package task

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/workflow"
)

// TestParsePayloadDegradesMalformedFields 验证任务 payload 遇到历史脏字段时逐项降级而不整体失败。
func TestParsePayloadDegradesMalformedFields(t *testing.T) {
	raw := `{
		"workflow":{"name":"流程","statuses":[{"value":"todo","label":"待办"}],"initial":"todo","edges":[]},
		"links":[
			{"kind":"link","url":" /a "},
			{"kind":"link","url":"https://example.com/x"},
			{"kind":"link","url":"//evil.example.com"},
			{"kind":"link","url":"javascript:alert(1)"},
			{"kind":"text","url":"/b"},
			"bad"
		],
		"attachments":["file-1",2,null,"file-2"],
		"reminders":{"executor":{"cadence":"off"}},
		"report":{"reportId":"rpt-1","parentParticipates":true}
	}`
	payload := parsePayload(raw)
	if payload.Workflow.Initial != "todo" || len(payload.Workflow.Statuses) != 1 {
		t.Fatalf("流程快照解析不正确: %+v", payload.Workflow)
	}
	if len(payload.Links) != 2 || payload.Links[0].URL != "/a" || payload.Links[1].URL != "https://example.com/x" {
		t.Fatalf("链接过滤不正确: %+v", payload.Links)
	}
	if len(payload.Attachments) != 2 || payload.Attachments[0] != "file-1" || payload.Attachments[1] != "file-2" {
		t.Fatalf("附件解析应忽略非字符串: %+v", payload.Attachments)
	}
	if string(payload.Reminders) != `{"executor":{"cadence":"off"}}` {
		t.Fatalf("提醒原文未保留: %s", payload.Reminders)
	}
	if payload.Report == nil || payload.Report.ReportId != "rpt-1" || !payload.Report.ParentParticipates {
		t.Fatalf("填报绑定解析不正确: %+v", payload.Report)
	}

	badFields := parsePayload(`{"workflow":"bad","links":{"x":1},"attachments":"bad","report":1}`)
	if badFields.Workflow.Initial != "" || badFields.Links != nil || badFields.Attachments != nil || badFields.Report != nil {
		t.Fatalf("字段形状不符时应逐项丢弃: %+v", badFields)
	}
	if zero := parsePayload("{bad"); zero.Workflow.Initial != "" || zero.Links != nil {
		t.Fatalf("坏 JSON 应返回零值: %+v", zero)
	}
	if blank := parsePayload("   "); blank.Report != nil || blank.Reminders != nil {
		t.Fatalf("空白 payload 应返回零值: %+v", blank)
	}
	if nullReport := parsePayload(`{"report":null,"reminders":null}`); nullReport.Report != nil || nullReport.Reminders != nil {
		t.Fatalf("null 字段不应产生绑定或提醒: %+v", nullReport)
	}
}

// TestParseLinkBlocksRejectsUnsafeURLs 验证任务内容链接只放行站内路径与 http(s) 地址。
func TestParseLinkBlocksRejectsUnsafeURLs(t *testing.T) {
	blocks := parseLinkBlocks(json.RawMessage(`[
		{"kind":"link","url":"/task/1"},
		{"kind":"link","url":"HTTPS://example.com/a"},
		{"kind":"link","url":"http://example.com"},
		{"kind":"link","url":"//evil.com"},
		{"kind":"link","url":"data:text/html,1"},
		{"kind":"link","url":"relative/path"},
		{"kind":"link","url":"   "},
		{"kind":"other","url":"/skip"}
	]`))
	if len(blocks) != 3 || blocks[0].URL != "/task/1" || blocks[1].URL != "HTTPS://example.com/a" || blocks[2].URL != "http://example.com" {
		t.Fatalf("链接安全过滤不正确: %+v", blocks)
	}
	if got := parseLinkBlocks(json.RawMessage(`"bad"`)); got != nil {
		t.Fatalf("非数组输入应返回 nil: %+v", got)
	}
}

// TestParseAttachmentIDsIgnoresNonStrings 验证任务附件数组只提取字符串元素。
func TestParseAttachmentIDsIgnoresNonStrings(t *testing.T) {
	ids := parseAttachmentIDs(json.RawMessage(`["a",1,{"id":"b"},null,"c"]`))
	if len(ids) != 2 || ids[0] != "a" || ids[1] != "c" {
		t.Fatalf("附件 ID 提取不正确: %+v", ids)
	}
	if got := parseAttachmentIDs(json.RawMessage(`"bad"`)); got != nil {
		t.Fatalf("非数组应返回 nil: %+v", got)
	}
	if got := parseAttachmentIDs(json.RawMessage(`{bad`)); got != nil {
		t.Fatalf("坏 JSON 应返回 nil: %+v", got)
	}
}

// TestStatusMetaFallsBackToRawStatus 验证状态展示名优先取快照标签、缺失时回退原值。
func TestStatusMetaFallsBackToRawStatus(t *testing.T) {
	payload := Payload{Workflow: Workflow{Statuses: []workflow.Status{
		{Value: "todo", Label: "待办"},
		{Value: "done", Label: "完成", Terminal: true},
	}}}
	if got := statusMeta(payload, "todo"); got != "待办" {
		t.Fatalf("快照标签 = %q", got)
	}
	if got := statusMeta(payload, "legacy"); got != "legacy" {
		t.Fatalf("未知状态应回退原值: %q", got)
	}
	if status, ok := workflowStatusOf(payload.Workflow, "done"); !ok || !status.Terminal {
		t.Fatalf("状态查询不正确: %+v %v", status, ok)
	}
	if _, ok := workflowStatusOf(payload.Workflow, "missing"); ok {
		t.Fatal("未知状态不应命中")
	}
}

