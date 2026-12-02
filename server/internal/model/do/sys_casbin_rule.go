// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysCasbinRule is the golang structure of table sys_casbin_rule for DAO operations like Where/Data.
type SysCasbinRule struct {
	g.Meta    `orm:"table:sys_casbin_rule, do:true"`
	Id        any         // 主键(nanoid,由代码生成)
	Ptype     any         // 规则类型:p(角色 → 权限)/ g(用户 → 角色、角色 → 角色)
	V0        any         // p:role:<角色 id>;g:user:<用户 id> 或 role:<角色 id>
	V1        any         // p:menu:<菜单/按钮 id>;g:role:<角色 id>
	V2        any         // p:access;g:空串
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
	DeletedAt *gtime.Time // 软删除时间(null = 未删除)
}
