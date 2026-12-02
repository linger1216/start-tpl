package auth

import (
	"context"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/mailer"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	usersvc "stacktpl/server/internal/service/user"
)

const purposeResetPassword = "password_reset"

// RequestPasswordReset 发重置密码邮件,返回原始令牌(仅测试用)。
// 无论邮箱是否存在都静默成功,避免枚举账号。
func RequestPasswordReset(ctx context.Context, email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !usersvc.ValidEmail(email) {
		return "", nil
	}
	cols := dao.SysUser.Columns()
	record, err := dao.SysUser.Ctx(ctx).
		Where(cols.Email, email).
		Where(cols.Status, 1).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil {
		g.Log().Errorf(ctx, "查询重置密码用户失败: %v", err)
		return "", nil
	}
	if record.IsEmpty() {
		return "", nil
	}
	var user entity.SysUser
	if err = record.Struct(&user); err != nil {
		g.Log().Errorf(ctx, "解析重置密码用户失败: %v", err)
		return "", nil
	}
	raw, err := createVerification(ctx, user.Id, purposeResetPassword, email)
	if err != nil {
		// 冷却中或写入失败都不向外透露,只记录日志。
		g.Log().Warningf(ctx, "创建重置密码令牌失败: %v", err)
		return "", nil
	}
	link := siteURL() + "/reset-password?token=" + url.QueryEscape(raw)
	if err = mailer.Send(ctx, email, "重置密码", mailHTML("重置密码", "点击下面的按钮设置新密码。", link, user.Name)); err != nil {
		deleteVerification(ctx, user.Id, purposeResetPassword)
		g.Log().Errorf(ctx, "发送重置密码邮件失败: %v", err)
		return "", nil
	}
	return raw, nil
}

// ResetPasswordByToken 消费令牌并设置新密码,成功后吊销全部会话。
func ResetPasswordByToken(ctx context.Context, token, newPassword string) error {
	if length := utf8.RuneCountInString(newPassword); length < 8 {
		return gerror.NewCode(consts.CodeBadRequest, "新密码至少 8 位")
	} else if length > 128 {
		return gerror.NewCode(consts.CodeBadRequest, "密码不能超过 128 位")
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return gerror.NewCode(consts.CodeBadRequest, "重置链接无效或已过期")
	}
	cols := dao.SysVerification.Columns()
	record, err := dao.SysVerification.Ctx(ctx).
		Where(cols.Value, hashToken(token)).
		WhereGT(cols.ExpiresAt, gtime.Now()).
		One()
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return gerror.NewCode(consts.CodeBadRequest, "重置链接无效或已过期")
	}
	var item entity.SysVerification
	if err = record.Struct(&item); err != nil {
		return err
	}
	if item.Purpose != purposeResetPassword {
		return gerror.NewCode(consts.CodeBadRequest, "重置链接无效或已过期")
	}
	user, err := userByID(ctx, item.UserId)
	if err != nil {
		return gerror.NewCode(consts.CodeBadRequest, "重置链接无效或已过期")
	}
	if !strings.EqualFold(user.Email, item.Identifier) {
		return gerror.NewCode(consts.CodeBadRequest, "邮箱已变更,请重新申请")
	}
	account, err := accountOf(ctx, user.Id)
	if err != nil || account == nil {
		return gerror.NewCode(consts.CodeBadRequest, "账号不存在")
	}
	if _, err = dao.SysVerification.Ctx(ctx).Where(cols.Id, item.Id).Delete(); err != nil {
		return err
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
	_ = clearFailures(ctx, user.Email)
	return session.RevokeOthers(ctx, user.Id, "")
}
