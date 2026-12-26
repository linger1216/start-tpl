package task

import (
	"encoding/json"
	"testing"

	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/workflow"
)

// TestActionsLockedOnlyCountsLiveLocking 验证只有 active/queued 的锁定动作会阻塞任务状态推进。
func TestActionsLockedOnlyCountsLiveLocking(t *testing.T) {
	cases := []struct {
		name    string
		actions []ActionItem
		want    bool
	}{
		{"active 锁定", []ActionItem{{IsLocking: true, Status: "active"}}, true},
		{"queued 锁定", []ActionItem{{IsLocking: true, Status: "queued"}}, true},
		{"active 非锁定", []ActionItem{{IsLocking: false, Status: "active"}}, false},
		{"approved 锁定", []ActionItem{{IsLocking: true, Status: "approved"}}, false},
		{"rejected 锁定", []ActionItem{{IsLocking: true, Status: "rejected"}}, false},
		{"cancelled 锁定", []ActionItem{{IsLocking: true, Status: "cancelled"}}, false},
		{"withdrawn 锁定", []ActionItem{{IsLocking: true, Status: "withdrawn"}}, false},
		{"无动作", nil, false},
	}
	for _, item := range cases {
		if got := actionsLocked(item.actions); got != item.want {
			t.Fatalf("%s: actionsLocked = %v, want %v", item.name, got, item.want)
		}
	}
}

// TestTaskPermissionsBuildsTransitionsAndFlags 验证任务权限按锁定、who 角色、管理员旁路与终态计算。
func TestTaskPermissionsBuildsTransitionsAndFlags(t *testing.T) {
	payload := Payload{Workflow: Workflow{Edges: []workflow.Edge{
		{From: "todo", To: "doing", Who: []string{"creator"}, Via: "direct"},
		{From: "todo", To: "review", Who: []string{"participant"}, Via: "action"},
		{From: "todo", To: "done", Who: []string{"executor"}, Via: "direct"},
		{From: "other", To: "done", Who: []string{"creator"}, Via: "direct"},
	}}}
	task := entity.TcTask{Id: "task-1", FlowStatus: "todo", CreatorId: "creator-1", ExecutorId: "executor-1"}

	creator := taskPermissions(task, payload, nil, "creator-1", false, false, false)
	if creator.Locked || len(creator.Transitions) != 1 || creator.Transitions[0] != "doing" || len(creator.ActionTargets) != 0 {
		t.Fatalf("创建人可用转移不正确: %+v", creator)
	}
	if !creator.IsParticipant || !creator.CanInitiateConsult || !creator.CanManage || !creator.CanRemoveChildren || creator.CanDispatch || creator.CanTransfer {
		t.Fatalf("创建人权限标志不正确: %+v", creator)
	}

	executor := taskPermissions(task, payload, nil, "executor-1", false, false, false)
	if len(executor.Transitions) != 1 || executor.Transitions[0] != "done" {
		t.Fatalf("执行人可用转移不正确: %+v", executor)
	}
	if !executor.CanDispatch || !executor.CanTransfer || executor.CanManage {
		t.Fatalf("执行人权限标志不正确: %+v", executor)
	}

	member := taskPermissions(task, payload, nil, "member-1", false, true, false)
	if len(member.ActionTargets) != 1 || member.ActionTargets[0] != "review" || len(member.Transitions) != 0 {
		t.Fatalf("参与者可用审批目标不正确: %+v", member)
	}
	if !member.CanInitiateConsult || member.CanManage || member.CanDispatch {
		t.Fatalf("参与者权限标志不正确: %+v", member)
	}

	admin := taskPermissions(task, payload, nil, "admin-1", true, false, false)
	if len(admin.Transitions) != 2 || len(admin.ActionTargets) != 1 || !admin.CanManage || !admin.CanDispatch || !admin.CanTransfer {
		t.Fatalf("管理员应旁路 who 并拥有管理标志: %+v", admin)
	}

	locked := taskPermissions(task, payload, []ActionItem{{IsLocking: true, Status: "active"}}, "admin-1", true, false, false)
	if !locked.Locked || len(locked.Transitions) != 0 || len(locked.ActionTargets) != 0 {
		t.Fatalf("锁定动作应清空所有可用转移: %+v", locked)
	}

	terminal := taskPermissions(entity.TcTask{Id: "task-2", FlowStatus: "done", CreatorId: "creator-1"}, payload, nil, "creator-1", false, false, true)
	if terminal.CanInitiateConsult || terminal.CanDispatch || !terminal.CanManage || !terminal.CanRemoveChildren || terminal.CanTransfer {
		t.Fatalf("终态任务的权限标志不正确: %+v", terminal)
	}
}

