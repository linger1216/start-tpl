// 任务审批/征询动作的 HTTP 契约。
//
// 动作（action）是任务状态机之外的第二条流转通道：发起人在任务上加一条
// 待处理记录，由指定处理人通过、驳回、回复或撤回后，由 service 决定是否
// 推进任务状态。本文件只描述参数与响应，不承载锁、权限与状态机规则。
// 所有写接口由 controller 统一挂 guard；Id 同时出现在路径和 body 时以路径为准。
package v1

import "github.com/gogf/gf/v2/frame/g"

// TransitTaskReq 是直接改状态入参。
type TransitTaskReq struct {
	g.Meta   `path:"/tasks/{id}/transitions" method:"post" tags:"Task" summary:"直接转移任务状态"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ToStatus string `json:"toStatus" p:"目标状态" v:"required|max-length:32"`
}

// TransitTaskRes 是直接改状态结果。
// 直接转移不走 action 记录，但仍受状态机、who 权限和任务锁约束。
type TransitTaskRes struct {
	Success bool `json:"success"`
}

// CreateTaskActionReq 是发起审批 / 征询入参。
//
// AssigneeId 是当前动作处理人；NextAssigneeIds 与 FlowMode 描述后续接力，
// serial 逐个 active，parallel 同时 active。ToStatus 为空表示动作不改变状态
// （例如纯征询），由 service 按模板解析。
type CreateTaskActionReq struct {
	g.Meta          `path:"/tasks/{id}/actions" method:"post" tags:"Task" summary:"发起审批或征询"`
	Id              string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ToStatus        string   `json:"toStatus" p:"目标状态" v:"max-length:32"`
	AssigneeId      string   `json:"assigneeId" p:"处理人" v:"required|max-length:36"`
	NextAssigneeIds []string `json:"nextAssigneeIds" p:"后续处理人" v:"max-length:49"`
	FlowMode        string   `json:"flowMode" p:"流转方式" v:"in:,serial,parallel"`
}

// CreateTaskActionRes 是发起动作结果，返回新建动作的根动作 ID。
type CreateTaskActionRes struct {
	Id string `json:"id"`
}

// RespondTaskActionReq 是审批答复入参。
// Approved 使用 *bool 以区分「未传」与显式 false；Reason 是可选意见。
type RespondTaskActionReq struct {
	g.Meta   `path:"/tasks/{id}/actions/{actionId}/respond" method:"post" tags:"Task" summary:"审批通过或驳回"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ActionId string `json:"actionId" in:"path" p:"动作 ID" v:"required|max-length:36"`
	Approved *bool  `json:"approved" p:"是否通过" v:"required"`
	Reason   string `json:"reason" p:"意见" v:"max-length:2000"`
}

// ViewTaskActionReq 是查看动作入参。
// 查看动作只更新「已读」状态并触发节点提醒的取消/重排，不改变处理结果。
type ViewTaskActionReq struct {
	g.Meta   `path:"/tasks/{id}/actions/{actionId}/view" method:"post" tags:"Task" summary:"查看待处理动作"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ActionId string `json:"actionId" in:"path" p:"动作 ID" v:"required|max-length:36"`
}

// ViewTaskActionRes 是查看动作结果；重复查看是幂等的。
type ViewTaskActionRes struct {
	Success bool `json:"success"`
}

// RespondTaskActionRes 是审批答复结果。
// CommentId 仅在通过/驳回产生评论时返回，前端据此展示到活动流。
type RespondTaskActionRes struct {
	Success   bool    `json:"success"`
	CommentId *string `json:"commentId,omitempty"`
}

// ReplyTaskActionReq 是征询答复入参。
// Attachments 携带时必须是当前用户已上传、且归属可核验的文件 ID。
type ReplyTaskActionReq struct {
	g.Meta      `path:"/tasks/{id}/actions/{actionId}/reply" method:"post" tags:"Task" summary:"回复征询"`
	Id          string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ActionId    string   `json:"actionId" in:"path" p:"动作 ID" v:"required|max-length:36"`
	Content     string   `json:"content" p:"回复内容" v:"required|max-length:5000"`
	Attachments []string `json:"attachments" p:"附件" v:"max-length:20"`
	MentionIds  []string `json:"mentionIds" p:"提及成员" v:"max-length:50"`
}

// ReplyTaskActionRes 是征询答复结果。
// CommentId 是回复写入活动流后的评论 ID；回复不会直接改变任务状态。
type ReplyTaskActionRes struct {
	Success   bool    `json:"success"`
	CommentId *string `json:"commentId,omitempty"`
}

// WithdrawTaskActionReq 是撤回动作入参。
// 仅动作发起人或管理员可撤回；撤回后若该动作曾锁定任务则一并释放。
type WithdrawTaskActionReq struct {
	g.Meta   `path:"/tasks/{id}/actions/{actionId}/withdraw" method:"post" tags:"Task" summary:"撤回动作"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ActionId string `json:"actionId" in:"path" p:"动作 ID" v:"required|max-length:36"`
}

// WithdrawTaskActionRes 是撤回动作结果。
// 仅未处理（active/queued）的动作可撤回；done/rejected 已终态不可撤回。
type WithdrawTaskActionRes struct {
	Success bool `json:"success"`
}
