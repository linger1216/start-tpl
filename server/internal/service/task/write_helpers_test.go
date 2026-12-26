package task

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/service/workflow"
)

// TestNormalizeTaskContentSanitizesLinksAndAttachments 验证任务内容区清洗非法链接、重复项并执行数量与长度上限。
func TestNormalizeTaskContentSanitizesLinksAndAttachments(t *testing.T) {
	links := []LinkBlock{{Kind: "link", URL: " /a "}, {Kind: "link", URL: "/a"}, {Kind: "other", URL: "/x"}}
	for index := 0; index < 35; index++ {
		links = append(links, LinkBlock{Kind: "link", URL: fmt.Sprintf("/p%d", index)})
	}
	links = append(links,
		LinkBlock{Kind: "link", URL: "//evil"},
		LinkBlock{Kind: "link", URL: "javascript:alert(1)"},
		LinkBlock{Kind: "link", URL: "/" + strings.Repeat("a", 2000)},
	)
	attachments := []string{" f1 ", "f1", "", strings.Repeat("f", 37)}
	for index := 0; index < 25; index++ {
		attachments = append(attachments, fmt.Sprintf("file-%d", index))
	}
	got := normalizeTaskContent(ContentInput{Links: links, Attachments: attachments})
	if len(got.Links) != maxTaskLinks || got.Links[0].URL != "/a" || got.Links[1].URL != "/p0" {
		t.Fatalf("链接清洗结果不正确: len=%d first=%v", len(got.Links), got.Links[:2])
	}
	if len(got.Attachments) != maxTaskAttachments || got.Attachments[0] != "f1" || got.Attachments[1] != "file-0" {
		t.Fatalf("附件清洗结果不正确: len=%d first=%v", len(got.Attachments), got.Attachments[:2])
	}
}

// TestTaskContentEqualComparesOrder 验证任务内容区比较对链接与附件顺序敏感。
func TestTaskContentEqualComparesOrder(t *testing.T) {
	base := ContentInput{
		Links:       []LinkBlock{{Kind: "link", URL: "/a"}, {Kind: "link", URL: "/b"}},
		Attachments: []string{"f1", "f2"},
	}
	if !taskContentEqual(base, base) {
		t.Fatal("相同内容应相等")
	}
	if taskContentEqual(base, ContentInput{
		Links:       []LinkBlock{{Kind: "link", URL: "/b"}, {Kind: "link", URL: "/a"}},
		Attachments: []string{"f1", "f2"},
	}) {
		t.Fatal("链接顺序不同应不相等")
	}
	if taskContentEqual(base, ContentInput{
		Links:       base.Links,
		Attachments: []string{"f2", "f1"},
	}) {
		t.Fatal("附件顺序不同应不相等")
	}
	if taskContentEqual(base, ContentInput{
		Links:       base.Links[:1],
		Attachments: base.Attachments,
	}) {
		t.Fatal("链接数量不同应不相等")
	}
}

