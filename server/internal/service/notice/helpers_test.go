package notice

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// 通知跳转路径只允许站内安全路径并拒绝脚本与协议注入
func TestSafeNoticePathRules(t *testing.T) {
	legal := map[string]string{
		"":                "",
		"/notices":        "/notices",
		" /tasks/1 ":      "/tasks/1",
		"/a-b_c.d/[1]":    "/a-b_c.d/[1]",
		"/settings/users": "/settings/users",
	}
	for input, want := range legal {
		if got := safePath(input); got != want {
			t.Fatalf("safePath(%q)=%q want=%q", input, got, want)
		}
	}
	illegal := []string{
		"//evil.com/x",
		"javascript:alert(1)",
		"http://evil.com",
		"/path with space",
		"/" + strings.Repeat("a", 255),
	}
	for _, input := range illegal {
		if got := safePath(input); got != "" {
			t.Fatalf("非法路径 %q 应清空,得到 %q", input, got)
		}
	}
}

// 按字符截断文本时保留完整中文且不超上限
func TestTruncateRunesByLength(t *testing.T) {
	if got := truncateRunes("中文文本", 10); got != "中文文本" {
		t.Fatalf("未超长不应改变: %q", got)
	}
	if got := truncateRunes("中文文本", 2); got != "中文" {
		t.Fatalf("应按字符截断: %q", got)
	}
	if got := truncateRunes("abc", 0); got != "" {
		t.Fatalf("上限 0 应返回空: %q", got)
	}
}

// 收件人归一化会去空格、按用户加渠道去重并校验必填渠道
func TestNormalizeRecipientsDedupeAndValidate(t *testing.T) {
	recipients, userIDs, err := normalizeRecipients([]Recipient{
		{UserID: " u1 ", Channel: " in_app "},
		{UserID: "u1", Channel: "in_app"},
		{UserID: "u1", Channel: "email", Target: " a@example.com "},
		{UserID: "u2", Channel: "sms", Target: "13800000000"},
	})
	if err != nil {
		t.Fatalf("合法收件人不应失败: %v", err)
	}
	if len(recipients) != 3 {
		t.Fatalf("应按用户+渠道去重: %+v", recipients)
	}
	if recipients[0].UserID != "u1" || recipients[0].Channel != "in_app" || recipients[2].Target != "13800000000" {
		t.Fatalf("收件人字段未 trim: %+v", recipients)
	}
	if len(userIDs) != 2 || userIDs[0] != "u1" || userIDs[1] != "u2" {
		t.Fatalf("用户去重列表不正确: %v", userIDs)
	}
	if _, _, err := normalizeRecipients([]Recipient{{UserID: " ", Channel: "in_app"}}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空用户应 400,得到 %v", err)
	}
	if _, _, err := normalizeRecipients([]Recipient{{UserID: "u1", Channel: "wechat"}}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("不支持渠道应 400,得到 %v", err)
	}
}

// 渠道分片与名称映射按固定大小切分并识别邮件短信
func TestChunksOfAndChannelLabel(t *testing.T) {
	values := []string{"a", "b", "c", "d", "e"}
	chunks := chunksOf(values, 2)
	if len(chunks) != 3 || len(chunks[0]) != 2 || len(chunks[2]) != 1 || chunks[2][0] != "e" {
		t.Fatalf("分片结果不正确: %v", chunks)
	}
	if chunks := chunksOf(nil, 0); len(chunks) != 0 {
		t.Fatalf("空列表应无分片: %v", chunks)
	}
	if channelLabel(channelEmail) != "邮箱" || channelLabel(channelSMS) != "联系电话" {
		t.Fatalf("渠道名称不正确: %s / %s", channelLabel(channelEmail), channelLabel(channelSMS))
	}
	if got := dedupe([]string{" a ", "", "a", "b"}); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("去重不正确: %v", got)
	}
}
