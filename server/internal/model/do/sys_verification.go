// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysVerification is the golang structure of table sys_verification for DAO operations like Where/Data.
type SysVerification struct {
	g.Meta     `orm:"table:sys_verification, do:true"`
	Id         any         // 主键(nanoid)
	UserId     any         // 发起验证的用户 id
	Identifier any         // 要对谁验证(邮箱 / 手机号等)
	Purpose    any         // 用途:email_verification / email_change
	Value      any         // 验证码 / 一次性令牌的值
	ExpiresAt  *gtime.Time // 过期时间
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 更新时间
}
