// 任务提醒（截止提醒、节点提醒、手动提醒）的 HTTP 契约。
//
// 提醒分「计划（plan）」与「投递（delivery）」两层：计划由规则计算并落库，
// 由后台 worker 抢占（claim）后投递；投递记录保留成功/失败结果供历史查询。
// 本文件仅描述传输结构；时间窗、去重键与退避策略由 service/task 决定。
package v1

import "github.com/gogf/gf/v2/frame/g"

// TaskReminderPreviewItem 是即将发生的提醒。
type TaskReminderPreviewItem struct {
	Id            string   `json:"id"`
	Reminder      string   `json:"reminder"`
	ScheduledAt   *string  `json:"scheduledAt"`
	RecipientName string   `json:"recipientName"`
	Channels      []string `json:"channels"`
}

// GetTaskReminderPreviewReq 是提醒计划预览入参。
type GetTaskReminderPreviewReq struct {
	g.Meta `path:"/tasks/{id}/reminders/preview" method:"get" tags:"Task" summary:"任务提醒计划预览"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
}

// GetTaskReminderPreviewRes 是提醒计划预览结果。
type GetTaskReminderPreviewRes struct {
	Total int                       `json:"total"`
	Items []TaskReminderPreviewItem `json:"items"`
	Last  *string                   `json:"last"`
}

// TaskReminderPlanItem 是提醒历史里的计划行。
type TaskReminderPlanItem struct {
	Kind          string   `json:"kind"`
	Id            string   `json:"id"`
	Reminder      string   `json:"reminder"`
	ScheduledAt   *string  `json:"scheduledAt"`
	RecipientId   string   `json:"recipientId"`
	RecipientName string   `json:"recipientName"`
	Channels      []string `json:"channels"`
}

// TaskReminderDeliveryItem 是提醒历史里的投递行。
type TaskReminderDeliveryItem struct {
	Kind          string  `json:"kind"`
	Id            string  `json:"id"`
	SenderId      string  `json:"senderId"`
	SenderName    string  `json:"senderName"`
	RecipientId   string  `json:"recipientId"`
	RecipientName string  `json:"recipientName"`
	Channel       string  `json:"channel"`
	Status        string  `json:"status"`
	Error         *string `json:"error"`
	CreatedAt     *string `json:"createdAt"`
}

// GetTaskReminderHistoryReq 是提醒历史入参。
type GetTaskReminderHistoryReq struct {
	g.Meta `path:"/tasks/{id}/reminders/history" method:"get" tags:"Task" summary:"任务提醒记录"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
}

// GetTaskReminderHistoryRes 是提醒历史结果。
type GetTaskReminderHistoryRes struct {
	Planned      []TaskReminderPlanItem     `json:"planned"`
	Records      []TaskReminderDeliveryItem `json:"records"`
	PlannedTotal int                        `json:"plannedTotal"`
}

// PreviewTaskReminderRuleReq 是截止提醒规则预览入参(执行人规则 + 截止时间)。
type PreviewTaskReminderRuleReq struct {
	g.Meta     `path:"/tasks/reminder-rule/preview" method:"get" tags:"Task" summary:"截止提醒规则预览"`
	Cadence    string `json:"cadence" in:"query" p:"提醒频率" v:"required|in:off,daily,weekly"`
	Time       string `json:"time" in:"query" p:"提醒时刻" v:"required|max-length:8"`
	DaysBefore int    `json:"daysBefore" in:"query" p:"提前天数" v:"required|between:1,90"`
	Channels   string `json:"channels" in:"query" p:"提醒方式" v:"max-length:64"`
	DueAt      string `json:"dueAt" in:"query" p:"截止时间" v:"required|max-length:64"`
}

// PreviewTaskReminderRuleRes 是截止提醒规则预览结果。
type PreviewTaskReminderRuleRes struct {
	Times []string `json:"times"`
	Total int      `json:"total"`
	Last  *string  `json:"last"`
	Known bool     `json:"known"`
}

// SendTaskReminderReq 是手动提醒入参。
// RequestId 是客户端幂等键：同一 requestId 重试不会重复投递；
// RecipientIds 必须属于任务可见范围，Channels 由服务端过滤为已启用的渠道。
type SendTaskReminderReq struct {
	g.Meta       `path:"/tasks/{id}/reminders" method:"post" tags:"Task" summary:"手动发送任务提醒"`
	Id           string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	RecipientIds []string `json:"recipientIds" p:"提醒对象" v:"required|min-length:1|max-length:100"`
	Channels     []string `json:"channels" p:"提醒方式" v:"required|min-length:1|max-length:3"`
	RequestId    string   `json:"requestId" p:"请求 ID" v:"required|max-length:64"`
}

// TaskReminderSendResult 是单个接收人的结果。
type TaskReminderSendResult struct {
	RecipientId    string  `json:"recipientId"`
	Status         string  `json:"status"`
	NotificationId *string `json:"notificationId"`
}

// SendTaskReminderRes 是手动提醒结果。
// 按接收人返回状态；部分失败不回滚其余接收人，调用方需逐条判断。
type SendTaskReminderRes struct {
	Results []TaskReminderSendResult `json:"results"`
}