// TestReminderConfigFallsBackOnInvalidInput 验证提醒配置缺失或非法时整体回落默认值。
func TestReminderConfigFallsBackOnInvalidInput(t *testing.T) {
	fallback := defaultReminderConfig()
	if fallback.Executor.Cadence != "off" || fallback.Executor.Time != "09:00" || fallback.Executor.DaysBefore != 3 ||
		fallback.Executor.Channels == nil || len(fallback.Executor.Channels) != 0 ||
		fallback.Node.AfterMinutes == nil || *fallback.Node.AfterMinutes != 60 ||
		len(fallback.Node.Channels) != 1 || fallback.Node.Channels[0] != "in_app" {
		t.Fatalf("默认提醒配置不正确: %+v", fallback)
	}
	for _, raw := range []json.RawMessage{nil, json.RawMessage(`null`), json.RawMessage(`{bad`), json.RawMessage(`{}`)} {
		got := parseReminderConfig(raw)
		if got.Executor.Cadence != "off" || got.Node.AfterMinutes == nil || *got.Node.AfterMinutes != 60 {
			t.Fatalf("输入 %s 应回落默认配置: %+v", raw, got)
		}
	}
	got := parseReminderConfig(json.RawMessage(`{
		"executor":{"cadence":"off","time":"08:30","daysBefore":5},
		"node":{}
	}`))
	if got.Executor.Cadence != "off" || got.Executor.Time != "08:30" || got.Executor.DaysBefore != 5 ||
		got.Executor.Channels == nil || len(got.Executor.Channels) != 0 ||
		got.Node.AfterMinutes != nil || got.Node.Channels == nil || len(got.Node.Channels) != 0 {
		t.Fatalf("合法配置应保留值并把 nil 渠道归一为空切片: %+v", got)
	}
}

