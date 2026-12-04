// 任务创建、修改、删除、附件维护与下发的 HTTP 契约。
//
// 写接口的服务端不变量：请求体中的附件/链接全部只能是「引用」，真实文件由
// attachment_ref 指向；修改与下发使用明确的版本/期望值字段避免覆盖并发修改。
// 多执行人创建会 fan-out 为「1 个父任务 + N 个子任务」，父任务仅用于汇总。
package v1

import "github.com/gogf/gf/v2/frame/g"

// TaskContentInput 是任务可写内容区(链接 + 附件)。
// Attachments 是文件 ID 列表，不是 URL；URL 由文件服务按权限临时签发。
type TaskContentInput struct {
	Links       []TaskLinkBlock `json:"links" p:"链接" v:"max-length:30"`
	Attachments []string        `json:"attachments" p:"附件" v:"max-length:20"`
}

// CreateTaskReq 是新建任务入参。
type CreateTaskReq struct {
	g.Meta      `path:"/tasks" method:"post" tags:"Task" summary:"新建任务"`
	Name        string                  `json:"name" p:"任务名称" v:"required|max-length:255"`
	Description string                  `json:"description" p:"任务说明" v:"max-length:5000"`
	DueAt       string                  `json:"dueAt" p:"截止时间" v:"max-length:64"`
	Priority    *int                    `json:"priority" p:"优先级" v:"in:0,1,2"`
	WorkflowId  string                  `json:"workflowId" p:"流程模板" v:"required|max-length:36"`
	ExecutorId  string                  `json:"executorId" p:"执行人" v:"max-length:36"`
	Members     []TaskCreateMemberInput `json:"members" p:"任务成员" v:"max-length:50"`
	Payload     *TaskContentInput       `json:"payload" p:"内容"`
	Report      *TaskReportBindingInput `json:"report" p:"填报绑定"`
	Reminders   *TaskReminderConfig     `json:"reminders" p:"提醒设置"`
}

// CreateTaskRes 是新建任务结果。
type CreateTaskRes struct {
	Id string `json:"id"`
}

// UpdateTaskReq 是修改任务入参。
type UpdateTaskReq struct {
	g.Meta          `path:"/tasks/{id}" method:"put" tags:"Task" summary:"修改任务"`
	Id              string              `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Name            string              `json:"name" p:"任务名称" v:"required|max-length:255"`
	Description     *string             `json:"description" p:"任务说明" v:"max-length:5000"`
	DueAt           *string             `json:"dueAt" p:"截止时间" v:"max-length:64"`
	Priority        *int                `json:"priority" p:"优先级" v:"in:0,1,2"`
	ClearPriority   bool                `json:"clearPriority" p:"清空优先级"`
	Payload         *TaskContentInput   `json:"payload" p:"内容"`
	ExpectedPayload *TaskContentInput   `json:"expectedPayload" p:"预期内容"`
	Reminders       *TaskReminderConfig `json:"reminders" p:"提醒设置"`
}

// UpdateTaskRes 是修改任务结果。
type UpdateTaskRes struct {
	Success        bool `json:"success"`
	SyncedChildren int  `json:"syncedChildren"`
}

// RemoveTaskReq 是删除任务入参。
type RemoveTaskReq struct {
	g.Meta `path:"/tasks/{id}" method:"delete" tags:"Task" summary:"删除任务"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
}

// RemoveTaskRes 是删除任务结果。
type RemoveTaskRes struct {
	Success      bool `json:"success"`
	DeletedCount int  `json:"deletedCount"`
}

// AttachTaskReq 是维护任务附件入参。
type AttachTaskReq struct {
	g.Meta              `path:"/tasks/{id}/attachments" method:"post" tags:"Task" summary:"维护任务附件"`
	Id                  string    `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Attachments         []string  `json:"attachments" p:"附件" v:"max-length:20"`
	ExpectedAttachments *[]string `json:"expectedAttachments" p:"预期附件" v:"max-length:20"`
}

// AttachTaskRes 是维护任务附件结果。
type AttachTaskRes struct {
	Success        bool `json:"success"`
	SyncedChildren int  `json:"syncedChildren"`
}

// TaskDispatchTargetInput 是一次下发的目标。
// Mode=filter 时按 Filter 圈定数据行；Mode=manual 时按 RowIndexes 精确选择。
// 两种模式互斥，具体优先级由 service 判定。
type TaskDispatchTargetInput struct {
	UserId string `json:"userId" p:"下发对象" v:"required|max-length:36"`
	// Mode 为 filter(默认)或 manual。
	Mode       string `json:"mode" p:"下发方式" v:"in:,filter,manual"`
	Filter     any    `json:"filter" p:"数据范围"`
	RowIndexes []int  `json:"rowIndexes" p:"数据行"`
}

// DispatchTaskReq 是任务下发入参。
type DispatchTaskReq struct {
	g.Meta           `path:"/tasks/{id}/dispatch" method:"post" tags:"Task" summary:"下发任务"`
	Id               string                    `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Targets          []TaskDispatchTargetInput `json:"targets" p:"下发对象" v:"required|min-length:1|max-length:100"`
	ExpectedRevision *int                      `json:"expectedRevision" p:"填报版本" v:"min:0"`
}

// DispatchTaskRes 是任务下发结果。
type DispatchTaskRes struct {
	ChildIds []string `json:"childIds"`
}
