// Package auth 暴露登录、登出、会话与改密接口。
package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/captcha"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/session"
	authsvc "stacktpl/server/internal/service/auth"
	"stacktpl/server/internal/service/permission"
	usersvc "stacktpl/server/internal/service/user"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// Captcha 处理取登录验证码请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Captcha(ctx context.Context, req *v1.CaptchaReq) (*v1.CaptchaRes, error) {
	res := &v1.CaptchaRes{Enabled: captcha.IsEnabled(ctx)}
	if !res.Enabled {
		return res, nil
	}
	info, err := captcha.GenerateChallenge()
	if err != nil {
		return nil, err
	}
	res.CaptchaId = info.ID
	res.Image = info.Image
	res.Thumb = info.Thumb
	res.ThumbX = info.ThumbX
	res.ThumbY = info.ThumbY
	res.ThumbWidth = info.ThumbWidth
	res.ThumbHeight = info.ThumbHeight
	return res, nil
}

// VerifyCaptcha 处理校验滑动验证码请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) VerifyCaptcha(ctx context.Context, req *v1.VerifyCaptchaReq) (*v1.VerifyCaptchaRes, error) {
	proof, ok := captcha.VerifyAndIssueProof(req.CaptchaId, req.CaptchaX, req.CaptchaY)
	if !ok {
		return nil, gerror.NewCode(consts.CodeBadRequest, "验证失败,请重试")
	}
	return &v1.VerifyCaptchaRes{Verified: true, Proof: proof}, nil
}

// Login 处理邮箱密码登录请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	r := g.RequestFromCtx(ctx)
	token, expiresAt, user, err := authsvc.Login(
		ctx,
		req.Email, req.Password, req.CaptchaId,
		req.CaptchaX, req.CaptchaY,
		req.CaptchaProof,
		// 限流与锁定按 TCP 对端 IP,不信任客户端可伪造的 X-Forwarded-For。
		r.GetRemoteIp(),
		r.GetHeader("User-Agent"),
	)
	if err != nil {
		writeAuthAudit(ctx, "auth.login", "登录", "", "", req.Email, err)
		return nil, err
	}
	writeAuthAudit(ctx, "auth.login", "登录", user.ID, user.Name, user.Email, nil)
	// 身份校验与会话落库成功后才下发 Cookie；响应体返回用户和到期时间。
	setSessionCookie(r, token, expiresAt)
	clearLegacyCookies(r)
	return &v1.LoginRes{
		User:      v1.SessionUser{Id: user.ID, Name: user.Name, Email: user.Email},
		ExpiresAt: expiresAt.Time.UTC().Format(time.RFC3339),
	}, nil
}

// Logout 处理退出登录请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Logout(ctx context.Context, req *v1.LogoutReq) (*v1.LogoutRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.TokenFromRequest(r)
	identity, _ := authsvc.CurrentIdentity(ctx, token)
	operatorID, operatorName, target := "", "", ""
	if identity != nil {
		operatorID, operatorName, target = identity.ID, identity.Name, identity.Email
	}
	if err := authsvc.Logout(ctx, token); err != nil {
		writeAuthAudit(ctx, "auth.logout", "登出", operatorID, operatorName, target, err)
		return nil, err
	}
	writeAuthAudit(ctx, "auth.logout", "登出", operatorID, operatorName, target, nil)
	clearSessionCookie(r)
	clearLegacyCookies(r)
	return &v1.LogoutRes{}, nil
}

// Session 处理当前登录用户请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Session(ctx context.Context, req *v1.SessionReq) (*v1.SessionRes, error) {
	r := g.RequestFromCtx(ctx)
	identity, err := authsvc.CurrentIdentity(ctx, session.TokenFromRequest(r))
	if err != nil {
		return nil, err
	}
	user := v1.SessionUser{Id: identity.ID, Name: identity.Name, Email: identity.Email}
	return &user, nil
}

// AccessCheck 处理当前用户能否打开指定页面请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) AccessCheck(ctx context.Context, req *v1.AccessCheckReq) (*v1.AccessCheckRes, error) {
	r := g.RequestFromCtx(ctx)
	identity, err := authsvc.CurrentIdentity(ctx, session.TokenFromRequest(r))
	if err != nil {
		return nil, err
	}
	// 页面访问检查只判断当前路径；业务写入接口仍各自检查操作权限。
	allowed, pageName, err := permission.CanViewPath(ctx, identity.ID, req.Path)
	if err != nil {
		return nil, err
	}
	info := v1.AccessInfo{Allowed: allowed, PageName: pageName}
	return &info, nil
}

// Profile 处理个人资料请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Profile(ctx context.Context, req *v1.ProfileReq) (*v1.ProfileRes, error) {
	r := g.RequestFromCtx(ctx)
	identity, err := authsvc.CurrentIdentity(ctx, session.TokenFromRequest(r))
	if err != nil {
		return nil, err
	}
	row, err := usersvc.GetByID(ctx, identity.ID, true)
	if err != nil {
		return nil, err
	}
	info, err := profileInfoOf(ctx, row)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