// TestMergeInheritedPayloadMergesContent 验证父任务内容同步到子任务时按旧语义合并并保留其他 payload。
func TestMergeInheritedPayloadMergesContent(t *testing.T) {
	previous := `{"links":[{"kind":"link","url":"/old"},{"kind":"link","url":"/stay"}],"attachments":["f-old"],"workflow":{"initial":"todo"},"report":{"reportId":"rpt-1"}}`
	next := `{"links":[{"kind":"link","url":"/new"}],"attachments":["f-new"]}`
	child := `{"links":[{"kind":"link","url":"/old"},{"kind":"link","url":"/child"}],"attachments":["f-old","f-child"],"workflow":{"initial":"todo"},"report":{"reportId":"rpt-1"}}`
	merged, changed, err := mergeInheritedPayload(previous, next, child)
	if err != nil || !changed {
		t.Fatalf("合并应成功且发生变更: changed=%v err=%v", changed, err)
	}
	content := taskContentOf(merged)
	if len(content.Links) != 2 || content.Links[0].URL != "/new" || content.Links[1].URL != "/child" {
		t.Fatalf("合并后的链接不正确: %+v", content.Links)
	}
	if len(content.Attachments) != 2 || content.Attachments[0] != "f-new" || content.Attachments[1] != "f-child" {
		t.Fatalf("合并后的附件不正确: %+v", content.Attachments)
	}
	payload := parsePayload(merged)
	if payload.Workflow.Initial != "todo" || payload.Report == nil || payload.Report.ReportId != "rpt-1" {
		t.Fatalf("合并后其他 payload 字段应保留: %+v", payload)
	}

	unchanged, changed, err := mergeInheritedPayload(
		`{"links":[{"kind":"link","url":"/old"}]}`,
		`{"links":[{"kind":"link","url":"/new"}]}`,
		`{"links":[{"kind":"link","url":"/new"}]}`,
	)
	if err != nil || changed || unchanged != `{"links":[{"kind":"link","url":"/new"}]}` {
		t.Fatalf("内容未变时应返回原子任务 payload: changed=%v raw=%s err=%v", changed, unchanged, err)
	}
	if _, _, err := mergeInheritedPayload(`{}`, `{"links":[{"kind":"link","url":"/new"}]}`, `{bad`); err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("子任务 payload 损坏且需要改写时应报 400: %v", err)
	}
}

// TestMergePayloadContentPreservesOtherFields 验证替换内容区时保留 workflow/report/reminders 等键。
func TestMergePayloadContentPreservesOtherFields(t *testing.T) {
	raw := `{"workflow":{"initial":"todo"},"links":[{"kind":"link","url":"/old"}],"attachments":["f-old"],"reminders":{"x":1}}`
	merged, err := mergePayloadContent(raw, ContentInput{
		Links:       []LinkBlock{{Kind: "link", URL: "/new"}},
		Attachments: []string{"f-new"},
	})
	if err != nil {
		t.Fatalf("合并 payload 不应报错: %v", err)
	}
	fields, err := decodePayloadObject(merged)
	if err != nil {
		t.Fatalf("解析合并结果: %v", err)
	}
	if string(fields["workflow"]) != `{"initial":"todo"}` || string(fields["reminders"]) != `{"x":1}` {
		t.Fatalf("其他字段应原样保留: %s", merged)
	}
	content := taskContentOf(merged)
	if len(content.Links) != 1 || content.Links[0].URL != "/new" || len(content.Attachments) != 1 || content.Attachments[0] != "f-new" {
		t.Fatalf("内容区未替换: %+v", content)
	}
	cleared, err := mergePayloadContent(raw, ContentInput{})
	if err != nil {
		t.Fatalf("清空内容区不应报错: %v", err)
	}
	clearedFields, _ := decodePayloadObject(cleared)
	if _, ok := clearedFields["links"]; ok {
		t.Fatalf("空链接应删除键: %s", cleared)
	}
	if _, ok := clearedFields["attachments"]; ok {
		t.Fatalf("空附件应删除键: %s", cleared)
	}
	if _, err = mergePayloadContent("{bad", ContentInput{}); err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("坏 payload 应报 400: %v", err)
	}
}

// TestDecodeTaskWorkflowSnapshotValidatesInitial 验证任务流程快照只做合法 JSON 与初始态存在校验。
func TestDecodeTaskWorkflowSnapshotValidatesInitial(t *testing.T) {
	for _, raw := range []string{"", "  ", "{bad"} {
		if _, err := decodeTaskWorkflowSnapshot(raw); err == nil || !strings.Contains(err.Error(), "流程模板内容不正确") {
			t.Fatalf("输入 %q 应报流程模板内容不正确: %v", raw, err)
		}
	}
	if _, err := decodeTaskWorkflowSnapshot(`{"statuses":[{"value":"todo"}]}`); err == nil || !strings.Contains(err.Error(), "缺少初始状态") {
		t.Fatalf("缺初始态应拒绝: %v", err)
	}
	if _, err := decodeTaskWorkflowSnapshot(`{"statuses":[{"value":"todo"}],"initial":"done"}`); err == nil || !strings.Contains(err.Error(), "不在状态集合里") {
		t.Fatalf("初始态不存在应拒绝: %v", err)
	}
	snapshot, err := decodeTaskWorkflowSnapshot(`{"name":"流程","statuses":[{"value":"todo","label":"待办"}],"initial":" todo ","edges":[{"from":"missing","to":"todo"}]}`)
	if err != nil || snapshot.Initial != "todo" || len(snapshot.Statuses) != 1 {
		t.Fatalf("合法快照应返回并清洗初始态: %+v %v", snapshot, err)
	}
}

