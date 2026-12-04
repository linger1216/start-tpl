package v1

import "github.com/gogf/gf/v2/frame/g"

// TransitTaskReq 是直接改状态入参。
type TransitTaskReq struct {
	g.Meta   `path:"/tasks/{id}/transitions" method:"post" tags:"Task" summary:"直接转移任务状态"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ToStatus string `json:"toStatus" p:"目标状态" v:"required|max-length:32"`
}

// TransitTaskRes 是直接改状态结果。
type TransitTaskRes struct {
	Success bool `json:"success"`
}

// CreateTaskActionReq 是发起审批 / 征询入参。
type CreateTaskActionReq struct {
	g.Meta          `path:"/tasks/{id}/actions" method:"post" tags:"Task" summary:"发起审批或征询"`
	Id              string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ToStatus        string   `json:"toStatus" p:"目标状态" v:"max-length:32"`
	AssigneeId      string   `json:"assigneeId" p:"处理人" v:"required|max-length:36"`
	NextAssigneeIds []string `json:"nextAssigneeIds" p:"后续处理人" v:"max-length:49"`
	FlowMode        string   `json:"flowMode" p:"流转方式" v:"in:,serial,parallel"`
}

// CreateTaskActionRes 是发起动作结果。
type CreateTaskActionRes struct {
	Id string `json:"id"`
}

// RespondTaskActionReq 是审批答复入参。
type RespondTaskActionReq struct {
	g.Meta   `path:"/tasks/{id}/actions/{actionId}/respond" method:"post" tags:"Task" summary:"审批通过或驳回"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ActionId string `json:"actionId" in:"path" p:"动作 ID" v:"required|max-length:36"`
	Approved *bool  `json:"approved" p:"是否通过" v:"required"`
	Reason   string `json:"reason" p:"意见" v:"max-length:2000"`
}

// ViewTaskActionReq 是查看动作入参。
type ViewTaskActionReq struct {
	g.Meta   `path:"/tasks/{id}/actions/{actionId}/view" method:"post" tags:"Task" summary:"查看待处理动作"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ActionId string `json:"actionId" in:"path" p:"动作 ID" v:"required|max-length:36"`
}

// ViewTaskActionRes 是查看动作结果。
type ViewTaskActionRes struct {
	Success bool `json:"success"`
}

// RespondTaskActionRes 是审批答复结果。
type RespondTaskActionRes struct {
	Success   bool    `json:"success"`
	CommentId *string `json:"commentId,omitempty"`
}

// ReplyTaskActionReq 是征询答复入参。
type ReplyTaskActionReq struct {
	g.Meta      `path:"/tasks/{id}/actions/{actionId}/reply" method:"post" tags:"Task" summary:"回复征询"`
	Id          string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ActionId    string   `json:"actionId" in:"path" p:"动作 ID" v:"required|max-length:36"`
	Content     string   `json:"content" p:"回复内容" v:"required|max-length:5000"`
	Attachments []string `json:"attachments" p:"附件" v:"max-length:20"`
	MentionIds  []string `json:"mentionIds" p:"提及成员" v:"max-length:50"`
}

// ReplyTaskActionRes 是征询答复结果。
type ReplyTaskActionRes struct {
	Success   bool    `json:"success"`
	CommentId *string `json:"commentId,omitempty"`
}

// WithdrawTaskActionReq 是撤回动作入参。
type WithdrawTaskActionReq struct {
	g.Meta   `path:"/tasks/{id}/actions/{actionId}/withdraw" method:"post" tags:"Task" summary:"撤回动作"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	ActionId string `json:"actionId" in:"path" p:"动作 ID" v:"required|max-length:36"`
}

// WithdrawTaskActionRes 是撤回动作结果。
type WithdrawTaskActionRes struct {
	Success bool `json:"success"`
}
