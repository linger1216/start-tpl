package auth

import (
	"context"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/mailer"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/model/entity"
	usersvc "stacktpl/server/internal/service/user"
)

const purposeResetPassword = "password_reset"

// RequestPasswordReset 发重置密码邮件,返回原始令牌(仅测试用)。
// 无论邮箱是否存在都静默成功,避免枚举账号。
func RequestPasswordReset(ctx context.Context, email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !usersvc.IsValidEmail(email) {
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
	raw, err := createVerificationToken(ctx, user.Id, purposeResetPassword, email)
	if err != nil {
		// 冷却中或写入失败都不向外透露,只记录日志。
		g.Log().Warningf(ctx, "创建重置密码令牌失败: %v", err)
		return "", nil
	}
	link := siteBaseURL() + "/reset-password?token=" + url.QueryEscape(raw)
	if err = mailer.Send(ctx, email, "重置密码", verificationMailHTML("重置密码", "点击下面的按钮设置新密码。", link, user.Name)); err != nil {
		deleteVerificationToken(ctx, user.Id, purposeResetPassword)
		g.Log().Errorf(ctx, "发送重置密码邮件失败: %v", err)
		return "", nil
	}
	return raw, nil
}

// ResetPasswordByToken 消费令牌并设置新密码,成功后吊销全部会话,返回用户 id 与邮箱。
func ResetPasswordByToken(ctx context.Context, token, newPassword string) (string, string, error) {
	if length := utf8.RuneCountInString(newPassword); length < 8 {
		return "", "", gerror.NewCode(consts.CodeBadRequest, "新密码至少 8 位")
	} else if length > 128 {
		return "", "", gerror.NewCode(consts.CodeBadRequest, "密码不能超过 128 位")
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", "", gerror.NewCode(consts.CodeBadRequest, "重置链接无效或已过期")
	}
	// 先用廉价查询排除无效令牌，避免对每个无效请求执行密码哈希。
	cols := dao.SysVerification.Columns()
	digest := hashVerificationToken(token)
	exists, err := dao.SysVerification.Ctx(ctx).Where(cols.Value, digest).
		Where(cols.Purpose, purposeResetPassword).WhereGT(cols.ExpiresAt, gtime.Now()).Exist()
	if err != nil {
		return "", "", err
	}
	if !exists {
		return "", "", gerror.NewCode(consts.CodeBadRequest, "重置链接无效或已过期")
	}
	hash, err := password.Hash(newPassword)
	if err != nil {
		return "", "", err
	}
	var userID, email string
	// 哈希期间令牌可能被其他请求消费，因此事务内仍需加锁复核。
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		record, err := dao.SysVerification.Ctx(ctx).TX(tx).Where(cols.Value, digest).WhereGT(cols.ExpiresAt, gtime.Now()).LockUpdate().One()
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
		userCols := dao.SysUser.Columns()
		userRecord, err := dao.SysUser.Ctx(ctx).TX(tx).Where(userCols.Id, item.UserId).LockUpdate().One()
		if err != nil {
			return err
		}
		if userRecord.IsEmpty() {
			return gerror.NewCode(consts.CodeBadRequest, "重置链接无效或已过期")
		}
		var user entity.SysUser
		if err = userRecord.Struct(&user); err != nil {
			return err
		}
		if !strings.EqualFold(user.Email, item.Identifier) {
			return gerror.NewCode(consts.CodeBadRequest, "邮箱已变更,请重新申请")
		}
		if err = usersvc.ResetCredentialsTx(ctx, tx, user.Id, user.Email, hash, user.Id); err != nil {
			return err
		}
		if _, err = dao.SysVerification.Ctx(ctx).TX(tx).Where(cols.Id, item.Id).Unscoped().Delete(); err != nil {
			return err
		}
		userID, email = user.Id, user.Email
		return nil
	})
	if err != nil {
		return "", "", err
	}
	if err = mailer.SendNotice(ctx, email, "密码已重置", "你的账号密码已通过邮件链接重置。如非本人操作,请立即联系管理员。"); err != nil {
		g.Log().Warningf(ctx, "发送密码重置通知失败: %v", err)
	}
	return userID, email, nil
}
