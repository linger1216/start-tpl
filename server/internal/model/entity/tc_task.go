// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcTask is the golang structure for table tc_task.
type TcTask struct {
	Id          string      `json:"id"          orm:"id"          description:"主键 UUID(nanoid)"`                                                             // 主键 UUID(nanoid)
	Name        string      `json:"name"        orm:"name"        description:"标题"`                                                                          // 标题
	Description string      `json:"description" orm:"description" description:"任务说明"`                                                                        // 任务说明
	FlowStatus  string      `json:"flowStatus"  orm:"flow_status" description:"工作流当前状态值,取值来自 payload.workflow.statuses(与 sys_*.status 的启停语义无关)"`             // 工作流当前状态值,取值来自 payload.workflow.statuses(与 sys_*.status 的启停语义无关)
	CreatorId   string      `json:"creatorId"   orm:"creator_id"  description:"创建人;任务的固有属性,唯一恒定"`                                                            // 创建人;任务的固有属性,唯一恒定
	ExecutorId  string      `json:"executorId"  orm:"executor_id" description:"唯一执行人;任务的固有属性,至多一个(由本列保证),null=未指派"`                                          // 唯一执行人;任务的固有属性,至多一个(由本列保证),null=未指派
	DueAt       *gtime.Time `json:"dueAt"       orm:"due_at"      description:"任务期限"`                                                                        // 任务期限
	Priority    int         `json:"priority"    orm:"priority"    description:"任务优先级:0=P0 / 1=P1 / 2=P2;null=未设置"`                                           // 任务优先级:0=P0 / 1=P1 / 2=P2;null=未设置
	Payload     string      `json:"payload"     orm:"payload"     description:"一列装四样:内容区(links/attachments)+ 状态图快照 workflow + 提醒规则 reminders + 填报绑定 report"` // 一列装四样:内容区(links/attachments)+ 状态图快照 workflow + 提醒规则 reminders + 填报绑定 report
	ParentId    string      `json:"parentId"    orm:"parent_id"   description:"→ tc_task.id(父任务;多执行人 + 填报模板建任务时 fan-out 产生)"`                                // → tc_task.id(父任务;多执行人 + 填报模板建任务时 fan-out 产生)
	ClosedAt    *gtime.Time `json:"closedAt"    orm:"closed_at"   description:"进入模板终态的时间;重开时清空"`                                                             // 进入模板终态的时间;重开时清空
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"  description:"软删除时间(null = 未删除);口径见 lib/soft-delete.ts"`                                    // 软删除时间(null = 未删除);口径见 lib/soft-delete.ts
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`                                                                        // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`                                                                        // 更新时间
	CreatedBy   string      `json:"createdBy"   orm:"created_by"  description:"创建人 id"`                                                                      // 创建人 id
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"  description:"最后修改人 id"`                                                                    // 最后修改人 id
	Status      int         `json:"status"      orm:"status"      description:"0 停用 / 1 启用"`                                                                 // 0 停用 / 1 启用
}
