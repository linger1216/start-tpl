// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysCasbinRule is the golang structure for table sys_casbin_rule.
type SysCasbinRule struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(nanoid,由代码生成)"`                             // 主键(nanoid,由代码生成)
	Ptype     string      `json:"ptype"     orm:"ptype"      description:"规则类型:p(角色 → 权限)/ g(用户 → 角色、角色 → 角色)"`          // 规则类型:p(角色 → 权限)/ g(用户 → 角色、角色 → 角色)
	V0        string      `json:"v0"        orm:"v0"         description:"p:role:<角色 id>;g:user:<用户 id> 或 role:<角色 id>"` // p:role:<角色 id>;g:user:<用户 id> 或 role:<角色 id>
	V1        string      `json:"v1"        orm:"v1"         description:"p:menu:<菜单/按钮 id>;g:role:<角色 id>"`             // p:menu:<菜单/按钮 id>;g:role:<角色 id>
	V2        string      `json:"v2"        orm:"v2"         description:"p:access;g:空串"`                                // p:access;g:空串
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                         // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                         // 更新时间
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                       // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                     // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                                  // 0 停用 / 1 启用
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除)"`                            // 软删除时间(null = 未删除)
}
