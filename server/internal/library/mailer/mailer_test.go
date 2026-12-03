package mailer

import (
	"context"
	"testing"
)

func TestSendNoticeConsoleDriver(t *testing.T) {
	t.Setenv("SMTP_HOST", "")
	if err := SendNotice(context.Background(), "nobody@example.com", "安全通知", "密码已修改"); err != nil {
		t.Fatalf("console 模式不应失败: %v", err)
	}
}
