package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/mailer"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	usersvc "stacktpl/server/internal/service/user"
)

const (
	purposeVerifyEmail = "email_verification"
	purposeChangeEmail = "email_change"
	verificationTTL    = 24 * time.Hour
	verificationCool   = time.Minute
)

// SendEmailVerification 给当前登录用户发验证信,返回原始令牌(仅测试用)。
func SendEmailVerification(ctx context.Context, sessionToken string) (string, error) {
	identity, err := CurrentIdentity(ctx, sessionToken)
	if err != nil {
		return "", err
	}
	user, err := findUserByID(ctx, identity.ID)
	if err != nil {
		return "", err
	}
	raw, err := createVerificationToken(ctx, user.Id, purposeVerifyEmail, user.Email)
	if err != nil {
		return "", err
	}
	link := siteBaseURL() + "/settings/profile?verifyToken=" + url.QueryEscape(raw)
	if err = mailer.Send(ctx, user.Email, "验证你的邮箱", verificationMailHTML("验证你的邮箱", "点击下面的按钮完成邮箱验证。", link, user.Name)); err != nil {
		deleteVerificationToken(ctx, user.Id, purposeVerifyEmail)
		return "", gerror.Wrap(err, "发送邮件失败")
	}
	return raw, nil
}

// RequestEmailChange 向新邮箱发确认信;点链接后才会真正换绑。
func RequestEmailChange(ctx context.Context, sessionToken, newEmail, currentPassword string) (string, error) {
	identity, err := CurrentIdentity(ctx, sessionToken)
	if err != nil {
		return "", err
	}
	account, err := credentialAccountOf(ctx, identity.ID)
	if err != nil {
		return "", err
	}
	if account == nil {
		return "", gerror.NewCode(consts.CodeBadRequest, "账号不存在")
	}
	ok, err := password.Verify(account.Password, currentPassword)
	if err != nil || !ok {
		return "", gerror.NewCode(consts.CodeBadRequest, "当前密码不正确")
	}
	newEmail = strings.ToLower(strings.TrimSpace(newEmail))
	if !usersvc.IsValidEmail(newEmail) {
		return "", gerror.NewCode(consts.CodeBadRequest, "请输入有效的邮箱地址")
	}
	if newEmail == strings.ToLower(identity.Email) {
		return "", gerror.NewCode(consts.CodeBadRequest, "新邮箱与当前邮箱相同")
	}
	if err = usersvc.AssertEmailFree(ctx, newEmail, identity.ID); err != nil {
		return "", err
	}
	raw, err := createVerificationToken(ctx, identity.ID, purposeChangeEmail, newEmail)
	if err != nil {
		return "", err
	}
	link := siteBaseURL() + "/settings/profile?verifyToken=" + url.QueryEscape(raw)
	if err = mailer.Send(ctx, newEmail, "确认更换邮箱", verificationMailHTML("确认更换邮箱", "你正在把账号邮箱更换为 "+newEmail+",点击下面的按钮确认。", link, identity.Name)); err != nil {
		deleteVerificationToken(ctx, identity.ID, purposeChangeEmail)
		return "", gerror.Wrap(err, "发送邮件失败")
	}
	return raw, nil
}

// VerifyEmail 消费令牌:验证当前邮箱或完成邮箱换绑,返回用户 id 与确认后的邮箱。
func VerifyEmail(ctx context.Context, token string) (string, string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", "", gerror.NewCode(consts.CodeBadRequest, "验证链接无效或已过期")
	}
	cols := dao.SysVerification.Columns()
	record, err := dao.SysVerification.Ctx(ctx).
		Where(cols.Value, hashVerificationToken(token)).
		WhereGT(cols.ExpiresAt, gtime.Now()).
		One()
	if err != nil {
		return "", "", err
	}
	if record.IsEmpty() {
		return "", "", gerror.NewCode(consts.CodeBadRequest, "验证链接无效或已过期")
	}
	var item entity.SysVerification
	if err = record.Struct(&item); err != nil {
		return "", "", err
	}
	user, err := findUserByID(ctx, item.UserId)
	if err != nil {
		return "", "", err
	}
	switch item.Purpose {
	case purposeVerifyEmail:
		if !strings.EqualFold(user.Email, item.Identifier) {
			return "", "", gerror.NewCode(consts.CodeBadRequest, "邮箱已变更,请重新发送验证邮件")
		}
		if _, err = dao.SysVerification.Ctx(ctx).Where(cols.Id, item.Id).Delete(); err != nil {
			return "", "", err
		}
		if _, err = dao.SysUser.Ctx(ctx).
			Where(dao.SysUser.Columns().Id, user.Id).
			Data(do.SysUser{EmailVerified: 1, UpdatedBy: convert.NullableActor(user.Id)}).
			Update(); err != nil {
			return "", "", err
		}
		return user.Id, user.Email, nil
	case purposeChangeEmail:
		if err := usersvc.AssertEmailFree(ctx, item.Identifier, user.Id); err != nil {
			return "", "", err
		}
		if _, err = dao.SysVerification.Ctx(ctx).Where(cols.Id, item.Id).Delete(); err != nil {
			return "", "", err
		}
		confirmed, err := applyEmailChange(ctx, user, item.Identifier)
		return user.Id, confirmed, err
	default:
		_, _ = dao.SysVerification.Ctx(ctx).Where(cols.Id, item.Id).Delete()
		return "", "", gerror.NewCode(consts.CodeBadRequest, "验证链接无效或已过期")
	}
}

