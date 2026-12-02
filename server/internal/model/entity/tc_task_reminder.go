// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcTaskReminder is the golang structure for table tc_task_reminder.
type TcTaskReminder struct {
	Id             string      `json:"id"             orm:"id"              description:"主键"`                   // 主键
	TaskId         string      `json:"taskId"         orm:"task_id"         description:"任务 ID"`                // 任务 ID
	ActionId       string      `json:"actionId"       orm:"action_id"       description:"节点动作 ID;执行人提醒为空"`      // 节点动作 ID;执行人提醒为空
	RecipientId    string      `json:"recipientId"    orm:"recipient_id"    description:"提醒接收人 ID"`             // 提醒接收人 ID
	Kind           string      `json:"kind"           orm:"kind"            description:"提醒类型:executor 或 node"` // 提醒类型:executor 或 node
	OffsetMinutes  int         `json:"offsetMinutes"  orm:"offset_minutes"  description:"距截止时间或节点激活时间的分钟数"`     // 距截止时间或节点激活时间的分钟数
	Channels       string      `json:"channels"       orm:"channels"        description:"提醒渠道列表"`               // 提醒渠道列表
	ScheduledAt    *gtime.Time `json:"scheduledAt"    orm:"scheduled_at"    description:"计划执行时间"`               // 计划执行时间
	ReminderStatus string      `json:"reminderStatus" orm:"reminder_status" description:"提醒执行状态"`               // 提醒执行状态
	EventKey       string      `json:"eventKey"       orm:"event_key"       description:"事件幂等键"`                // 事件幂等键
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"      description:"创建时间"`                 // 创建时间
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"      description:"更新时间"`                 // 更新时间
	CreatedBy      string      `json:"createdBy"      orm:"created_by"      description:"创建人 id"`               // 创建人 id
	UpdatedBy      string      `json:"updatedBy"      orm:"updated_by"      description:"最后修改人 id"`             // 最后修改人 id
	Status         int         `json:"status"         orm:"status"          description:"0 停用 / 1 启用"`          // 0 停用 / 1 启用
	DeletedAt      *gtime.Time `json:"deletedAt"      orm:"deleted_at"      description:"软删除时间(null = 未删除)"`    // 软删除时间(null = 未删除)
}
