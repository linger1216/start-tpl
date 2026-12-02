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
	"stacktpl/server/internal/library/captcha"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/session"
	authsvc "stacktpl/server/internal/service/auth"
	"stacktpl/server/internal/service/authz"
	usersvc "stacktpl/server/internal/service/user"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) Captcha(ctx context.Context, req *v1.CaptchaReq) (*v1.CaptchaRes, error) {
	res := &v1.CaptchaRes{Enabled: captcha.Enabled(ctx)}
	if !res.Enabled {
		return res, nil
	}
	info, err := captcha.Generate()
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

func (c *Controller) VerifyCaptcha(ctx context.Context, req *v1.VerifyCaptchaReq) (*v1.VerifyCaptchaRes, error) {
	proof, ok := captcha.VerifyAndIssueProof(req.CaptchaId, req.CaptchaX, req.CaptchaY)
	if !ok {
		return nil, gerror.NewCode(consts.CodeBadRequest, "验证失败,请重试")
	}
	return &v1.VerifyCaptchaRes{Verified: true, Proof: proof}, nil
}

func (c *Controller) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	r := g.RequestFromCtx(ctx)
	result, err := authsvc.Login(ctx, authsvc.LoginInput{
		Email:        req.Email,
		Password:     req.Password,
		CaptchaID:    req.CaptchaId,
		CaptchaX:     req.CaptchaX,
		CaptchaY:     req.CaptchaY,
		CaptchaProof: req.CaptchaProof,
		// 限流与锁定按 TCP 对端 IP,不信任客户端可伪造的 X-Forwarded-For。
		IP:        r.GetRemoteIp(),
		UserAgent: r.GetHeader("User-Agent"),
	})
	if err != nil {
		return nil, err
	}
	setSessionCookie(r, result.Token, result.ExpiresAt)
	clearLegacyCookies(r)
	return &v1.LoginRes{
		User:      v1.UserInfo{Id: result.User.ID, Name: result.User.Name, Email: result.User.Email},
		ExpiresAt: result.ExpiresAt.Time.UTC().Format(time.RFC3339),
	}, nil
}

func (c *Controller) Logout(ctx context.Context, req *v1.LogoutReq) (*v1.LogoutRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.Token(r)
	if err := authsvc.Logout(ctx, token); err != nil {
		return nil, err
	}
	clearSessionCookie(r)
	clearLegacyCookies(r)
	return &v1.LogoutRes{}, nil
}

func (c *Controller) Me(ctx context.Context, req *v1.MeReq) (*v1.MeRes, error) {
	r := g.RequestFromCtx(ctx)
	identity, err := authsvc.Me(ctx, session.Token(r))
	if err != nil {
		return nil, err
	}
	user := v1.UserInfo{Id: identity.ID, Name: identity.Name, Email: identity.Email}
	return &user, nil
}

func (c *Controller) Access(ctx context.Context, req *v1.AccessReq) (*v1.AccessRes, error) {
	r := g.RequestFromCtx(ctx)
	identity, err := authsvc.Me(ctx, session.Token(r))
	if err != nil {
		return nil, err
	}
	allowed, pageName, err := authz.CanViewPath(ctx, identity.ID, req.Path)
	if err != nil {
		return nil, err
	}
	info := v1.AccessInfo{Allowed: allowed, PageName: pageName}
	return &info, nil
}

func (c *Controller) Profile(ctx context.Context, req *v1.ProfileReq) (*v1.ProfileRes, error) {
	r := g.RequestFromCtx(ctx)
	identity, err := authsvc.Me(ctx, session.Token(r))
	if err != nil {
		return nil, err
	}
	row, err := usersvc.Get(ctx, identity.ID, true)
	if err != nil {
		return nil, err
	}
	info := profileOf(ctx, row)
	return &info, nil
}

func (c *Controller) UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (*v1.UpdateProfileRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.Token(r)
	if err := authsvc.UpdateProfile(ctx, token, req.Name); err != nil {
		return nil, err
	}
	identity, err := authsvc.Me(ctx, token)
	if err != nil {
		return nil, err
	}
	row, err := usersvc.Get(ctx, identity.ID, true)
	if err != nil {
		return nil, err
	}
	info := profileOf(ctx, row)
	return &info, nil
}

