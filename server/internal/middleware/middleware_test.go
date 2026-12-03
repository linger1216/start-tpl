package middleware

import "testing"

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
		{"http://app.example.com", "app.example.com", true},
		{"https://a.b.example.com", "x.test", false},
		{"http://localhost:3000", "localhost:8090", true},
		{"not-a-url", "localhost", false},
	}
	for _, c := range cases {
		if got := allowedOrigin(c.origin, c.host, patterns); got != c.want {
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
