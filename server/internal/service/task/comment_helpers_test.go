package task

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// TestNormalizeCommentAttachmentsDedupesAndLimits 验证评论附件清洗去空白、去重并限制 ID 长度和数量。
func TestNormalizeCommentAttachmentsDedupesAndLimits(t *testing.T) {
	got, err := normalizeCommentAttachments([]string{" f1 ", "f1", "", "   ", "f2"})
	if err != nil || len(got) != 2 || got[0] != "f1" || got[1] != "f2" {
		t.Fatalf("评论附件清洗不正确: %#v %v", got, err)
	}
	if empty, err := normalizeCommentAttachments(nil); err != nil || len(empty) != 0 {
		t.Fatalf("空附件应返回空列表: %#v %v", empty, err)
	}
	if _, err := normalizeCommentAttachments([]string{strings.Repeat("f", 37)}); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超长附件 ID 应报 400: %v", err)
	}
	many := make([]string, 0, maxCommentAttachments+1)
	for index := 0; index <= maxCommentAttachments; index++ {
		many = append(many, fmt.Sprintf("file-%d", index))
	}
	if _, err := normalizeCommentAttachments(many); err == nil ||
		!strings.Contains(err.Error(), "附件最多 20 个") {
		t.Fatalf("超过 20 个附件应拒绝: %v", err)
	}
}

// TestCommentAttachmentIDsParsesMixedArray 验证评论表附件列对空白、坏 JSON 与混合类型元素的容错解析。
func TestCommentAttachmentIDsParsesMixedArray(t *testing.T) {
	if got := commentAttachmentIDs("  "); got != nil {
		t.Fatalf("空白列应返回 nil: %#v", got)
	}
	if got := commentAttachmentIDs("{bad"); got != nil {
		t.Fatalf("坏 JSON 应返回 nil: %#v", got)
	}
	if got := commentAttachmentIDs(`{"a":1}`); got != nil {
		t.Fatalf("非数组应返回 nil: %#v", got)
	}
	if got := commentAttachmentIDs(`["f1", 2, "f2"]`); len(got) != 2 || got[0] != "f1" || got[1] != "f2" {
		t.Fatalf("混合数组应只提取字符串: %#v", got)
	}
}

// TestLogDetailFieldAndTargetPersonID 验证活动流 detail 字符串读取与目标人员 ID 推导。
func TestLogDetailFieldAndTargetPersonID(t *testing.T) {
	detail := `{"assigneeId":"u1","consultOf":"u2","target":"u3"}`
	if logDetailField(detail, "assigneeId") != "u1" || logDetailField(detail, "missing") != "" {
		t.Fatal("detail 字符串字段读取不正确")
	}
	for _, raw := range []string{"", "  ", "{bad", "[]"} {
		if got := logDetailField(raw, "assigneeId"); got != "" {
			t.Fatalf("异常 detail %q 应返回空串: %q", raw, got)
		}
	}
	if got := logDetailField(`{"assigneeId":1}`, "assigneeId"); got != "" {
		t.Fatalf("非字符串字段应返回空串: %q", got)
	}
	for _, event := range []string{"member.add", "member.remove", "member.transfer"} {
		if got := logTargetPersonID(event, detail, "u9"); got != "u9" {
			t.Fatalf("%s 目标人应为 targetId: %q", event, got)
		}
	}
	if got := logTargetPersonID("action.create", detail, "u9"); got != "u1" {
		t.Fatalf("action.create 目标人应为 assigneeId: %q", got)
	}
	if got := logTargetPersonID("action.reply", detail, "u9"); got != "u2" {
		t.Fatalf("action.reply 目标人应为 consultOf: %q", got)
	}
	if got := logTargetPersonID("task.update", detail, "u9"); got != "" {
		t.Fatalf("其他事件目标人应为空: %q", got)
	}
	if got := logTargetPersonID("action.create", "{bad", "u9"); got != "" {
		t.Fatalf("坏 detail 时目标人应为空: %q", got)
	}
}

// TestLogExcerptTruncatesRunes 验证评论摘要去空白、空内容转 nil 并按 rune 截断到 80 字。
func TestLogExcerptTruncatesRunes(t *testing.T) {
	if got := logExcerpt("  "); got != nil {
		t.Fatalf("空白内容摘要应为 nil: %v", *got)
	}
	short := logExcerpt(" 你好 ")
	if short == nil || *short != "你好" {
		t.Fatalf("短内容摘要应去空白: %v", short)
	}
	long := logExcerpt(strings.Repeat("长", maxLogExcerptRunes+20))
	if long == nil || utf8.RuneCountInString(*long) != maxLogExcerptRunes {
		t.Fatalf("长内容摘要应按 rune 截断到 %d: %d", maxLogExcerptRunes, utf8.RuneCountInString(*long))
	}
}
