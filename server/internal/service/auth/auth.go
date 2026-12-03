// Package auth 实现登录、会话、改密等认证业务。
package auth

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/captcha"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/library/ratelimit"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/authz"
)

const providerCredential = "credential"

func Login(
	ctx context.Context,
	email, plainPassword, captchaID string,
	captchaX, captchaY int,
	captchaProof, ip, userAgent string,
) (string, *gtime.Time, session.Identity, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || plainPassword == "" {
		return "", nil, session.Identity{}, gerror.NewCode(consts.CodeBadRequest, "邮箱和密码不能为空")
	}
	if captcha.Enabled(ctx) && !captcha.ConsumeProof(captchaProof) && !captcha.Verify(captchaID, captchaX, captchaY) {
		return "", nil, session.Identity{}, gerror.NewCode(consts.CodeBadRequest, "验证码错误或已过期")
	}
	limitKey := ratelimit.LoginKey(ip)
	if allowed, err := ratelimit.Allowed(ctx, limitKey, ratelimit.LoginLimit); err != nil {
		return "", nil, session.Identity{}, err
	} else if !allowed {
		return "", nil, session.Identity{}, gerror.NewCode(consts.CodeTooManyRequests, "登录尝试过于频繁,请稍后再试")
	}
	if remaining, err := lockRemaining(ctx, email); err != nil {
		return "", nil, session.Identity{}, err
	} else if remaining > 0 {
		seconds := int(math.Ceil(remaining.Seconds()))
		return "", nil, session.Identity{}, gerror.NewCodef(consts.CodeTooManyRequests, "账号已被锁定,请 %d 秒后再试", seconds)
	}

	user, hash, err := credentialsOf(ctx, email)
	if err != nil {
		return "", nil, session.Identity{}, err
	}
	if user == nil || hash == "" {
		_ = recordFailure(ctx, email, ip)
		_ = ratelimit.Hit(ctx, limitKey)
		return "", nil, session.Identity{}, errBadCredentials()
	}
	ok, err := password.Verify(hash, plainPassword)
	if err != nil || !ok {
		_ = recordFailure(ctx, email, ip)
		_ = ratelimit.Hit(ctx, limitKey)
		return "", nil, session.Identity{}, errBadCredentials()
	}
	if err = clearFailures(ctx, email); err != nil {
		return "", nil, session.Identity{}, err
	}

	token, expires, err := session.Issue(ctx, user.ID, ip, userAgent)
	if err != nil {
		return "", nil, session.Identity{}, err
	}
	return token, expires, *user, nil
}

// Me 用会话令牌换当前用户;未登录返回 UNAUTHORIZED。
func Me(ctx context.Context, token string) (*session.Identity, error) {
	identity, err := session.Resolve(ctx, token)
	if err != nil {
		return nil, err
	}
	if identity == nil {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "请先登录")
	}
	return identity, nil
}

func Logout(ctx context.Context, token string) error {
	return session.Revoke(ctx, token)
}

// ChangePassword 校验原密码后更新哈希,并吊销其它会话。
func ChangePassword(ctx context.Context, token, oldPassword, newPassword string) error {
	identity, err := Me(ctx, token)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(newPassword) < 8 {
		return gerror.NewCode(consts.CodeBadRequest, "新密码至少 8 位")
	}
	account, err := accountOf(ctx, identity.ID)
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
	if _, err = dao.SysAccount.Ctx(ctx).
		Where(dao.SysAccount.Columns().Id, account.Id).
		Data(do.SysAccount{Password: hash}).
		Update(); err != nil {
		return err
	}
	return session.RevokeOthers(ctx, identity.ID, token)
}

// UpdateProfile 只允许改自己的显示名;邮箱与角色仍由管理员维护。
func UpdateProfile(ctx context.Context, token, name string) error {
	identity, err := Me(ctx, token)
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
	admin, err := authz.IsAdmin(ctx, identity.ID)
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

func credentialsOf(ctx context.Context, email string) (*session.Identity, string, error) {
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
	account, err := accountOf(ctx, u.Id)
	if err != nil || account == nil {
		return nil, "", err
	}
	return &session.Identity{ID: u.Id, Name: u.Name, Email: u.Email}, account.Password, nil
}

func accountOf(ctx context.Context, userID string) (*entity.SysAccount, error) {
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

func errBadCredentials() error {
	return gerror.NewCode(consts.CodeUnauthorized, "邮箱或密码错误")
}
