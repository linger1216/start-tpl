// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysMenu is the golang structure of table sys_menu for DAO operations like Where/Data.
type SysMenu struct {
	g.Meta    `orm:"table:sys_menu, do:true"`
	Id        any         // 主键(nanoid,由代码生成)
	ParentId  any         // 父菜单 id(nanoid);null = 一级菜单
	Name      any         // 菜单名(侧边栏展示名)
	Path      any         // 业务键:页面路由(not null + 唯一;纯分组请给占位路径)
	Icon      any         // 图标名(小写 kebab-case,与 NAV_ICON_MAP 的键一致)
	Sort      any         // 同级排序,越小越靠前
	Visible   any         // 1 显示 / 0 隐藏(隐藏的分组连带子树一起不显示)
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Type      any         // 1 目录 / 2 菜单 / 3 按钮(按钮只是权限点,不进侧边栏)
	Perm      any         // 权限标识,如 sys:role:write;前端 useHasPerm() 认它
	DeletedAt *gtime.Time // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
}
