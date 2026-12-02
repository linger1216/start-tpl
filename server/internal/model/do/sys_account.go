// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAccount is the golang structure of table sys_account for DAO operations like Where/Data.
type SysAccount struct {
	g.Meta                `orm:"table:sys_account, do:true"`
	Id                    any         // 主键(nanoid)
	Identifier            any         // 登录标识(本地密码登录时为邮箱)
	Provider              any         // 登录方式(本地密码 = credential)
	UserId                any         // 用户 id → sys_user.id(级联删除)
	AccessToken           any         // OAuth 访问令牌(邮箱密码登录时为 null)
	RefreshToken          any         // OAuth 刷新令牌
	IdToken               any         // OIDC id_token
	AccessTokenExpiresAt  *gtime.Time // 访问令牌过期时间
	RefreshTokenExpiresAt *gtime.Time // 刷新令牌过期时间
	Scope                 any         // OAuth 授权范围
	Password              any         // 密码哈希(scrypt)
	CreatedAt             *gtime.Time // 创建时间
	UpdatedAt             *gtime.Time // 更新时间
	CreatedBy             any         // 创建人 id
	UpdatedBy             any         // 最后修改人 id
	Status                any         // 0 停用 / 1 启用
	DeletedAt             *gtime.Time // 软删除时间(null = 未删除)
}