func applyEmailChange(ctx context.Context, user *entity.SysUser, newEmail string) (string, error) {
	if err := usersvc.AssertEmailFree(ctx, newEmail, user.Id); err != nil {
		return "", err
	}
	userCols := dao.SysUser.Columns()
	accountCols := dao.SysAccount.Columns()
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).
			Where(userCols.Id, user.Id).
			Data(do.SysUser{Email: newEmail, EmailVerified: 1, UpdatedBy: convert.NullableActor(user.Id)}).
			Update(); err != nil {
			return err
		}
		result, err := dao.SysAccount.Ctx(ctx).TX(tx).
			Where(accountCols.UserId, user.Id).
			Where(accountCols.Provider, providerCredential).
			Data(do.SysAccount{Identifier: newEmail, UpdatedBy: convert.NullableActor(user.Id)}).
			Update()
		if err != nil {
			return err
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			return gerror.NewCode(consts.CodeNotFound, "账号不存在")
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if err = mailer.SendNotice(ctx, user.Email, "邮箱已变更",
		fmt.Sprintf("你的登录邮箱已从 %s 变更为 %s。如非本人操作,请立即联系管理员。", user.Email, newEmail)); err != nil {
		g.Log().Warningf(ctx, "发送换绑通知失败: %v", err)
	}
	return newEmail, nil
}

func createVerificationToken(ctx context.Context, userID, purpose, identifier string) (string, error) {
	cols := dao.SysVerification.Columns()
	// 懒清理:每次发信顺手删过期令牌,避免表无限增长。
	if _, err := dao.SysVerification.Ctx(ctx).WhereLT(cols.ExpiresAt, gtime.Now()).Delete(); err != nil {
		return "", err
	}
	recent, err := dao.SysVerification.Ctx(ctx).
		Where(cols.UserId, userID).
		Where(cols.Purpose, purpose).
		WhereGT(cols.CreatedAt, gtime.Now().Add(-verificationCool)).
		Count()
	if err != nil {
		return "", err
	}
	if recent > 0 {
		return "", gerror.NewCode(consts.CodeTooManyRequests, "操作太频繁,请稍后再试")
	}
	if _, err = dao.SysVerification.Ctx(ctx).
		Where(cols.UserId, userID).
		Where(cols.Purpose, purpose).
		Delete(); err != nil {
		return "", err
	}
	raw, err := newVerificationToken()
	if err != nil {
		return "", err
	}
	_, err = dao.SysVerification.Ctx(ctx).Data(do.SysVerification{
		Id:         ids.New(),
		UserId:     userID,
		Identifier: identifier,
		Purpose:    purpose,
		Value:      hashVerificationToken(raw),
		ExpiresAt:  gtime.New(time.Now().Add(verificationTTL)),
	}).Insert()
	if err != nil {
		return "", err
	}
	return raw, nil
}

func deleteVerificationToken(ctx context.Context, userID, purpose string) {
	cols := dao.SysVerification.Columns()
	_, _ = dao.SysVerification.Ctx(ctx).
		Where(cols.UserId, userID).
		Where(cols.Purpose, purpose).
		Delete()
}

func findUserByID(ctx context.Context, id string) (*entity.SysUser, error) {
	cols := dao.SysUser.Columns()
	record, err := dao.SysUser.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "账号不存在")
	}
	var user entity.SysUser
	if err = record.Struct(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func siteBaseURL() string {
	if value := strings.TrimRight(strings.TrimSpace(os.Getenv("SITE_URL")), "/"); value != "" {
		return value
	}
	return "http://localhost:3000"
}

func hashVerificationToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newVerificationToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func verificationMailHTML(title, intro, link, name string) string {
	return fmt.Sprintf(`<div style="max-width:520px;margin:0 auto;padding:24px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;color:#1f2937">
  <h2 style="margin:0 0 16px;font-size:18px">%s</h2>
  <p style="margin:0 0 8px">%s,你好:</p>
  <p style="margin:0 0 16px">%s 链接 24 小时内有效,且只能使用一次。</p>
  <p style="margin:0 0 16px"><a href="%s" style="display:inline-block;padding:10px 18px;border-radius:6px;background:#2563eb;color:#fff;text-decoration:none">%s</a></p>
  <p style="margin:0 0 8px;color:#6b7280;font-size:12px">如果按钮无法点击,复制以下地址到浏览器:</p>
  <p style="margin:0;word-break:break-all;font-size:12px;color:#6b7280">%s</p>
</div>`, html.EscapeString(title), html.EscapeString(name), html.EscapeString(intro), html.EscapeString(link), html.EscapeString(title), html.EscapeString(link))
}
