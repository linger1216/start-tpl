// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DemoGrid is the golang structure of table demo_grid for DAO operations like Where/Data.
type DemoGrid struct {
	g.Meta    `orm:"table:demo_grid, do:true"`
	Id        any         // 主键(nanoid,由代码生成)
	Name      any         // 网格名称(片区名)
	TownName  any         // 所属街镇(文本)
	TownId    any         // 所属街镇 → sys_dept.id(数据权限:「我的部门及以下」按它筛)
	OwnerName any         // 网格长姓名
	OwnerId   any         // 负责人 → sys_user.id(数据权限:「我本人」按它筛)
	Duty      any         // 工作职务
	Remark    any         // 备注
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
}
