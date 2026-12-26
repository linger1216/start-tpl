package mailer

import "testing"

// clearMailerEnv 清空邮件相关环境变量，保证各用例互不影响。
func clearMailerEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{"SMTP_HOST", "SMTP_PORT", "SMTP_SECURE", "SMTP_USER", "SMTP_PASS", "MAIL_FROM"} {
		t.Setenv(name, "")
	}
}

// 未配置任何 SMTP 环境变量时应回落默认端口 587 且不启用 TLS、发件人为空。
func TestFromEnvDefaults(t *testing.T) {
	clearMailerEnv(t)
	cfg := FromEnv()
	if cfg.Host != "" || cfg.Port != 587 || cfg.Secure || cfg.User != "" || cfg.Pass != "" || cfg.From != "" {
		t.Fatalf("默认配置不正确: %+v", cfg)
	}
}

// SMTP_SECURE 显式值优先于端口推断，非法值按端口 465 推断隐式 TLS。
func TestFromEnvSecureFlagValues(t *testing.T) {
	cases := []struct {
		port       string
		secureFlag string
		wantPort   int
		wantSecure bool
	}{
		{"465", "", 465, true},
		{"465", "false", 465, false},
		{"465", "0", 465, false},
		{"465", "no", 465, false},
		{"465", "maybe", 465, true},
		{"587", "", 587, false},
		{"587", "true", 587, true},
		{"587", "1", 587, true},
		{"587", " YES ", 587, true},
		{"2525", "off", 2525, false},
	}
	for _, c := range cases {
		clearMailerEnv(t)
		t.Setenv("SMTP_HOST", "smtp.example.com")
		t.Setenv("SMTP_PORT", c.port)
		t.Setenv("SMTP_SECURE", c.secureFlag)
		cfg := FromEnv()
		if cfg.Port != c.wantPort || cfg.Secure != c.wantSecure {
			t.Fatalf("端口=%s secure=%q 解析错误: port=%d secure=%v", c.port, c.secureFlag, cfg.Port, cfg.Secure)
		}
	}
}

// 非法的 SMTP_PORT（空、非数字、越界）应回落默认 587，合法端口原样保留。
func TestFromEnvPortParsingFallback(t *testing.T) {
	for _, raw := range []string{"", "abc", "0", "-1", "65536", "70000"} {
		clearMailerEnv(t)
		t.Setenv("SMTP_PORT", raw)
		if cfg := FromEnv(); cfg.Port != 587 || cfg.Secure {
			t.Fatalf("非法端口 %q 应回落 587 且非 TLS: %+v", raw, cfg)
		}
	}
	valid := map[string]int{"2525": 2525, "65535": 65535, " 465 ": 465}
	for raw, wantPort := range valid {
		clearMailerEnv(t)
		t.Setenv("SMTP_PORT", raw)
		cfg := FromEnv()
		if cfg.Port != wantPort {
			t.Fatalf("合法端口 %q 应解析为 %d，得到 %d", raw, wantPort, cfg.Port)
		}
		if wantPort == 465 && !cfg.Secure {
			t.Fatalf("端口 465 应默认启用隐式 TLS: %+v", cfg)
		}
	}
}

// MAIL_FROM 为空时回落到 SMTP_USER，环境变量首尾空白应被去除。
func TestFromEnvFromFallbackAndTrim(t *testing.T) {
	clearMailerEnv(t)
	t.Setenv("SMTP_USER", "  sender@example.com  ")
	if cfg := FromEnv(); cfg.From != "sender@example.com" || cfg.User != "sender@example.com" {
		t.Fatalf("MAIL_FROM 应回落到 SMTP_USER: %+v", cfg)
	}
	clearMailerEnv(t)
	t.Setenv("SMTP_USER", "  sender@example.com  ")
	t.Setenv("MAIL_FROM", "  noreply@example.com  ")
	if cfg := FromEnv(); cfg.From != "noreply@example.com" {
		t.Fatalf("MAIL_FROM 应优先并去除空白: %+v", cfg)
	}
	clearMailerEnv(t)
	t.Setenv("SMTP_PASS", " pass with spaces ")
	if cfg := FromEnv(); cfg.Pass != " pass with spaces " {
		t.Fatalf("SMTP_PASS 不应被裁剪: %q", cfg.Pass)
	}
}
