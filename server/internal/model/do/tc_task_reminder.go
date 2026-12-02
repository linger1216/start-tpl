// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcTaskReminder is the golang structure of table tc_task_reminder for DAO operations like Where/Data.
type TcTaskReminder struct {
	g.Meta         `orm:"table:tc_task_reminder, do:true"`
	Id             any         // 主键
	TaskId         any         // 任务 ID
	ActionId       any         // 节点动作 ID;执行人提醒为空
	RecipientId    any         // 提醒接收人 ID
	Kind           any         // 提醒类型:executor 或 node
	OffsetMinutes  any         // 距截止时间或节点激活时间的分钟数
	Channels       any         // 提醒渠道列表
	ScheduledAt    *gtime.Time // 计划执行时间
	ReminderStatus any         // 提醒执行状态
	EventKey       any         // 事件幂等键
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
	CreatedBy      any         // 创建人 id
	UpdatedBy      any         // 最后修改人 id
	Status         any         // 0 停用 / 1 启用
	DeletedAt      *gtime.Time // 软删除时间(null = 未删除)
}
