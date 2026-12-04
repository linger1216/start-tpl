// 任务详情聚合 DTO。
//
// 详情接口把任务、内容区、子任务、成员、动作、到达时间与「我能做什么」
// 一次性返回，减少前端串行请求。TaskDetailTask 内嵌流程快照，
// 因此即使模板后改，历史任务仍按创建时口径渲染。字段只读，写操作走独立接口。
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// TaskLinkBlock 是任务内容区的一条链接。
type TaskLinkBlock struct {
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

// TaskAttachmentItem 是任务附件元数据。
type TaskAttachmentItem struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Size        int64   `json:"size"`
	ContentType *string `json:"contentType"`
}

// TaskOwnContent 是当前任务自己的内容区。
type TaskOwnContent struct {
	Links         []TaskLinkBlock      `json:"links"`
	Attachments   []TaskAttachmentItem `json:"attachments"`
	AttachmentIds []string             `json:"attachmentIds"`
}

// TaskExecutorReminder 是执行人截止提醒规则。
type TaskExecutorReminder struct {
	Cadence    string   `json:"cadence"`
	Time       string   `json:"time"`
	DaysBefore int      `json:"daysBefore"`
	Channels   []string `json:"channels"`
}

// TaskNodeReminder 是节点未查看提醒规则。
type TaskNodeReminder struct {
	AfterMinutes *int     `json:"afterMinutes"`
	Channels     []string `json:"channels"`
}

// TaskReminderConfig 是任务提醒配置。
type TaskReminderConfig struct {
	Executor TaskExecutorReminder `json:"executor"`
	Node     TaskNodeReminder     `json:"node"`
}

// TaskDetailTask 是任务详情中的任务本体。
type TaskDetailTask struct {
	Id             string              `json:"id"`
	Name           string              `json:"name"`
	Description    string              `json:"description"`
	Status         string              `json:"status"`
	StatusLabel    string              `json:"statusLabel"`
	CreatorId      string              `json:"creatorId"`
	CreatorName    *string             `json:"creatorName"`
	ExecutorId     *string             `json:"executorId"`
	ExecutorName   *string             `json:"executorName"`
	ParentId       *string             `json:"parentId"`
	DueAt          *string             `json:"dueAt"`
	CreatedAt      *string             `json:"createdAt"`
	UpdatedAt      *string             `json:"updatedAt"`
	Priority       *int                `json:"priority"`
	Terminal       bool                `json:"terminal"`
	Workflow       TaskWorkflowPayload `json:"workflow"`
	ReminderConfig TaskReminderConfig  `json:"reminderConfig"`
}

// TaskChildItem 是子任务列表项，在详情子任务基础上额外输出 executorId。
type TaskChildItem struct {
	TaskDetailChildItem
	ExecutorId *string `json:"executorId"`
}

