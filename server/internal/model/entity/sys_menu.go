// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysMenu is the golang structure for table sys_menu.
type SysMenu struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(nanoid,由代码生成)"`                                         // 主键(nanoid,由代码生成)
	ParentId  string      `json:"parentId"  orm:"parent_id"  description:"父菜单 id(nanoid);null = 一级菜单"`                               // 父菜单 id(nanoid);null = 一级菜单
	Name      string      `json:"name"      orm:"name"       description:"菜单名(侧边栏展示名)"`                                              // 菜单名(侧边栏展示名)
	Path      string      `json:"path"      orm:"path"       description:"业务键:页面路由(not null + 唯一;纯分组请给占位路径)"`                        // 业务键:页面路由(not null + 唯一;纯分组请给占位路径)
	Icon      string      `json:"icon"      orm:"icon"       description:"图标名(小写 kebab-case,与 NAV_ICON_MAP 的键一致)"`                   // 图标名(小写 kebab-case,与 NAV_ICON_MAP 的键一致)
	Sort      int         `json:"sort"      orm:"sort"       description:"同级排序,越小越靠前"`                                               // 同级排序,越小越靠前
	Visible   int         `json:"visible"   orm:"visible"    description:"1 显示 / 0 隐藏(隐藏的分组连带子树一起不显示)"`                              // 1 显示 / 0 隐藏(隐藏的分组连带子树一起不显示)
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                                     // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                                     // 更新时间
	Type      int         `json:"type"      orm:"type"       description:"1 目录 / 2 菜单 / 3 按钮(按钮只是权限点,不进侧边栏)"`                        // 1 目录 / 2 菜单 / 3 按钮(按钮只是权限点,不进侧边栏)
	Perm      string      `json:"perm"      orm:"perm"       description:"权限标识,如 sys:role:write;前端 useHasPerm() 认它"`                 // 权限标识,如 sys:role:write;前端 useHasPerm() 认它
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"` // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                                   // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                                 // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                                              // 0 停用 / 1 启用
}