// TestReminderConfigValidatesRuleBounds 验证执行人与节点提醒规则的频率、时间、天数、分钟数与渠道边界。
func TestReminderConfigValidatesRuleBounds(t *testing.T) {
	after := func(value int) *int { return &value }
	executorCases := []struct {
		name string
		rule ExecutorReminderRule
		want bool
	}{
		{"关闭且无渠道", ExecutorReminderRule{Cadence: "off", Time: "09:00", DaysBefore: 3, Channels: []string{}}, true},
		{"每日有渠道", ExecutorReminderRule{Cadence: "daily", Time: "23:59", DaysBefore: 1, Channels: []string{"in_app"}}, true},
		{"每周有渠道", ExecutorReminderRule{Cadence: "weekly", Time: "00:00", DaysBefore: 90, Channels: []string{"email", "sms"}}, true},
		{"频率非法", ExecutorReminderRule{Cadence: "monthly", Time: "09:00", DaysBefore: 1, Channels: []string{"in_app"}}, false},
		{"时间非法", ExecutorReminderRule{Cadence: "daily", Time: "24:00", DaysBefore: 1, Channels: []string{"in_app"}}, false},
		{"提前天数为零", ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 0, Channels: []string{"in_app"}}, false},
		{"提前天数超限", ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 91, Channels: []string{"in_app"}}, false},
		{"每日缺渠道", ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{}}, false},
		{"未知渠道", ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{"push"}}, false},
		{"重复渠道", ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{"sms", "sms"}}, false},
		{"渠道超限", ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{"in_app", "sms", "email", "in_app"}}, false},
	}
	for _, item := range executorCases {
		if got := validExecutorReminderRule(item.rule); got != item.want {
			t.Fatalf("%s: validExecutorReminderRule = %v, want %v", item.name, got, item.want)
		}
	}
	baseExecutor := ExecutorReminderRule{Cadence: "off", Time: "09:00", DaysBefore: 3, Channels: []string{}}
	nodeCases := []struct {
		name string
		node NodeReminderRule
		want bool
	}{
		{"默认节点规则", NodeReminderRule{AfterMinutes: after(60), Channels: []string{"in_app"}}, true},
		{"最大分钟数", NodeReminderRule{AfterMinutes: after(10080), Channels: []string{"sms"}}, true},
		{"关闭节点提醒", NodeReminderRule{AfterMinutes: nil, Channels: []string{}}, true},
		{"零分钟", NodeReminderRule{AfterMinutes: after(0), Channels: []string{"in_app"}}, false},
		{"分钟超限", NodeReminderRule{AfterMinutes: after(10081), Channels: []string{"in_app"}}, false},
		{"有分钟缺渠道", NodeReminderRule{AfterMinutes: after(60), Channels: []string{}}, false},
		{"节点渠道重复", NodeReminderRule{AfterMinutes: after(60), Channels: []string{"email", "email"}}, false},
	}
	for _, item := range nodeCases {
		config := ReminderConfig{Executor: baseExecutor, Node: item.node}
		if got := validReminderConfig(config); got != item.want {
			t.Fatalf("%s: validReminderConfig = %v, want %v", item.name, got, item.want)
		}
	}
	if validReminderConfig(ReminderConfig{
		Executor: ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{}},
		Node:     NodeReminderRule{Channels: []string{"in_app"}},
	}) {
		t.Fatal("执行人规则非法时整体配置应无效")
	}
}

// TestFamilyContentDedupesLinksAndKeepsAttachments 验证任务树内容区按 URL 去重链接并保留全部附件顺序。
func TestFamilyContentDedupesLinksAndKeepsAttachments(t *testing.T) {
	rows := []taskRecord{
		{Entity: entity.TcTask{Payload: `{"links":[{"kind":"link","url":"/a"},{"kind":"link","url":"/b"}],"attachments":["f1"]}`}},
		{Entity: entity.TcTask{Payload: `{"links":[{"kind":"link","url":"/a"},{"kind":"link","url":"/c"}],"attachments":["f2","f1"]}`}},
	}
	links, attachments := familyContent(rows)
	if len(links) != 3 || links[0].URL != "/a" || links[1].URL != "/b" || links[2].URL != "/c" {
		t.Fatalf("任务树链接去重不正确: %+v", links)
	}
	if len(attachments) != 3 || attachments[0] != "f1" || attachments[1] != "f2" || attachments[2] != "f1" {
		t.Fatalf("任务树附件应保留全部顺序: %+v", attachments)
	}
	if emptyLinks, emptyAttachments := familyContent(nil); len(emptyLinks) != 0 || len(emptyAttachments) != 0 {
		t.Fatalf("空任务树应返回空切片: %+v %+v", emptyLinks, emptyAttachments)
	}
}

// TestNonNilLinksNormalizesNil 验证内容链接为空时输出空切片而非 nil。
func TestNonNilLinksNormalizesNil(t *testing.T) {
	if got := nonNilLinks(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil 链接应转为空切片: %#v", got)
	}
	links := []LinkBlock{{Kind: "link", URL: "/a"}}
	if got := nonNilLinks(links); len(got) != 1 || got[0].URL != "/a" {
		t.Fatalf("非空链接应原样返回: %#v", got)
	}
}