// TaskDetailChildItem 是任务详情内嵌的直属子任务,不输出 executorId。
type TaskDetailChildItem struct {
	Id           string  `json:"id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Status       string  `json:"status"`
	StatusLabel  string  `json:"statusLabel"`
	CreatorId    string  `json:"creatorId"`
	CreatorName  *string `json:"creatorName"`
	ExecutorName *string `json:"executorName"`
	DueAt        *string `json:"dueAt"`
	CreatedAt    *string `json:"createdAt"`
	Priority     *int    `json:"priority"`
	Terminal     bool    `json:"terminal"`
	ChildCount   int     `json:"childCount"`
}

// TaskMemberItem 是任务参与者。
type TaskMemberItem struct {
	UserId string  `json:"userId"`
	Name   *string `json:"name"`
}

// TaskActionItem 是任务动作流中的一条动作。
type TaskActionItem struct {
	Id           string  `json:"id"`
	RootActionId string  `json:"rootActionId"`
	IsLocking    bool    `json:"isLocking"`
	FromStatus   *string `json:"fromStatus"`
	ToStatus     *string `json:"toStatus"`
	CreatorId    string  `json:"creatorId"`
	CreatorName  *string `json:"creatorName"`
	AssigneeId   string  `json:"assigneeId"`
	AssigneeName *string `json:"assigneeName"`
	Status       string  `json:"status"`
}

// TaskReachedItem 是流程状态首次到达时间。
type TaskReachedItem struct {
	Status string  `json:"status"`
	At     *string `json:"at"`
}

// TaskPermissions 是服务端算好的「我能做什么」。
type TaskPermissions struct {
	IsAdmin            bool     `json:"isAdmin"`
	Locked             bool     `json:"locked"`
	Transitions        []string `json:"transitions"`
	ActionTargets      []string `json:"actionTargets"`
	IsParticipant      bool     `json:"isParticipant"`
	CanInitiateConsult bool     `json:"canInitiateConsult"`
	CanDispatch        bool     `json:"canDispatch"`
	CanManage          bool     `json:"canManage"`
	CanRemoveChildren  bool     `json:"canRemoveChildren"`
	CanTransfer        bool     `json:"canTransfer"`
}

// GetTaskReq 是任务详情入参；调用者必须对任务可见。
type GetTaskReq struct {
	g.Meta `path:"/tasks/{id}" method:"get" tags:"Task" summary:"任务详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}

// GetTaskRes 是任务详情聚合结果。
// Permissions 由服务端统一计算，前端不自行推导；Actions 返回全部未删除动作，
// 前端按 status 过滤；Reached 记录各状态首次到达时间，用于流程耗时展示。
type GetTaskRes struct {
	Task          TaskDetailTask        `json:"task"`
	Links         []TaskLinkBlock       `json:"links"`
	Attachments   []TaskAttachmentItem  `json:"attachments"`
	Own           TaskOwnContent        `json:"own"`
	Children      []TaskDetailChildItem `json:"children"`
	ChildrenCount int                   `json:"childrenCount"`
	Members       []TaskMemberItem      `json:"members"`
	Actions       []TaskActionItem      `json:"actions"`
	Reached       []TaskReachedItem     `json:"reached"`
	Permissions   TaskPermissions       `json:"permissions"`
	MeId          string                `json:"meId"`
}

// ListTaskChildrenReq 是直属子任务列表入参；Keyword 模糊匹配名称。
type ListTaskChildrenReq struct {
	g.Meta   `path:"/tasks/{id}/children" method:"get" tags:"Task" summary:"任务直属子任务"`
	Id       string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	Keyword  string `json:"keyword" p:"关键词" v:"max-length:100"`
	Page     int    `json:"page" p:"页码"`
	PageSize int    `json:"pageSize" p:"每页"`
}

// ListTaskChildrenRes 是直属子任务分页结果。
type ListTaskChildrenRes struct {
	Items    []TaskChildItem `json:"items"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

// GetTaskDefaultsReq 是新建任务默认值入参。
type GetTaskDefaultsReq struct {
	g.Meta `path:"/tasks/defaults" method:"get" tags:"Task" summary:"新建任务默认值"`
}

// GetTaskDefaultsRes 是新建任务默认值结果；由服务端按工作日/时区计算。
type GetTaskDefaultsRes struct {
	DueAt    *string `json:"dueAt"`
	Priority int     `json:"priority"`
}

// GetTaskAttachmentURLReq 是任务附件访问地址入参。
// Download=true 时返回带 Content-Disposition 的下载地址。
type GetTaskAttachmentURLReq struct {
	g.Meta   `path:"/tasks/{id}/attachments/{fileId}/url" method:"get" tags:"Task" summary:"任务附件访问地址"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	FileId   string `json:"fileId" in:"path" p:"文件 ID" v:"required|max-length:36"`
	Download bool   `json:"download" p:"是否下载"`
}

// TaskFileURLRes 是任务域文件访问地址结果；URL 为短期签名地址。
type TaskFileURLRes struct {
	URL         string  `json:"url"`
	OriginName  string  `json:"originName"`
	ContentType *string `json:"contentType"`
	Size        int64   `json:"size"`
	Ext         *string `json:"ext"`
}

// GetTaskAttachmentURLRes 是任务附件访问地址结果。
type GetTaskAttachmentURLRes = TaskFileURLRes
