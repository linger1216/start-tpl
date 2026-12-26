package middleware

import (
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"stacktpl/server/internal/consts"
	"strings"
	"testing"
)

func TestAllowedOrigin(t *testing.T) {
	patterns := map[string]struct{}{
		"https://*.example.com": {},
	}
	cases := []struct {
		origin string
		host   string
		want   bool
	}{
		{"https://app.example.com", "app.example.com", true},
		{"https://sub.app.example.com", "sub.app.example.com", true},
		{"https://evil.com", "app.example.com", false},
		{"http://app.example.com", "app.example.com", false},
		{"https://a.b.example.com", "x.test", false},
		{"http://localhost:3000", "localhost:8090", false},
		{"http://localhost:3000", "app.example.com", false},
		{"https://app.example.com:8443", "app.example.com", false},
		{"https://a.example.com:8443", "x.test", false},
		{"not-a-url", "localhost", false},
	}
	for _, c := range cases {
		if got := allowedOrigin(c.origin, "https://"+c.host, patterns); got != c.want {
			t.Fatalf("allowedOrigin(%q,%q)=%v, want %v", c.origin, c.host, got, c.want)
		}
	}
}

func TestMatchHost(t *testing.T) {
	if !matchHost("*.example.com", "a.example.com") || matchHost("*.example.com", "a.b.example.com") {
		t.Fatal("单段通配匹配不正确")
	}
	if !matchHost("example.com", "example.com") || matchHost("*.example.com", "example.com") {
		t.Fatal("精确匹配不正确")
	}
}

func TestHTTPStatusOf(t *testing.T) {
	if httpStatusOf(40000) != 400 || httpStatusOf(40300) != 403 || httpStatusOf(50000) != 500 {
		t.Fatal("业务码 → HTTP 状态映射不正确")
	}
	if httpStatusOf(0) != 500 || httpStatusOf(99900) != 500 {
		t.Fatal("未知码应回落 500")
	}
}

func TestPublicErrorHidesInternalDetails(t *testing.T) {
	code, message := publicError(errors.New("SELECT secret FROM private_table"))
	if code != 50000 || strings.Contains(message, "private_table") {
		t.Fatalf("内部错误不应暴露: %d %q", code, message)
	}
	code, message = publicError(gerror.NewCode(consts.CodeBadRequest, "参数无效"))
	if code != 40000 || message != "参数无效" {
		t.Fatalf("业务错误应保留: %d %q", code, message)
	}
}

func TestSecurityHeaders(t *testing.T) {
	headers := securityHeaders()
	wants := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "SAMEORIGIN",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
	for name, want := range wants {
		if got := headers[name]; got != want {
			t.Fatalf("%s = %q, want %q", name, got, want)
		}
	}
}