// UpdateProfile 处理修改自己的姓名请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (*v1.UpdateProfileRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.TokenFromRequest(r)
	if err := authsvc.UpdateProfile(ctx, token, req.Name); err != nil {
		return nil, err
	}
	identity, err := authsvc.CurrentIdentity(ctx, token)
	if err != nil {
		return nil, err
	}
	row, err := usersvc.GetByID(ctx, identity.ID, true)
	if err != nil {
		return nil, err
	}
	info, err := profileInfoOf(ctx, row)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

// UpdateAvatar 修改当前用户头像。
func (c *Controller) UpdateAvatar(ctx context.Context, req *v1.UpdateAvatarReq) (*v1.UpdateAvatarRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.TokenFromRequest(r)
	identity, err := authsvc.CurrentIdentity(ctx, token)
	if err != nil {
		return nil, err
	}
	err = authsvc.UpdateProfileAvatar(ctx, token, req.Image)
	writeAuthAudit(ctx, "auth.updateAvatar", "修改头像", identity.ID, identity.Name, identity.Email, err)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateAvatarRes{Success: true}, nil
}

func profileInfoOf(ctx context.Context, row *usersvc.Row) (v1.ProfileInfo, error) {
	info, err := convert.MapStruct[v1.ProfileInfo](row)
	if err != nil {
		return info, err
	}
	roles := make([]v1.ProfileRef, 0, len(row.RoleIDs))
	for i, id := range row.RoleIDs {
		name := ""
		if i < len(row.RoleNames) {
			name = row.RoleNames[i]
		}
		roles = append(roles, v1.ProfileRef{Id: id, Name: name})
	}
	departments := make([]v1.ProfileRef, 0, len(row.DepartmentIDs))
	for i, id := range row.DepartmentIDs {
		name := ""
		if i < len(row.DepartmentNames) {
			name = row.DepartmentNames[i]
		}
		departments = append(departments, v1.ProfileRef{Id: id, Name: name})
	}
	user := row.User
	isAdmin, _ := permission.IsAdmin(ctx, user.Id)
	info.CommonDto = v1.NewCommon(user.Id, user.Status, user.CreatedBy, user.UpdatedBy, user.CreatedAt, user.UpdatedAt)
	info.Name = user.Name
	info.Email = user.Email
	info.Phone = convert.Optional(user.Phone)
	info.Image = convert.Optional(user.Image)
	info.EmailVerified = user.EmailVerified == 1
	info.IsAdmin = isAdmin
	info.Roles = roles
	info.Departments = departments
	return info, nil
}

// SendEmailVerification 处理发送邮箱验证邮件请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) SendEmailVerification(ctx context.Context, req *v1.SendEmailVerificationReq) (*v1.SendEmailVerificationRes, error) {
	r := g.RequestFromCtx(ctx)
	identity, err := authsvc.CurrentIdentity(ctx, session.TokenFromRequest(r))
	if err != nil {
		return nil, err
	}
	_, err = authsvc.SendEmailVerification(ctx, session.TokenFromRequest(r))
	writeAuthAudit(ctx, "auth.sendVerification", "发送验证邮件", identity.ID, identity.Name, identity.Email, err)
	if err != nil {
		return nil, err
	}
	return &v1.SendEmailVerificationRes{Sent: true}, nil
}

// ChangeEmail 处理申请更换邮箱请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ChangeEmail(ctx context.Context, req *v1.ChangeEmailReq) (*v1.ChangeEmailRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.TokenFromRequest(r)
	identity, err := authsvc.CurrentIdentity(ctx, token)
	if err != nil {
		return nil, err
	}
	_, err = authsvc.RequestEmailChange(ctx, token, req.Email, req.Password)
	writeAuthAudit(ctx, "auth.changeEmail", "申请换绑邮箱", identity.ID, identity.Name, req.Email, err)
	if err != nil {
		return nil, err
	}
	return &v1.ChangeEmailRes{Sent: true}, nil
}

// VerifyEmail 处理消费邮箱验证令牌请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) VerifyEmail(ctx context.Context, req *v1.VerifyEmailReq) (*v1.VerifyEmailRes, error) {
	userID, email, err := authsvc.VerifyEmail(ctx, req.Token)
	writeAuthAudit(ctx, "auth.verifyEmail", "验证邮箱", userID, "", email, err)
	if err != nil {
		return nil, err
	}
	return &v1.VerifyEmailRes{Verified: true, Email: email}, nil
}

