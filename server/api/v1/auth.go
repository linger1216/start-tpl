package v1

import "github.com/gogf/gf/v2/frame/g"

type UserInfo struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CaptchaReq struct {
	g.Meta `path:"/auth/captcha" method:"get" tags:"Auth" summary:"取登录验证码"`
}

type CaptchaRes struct {
	Enabled   bool   `json:"enabled"`
	CaptchaId string `json:"captchaId"`
	Image     string `json:"image"`
}

type LoginReq struct {
	g.Meta        `path:"/auth/login" method:"post" tags:"Auth" summary:"邮箱密码登录"`
	Email         string `json:"email"`
	Password      string `json:"password"`
	CaptchaId     string `json:"captchaId"`
	CaptchaAnswer string `json:"captchaAnswer"`
}

type LoginRes struct {
	User      UserInfo `json:"user"`
	ExpiresAt string   `json:"expiresAt"`
}

type LogoutReq struct {
	g.Meta `path:"/auth/logout" method:"post" tags:"Auth" summary:"退出登录"`
}

type LogoutRes struct{}

type MeReq struct {
	g.Meta `path:"/auth/me" method:"get" tags:"Auth" summary:"当前登录用户"`
}

type MeRes struct {
	User UserInfo `json:"user"`
}

type PasswordReq struct {
	g.Meta      `path:"/auth/password" method:"post" tags:"Auth" summary:"修改密码"`
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

type PasswordRes struct{}

type AccessReq struct {
	g.Meta `path:"/auth/access" method:"get" tags:"Auth" summary:"当前用户能否打开指定页面"`
	Path   string `json:"path"`
}

type AccessRes struct {
	Allowed  bool    `json:"allowed"`
	PageName *string `json:"pageName"`
}
