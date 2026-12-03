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

func TestFromEnv(t *testing.T) {
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "465")
	t.Setenv("SMTP_SECURE", "")
	t.Setenv("SMTP_USER", "u@example.com")
	t.Setenv("SMTP_PASS", "secret")
	t.Setenv("MAIL_FROM", "")
	cfg := FromEnv()
	if cfg.Host != "smtp.example.com" || cfg.Port != 465 || !cfg.Secure || cfg.From != "u@example.com" {
		t.Fatalf("配置解析不正确: %+v", cfg)
	}
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_SECURE", "false")
	if cfg = FromEnv(); cfg.Secure || cfg.Port != 587 {
		t.Fatalf("端口推断不正确: %+v", cfg)
	}
}

func TestSendConsoleDriver(t *testing.T) {
	t.Setenv("SMTP_HOST", "")
	if err := Send(t.Context(), "nobody@example.com", "标题", "<p>正文</p>"); err != nil {
		t.Fatalf("console 模式不应失败: %v", err)
	}
}
