// Package task 实现任务闭环的查询与权限。
//
// 职责：把 tc_task / tc_member / tc_action / tc_report 等表组装成 API DTO，
// 执行状态机与 who 权限判定，并维护任务快照（workflow/report schema）。
// 边界：HTTP 绑定与参数格式校验在 api/v1 + controller；本包只处理业务不变量
// （可见性、锁、状态合法性、唯一性），不直接写响应。
// 不变量：
//   - 任务状态只能沿创建时快照 Workflow 中的边转移；终态可经模板显式边重开，离开终态清空 closed_at；
//   - payload 旧数据必须可读：解析失败按空值降级，不能因历史脏 JSON 报 500；
//   - 附件只存文件 ID，真实文件由 attachment_ref 唯一引用。
package task

import (
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/reportspec"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/workflow"
)

// 任务快照直接复用流程模板的形状，避免两处结构各自演化。
type WorkflowEdge = workflow.Edge
type Workflow = workflow.Payload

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

// TaskCard 是列表卡片与子任务卡片共用的字段。
type TaskCard struct {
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
}

// Brief 是列表卡片,在公共字段上追加当前用户相关标记。
type Brief struct {
	TaskCard
	HasMyAction bool `json:"hasMyAction"`
	CanRemove   bool `json:"canRemove"`
}

// Stats 是列表统计卡。
type Stats struct {
	DueSoon     int `json:"dueSoon"`
	Overdue     int `json:"overdue"`
	PendingMine int `json:"pendingMine"`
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
//
// 失败场景：payload 不是 JSON 对象、某字段类型不符时，只丢弃该字段而非整条
// 任务；这样历史脏数据仍能打开详情。返回的 Reminders 是原始 JSON 片段，
// 由调用方按需解析，避免这里替后续消费者决定默认值。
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

// parseLinkBlocks 过滤内容区链接：只接受 kind=link 且 URL 为站内路径或 http(s)。
// 非法 URL（如 javascript:、data:）在这里丢弃，是渲染层的安全前置。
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

// usableLinkURL 只放行站内相对路径与 http(s) 绝对地址。
// `//host/path` 是协议相对地址，会跳出本站，必须排除。
func usableLinkURL(value string) bool {
	if strings.HasPrefix(value, "//") {
		return false
	}
	return strings.HasPrefix(value, "/") ||
		strings.HasPrefix(strings.ToLower(value), "http://") ||
		strings.HasPrefix(strings.ToLower(value), "https://")
}

// parseAttachmentIDs 只提取字符串元素；混合类型数组中的非字符串项被忽略。
// 这样旧版本写入的 {id:...} 对象不会导致整段附件列表丢失。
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

// workflowStatusOf 按 value 查流程状态；未知状态返回零值与 false。
func workflowStatusOf(wf Workflow, value string) (workflow.Status, bool) {
	for _, status := range wf.Statuses {
		if status.Value == value {
			return status, true
		}
	}
	return workflow.Status{}, false
}

// statusMeta 从快照中查状态展示名。
// 快照里找不到的状态回退为原值，兼容模板升级后旧状态残留。
func statusMeta(payload Payload, value string) string {
	if status, ok := workflowStatusOf(payload.Workflow, value); ok {
		return status.Label
	}
	return value
}

// taskCardOf 把任务行组装成列表卡片与子任务卡片共用的字段。
//
// 输入：task 是未删除任务行；priority 单独传入是因为 tc_task.priority 可空，
// 不能只用 entity 默认值区分「0」与「未设置」；names 是已批量补全的
// 用户 ID→姓名映射（缺失时输出 nil）；childCount 是直属子任务数。
// 返回：Terminal 一律取 closed_at != nil，而不是判断 flow_status 文本；
// StatusLabel 来自任务自己的 workflow 快照，模板后续修改不影响历史任务。
func taskCardOf(task entity.TcTask, priority *int, names map[string]*string, childCount int) TaskCard {
	return TaskCard{
		Id: task.Id, Name: task.Name, Description: task.Description,
		Status: task.FlowStatus, StatusLabel: statusMeta(parsePayload(task.Payload), task.FlowStatus),
		CreatorId: task.CreatorId, CreatorName: names[task.CreatorId], ExecutorName: names[task.ExecutorId],
		DueAt: task.DueAt, CreatedAt: task.CreatedAt, Priority: priority,
		Terminal: task.ClosedAt != nil, ChildCount: childCount,
	}
}

// sameJSONValue 按 JSON 序列化结果比较两个值；任一序列化失败视为不相等。
func sameJSONValue(left, right any) bool {
	leftBody, leftErr := json.Marshal(left)
	rightBody, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && string(leftBody) == string(rightBody)
}

// rawJSONMessage 把数据库字符串转成 RawMessage；空白、null 或非法 JSON 返回 nil，
// 避免把历史脏数据拼进响应导致前端解析失败。
func rawJSONMessage(value string) json.RawMessage {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || trimmed == "null" || !json.Valid([]byte(trimmed)) {
		return nil
	}
	return json.RawMessage(trimmed)
}

// decodePayloadObject 把 payload 解析成字段对象。
//
// 输入：数据库中的 payload 原文。空白（含纯空格）视为空对象，方便新建任务
// 与旧数据复用同一条合并路径。
// 返回：字段名→原始 JSON 片段；字段值保持 RawMessage，调用方只改自己关心的
// 键，不会把其他键重新编码而丢精度。
// 错误：非 JSON 对象或坏 JSON 返回 400「任务内容格式不正确」；JSON null 也
// 会被 Unmarshal 成 nil map，这里统一归一为空对象，避免后续写入 panic。
func decodePayloadObject(raw string) (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if strings.TrimSpace(raw) == "" {
		return fields, nil
	}
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "任务内容格式不正确")
	}
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	return fields, nil
}

// clampPage 校正分页参数，保证列表接口对越界输入保持容错。
//
// 规则：page < 1 归一为 1（前端「第一页」常省略或传 0）；pageSize < 1
// 或超过 maxSize 时回落到 defaultSize，而不是报错。返回规范化后的
// (page, pageSize)，调用方必须用返回值回显分页信息，避免前端按原始
// 越界值计算下一页。纯函数、无 IO、无锁。
func clampPage(page, pageSize, defaultSize, maxSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > maxSize {
		pageSize = defaultSize
	}
	return page, pageSize
}
