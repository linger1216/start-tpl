// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcAction is the golang structure for table tc_action.
type TcAction struct {
	Id             string      `json:"id"             orm:"id"               description:"主键 (nanoid)"`                                                           // 主键 (nanoid)
	TaskId         string      `json:"taskId"         orm:"task_id"          description:"所属任务"`                                                                  // 所属任务
	RootActionId   string      `json:"rootActionId"   orm:"root_action_id"   description:"根动作 ID;同一处理链中的动作共用"`                                                    // 根动作 ID;同一处理链中的动作共用
	ParentActionId string      `json:"parentActionId" orm:"parent_action_id" description:"上级 action;根级为 NULL(只有根级能推进 tc_task.status,子 action 的 from/to 必须 NULL)"` // 上级 action;根级为 NULL(只有根级能推进 tc_task.status,子 action 的 from/to 必须 NULL)
	IsLocking      int         `json:"isLocking"      orm:"is_locking"       description:"是否锁任务状态(挂载期间任何人都不能直接 transit)"`                                         // 是否锁任务状态(挂载期间任何人都不能直接 transit)
	FromStatus     string      `json:"fromStatus"     orm:"from_status"      description:"声明的转移起点;子 action 必须 NULL"`                                              // 声明的转移起点;子 action 必须 NULL
	ToStatus       string      `json:"toStatus"       orm:"to_status"        description:"结算后推进到的状态;子 action 必须 NULL"`                                            // 结算后推进到的状态;子 action 必须 NULL
	Sequence       int         `json:"sequence"       orm:"sequence"         description:"同 root_action_id 内顺序 1,2,3... 用于逐级审批"`                                  // 同 root_action_id 内顺序 1,2,3... 用于逐级审批
	CreatorId      string      `json:"creatorId"      orm:"creator_id"       description:"发起人"`                                                                   // 发起人
	AssigneeId     string      `json:"assigneeId"     orm:"assignee_id"      description:"处理人;多人处理时每人一条动作"`                                                       // 处理人;多人处理时每人一条动作
	ActionStatus   string      `json:"actionStatus"   orm:"action_status"    description:"queued/active/approved/rejected/withdrawn/cancelled"`                   // queued/active/approved/rejected/withdrawn/cancelled
	ViewedAt       *gtime.Time `json:"viewedAt"       orm:"viewed_at"        description:"处理人首次查看时间"`                                                             // 处理人首次查看时间
	ActivatedAt    *gtime.Time `json:"activatedAt"    orm:"activated_at"     description:"动作激活时间"`                                                                // 动作激活时间
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       description:"创建时间"`                                                                  // 创建时间
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       description:"更新时间"`                                                                  // 更新时间
	CreatedBy      string      `json:"createdBy"      orm:"created_by"       description:"创建人 id"`                                                                // 创建人 id
	UpdatedBy      string      `json:"updatedBy"      orm:"updated_by"       description:"最后修改人 id"`                                                              // 最后修改人 id
	Status         int         `json:"status"         orm:"status"           description:"0 停用 / 1 启用"`                                                           // 0 停用 / 1 启用
	DeletedAt      *gtime.Time `json:"deletedAt"      orm:"deleted_at"       description:"软删除时间(null = 未删除)"`                                                     // 软删除时间(null = 未删除)
}
