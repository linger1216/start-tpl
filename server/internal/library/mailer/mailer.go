// Package mailer 发送事务邮件(SMTP);未配置 SMTP 时只把内容打到日志。
package mailer

import (
	"context"
	"fmt"
	"html"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/wneessen/go-mail"
)

type Config struct {
	Host   string
	Port   int
	Secure bool
	User   string
	Pass   string
	From   string
}

// FromEnv 读取 SMTP_* 环境变量;SMTP_SECURE 为空时按端口推断(465 隐式 TLS)。
func FromEnv() Config {
	cfg := Config{
		Host: strings.TrimSpace(os.Getenv("SMTP_HOST")),
		User: strings.TrimSpace(os.Getenv("SMTP_USER")),
		Pass: os.Getenv("SMTP_PASS"),
		From: strings.TrimSpace(os.Getenv("MAIL_FROM")),
	}
	port := 587
	if raw := strings.TrimSpace(os.Getenv("SMTP_PORT")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 65535 {
			port = n
		}
	}
	cfg.Port = port
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SMTP_SECURE"))) {
	case "1", "true", "yes":
		cfg.Secure = true
	case "0", "false", "no":
		cfg.Secure = false
	default:
		cfg.Secure = port == 465
	}
	if cfg.From == "" {
		cfg.From = cfg.User
	}
	return cfg
}

// SendNotice 发送纯文本安全通知(标题 + 一段正文)。
func SendNotice(ctx context.Context, to, title, body string) error {
	bodyHTML := fmt.Sprintf(`<div style="max-width:520px;margin:0 auto;padding:24px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;color:#1f2937"><h2 style="margin:0 0 12px;font-size:18px">%s</h2><p style="margin:0;line-height:1.7">%s</p></div>`,
		html.EscapeString(title), html.EscapeString(body))
	return Send(ctx, to, title, bodyHTML)
}

// Send 发送 HTML 邮件;SMTP_HOST 未配置时视为开发模式,只记日志。
func Send(ctx context.Context, to, subject, html string) error {
	cfg := FromEnv()
	if cfg.Host == "" {
		g.Log().Infof(ctx, "[mailer] 未配置 SMTP,邮件未发送: to=%s subject=%s\n%s", to, subject, html)
		return nil
	}
	message := mail.NewMsg()
	if err := message.From(cfg.From); err != nil {
		return err
	}
	if err := message.To(to); err != nil {
		return err
	}
	message.Subject(subject)
	message.SetBodyString(mail.TypeTextHTML, html)

	options := []mail.Option{mail.WithPort(cfg.Port), mail.WithTimeout(15 * time.Second)}
	if cfg.Secure {
		options = append(options, mail.WithSSL())
	}
	if cfg.User != "" {
		options = append(options,
			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(cfg.User),
			mail.WithPassword(cfg.Pass),
		)
	}
	client, err := mail.NewClient(cfg.Host, options...)
	if err != nil {
		return err
	}
	return client.DialAndSendWithContext(ctx, message)
}
