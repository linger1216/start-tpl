// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcAction is the golang structure of table tc_action for DAO operations like Where/Data.
type TcAction struct {
	g.Meta         `orm:"table:tc_action, do:true"`
	Id             any         // 主键 (nanoid)
	TaskId         any         // 所属任务
	RootActionId   any         // 根动作 ID;同一处理链中的动作共用
	ParentActionId any         // 上级 action;根级为 NULL(只有根级能推进 tc_task.status,子 action 的 from/to 必须 NULL)
	IsLocking      any         // 是否锁任务状态(挂载期间任何人都不能直接 transit)
	FromStatus     any         // 声明的转移起点;子 action 必须 NULL
	ToStatus       any         // 结算后推进到的状态;子 action 必须 NULL
	Sequence       any         // 同 root_action_id 内顺序 1,2,3... 用于逐级审批
	CreatorId      any         // 发起人
	AssigneeId     any         // 处理人;多人处理时每人一条动作
	ActionStatus   any         // queued/active/approved/rejected/withdrawn/cancelled
	ViewedAt       *gtime.Time // 处理人首次查看时间
	ActivatedAt    *gtime.Time // 动作激活时间
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
	CreatedBy      any         // 创建人 id
	UpdatedBy      any         // 最后修改人 id
	Status         any         // 0 停用 / 1 启用
	DeletedAt      *gtime.Time // 软删除时间(null = 未删除)
}
