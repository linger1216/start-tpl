package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// TestNormalizeWorkflowInputRejectsInvalidShape 验证流程模板入参的形状、上限与引用校验。
func TestNormalizeWorkflowInputRejectsInvalidShape(t *testing.T) {
	validStatuses := []Status{{Value: "todo", Label: "待办"}, {Value: "done", Label: "完成", Terminal: true}}
	validEdge := Edge{From: "todo", To: "done", Who: []string{"creator"}, Via: "direct"}
	manyStatuses := make([]Status, 0, MaxStatuses+1)
	for index := 0; index <= MaxStatuses; index++ {
		manyStatuses = append(manyStatuses, Status{Value: fmt.Sprintf("s%d", index)})
	}
	manyEdges := make([]Edge, 0, MaxEdges+1)
	for index := 0; index <= MaxEdges; index++ {
		manyEdges = append(manyEdges, validEdge)
	}
	cases := []struct {
		name   string
		input  Input
		expect string
	}{
		{"名称空白", Input{Statuses: validStatuses, Initial: "todo"}, "模板名称不能为空"},
		{"名称超长", Input{Name: strings.Repeat("名", 101), Statuses: validStatuses, Initial: "todo"}, "模板名称不能为空"},
		{"缺少状态", Input{Name: "流程", Initial: "todo"}, "状态数量必须在 1..30"},
		{"状态超限", Input{Name: "流程", Statuses: manyStatuses, Initial: "s0"}, "状态数量必须在 1..30"},
		{"转移边超限", Input{Name: "流程", Statuses: validStatuses, Initial: "todo", Edges: manyEdges}, "转移边最多 200 条"},
		{"状态标识空白", Input{Name: "流程", Statuses: []Status{{Value: " "}}, Initial: "todo"}, "状态标识不能为空"},
		{"状态标识超长", Input{Name: "流程", Statuses: []Status{{Value: strings.Repeat("s", 33)}}, Initial: "x"}, "状态标识最长 32 字符"},
		{"状态标识重复", Input{Name: "流程", Statuses: []Status{{Value: "todo"}, {Value: " todo "}}, Initial: "todo"}, "状态标识重复"},
		{"初始态空白", Input{Name: "流程", Statuses: validStatuses, Initial: " "}, "初始态「」不在状态集合里"},
		{"初始态不存在", Input{Name: "流程", Statuses: validStatuses, Initial: "missing"}, "初始态「missing」不在状态集合里"},
		{"边起点不存在", Input{Name: "流程", Statuses: validStatuses, Initial: "todo",
			Edges: []Edge{{From: "missing", To: "done", Who: []string{"creator"}, Via: "direct"}}}, "转移边引用了未知状态"},
		{"边终点不存在", Input{Name: "流程", Statuses: validStatuses, Initial: "todo",
			Edges: []Edge{{From: "todo", To: "missing", Who: []string{"creator"}, Via: "direct"}}}, "转移边引用了未知状态"},
		{"边重复", Input{Name: "流程", Statuses: validStatuses, Initial: "todo", Edges: []Edge{validEdge, validEdge}}, "同一对状态只能有一条边"},
		{"转移方式非法", Input{Name: "流程", Statuses: validStatuses, Initial: "todo",
			Edges: []Edge{{From: "todo", To: "done", Who: []string{"creator"}, Via: "jump"}}}, "转移方式只能是 direct 或 action"},
		{"缺少角色", Input{Name: "流程", Statuses: validStatuses, Initial: "todo",
			Edges: []Edge{{From: "todo", To: "done", Via: "direct"}}}, "每条边必须有 1..3 个可发起角色"},
		{"角色超限", Input{Name: "流程", Statuses: validStatuses, Initial: "todo",
			Edges: []Edge{{From: "todo", To: "done", Who: []string{"creator", "executor", "participant", "creator"}, Via: "direct"}}}, "每条边必须有 1..3 个可发起角色"},
		{"角色未知", Input{Name: "流程", Statuses: validStatuses, Initial: "todo",
			Edges: []Edge{{From: "todo", To: "done", Who: []string{"admin"}, Via: "direct"}}}, "不支持的 who 角色"},
	}
	for _, item := range cases {
		_, err := normalize(item.input)
		if err == nil || !strings.Contains(err.Error(), item.expect) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.expect)
		}
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("%s: 错误码 = %v, 期望 40000", item.name, gerror.Code(err).Code())
		}
	}
}

// TestNormalizeWorkflowInputTrimsAndDefaults 验证流程模板入参清洗空白并回填状态标签。
func TestNormalizeWorkflowInputTrimsAndDefaults(t *testing.T) {
	payload, err := normalize(Input{
		Name: " 周审批流程 ",
		Statuses: []Status{
			{Value: " todo ", Label: "  "},
			{Value: "done", Label: " 完成 ", Terminal: true},
		},
		Initial: " todo ",
		Edges: []Edge{{
			From: " todo ", To: " done ", Who: []string{"creator", "participant"}, Via: "action",
		}},
	})
	if err != nil {
		t.Fatalf("合法流程模板不应报错: %v", err)
	}
	if payload.Name != "周审批流程" || payload.Initial != "todo" {
		t.Fatalf("名称或初始态未清洗: %+v", payload)
	}
	if len(payload.Statuses) != 2 || payload.Statuses[0].Value != "todo" || payload.Statuses[0].Label != "todo" ||
		payload.Statuses[1].Label != "完成" || !payload.Statuses[1].Terminal {
		t.Fatalf("状态清洗或标签回填不正确: %+v", payload.Statuses)
	}
	if len(payload.Edges) != 1 || payload.Edges[0].From != "todo" || payload.Edges[0].To != "done" ||
		payload.Edges[0].Via != "action" || len(payload.Edges[0].Who) != 2 {
		t.Fatalf("转移边清洗不正确: %+v", payload.Edges)
	}
}

// TestDecodeWorkflowPayloadHandlesBlankAndMalformed 验证流程模板 payload 对空白与坏 JSON 的处理。
func TestDecodeWorkflowPayloadHandlesBlankAndMalformed(t *testing.T) {
	if payload, err := decodePayload("  "); err != nil || payload.Name != "" || len(payload.Statuses) != 0 {
		t.Fatalf("空白 payload 应返回零值: %+v %v", payload, err)
	}
	if _, err := decodePayload("{bad"); err == nil || !strings.Contains(err.Error(), "无法解析") {
		t.Fatalf("坏 payload 应报解析错误: %v", err)
	}
	body, err := json.Marshal(Payload{
		Name: "流程", Statuses: []Status{{Value: "todo", Label: "待办"}}, Initial: "todo",
	})
	if err != nil {
		t.Fatalf("序列化 payload: %v", err)
	}
	payload, err := decodePayload(string(body))
	if err != nil || payload.Name != "流程" || payload.Initial != "todo" || len(payload.Statuses) != 1 {
		t.Fatalf("合法 payload 解析不正确: %+v %v", payload, err)
	}
}

// TestRemoveWorkflowRejectsDefaultTemplate 验证内置默认流程模板不能删除。
func TestRemoveWorkflowRejectsDefaultTemplate(t *testing.T) {
	err := Remove(context.Background(), DefaultID, "actor-1")
	if err == nil || !strings.Contains(err.Error(), "内置默认模板不能删除") {
		t.Fatalf("删除默认模板应拒绝: %v", err)
	}
	if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("错误码 = %v, 期望 40000", gerror.Code(err).Code())
	}
}