// TestTaskStatusTerminalHandlesUnknownStatus 验证终态判定读快照的 terminal 标记，未知状态按非终态处理。
func TestTaskStatusTerminalHandlesUnknownStatus(t *testing.T) {
	snapshot := workflow.Payload{Statuses: []workflow.Status{
		{Value: "todo", Terminal: false}, {Value: "done", Terminal: true},
	}}
	if taskStatusTerminal(snapshot, "todo") || taskStatusTerminal(snapshot, "missing") {
		t.Fatal("非终态或未知状态应返回 false")
	}
	if !taskStatusTerminal(snapshot, "done") {
		t.Fatal("终态应返回 true")
	}
}

// TestNormalizeDispatchTargetsValidatesModes 验证下发对象的数量、用户去重、模式互斥与行号规则。
func TestNormalizeDispatchTargetsValidatesModes(t *testing.T) {
	many := make([]DispatchTarget, 0, maxDispatchTargets+1)
	for index := 0; index <= maxDispatchTargets; index++ {
		many = append(many, DispatchTarget{UserId: fmt.Sprintf("u%d", index), Mode: dispatchModeFilter})
	}
	cases := []struct {
		name    string
		targets []DispatchTarget
		want    string
	}{
		{"无对象", nil, "下发对象数量必须在 1 到 100 之间"},
		{"对象超限", many, "下发对象数量必须在 1 到 100 之间"},
		{"用户为空", []DispatchTarget{{UserId: " "}}, "下发对象不能为空"},
		{"用户重复", []DispatchTarget{{UserId: "u1"}, {UserId: " u1 "}}, "下发对象不能重复"},
		{"模式非法", []DispatchTarget{{UserId: "u1", Mode: "auto"}}, "下发方式无效"},
		{"筛选模式带行号", []DispatchTarget{{UserId: "u1", Mode: dispatchModeFilter, RowIndexes: []int{0}}}, "按条件筛选下发不能指定数据行"},
		{"手动模式带筛选", []DispatchTarget{{UserId: "u1", Mode: dispatchModeManual, RowIndexes: []int{0}, Filter: json.RawMessage(`[{"field":"a","value":1}]`)}}, "手动分配不能同时指定筛选条件"},
		{"手动模式缺行号", []DispatchTarget{{UserId: "u1", Mode: dispatchModeManual}}, "手动分配至少选择一行数据"},
		{"手动模式负行号", []DispatchTarget{{UserId: "u1", Mode: dispatchModeManual, RowIndexes: []int{-1}}}, "数据行序号无效"},
		{"手动模式重复行号", []DispatchTarget{{UserId: "u1", Mode: dispatchModeManual, RowIndexes: []int{1, 1}}}, "数据行不能重复选择"},
	}
	for _, item := range cases {
		_, err := normalizeDispatchTargets(item.targets)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.want)
		}
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("%s: 错误码应为 40000: %v", item.name, gerror.Code(err).Code())
		}
	}

	normalized, err := normalizeDispatchTargets([]DispatchTarget{
		{UserId: " u1 ", Mode: "  "},
		{UserId: "u2", Mode: " MANUAL ", RowIndexes: []int{0, 2}, Filter: json.RawMessage(`[]`)},
	})
	if err != nil {
		t.Fatalf("合法下发对象不应报错: %v", err)
	}
	if normalized[0].UserId != "u1" || normalized[0].Mode != dispatchModeFilter ||
		normalized[1].UserId != "u2" || normalized[1].Mode != dispatchModeManual {
		t.Fatalf("下发对象归一化不正确: %+v", normalized)
	}
}

