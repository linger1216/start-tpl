package task

import (
	"context"
	"testing"
)

// TestAttachmentRefAllowedRejectsUnknownAndCrossTask 验证附件引用放行规则拒绝未知来源与跨任务引用。
func TestAttachmentRefAllowedRejectsUnknownAndCrossTask(t *testing.T) {
	ctx := context.Background()
	family := map[string]bool{"task-1": true}
	direct := map[string]bool{}
	if allowed, err := attachmentRefAllowed(ctx, attachmentRef{
		TaskId: "task-1", SourceType: "task",
	}, "task-1", family, direct); err != nil || !allowed {
		t.Fatalf("任务族内 task 引用应放行: %v %v", allowed, err)
	}
	cases := []struct {
		name string
		ref  attachmentRef
		want bool
	}{
		{"任务族外 task", attachmentRef{TaskId: "other", SourceType: "task"}, false},
		{"其他任务评论", attachmentRef{TaskId: "other", SourceType: "comment", SourceId: "c1"}, false},
		{"其他任务草稿", attachmentRef{TaskId: "other", SourceType: "report_draft"}, false},
		{"非直属子任务已提交填报", attachmentRef{TaskId: "other", SourceType: "report_synced"}, false},
		{"未知来源 report_template", attachmentRef{TaskId: "task-1", SourceType: "report_template"}, false},
		{"空来源", attachmentRef{TaskId: "task-1", SourceType: ""}, false},
	}
	for _, item := range cases {
		allowed, err := attachmentRefAllowed(ctx, item.ref, "task-1", family, direct)
		if err != nil || allowed != item.want {
			t.Fatalf("%s: allowed=%v err=%v, want %v", item.name, allowed, err, item.want)
		}
	}
}