// TestTaskCardOfDerivesTerminalFromClosedAt 验证列表卡片终态只认 closed_at 且状态名取任务快照。
func TestTaskCardOfDerivesTerminalFromClosedAt(t *testing.T) {
	creatorName, executorName := "张三", "李四"
	priority := 1
	closedAt := gtime.Now()
	payload := `{"workflow":{"statuses":[{"value":"done","label":"已完成","terminal":true},{"value":"closed","label":"关闭"}]}}`
	task := entity.TcTask{
		Id: "task-1", Name: "任务", Description: "说明", FlowStatus: "done",
		CreatorId: "u1", ExecutorId: "u2", Payload: payload, ClosedAt: closedAt,
	}
	card := taskCardOf(task, &priority, map[string]*string{"u1": &creatorName, "u2": &executorName}, 3)
	if !card.Terminal || card.StatusLabel != "已完成" || card.ChildCount != 3 ||
		card.Priority == nil || *card.Priority != 1 || card.CreatorName != &creatorName || card.ExecutorName != &executorName {
		t.Fatalf("任务卡片字段不正确: %+v", card)
	}
	task.ClosedAt = nil
	task.FlowStatus = "closed"
	card = taskCardOf(task, nil, map[string]*string{}, 0)
	if card.Terminal {
		t.Fatal("closed_at 为空时即使状态名是终态也不应标记 Terminal")
	}
	if card.StatusLabel != "关闭" || card.CreatorName != nil || card.Priority != nil {
		t.Fatalf("空姓名与空优先级应保持 nil: %+v", card)
	}
}

// TestSameJSONValueComparesSerializedForms 验证 JSON 值按序列化结果比较且失败视为不相等。
func TestSameJSONValueComparesSerializedForms(t *testing.T) {
	if !sameJSONValue(map[string]any{"a": 1, "b": 2}, map[string]any{"b": 2, "a": 1}) {
		t.Fatal("键顺序不同的对象应视为相等")
	}
	if !sameJSONValue(1, float64(1)) || !sameJSONValue([]string{"a"}, []any{"a"}) {
		t.Fatal("同形 JSON 值应视为相等")
	}
	if sameJSONValue(map[string]any{"a": 1}, map[string]any{"a": 2}) || sameJSONValue([]any{"a", "b"}, []any{"b", "a"}) {
		t.Fatal("值或顺序不同应视为不相等")
	}
	if sameJSONValue(func() {}, nil) {
		t.Fatal("序列化失败应视为不相等")
	}
}

// TestRawJSONMessageDropsBlankAndInvalid 验证数据库 JSON 字符串转 RawMessage 时清理空白并丢弃脏值。
func TestRawJSONMessageDropsBlankAndInvalid(t *testing.T) {
	for _, value := range []string{"", "   ", "null", " null ", "{bad", "[1,"} {
		if got := rawJSONMessage(value); got != nil {
			t.Fatalf("应丢弃 %q，实际 %s", value, got)
		}
	}
	if got := rawJSONMessage(` {"a":1} `); string(got) != `{"a":1}` {
		t.Fatalf("合法 JSON 应保留且去空白: %s", got)
	}
}

// TestDecodePayloadObjectNormalizesBlankAndNull 验证 payload 对象解析对空白与 null 归一为空对象、坏结构报 400。
func TestDecodePayloadObjectNormalizesBlankAndNull(t *testing.T) {
	for _, raw := range []string{"", "   ", "null", " null "} {
		fields, err := decodePayloadObject(raw)
		if err != nil || fields == nil || len(fields) != 0 {
			t.Fatalf("输入 %q 应得到空对象: %+v %v", raw, fields, err)
		}
	}
	fields, err := decodePayloadObject(`{"workflow":{"initial":"todo"},"n":1}`)
	if err != nil || string(fields["workflow"]) != `{"initial":"todo"}` || string(fields["n"]) != "1" {
		t.Fatalf("对象解析不正确: %+v %v", fields, err)
	}
	for _, raw := range []string{"{bad", "[]"} {
		_, err := decodePayloadObject(raw)
		if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "任务内容格式不正确") {
			t.Fatalf("输入 %q 应报 400: %v", raw, err)
		}
	}
}

// TestClampPageNormalizesBounds 验证分页参数对越界页码和每页条数的容错归一。
func TestClampPageNormalizesBounds(t *testing.T) {
	cases := []struct {
		page, pageSize, defaultSize, maxSize, wantPage, wantSize int
	}{
		{0, 0, 20, 50, 1, 20},
		{-3, -1, 20, 50, 1, 20},
		{2, 50, 20, 50, 2, 50},
		{5, 51, 20, 50, 5, 20},
		{1, 1, 20, 50, 1, 1},
		{1, 51, 10, 50, 1, 10},
	}
	for _, item := range cases {
		page, size := clampPage(item.page, item.pageSize, item.defaultSize, item.maxSize)
		if page != item.wantPage || size != item.wantSize {
			t.Fatalf("clampPage(%d,%d,%d,%d) = (%d,%d), want (%d,%d)",
				item.page, item.pageSize, item.defaultSize, item.maxSize, page, size, item.wantPage, item.wantSize)
		}
	}
}