// TestHasReportFilterRawRecognizesEmptyForms 验证筛选条件空串、null 与空数组视为未配置。
func TestHasReportFilterRawRecognizesEmptyForms(t *testing.T) {
	for _, raw := range []json.RawMessage{nil, json.RawMessage(""), json.RawMessage("  "), json.RawMessage("null"), json.RawMessage("[]")} {
		if hasReportFilterRaw(raw) {
			t.Fatalf("空筛选形式 %q 应视为未配置", raw)
		}
	}
	for _, raw := range []string{`[{"field":"a","value":1}]`, `{"field":"a"}`} {
		if !hasReportFilterRaw(json.RawMessage(raw)) {
			t.Fatalf("非空筛选 %s 应识别为已配置", raw)
		}
	}
}

// TestAssertNoManualDispatchTargetRejectsNonTable 验证非表格填报不能使用手动分配模式。
func TestAssertNoManualDispatchTargetRejectsNonTable(t *testing.T) {
	if err := assertNoManualDispatchTarget([]DispatchTarget{{UserId: "u1", Mode: dispatchModeFilter}}); err != nil {
		t.Fatalf("筛选模式应放行: %v", err)
	}
	err := assertNoManualDispatchTarget([]DispatchTarget{{UserId: "u1", Mode: dispatchModeManual}})
	if err == nil || !strings.Contains(err.Error(), "手动分配仅支持表格填报") {
		t.Fatalf("手动分配应被拒绝: %v", err)
	}
}

// TestSameTaskPriorityAndTime 验证可空优先级与时间的相等语义（时间忽略时区表示）。
func TestSameTaskPriorityAndTime(t *testing.T) {
	a, b := 1, 2
	if !sameTaskPriority(nil, nil) || sameTaskPriority(nil, &a) || sameTaskPriority(&a, nil) ||
		!sameTaskPriority(&a, &a) || sameTaskPriority(&a, &b) {
		t.Fatal("优先级相等判定不正确")
	}
	utc := gtime.New(time.Date(2026, 12, 4, 8, 30, 0, 0, time.UTC))
	cst := gtime.New(time.Date(2026, 12, 4, 16, 30, 0, 0, time.FixedZone("CST", 8*3600)))
	other := gtime.New(time.Date(2026, 12, 4, 9, 30, 0, 0, time.UTC))
	if !sameTaskTime(nil, nil) || sameTaskTime(nil, utc) || sameTaskTime(utc, nil) {
		t.Fatal("nil 时间相等判定不正确")
	}
	if !sameTaskTime(utc, cst) || sameTaskTime(utc, other) {
		t.Fatal("同一时刻不同时区应相等，不同时刻应不相等")
	}
}

// TestTaskTextAndLogHelpers 验证任务日志文本、时间文本与操作人姓名截断辅助函数。
func TestTaskTextAndLogHelpers(t *testing.T) {
	if taskTimeText(nil) != nil {
		t.Fatal("nil 时间应输出 nil")
	}
	if got := taskTimeText(gtime.New(time.Date(2026, 12, 4, 8, 30, 0, 0, time.UTC))); got != "2026-12-04T08:30:00Z" {
		t.Fatalf("时间日志文本 = %v", got)
	}
	if taskTextOrNil("  ") != nil {
		t.Fatal("空白文本应转 nil")
	}
	if taskTextOrNil(" x ") != " x " {
		t.Fatal("非空文本应原样返回")
	}
	field := taskLogField("name", "旧", "新")
	if len(field) != 3 || field["key"] != "name" || field["from"] != "旧" || field["to"] != "新" {
		t.Fatalf("日志字段结构不正确: %#v", field)
	}
	if got := truncateTaskActorName("张三丰", 2); got != "张三" {
		t.Fatalf("按 rune 截断姓名 = %q", got)
	}
	if got := truncateTaskActorName("李四", 5); got != "李四" {
		t.Fatalf("未超长应原样返回: %q", got)
	}
	if got := truncateTaskActorName("张三", 0); got != "" {
		t.Fatalf("截断 0 个字符应为空: %q", got)
	}
}
