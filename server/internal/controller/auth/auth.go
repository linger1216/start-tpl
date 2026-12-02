// Package auth 暴露登录、登出、会话与改密接口。
package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/library/captcha"
	"stacktpl/server/internal/library/session"
	authsvc "stacktpl/server/internal/service/auth"
	"stacktpl/server/internal/service/authz"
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

func (c *Controller) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	r := g.RequestFromCtx(ctx)
	result, err := authsvc.Login(ctx, authsvc.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		CaptchaID: req.CaptchaId,
		CaptchaX:  req.CaptchaX,
		CaptchaY:  req.CaptchaY,
		IP:        r.GetClientIp(),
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
