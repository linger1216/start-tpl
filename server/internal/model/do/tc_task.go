// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcTask is the golang structure of table tc_task for DAO operations like Where/Data.
type TcTask struct {
	g.Meta      `orm:"table:tc_task, do:true"`
	Id          any         // 主键 UUID(nanoid)
	Name        any         // 标题
	Description any         // 任务说明
	FlowStatus  any         // 工作流当前状态值,取值来自 payload.workflow.statuses(与 sys_*.status 的启停语义无关)
	CreatorId   any         // 创建人;任务的固有属性,唯一恒定
	ExecutorId  any         // 唯一执行人;任务的固有属性,至多一个(由本列保证),null=未指派
	DueAt       *gtime.Time // 任务期限
	Priority    any         // 任务优先级:0=P0 / 1=P1 / 2=P2;null=未设置
	Payload     any         // 一列装四样:内容区(links/attachments)+ 状态图快照 workflow + 提醒规则 reminders + 填报绑定 report
	ParentId    any         // → tc_task.id(父任务;多执行人 + 填报模板建任务时 fan-out 产生)
	ClosedAt    *gtime.Time // 进入模板终态的时间;重开时清空
	DeletedAt   *gtime.Time // 软删除时间(null = 未删除);口径见 lib/soft-delete.ts
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	CreatedBy   any         // 创建人 id
	UpdatedBy   any         // 最后修改人 id
	Status      any         // 0 停用 / 1 启用
}
