package v1

import "github.com/gogf/gf/v2/frame/g"

type SessionUser struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CaptchaReq struct {
	g.Meta `path:"/auth/captcha" method:"get" tags:"Auth" summary:"取登录验证码"`
}

type CaptchaInfo struct {
	Enabled     bool   `json:"enabled"`
	CaptchaId   string `json:"captchaId"`
	Image       string `json:"image"`
	Thumb       string `json:"thumb"`
	ThumbX      int    `json:"thumbX"`
	ThumbY      int    `json:"thumbY"`
	ThumbWidth  int    `json:"thumbWidth"`
	ThumbHeight int    `json:"thumbHeight"`
}

type CaptchaRes = CaptchaInfo

type VerifyCaptchaReq struct {
	g.Meta    `path:"/auth/captcha/verify" method:"post" tags:"Auth" summary:"校验滑动验证码"`
	CaptchaId string `json:"captchaId" p:"验证码" v:"required"`
	CaptchaX  int    `json:"captchaX"`
	CaptchaY  int    `json:"captchaY"`
}

type VerifyCaptchaRes struct {
	Verified bool   `json:"verified"`
	Proof    string `json:"proof"`
}

type LoginReq struct {
	g.Meta       `path:"/auth/login" method:"post" tags:"Auth" summary:"邮箱密码登录"`
	Email        string `json:"email" p:"邮箱" v:"required|email|max-length:255"`
	Password     string `json:"password" p:"密码" v:"required|max-length:128"`
	CaptchaId    string `json:"captchaId"`
	CaptchaX     int    `json:"captchaX"`
	CaptchaY     int    `json:"captchaY"`
	CaptchaProof string `json:"captchaProof"`
}

type LoginRes struct {
	User      SessionUser `json:"user"`
	ExpiresAt string      `json:"expiresAt"`
}

type LogoutReq struct {
	g.Meta `path:"/auth/session" method:"delete" tags:"Auth" summary:"退出登录"`
}

type LogoutRes struct{}

type SessionReq struct {
	g.Meta `path:"/auth/session" method:"get" tags:"Auth" summary:"当前登录用户"`
}

type SessionRes = SessionUser

type ProfileReq struct {
	g.Meta `path:"/auth/profile" method:"get" tags:"Auth" summary:"个人资料"`
}

type ProfileRef struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type ProfileInfo struct {
	CommonDto
	Name          string       `json:"name"`
	Email         string       `json:"email"`
	Phone         *string      `json:"phone"`
	Image         *string      `json:"image"`
	EmailVerified bool         `json:"emailVerified"`
	IsAdmin       bool         `json:"isAdmin"`
	Roles         []ProfileRef `json:"roles"`
	Departments   []ProfileRef `json:"departments"`
}

type ProfileRes = ProfileInfo

type UpdateProfileReq struct {
	g.Meta `path:"/auth/profile" method:"put" tags:"Auth" summary:"修改自己的姓名"`
	Name   string `json:"name" p:"姓名" v:"required|max-length:128"`
}

type UpdateProfileRes = ProfileInfo

type SendEmailVerificationReq struct {
	g.Meta `path:"/auth/email/verification" method:"post" tags:"Auth" summary:"发送邮箱验证邮件"`
}

type SendEmailVerificationRes struct {
	Sent bool `json:"sent"`
}

type ChangeEmailReq struct {
	g.Meta   `path:"/auth/email/change" method:"post" tags:"Auth" summary:"申请更换邮箱"`
	Email    string `json:"email" p:"新邮箱" v:"required|email|max-length:255"`
	Password string `json:"password" p:"当前密码" v:"required"`
}

type ChangeEmailRes struct {
	Sent bool `json:"sent"`
}

type VerifyEmailReq struct {
	g.Meta `path:"/auth/email/verify" method:"post" tags:"Auth" summary:"消费邮箱验证令牌"`
	Token  string `json:"token" p:"令牌" v:"required"`
}

type VerifyEmailRes struct {
	Verified bool   `json:"verified"`
	Email    string `json:"email"`
}

type ListSessionsReq struct {
	g.Meta `path:"/auth/sessions" method:"get" tags:"Auth" summary:"我的登录设备"`
}

type SessionDeviceItem struct {
	Id        string  `json:"id"`
	Ip        string  `json:"ip"`
	UserAgent string  `json:"userAgent"`
	CreatedAt *string `json:"createdAt"`
	ExpiresAt *string `json:"expiresAt"`
	Current   bool    `json:"current"`
}

type ListSessionsRes struct {
	Rows []SessionDeviceItem `json:"rows"`
}

type RemoveSessionReq struct {
	g.Meta `path:"/auth/sessions/{id}" method:"delete" tags:"Auth" summary:"退出指定设备"`
	Id     string `json:"id" in:"path" p:"会话 ID" v:"required|max-length:36"`
}

type RemoveSessionRes struct {
	Success bool `json:"success"`
	Current bool `json:"current"`
}

type RemoveOtherSessionsReq struct {
	g.Meta `path:"/auth/sessions/others" method:"delete" tags:"Auth" summary:"退出其它设备"`
}

type RemoveOtherSessionsRes struct {
	Success bool `json:"success"`
}

type ForgotPasswordReq struct {
	g.Meta `path:"/auth/password/forgot" method:"post" tags:"Auth" summary:"发送重置密码邮件"`
	Email  string `json:"email" p:"邮箱" v:"required|email|max-length:255"`
}

type ForgotPasswordRes struct{}

type ResetPasswordReq struct {
	g.Meta      `path:"/auth/password/reset" method:"post" tags:"Auth" summary:"用令牌重置密码"`
	Token       string `json:"token" p:"令牌" v:"required"`
	NewPassword string `json:"newPassword" p:"新密码" v:"required|min-length:8|max-length:128"`
}

type ResetPasswordRes struct{}

type ChangePasswordReq struct {
	g.Meta      `path:"/auth/password" method:"post" tags:"Auth" summary:"修改密码"`
	OldPassword string `json:"oldPassword" p:"原密码" v:"required"`
	NewPassword string `json:"newPassword" p:"新密码" v:"required|min-length:8|max-length:128"`
}

type ChangePasswordRes struct{}

type AccessCheckReq struct {
	g.Meta `path:"/auth/access" method:"get" tags:"Auth" summary:"当前用户能否打开指定页面"`
	Path   string `json:"path" p:"页面路径" v:"required|max-length:255"`
}

type AccessInfo struct {
	Allowed  bool    `json:"allowed"`
	PageName *string `json:"pageName"`
}

type AccessCheckRes = AccessInfo

type UpdateAvatarReq struct {
	g.Meta `path:"/auth/profile/avatar" method:"put" tags:"Auth" summary:"修改自己的头像"`
	Image  string `json:"image" p:"头像地址" v:"max-length:512"`
}
type UpdateAvatarRes struct {
	Success bool `json:"success"`
}
