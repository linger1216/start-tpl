// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcWorkflow is the golang structure of table tc_workflow for DAO operations like Where/Data.
type TcWorkflow struct {
	g.Meta    `orm:"table:tc_workflow, do:true"`
	Id        any         // 主键 UUID(nanoid)
	Payload   any         // 状态图定义(name / statuses / initial / edges)
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 软删除时间(null = 未删除);口径见 lib/soft-delete.ts
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
}
