// Package auth 实现登录、会话、改密等认证业务。
package auth

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/captcha"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/mailer"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/library/ratelimit"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
)

const providerCredential = "credential"

// Login 依次校验验证码、IP 失败频率、账号锁定和密码，最后签发数据库会话。
// 返回原始令牌及到期时间，由 controller 写入 Cookie；身份用于组装登录响应。
func Login(
	ctx context.Context,
	email, plainPassword, captchaID string,
	captchaX, captchaY int,
	captchaProof, ip, userAgent string,
) (string, *gtime.Time, session.Identity, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if captcha.IsEnabled(ctx) && !captcha.ConsumeProof(captchaProof) && !captcha.VerifyAndConsume(captchaID, captchaX, captchaY) {
		return "", nil, session.Identity{}, gerror.NewCode(consts.CodeBadRequest, "验证码错误或已过期")
	}
	// IP 限流与邮箱锁定分别约束同一来源和同一账号，失败时两者都会计数。
	limitKey := ratelimit.LoginKey(ip)
	if allowed, err := ratelimit.IsWithinLimit(ctx, limitKey, ratelimit.LoginLimit); err != nil {
		return "", nil, session.Identity{}, err
	} else if !allowed {
		return "", nil, session.Identity{}, gerror.NewCode(consts.CodeTooManyRequests, "登录尝试过于频繁,请稍后再试")
	}
	if remaining, err := loginLockRemaining(ctx, email); err != nil {
		return "", nil, session.Identity{}, err
	} else if remaining > 0 {
		seconds := int(math.Ceil(remaining.Seconds()))
		return "", nil, session.Identity{}, gerror.NewCodef(consts.CodeTooManyRequests, "账号已被锁定,请 %d 秒后再试", seconds)
	}

	user, hash, err := lookupLoginCredentials(ctx, email)
	if err != nil {
		return "", nil, session.Identity{}, err
	}
	// 不区分用户不存在和密码错误的对外文案，避免直接暴露账号是否存在。
	if user == nil || hash == "" {
		if err = recordLoginFailure(ctx, email, ip); err != nil {
			return "", nil, session.Identity{}, err
		}
		if err = ratelimit.Increment(ctx, limitKey); err != nil {
			return "", nil, session.Identity{}, err
		}
		return "", nil, session.Identity{}, errInvalidCredentials()
	}
	ok, err := password.Verify(hash, plainPassword)
	if err != nil || !ok {
		if err = recordLoginFailure(ctx, email, ip); err != nil {
			return "", nil, session.Identity{}, err
		}
		if err = ratelimit.Increment(ctx, limitKey); err != nil {
			return "", nil, session.Identity{}, err
		}
		return "", nil, session.Identity{}, errInvalidCredentials()
	}
	// 凭据正确后清除账号失败记录，再创建新的会话。
	if err = resetLoginLockout(ctx, email); err != nil {
		return "", nil, session.Identity{}, err
	}

	token, expires, err := session.CreateSession(ctx, user.ID, ip, userAgent)
	if err != nil {
		return "", nil, session.Identity{}, err
	}
	return token, expires, *user, nil
}

// CurrentIdentity 用会话令牌换当前用户;未登录返回 UNAUTHORIZED。
func CurrentIdentity(ctx context.Context, token string) (*session.Identity, error) {
	identity, err := session.ResolveIdentity(ctx, token)
	if err != nil {
		return nil, err
	}
	if identity == nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "请先登录")
	}
	return identity, nil
}

func Logout(ctx context.Context, token string) error {
	return session.RevokeSession(ctx, token)
}

// ChangePassword 校验原密码后更新哈希,并吊销其它会话。
func ChangePassword(ctx context.Context, token, oldPassword, newPassword string) error {
	identity, err := CurrentIdentity(ctx, token)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(newPassword) < 8 {
		return gerror.NewCode(consts.CodeBadRequest, "新密码至少 8 位")
	}
	account, err := credentialAccountOf(ctx, identity.ID)
	if err != nil {
		return err
	}
	if account == nil {
		return gerror.NewCode(consts.CodeBadRequest, "账号不存在")
	}
	ok, err := password.Verify(account.Password, oldPassword)
	if err != nil || !ok {
		return gerror.NewCode(consts.CodeBadRequest, "原密码不正确")
	}
	hash, err := password.Hash(newPassword)
	if err != nil {
		return err
	}
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.SysAccount.Ctx(ctx).TX(tx).Where(dao.SysAccount.Columns().Id, account.Id).Data(do.SysAccount{Password: hash}).Update(); err != nil {
			return err
		}
		cols := dao.SysSession.Columns()
		_, err := dao.SysSession.Ctx(ctx).TX(tx).Where(cols.UserId, identity.ID).WhereNot(cols.SessionToken, token).Unscoped().Delete()
		return err
	})
	if err != nil {
		return err
	}
	if err = mailer.SendNotice(ctx, identity.Email, "密码已修改", "你的账号密码已修改,其它设备上的登录已失效。如非本人操作,请立即联系管理员。"); err != nil {
		g.Log().Warningf(ctx, "发送改密通知失败: %v", err)
	}
	return nil
}

// UpdateProfile 只允许改自己的显示名;邮箱与角色仍由管理员维护。
func UpdateProfile(ctx context.Context, token, name string) error {
	identity, err := CurrentIdentity(ctx, token)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return gerror.NewCode(consts.CodeBadRequest, "姓名不能为空")
	}
	if utf8.RuneCountInString(name) > 128 {
		return gerror.NewCode(consts.CodeBadRequest, "姓名不能超过 128 个字符")
	}
	admin, err := permission.IsAdmin(ctx, identity.ID)
	if err != nil {
		return err
	}
	if admin {
		return gerror.NewCode(consts.CodeForbidden, "管理员姓名不可修改")
	}
	_, err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, identity.ID).
		Data(do.SysUser{Name: name, UpdatedBy: convert.NullableActor(identity.ID)}).
		Update()
	return err
}

func lookupLoginCredentials(ctx context.Context, email string) (*session.Identity, string, error) {
	cols := dao.SysUser.Columns()
	record, err := dao.SysUser.Ctx(ctx).
		Where(cols.Email, email).
		Where(cols.Status, 1).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil || record.IsEmpty() {
		return nil, "", err
	}
	var u entity.SysUser
	if err = record.Struct(&u); err != nil {
		return nil, "", err
	}
	account, err := credentialAccountOf(ctx, u.Id)
	if err != nil || account == nil {
		return nil, "", err
	}
	return &session.Identity{ID: u.Id, Name: u.Name, Email: u.Email}, account.Password, nil
}

func credentialAccountOf(ctx context.Context, userID string) (*entity.SysAccount, error) {
	cols := dao.SysAccount.Columns()
	record, err := dao.SysAccount.Ctx(ctx).
		Where(cols.UserId, userID).
		Where(cols.Provider, providerCredential).
		One()
	if err != nil || record.IsEmpty() {
		return nil, err
	}
	var account entity.SysAccount
	if err = record.Struct(&account); err != nil {
		return nil, err
	}
	return &account, nil
}

func errInvalidCredentials() error {
	return gerror.NewCode(consts.CodeUnauthorized, "邮箱或密码错误")
}