func profileOf(ctx context.Context, row *usersvc.Row) v1.ProfileInfo {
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
	isAdmin, _ := authz.IsAdmin(ctx, user.Id)
	return v1.ProfileInfo{
		CommonDto:     v1.NewCommon(user.Id, user.Status, user.CreatedBy, user.UpdatedBy, user.CreatedAt, user.UpdatedAt),
		Name:          user.Name,
		Email:         user.Email,
		Phone:         convert.Optional(user.Phone),
		Image:         convert.Optional(user.Image),
		EmailVerified: user.EmailVerified == 1,
		IsAdmin:       isAdmin,
		Roles:         roles,
		Departments:   departments,
	}
}

func (c *Controller) SendEmailVerification(ctx context.Context, req *v1.SendEmailVerificationReq) (*v1.SendEmailVerificationRes, error) {
	r := g.RequestFromCtx(ctx)
	if _, err := authsvc.SendEmailVerification(ctx, session.Token(r)); err != nil {
		return nil, err
	}
	return &v1.SendEmailVerificationRes{Sent: true}, nil
}

func (c *Controller) ChangeEmail(ctx context.Context, req *v1.ChangeEmailReq) (*v1.ChangeEmailRes, error) {
	r := g.RequestFromCtx(ctx)
	if _, err := authsvc.RequestEmailChange(ctx, session.Token(r), req.Email, req.Password); err != nil {
		return nil, err
	}
	return &v1.ChangeEmailRes{Sent: true}, nil
}

func (c *Controller) VerifyEmail(ctx context.Context, req *v1.VerifyEmailReq) (*v1.VerifyEmailRes, error) {
	email, err := authsvc.VerifyEmail(ctx, req.Token)
	if err != nil {
		return nil, err
	}
	return &v1.VerifyEmailRes{Verified: true, Email: email}, nil
}

func (c *Controller) Sessions(ctx context.Context, req *v1.SessionsReq) (*v1.SessionsRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.Token(r)
	identity, err := authsvc.Me(ctx, token)
	if err != nil {
		return nil, err
	}
	devices, err := session.ListDevices(ctx, identity.ID, token)
	if err != nil {
		return nil, err
	}
	rows := make([]v1.SessionItem, 0, len(devices))
	for _, device := range devices {
		rows = append(rows, v1.SessionItem{
			Id:        device.ID,
			Ip:        device.IP,
			UserAgent: device.UserAgent,
			CreatedAt: convert.TimeString(device.CreatedAt),
			ExpiresAt: convert.TimeString(device.ExpiresAt),
			Current:   device.Current,
		})
	}
	return &v1.SessionsRes{Rows: rows}, nil
}

func (c *Controller) RemoveSession(ctx context.Context, req *v1.RemoveSessionReq) (*v1.RemoveSessionRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.Token(r)
	identity, err := authsvc.Me(ctx, token)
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

func (c *Controller) RemoveOtherSessions(ctx context.Context, req *v1.RemoveOtherSessionsReq) (*v1.RemoveOtherSessionsRes, error) {
	r := g.RequestFromCtx(ctx)
	token := session.Token(r)
	identity, err := authsvc.Me(ctx, token)
	if err != nil {
		return nil, err
	}
	if err = session.RevokeOthers(ctx, identity.ID, token); err != nil {
		return nil, err
	}
	return &v1.RemoveOtherSessionsRes{Success: true}, nil
}

func (c *Controller) ForgotPassword(ctx context.Context, req *v1.ForgotPasswordReq) (*v1.ForgotPasswordRes, error) {
	if _, err := authsvc.RequestPasswordReset(ctx, req.Email); err != nil {
		return nil, err
	}
	return &v1.ForgotPasswordRes{}, nil
}

func (c *Controller) ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (*v1.ResetPasswordRes, error) {
	if err := authsvc.ResetPasswordByToken(ctx, req.Token, req.NewPassword); err != nil {
		return nil, err
	}
	return &v1.ResetPasswordRes{}, nil
}

func (c *Controller) Password(ctx context.Context, req *v1.PasswordReq) (*v1.PasswordRes, error) {
	r := g.RequestFromCtx(ctx)
	if err := authsvc.ChangePassword(ctx, session.Token(r), req.OldPassword, req.NewPassword); err != nil {
		return nil, err
	}
	return &v1.PasswordRes{}, nil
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