// ListSessions 处理我的登录设备请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ListSessions(ctx context.Context, req *v1.ListSessionsReq) (*v1.ListSessionsRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.TokenFromRequest(r)
	identity, err := authsvc.CurrentIdentity(ctx, token)
	if err != nil {
		return nil, err
	}
	devices, err := session.ListDevices(ctx, identity.ID, token)
	if err != nil {
		return nil, err
	}
	rows := make([]v1.SessionDeviceItem, 0, len(devices))
	for _, device := range devices {
		item, mapErr := convert.MapStruct[v1.SessionDeviceItem](device)
		if mapErr != nil {
			return nil, mapErr
		}
		item.Id = device.ID
		item.Ip = device.IP
		item.UserAgent = device.UserAgent
		item.CreatedAt = convert.TimeString(device.CreatedAt)
		item.ExpiresAt = convert.TimeString(device.ExpiresAt)
		item.Current = device.Current
		rows = append(rows, item)
	}
	return &v1.ListSessionsRes{Rows: rows}, nil
}

// RemoveSession 处理退出指定设备请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) RemoveSession(ctx context.Context, req *v1.RemoveSessionReq) (*v1.RemoveSessionRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.TokenFromRequest(r)
	identity, err := authsvc.CurrentIdentity(ctx, token)
	if err != nil {
		return nil, err
	}
	current, err := session.RevokeDevice(ctx, identity.ID, req.Id, token)
	if err != nil {
		return nil, err
	}
	if current {
		clearSessionCookie(r)
	}
	return &v1.RemoveSessionRes{Success: true, Current: current}, nil
}

// RemoveOtherSessions 处理退出其它设备请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) RemoveOtherSessions(ctx context.Context, req *v1.RemoveOtherSessionsReq) (*v1.RemoveOtherSessionsRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.TokenFromRequest(r)
	identity, err := authsvc.CurrentIdentity(ctx, token)
	if err != nil {
		return nil, err
	}
	if err = session.RevokeOtherSessions(ctx, identity.ID, token); err != nil {
		return nil, err
	}
	return &v1.RemoveOtherSessionsRes{Success: true}, nil
}

// ForgotPassword 处理发送重置密码邮件请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ForgotPassword(ctx context.Context, req *v1.ForgotPasswordReq) (*v1.ForgotPasswordRes, error) {
	_, err := authsvc.RequestPasswordReset(ctx, req.Email)
	writeAuthAudit(ctx, "auth.forgotPassword", "申请重置密码", "", "", req.Email, err)
	if err != nil {
		return nil, err
	}
	return &v1.ForgotPasswordRes{}, nil
}

// ResetPassword 处理用令牌重置密码请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (*v1.ResetPasswordRes, error) {
	userID, email, err := authsvc.ResetPasswordByToken(ctx, req.Token, req.NewPassword)
	writeAuthAudit(ctx, "auth.resetPassword", "重置密码", userID, "", email, err)
	if err != nil {
		return nil, err
	}
	return &v1.ResetPasswordRes{}, nil
}

// ChangePassword 处理修改密码请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ChangePassword(ctx context.Context, req *v1.ChangePasswordReq) (*v1.ChangePasswordRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.TokenFromRequest(r)
	identity, _ := authsvc.CurrentIdentity(ctx, token)
	operatorID, operatorName, target := "", "", ""
	if identity != nil {
		operatorID, operatorName, target = identity.ID, identity.Name, identity.Email
	}
	err := authsvc.ChangePassword(ctx, token, req.OldPassword, req.NewPassword)
	writeAuthAudit(ctx, "auth.changePassword", "修改密码", operatorID, operatorName, target, err)
	if err != nil {
		return nil, err
	}
	return &v1.ChangePasswordRes{}, nil
}

func writeAuthAudit(ctx context.Context, path, label, operatorID, operatorName, target string, actionErr error) {
	audit.Write(ctx, audit.Entry{
		Path:         path,
		Label:        label,
		OperatorID:   operatorID,
		OperatorName: operatorName,
		Target:       target,
		Err:          actionErr,
	})
}

func setSessionCookie(r *ghttp.Request, token string, expires *gtime.Time) {
	r.Cookie.SetHttpCookie(&http.Cookie{
		Name:     session.CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecure(r),
		SameSite: http.SameSiteLaxMode,
		Expires:  expires.Time,
		MaxAge:   int(timeUntil(expires)),
	})
}

// clearLegacyCookies 清掉旧系统遗留的 cookie,避免浏览器一直带着无关凭据。
func clearLegacyCookies(r *ghttp.Request) {
	for _, name := range []string{"better-auth.session_token", "__Secure-better-auth.session_token", "better-auth.session_data", "impersonator_id", "sid"} {
		r.Cookie.SetHttpCookie(&http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   isSecure(r),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		})
	}
}

func clearSessionCookie(r *ghttp.Request) {
	r.Cookie.SetHttpCookie(&http.Cookie{
		Name:     session.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecure(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func isSecure(r *ghttp.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.GetHeader("X-Forwarded-Proto"), "https")
}

func timeUntil(expires *gtime.Time) int {
	seconds := int(expires.Time.Sub(gtime.Now().Time).Seconds())
	if seconds < 0 {
		return 0
	}
	return seconds
}
