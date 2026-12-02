// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysSession is the golang structure of table sys_session for DAO operations like Where/Data.
type SysSession struct {
	g.Meta    `orm:"table:sys_session, do:true"`
	Id        any         // 主键(better-auth 生成)
	ExpiresAt *gtime.Time // 过期时间(过了它 better-auth 就不再认这条会话)
	Token     any         // 会话令牌(浏览器 cookie 里带的就是它;唯一)
	IpAddress any         // 登录来源 IP(可空)
	UserAgent any         // 登录来源 UA(可空)
	UserId    any         // 用户 id → sys_user.id(级联删除)
	CreatedAt *gtime.Time // 创建时间(better-auth 口径)
	UpdatedAt *gtime.Time // 更新时间(better-auth 口径)
}
