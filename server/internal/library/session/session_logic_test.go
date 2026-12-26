package session

import (
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
)

// newTokenTestRequest 构造带令牌头、查询参数与 Cookie 的请求。
func newTokenTestRequest(t *testing.T, header, query, cookie string) *ghttp.Request {
	t.Helper()
	target := "/api/v1/ping"
	if query != "" {
		target += "?token=" + url.QueryEscape(query)
	}
	httpReq := httptest.NewRequest(http.MethodGet, target, nil)
	if header != "" {
		httpReq.Header.Set("X-Access-Token", header)
	}
	if cookie != "" {
		httpReq.AddCookie(&http.Cookie{Name: CookieName, Value: cookie})
	}
	req := &ghttp.Request{Request: httpReq}
	req.Cookie = ghttp.GetCookie(req)
	return req
}

// 令牌提取应去除首尾空白，并在请求头、查询参数为空时回落到 Cookie。
func TestTokenFromRequestTrimsAndFallsBack(t *testing.T) {
	cases := []struct {
		name   string
		header string
		query  string
		cookie string
		want   string
	}{
		{"请求头去空白", "  from-header  ", "from-query", "from-cookie", "from-header"},
		{"请求头空白时落到查询参数并去空白", "   ", "  from-query  ", "from-cookie", "from-query"},
		{"请求头与查询参数空白时落到 Cookie", "  ", "   ", "from-cookie", "from-cookie"},
		{"全部为空返回空串", "", "", "", ""},
	}
	for _, c := range cases {
		if got := TokenFromRequest(newTokenTestRequest(t, c.header, c.query, c.cookie)); got != c.want {
			t.Fatalf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// 会话令牌应为指定字节数的十六进制串且每次随机不同。
func TestNewSessionTokenFormat(t *testing.T) {
	first, err := newSessionToken(16)
	if err != nil {
		t.Fatalf("newSessionToken: %v", err)
	}
	second, err := newSessionToken(16)
	if err != nil {
		t.Fatalf("newSessionToken: %v", err)
	}
	if len(first) != 32 || first == second {
		t.Fatalf("令牌格式不正确: %q %q", first, second)
	}
	if _, err = hex.DecodeString(first); err != nil {
		t.Fatalf("令牌不是十六进制: %v", err)
	}
	empty, err := newSessionToken(0)
	if err != nil || empty != "" {
		t.Fatalf("0 字节令牌应为空串: %q %v", empty, err)
	}
}
