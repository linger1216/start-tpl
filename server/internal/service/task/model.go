// Package task 实现任务闭环的查询与权限。
package task

import (
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/reportspec"
)

// WorkflowStatus 是任务快照中的一个状态。
type WorkflowStatus struct {
	Value    string `json:"value"`
	Label    string `json:"label"`
	Terminal bool   `json:"terminal"`
}

// WorkflowEdge 是任务状态图快照中的一条转移边。
type WorkflowEdge struct {
	From string   `json:"from"`
	To   string   `json:"to"`
	Who  []string `json:"who"`
	Via  string   `json:"via"`
}

// Workflow 是任务创建时的状态图快照。
type Workflow struct {
	Name     string           `json:"name"`
	Statuses []WorkflowStatus `json:"statuses"`
	Initial  string           `json:"initial"`
	Edges    []WorkflowEdge   `json:"edges"`
}

// LinkBlock 是任务内容区的一条链接。
type LinkBlock struct {
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

// ReportBinding 是 tc_task.payload.report 的读取子集。
// Schema 是建任务时复制的结构快照;老任务缺失时回落到模板当前 payload。
type ReportBinding struct {
	ReportId           string              `json:"reportId"`
	Schema             json.RawMessage     `json:"schema,omitempty"`
	Filter             []reportspec.Filter `json:"filter,omitempty"`
	ParentParticipates bool                `json:"parentParticipates,omitempty"`
}

// ExecutorReminderRule 是执行人截止提醒规则。
type ExecutorReminderRule struct {
	Cadence    string   `json:"cadence"`
	Time       string   `json:"time"`
	DaysBefore int      `json:"daysBefore"`
	Channels   []string `json:"channels"`
}

// NodeReminderRule 是节点未查看提醒规则。
type NodeReminderRule struct {
	AfterMinutes *int     `json:"afterMinutes"`
	Channels     []string `json:"channels"`
}

// ReminderConfig 是任务提醒配置。
type ReminderConfig struct {
	Executor ExecutorReminderRule `json:"executor"`
	Node     NodeReminderRule     `json:"node"`
}

// Payload 是 tc_task.payload 的读取子集。
type Payload struct {
	Workflow    Workflow        `json:"workflow"`
	Links       []LinkBlock     `json:"links"`
	Attachments []string        `json:"attachments"`
	Reminders   json.RawMessage `json:"reminders"`
	Report      *ReportBinding  `json:"report"`
}

// Brief 是列表卡片。
type Brief struct {
	Id           string      `json:"id"`
	Name         string      `json:"name"`
	Description  string      `json:"description"`
	Status       string      `json:"status"`
	StatusLabel  string      `json:"statusLabel"`
	CreatorId    string      `json:"creatorId"`
	CreatorName  *string     `json:"creatorName"`
	ExecutorName *string     `json:"executorName"`
	DueAt        *gtime.Time `json:"dueAt"`
	CreatedAt    *gtime.Time `json:"createdAt"`
	Priority     *int        `json:"priority"`
	Terminal     bool        `json:"terminal"`
	ChildCount   int         `json:"childCount"`
	HasMyAction  bool        `json:"hasMyAction"`
	CanRemove    bool        `json:"canRemove"`
}

// Stats 是列表统计卡。
type Stats struct {
	Total         int `json:"total"`
	RecentCreated int `json:"recentCreated"`
	DueSoon       int `json:"dueSoon"`
	Overdue       int `json:"overdue"`
	PendingMine   int `json:"pendingMine"`
}

// ListFilter 是任务列表筛选。
type ListFilter struct {
	Status    string
	StartTime *gtime.Time
	EndTime   *gtime.Time
	Keyword   string
	Mine      bool
	Pending   bool
	Priority  []int
	Deadline  string
	Page      int
	PageSize  int
}

// ListResult 是任务列表结果。
type ListResult struct {
	Items []Brief
	Total int
	Stats Stats
}

// parsePayload 容忍旧任务缺少 workflow,也容忍单个字段形状异常。
func parsePayload(raw string) Payload {
	var payload Payload
	if strings.TrimSpace(raw) == "" {
		return payload
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return payload
	}
	if value, ok := fields["workflow"]; ok {
		_ = json.Unmarshal(value, &payload.Workflow)
	}
	if value, ok := fields["links"]; ok {
		payload.Links = parseLinkBlocks(value)
	}
	if value, ok := fields["attachments"]; ok {
		payload.Attachments = parseAttachmentIDs(value)
	}
	if value, ok := fields["reminders"]; ok && string(value) != "null" {
		payload.Reminders = append(json.RawMessage(nil), value...)
	}
	if value, ok := fields["report"]; ok && string(value) != "null" {
		var report ReportBinding
		if json.Unmarshal(value, &report) == nil {
			payload.Report = &report
		}
	}
	return payload
}

func parseLinkBlocks(raw json.RawMessage) []LinkBlock {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil {
		return nil
	}
	blocks := make([]LinkBlock, 0, len(items))
	for _, item := range items {
		var block LinkBlock
		if json.Unmarshal(item, &block) != nil {
			continue
		}
		url := strings.TrimSpace(block.URL)
		if block.Kind != "link" || !usableLinkURL(url) {
			continue
		}
		blocks = append(blocks, LinkBlock{Kind: "link", URL: url})
	}
	return blocks
}

func usableLinkURL(value string) bool {
	return strings.HasPrefix(value, "/") ||
		strings.HasPrefix(strings.ToLower(value), "http://") ||
		strings.HasPrefix(strings.ToLower(value), "https://")
}

func parseAttachmentIDs(raw json.RawMessage) []string {
	var values []any
	if json.Unmarshal(raw, &values) != nil {
		return nil
	}
	ids := make([]string, 0, len(values))
	for _, value := range values {
		if text, ok := value.(string); ok {
			ids = append(ids, text)
		}
	}
	return ids
}

func statusMeta(payload Payload, value string) (string, bool) {
	for _, item := range payload.Workflow.Statuses {
		if item.Value == value {
			return item.Label, item.Terminal
		}
	}
	return value, false
}

func ptrString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
