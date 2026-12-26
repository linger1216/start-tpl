package middleware

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

	"stacktpl/server/internal/consts"
)

// newOriginTestServer 启动仅挂载 Origin 中间件的本地测试服务，返回服务基址。
func newOriginTestServer(t *testing.T, allowed []string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("origin-test-%d", port))
	s.SetAddr("127.0.0.1")
	s.SetPort(port)
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(Origin(allowed))
		group.ALL("/any", func(r *ghttp.Request) {
			r.Response.Write("ok")
		})
	})
	if err = s.Start(); err != nil {
		t.Fatalf("启动测试服务: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

// sendOriginRequest 发送一次不带重定向的本地请求，返回响应。
func sendOriginRequest(t *testing.T, method, url string, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatalf("构造请求: %v", err)
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Do(req)
	if err != nil {
		t.Fatalf("请求 %s %s: %v", method, url, err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response
}

// 安全方法 GET/HEAD/OPTIONS 即使带有跨站 Origin 也应放行。
func TestOriginAllowsSafeMethods(t *testing.T) {
	base := newOriginTestServer(t, nil)
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		response := sendOriginRequest(t, method, base+"/any", map[string]string{"Origin": "https://evil.example.com"})
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s 应放行，实际状态 %d", method, response.StatusCode)
		}
	}
}

// 同源写请求（同源 Origin、同源 Referer、Sec-Fetch-Site: same-origin、无来源）应放行。
func TestOriginAllowsSameOriginWrites(t *testing.T) {
	base := newOriginTestServer(t, nil)
	cases := []struct {
		name    string
		headers map[string]string
	}{
		{"Origin 与请求同源", map[string]string{"Origin": base}},
		{"Sec-Fetch-Site 同源", map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://evil.example.com"}},
		{"Referer 与请求同源", map[string]string{"Referer": base + "/page"}},
		{"无 Origin 与 Referer", map[string]string{}},
	}
	for _, c := range cases {
		response := sendOriginRequest(t, http.MethodPost, base+"/any", c.headers)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s 应放行，实际状态 %d", c.name, response.StatusCode)
		}
	}
}

// 代理终止 HTTPS 时，按 X-Forwarded-Proto 推断同源协议并放行对应 Origin。
func TestOriginAllowsForwardedHTTPSOrigin(t *testing.T) {
	base := newOriginTestServer(t, nil)
	response := sendOriginRequest(t, http.MethodPost, base+"/any", map[string]string{
		"X-Forwarded-Proto": "https",
		"Origin":            replaceHTTPWithHTTPS(base),
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("https 同源代理请求应放行，实际状态 %d", response.StatusCode)
	}
	response = sendOriginRequest(t, http.MethodPost, base+"/any", map[string]string{
		"X-Forwarded-Proto": "https",
		"Origin":            base,
	})
	if response.StatusCode != http.StatusForbidden {
		t.Fatalf("协议不一致应拒绝，实际状态 %d", response.StatusCode)
	}
}

// 跨站来源的写请求应被 Origin 中间件以 403 业务码拒绝。
func TestOriginRejectsCrossOriginWrites(t *testing.T) {
	base := newOriginTestServer(t, nil)
	for _, headers := range []map[string]string{
		{"Origin": "https://evil.example.com"},
		{"Referer": "https://evil.example.com/page"},
		{"Origin": "http://user:pass@" + trimHTTP(base)},
		{"Origin": "not-a-url"},
	} {
		response := sendOriginRequest(t, http.MethodPost, base+"/any", headers)
		if response.StatusCode != http.StatusForbidden {
			t.Fatalf("跨站请求应 403，来源=%v，实际状态 %d", headers, response.StatusCode)
		}
		var payload map[string]any
		if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
			t.Fatalf("解析拒绝响应: %v", err)
		}
		if payload["code"] != float64(consts.CodeForbidden.Code()) || payload["message"] != "请求来源不被允许" || payload["data"] != nil {
			t.Fatalf("拒绝响应体不正确: %v", payload)
		}
	}
}

// 白名单支持单段通配的 HTTPS 来源，且只允许单层子域名与相同端口。
func TestOriginAllowsWhitelistedOrigins(t *testing.T) {
	base := newOriginTestServer(t, []string{"https://*.example.com/"})
	allowed := sendOriginRequest(t, http.MethodPost, base+"/any", map[string]string{"Origin": "https://app.example.com"})
	if allowed.StatusCode != http.StatusOK {
		t.Fatalf("白名单子域名应放行，实际状态 %d", allowed.StatusCode)
	}
	for _, origin := range []string{
		"https://a.b.example.com",
		"http://app.example.com",
		"https://app.example.com:8443",
	} {
		response := sendOriginRequest(t, http.MethodPost, base+"/any", map[string]string{"Origin": origin})
		if response.StatusCode != http.StatusForbidden {
			t.Fatalf("来源 %s 不应命中白名单，实际状态 %d", origin, response.StatusCode)
		}
	}
}

// replaceHTTPWithHTTPS 把本地测试基址的 http 协议换成 https。
func replaceHTTPWithHTTPS(base string) string {
	return "https://" + trimHTTP(base)
}

// trimHTTP 去掉本地测试基址的 http:// 前缀。
func trimHTTP(base string) string {
	return base[len("http://"):]
}
