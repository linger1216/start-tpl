// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysSession is the golang structure for table sys_session.
type SysSession struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(better-auth 生成)"`             // 主键(better-auth 生成)
	ExpiresAt *gtime.Time `json:"expiresAt" orm:"expires_at" description:"过期时间(过了它 better-auth 就不再认这条会话)"` // 过期时间(过了它 better-auth 就不再认这条会话)
	Token     string      `json:"token"     orm:"token"      description:"会话令牌(浏览器 cookie 里带的就是它;唯一)"`     // 会话令牌(浏览器 cookie 里带的就是它;唯一)
	IpAddress string      `json:"ipAddress" orm:"ip_address" description:"登录来源 IP(可空)"`                    // 登录来源 IP(可空)
	UserAgent string      `json:"userAgent" orm:"user_agent" description:"登录来源 UA(可空)"`                    // 登录来源 UA(可空)
	UserId    string      `json:"userId"    orm:"user_id"    description:"用户 id → sys_user.id(级联删除)"`      // 用户 id → sys_user.id(级联删除)
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间(better-auth 口径)"`           // 创建时间(better-auth 口径)
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间(better-auth 口径)"`           // 更新时间(better-auth 口径)
}
