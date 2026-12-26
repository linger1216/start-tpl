package datasystem

import "testing"

// 校验入档原因优先级：整体顺序先匹配不到，再字段级问题；只有部分入档模式时排除非字段级原因。
func TestBestArchiveNotePriorityAndPartialFilter(t *testing.T) {
	notes := []Issue{
		{Code: "same_value"},
		{Code: "field_conflict", Message: "值冲突"},
		{Code: "empty_input", Message: "空值"},
		{Code: "subject_not_found", Message: "未匹配"},
	}
	best, ok := bestArchiveNote(notes, false)
	if !ok || best.Code != "subject_not_found" {
		t.Fatalf("整体优先级应选未匹配: %+v %v", best, ok)
	}
	best, ok = bestArchiveNote(notes, true)
	if !ok || best.Code != "empty_input" {
		t.Fatalf("部分入档应选字段级问题中优先级最高的空值: %+v %v", best, ok)
	}
	if _, ok = bestArchiveNote([]Issue{{Code: "subject_not_found"}, {Code: "same_value"}}, true); ok {
		t.Fatal("部分入档不应选择非字段级原因")
	}
	if _, ok = bestArchiveNote(nil, false); ok {
		t.Fatal("空问题列表应返回 false")
	}
}

// 校验入档原因码到中文原因的固定映射及未知码兜底。
func TestArchiveReasonOfMapsCodes(t *testing.T) {
	cases := []struct {
		code   string
		reason string
	}{
		{"subject_not_found", "no_match"},
		{"ambiguous_subject", "multi_match"},
		{"empty_input", "no_value"},
		{"invalid_input", "invalid_input"},
		{"type_mismatch", "type_mismatch"},
		{"field_missing", "field_missing"},
		{"target_exists", "field_missing"},
		{"target_filled", "field_missing"},
		{"field_conflict", "value_conflict"},
		{"unknown", "other"},
	}
	for _, item := range cases {
		reason, message := archiveReasonOf(Issue{Code: item.code, Message: "原始消息"})
		if reason != item.reason || message == "" {
			t.Fatalf("%s => (%q, %q), want reason %q", item.code, reason, message, item.reason)
		}
	}
	reason, message := archiveReasonOf(Issue{Code: "invalid_input", Message: "格式不对"})
	if reason != "invalid_input" || message != "格式不对" {
		t.Fatalf("invalid_input 应透传原始消息: %q %q", reason, message)
	}
}

// 校验问题按行号偏移落到对应原始行的备注，越界或阻断问题被忽略。
func TestApplyArchiveIssuesUsesRowOffset(t *testing.T) {
	states := rawArchiveStates(3)
	applyArchiveIssues(states, []Issue{
		{Code: "empty_input", Row: 5},
		{Code: "type_mismatch", Row: 4},
		{Code: "invalid_input", Row: 7},
		{Code: "blocking", Row: 6, Blocking: true},
		{Code: "late", Row: 9},
	}, 4)
	if len(states[0].Notes) != 1 || states[0].Notes[0].Code != "empty_input" {
		t.Fatalf("第 5 行应落到第 1 行备注: %+v", states)
	}
	if len(states[1].Notes) != 0 {
		t.Fatalf("偏移前与阻断问题不应落备注: %+v", states[1])
	}
	if len(states[2].Notes) != 1 || states[2].Notes[0].Code != "invalid_input" {
		t.Fatalf("第 7 行应落到第 3 行备注: %+v", states[2])
	}
}

// 校验批量标记入档失败不会覆盖已经记录的失败原因。
func TestMarkArchiveFailedKeepsFirstFailure(t *testing.T) {
	states := rawArchiveStates(3)
	states[0].Failed = "最先失败"
	states[2].Failed = "已有原因"
	markArchiveFailed(states, "整体失败")
	if states[0].Failed != "最先失败" || states[1].Failed != "整体失败" || states[2].Failed != "已有原因" {
		t.Fatalf("失败原因不应被覆盖: %+v", states)
	}
	if got := rawArchiveStates(2); len(got) != 2 || got[0].Failed != "" {
		t.Fatalf("新状态应清零: %+v", got)
	}
}
