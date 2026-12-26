package task

import (
	"context"
	"testing"

	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/workflow"
)

// TestDuplicateTaskIDsListsRepeatedValues 验证重复任务 ID 检测按首次之后出现次数列出重复值。
func TestDuplicateTaskIDsListsRepeatedValues(t *testing.T) {
	got := duplicateTaskIDs([]string{"a", "b", "a", "c", "a"})
	if len(got) != 2 || got[0] != "a" || got[1] != "a" {
		t.Fatalf("重复值列表不正确: %#v", got)
	}
	if duplicates := duplicateTaskIDs([]string{"a", "b"}); len(duplicates) != 0 {
		t.Fatalf("无重复时应返回空: %#v", duplicates)
	}
}

// TestFindWorkflowEdgeMatchesVia 验证状态快照查边同时约束起点、终点与转移方式。
func TestFindWorkflowEdgeMatchesVia(t *testing.T) {
	snapshot := workflow.Payload{Edges: []workflow.Edge{
		{From: "todo", To: "done", Who: []string{"creator"}, Via: "direct"},
		{From: "todo", To: "review", Who: []string{"participant"}, Via: "action"},
	}}
	edge, ok := findWorkflowEdge(snapshot, "todo", "done", "direct")
	if !ok || edge.Who[0] != "creator" {
		t.Fatalf("应命中直接转移边: %+v %v", edge, ok)
	}
	if _, ok := findWorkflowEdge(snapshot, "todo", "done", "action"); ok {
		t.Fatal("via 不匹配时不应命中")
	}
	if _, ok := findWorkflowEdge(snapshot, "done", "todo", "direct"); ok {
		t.Fatal("方向相反时不应命中")
	}
}

// TestWorkflowHasStatusAndLiveActionStatus 验证状态存在性与动作活跃状态判定。
func TestWorkflowHasStatusAndLiveActionStatus(t *testing.T) {
	snapshot := workflow.Payload{Statuses: []workflow.Status{{Value: "todo"}, {Value: "done"}}}
	if !workflowHasStatus(snapshot, "todo") || workflowHasStatus(snapshot, "missing") {
		t.Fatal("状态存在性判定不正确")
	}
	for _, status := range []string{"active", "queued"} {
		if !isLiveActionStatus(status) {
			t.Fatalf("%s 应为活跃动作状态", status)
		}
	}
	for _, status := range []string{"approved", "rejected", "withdrawn", "cancelled", ""} {
		if isLiveActionStatus(status) {
			t.Fatalf("%s 不应为活跃动作状态", status)
		}
	}
}

// TestEdgeWhoAllowsRejectsEmptyWho 验证空 who 列表表示无人可走而非所有人可走。
func TestEdgeWhoAllowsRejectsEmptyWho(t *testing.T) {
	allowed, err := edgeWhoAllows(context.Background(), nil, entity.TcTask{Id: "task-1"}, "user-1", []string{})
	if err != nil || allowed {
		t.Fatalf("空 who 应直接拒绝且不查询成员表: allowed=%v err=%v", allowed, err)
	}
}
