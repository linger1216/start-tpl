package auth

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/middleware"
)

// newAuthControllerTestServer 启动绑定认证控制器与统一响应中间件的本地服务。
func newAuthControllerTestServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("auth-controller-test-%d", port))
	s.SetAddr("127.0.0.1")
	s.SetPort(port)
	s.SetDumpRouterMap(false)
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response)
		group.Bind(New())
	})
	if err = s.Start(); err != nil {
		t.Fatalf("启动测试服务: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })
	return fmt.Sprintf("http://127.0.0.1:%d/api/v1", port)
}

// callAuthEndpoint 向认证测试服务发送 JSON 请求并解析统一响应体。
func callAuthEndpoint(t *testing.T, base, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("编码请求体: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, base+path, reader)
	if err != nil {
		t.Fatalf("构造请求: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("请求 %s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	var payload map[string]any
	_ = json.NewDecoder(response.Body).Decode(&payload)
	return response.StatusCode, payload
}

// 未知验证码标识应直接判定校验失败并返回 400 业务错误。
func TestVerifyCaptchaRejectsUnknownChallenge(t *testing.T) {
	proof, err := (&Controller{}).VerifyCaptcha(context.Background(), &v1.VerifyCaptchaReq{CaptchaId: "unknown-id"})
	if proof != nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "验证失败,请重试" {
		t.Fatalf("未知验证码应 400: %+v %v", proof, err)
	}
}

// 安全 Cookie 判定应同时识别直连 TLS 与代理传来的 X-Forwarded-Proto。
func TestIsSecureDetectsTLSAndForwardedProto(t *testing.T) {
	cases := []struct {
		name       string
		tls        bool
		forwarded  string
		wantSecure bool
	}{
		{"纯 HTTP", false, "", false},
		{"直连 TLS", true, "", true},
		{"代理 https", false, "https", true},
		{"代理 HTTPS 大小写不敏感", false, "HTTPS", true},
		{"代理 http", false, "http", false},
		{"TLS 且代理 http", true, "http", true},
	}
	for _, c := range cases {
		httpReq := httptest.NewRequest(http.MethodGet, "/", nil)
		if c.tls {
			httpReq.TLS = &tls.ConnectionState{}
		}
		if c.forwarded != "" {
			httpReq.Header.Set("X-Forwarded-Proto", c.forwarded)
		}
		if got := isSecure(&ghttp.Request{Request: httpReq}); got != c.wantSecure {
			t.Fatalf("%s: isSecure=%v, want %v", c.name, got, c.wantSecure)
		}
	}
}

// 过期时间换算应向下取整剩余秒数，已过期或等于当前时刻返回 0。
func TestTimeUntilHandlesExpiredAndFuture(t *testing.T) {
	future := timeUntil(gtime.New(time.Now().Add(60 * time.Second)))
	if future < 58 || future > 60 {
		t.Fatalf("未来 60 秒应换算为 58-60，得到 %d", future)
	}
	if got := timeUntil(gtime.New(time.Now().Add(-time.Second))); got != 0 {
		t.Fatalf("已过期应返回 0，得到 %d", got)
	}
	if got := timeUntil(gtime.New(time.Now())); got != 0 {
		t.Fatalf("当前时刻应返回 0，得到 %d", got)
	}
}

// newCookieTestServer 启动暴露 Cookie 辅助方法的本地服务，返回基址。
func newCookieTestServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("auth-cookie-test-%d", port))
	s.SetAddr("127.0.0.1")
	s.SetPort(port)
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.GET("/set", func(r *ghttp.Request) {
			setSessionCookie(r, "tok-123", gtime.New(time.Now().Add(time.Hour)))
			r.Response.Write("ok")
		})
		group.GET("/clear", func(r *ghttp.Request) {
			clearSessionCookie(r)
			r.Response.Write("ok")
		})
		group.GET("/legacy", func(r *ghttp.Request) {
			clearLegacyCookies(r)
			r.Response.Write("ok")
		})
	})
	if err = s.Start(); err != nil {
		t.Fatalf("启动测试服务: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

// fetchCookieResponse 请求 Cookie 测试服务并返回响应。
func fetchCookieResponse(t *testing.T, url string, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("构造请求: %v", err)
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("请求 %s: %v", url, err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response
}

// findResponseCookie 按名称从响应的 Set-Cookie 中查找 Cookie。
func findResponseCookie(t *testing.T, response *http.Response, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

// 会话 Cookie 应带 HttpOnly、SameSite=Lax、Path=/ 与正数 Max-Age，HTTPS 代理下补 Secure。
func TestSetSessionCookieAttributes(t *testing.T) {
	base := newCookieTestServer(t)
	response := fetchCookieResponse(t, base+"/set", nil)
	cookie := findResponseCookie(t, response, session.CookieName)
	if cookie == nil {
		t.Fatal("未下发会话 Cookie")
	}
	if cookie.Value != "tok-123" || cookie.Path != "/" || !cookie.HttpOnly ||
		cookie.SameSite != http.SameSiteLaxMode || cookie.Secure || cookie.MaxAge <= 0 || cookie.MaxAge > 3600 {
		t.Fatalf("会话 Cookie 属性不正确: %+v", cookie)
	}
	secureResponse := fetchCookieResponse(t, base+"/set", map[string]string{"X-Forwarded-Proto": "https"})
	secureCookie := findResponseCookie(t, secureResponse, session.CookieName)
	if secureCookie == nil || !secureCookie.Secure {
		t.Fatalf("HTTPS 下会话 Cookie 应带 Secure: %+v", secureCookie)
	}
}

// 清理会话 Cookie 与旧系统遗留 Cookie 应置空值并立即过期。
func TestClearSessionAndLegacyCookies(t *testing.T) {
	base := newCookieTestServer(t)
	clearResponse := fetchCookieResponse(t, base+"/clear", nil)
	cleared := findResponseCookie(t, clearResponse, session.CookieName)
	if cleared == nil || cleared.Value != "" || cleared.MaxAge >= 0 || !cleared.HttpOnly {
		t.Fatalf("清理会话 Cookie 属性不正确: %+v", cleared)
	}
	legacyResponse := fetchCookieResponse(t, base+"/legacy", map[string]string{"X-Forwarded-Proto": "https"})
	legacyNames := []string{
		"better-auth.session_token",
		"__Secure-better-auth.session_token",
		"better-auth.session_data",
		"impersonator_id",
		"sid",
	}
	for _, name := range legacyNames {
		cookie := findResponseCookie(t, legacyResponse, name)
		if cookie == nil || cookie.Value != "" || cookie.MaxAge >= 0 || !cookie.HttpOnly || !cookie.Secure {
			t.Fatalf("旧 Cookie %s 未正确清理: %+v", name, cookie)
		}
	}
}

// 未携带会话令牌访问需登录的认证接口时应统一返回 401。
func TestAuthEndpointsRejectAnonymous(t *testing.T) {
	base := newAuthControllerTestServer(t)
	cases := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/auth/session", nil},
		{http.MethodGet, "/auth/access?path=/", nil},
		{http.MethodGet, "/auth/profile", nil},
		{http.MethodPut, "/auth/profile", map[string]any{"name": "新名字"}},
		{http.MethodPut, "/auth/profile/avatar", map[string]any{"image": "https://example.com/a.png"}},
		{http.MethodGet, "/auth/sessions", nil},
		{http.MethodDelete, "/auth/sessions/sess-1", nil},
		{http.MethodDelete, "/auth/sessions/others", nil},
		{http.MethodPost, "/auth/email/verification", nil},
		{http.MethodPost, "/auth/email/change", map[string]any{"email": "new@example.com", "password": "Passw0rd!123"}},
	}
	for _, c := range cases {
		status, payload := callAuthEndpoint(t, base, c.method, c.path, c.body)
		if status != http.StatusUnauthorized || payload["code"] != float64(consts.CodeUnauthorized.Code()) || payload["message"] != "请先登录" {
			t.Fatalf("%s %s 应 401: %d %v", c.method, c.path, status, payload)
		}
	}
}

// 认证接口的请求校验标签应统一转为 40000/400，且不进入控制器业务逻辑。
func TestAuthEndpointsValidateRequestInputs(t *testing.T) {
	base := newAuthControllerTestServer(t)
	tooLongID := strings.Repeat("s", 37)
	cases := []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/auth/captcha/verify", map[string]any{}},
		{http.MethodPost, "/auth/login", map[string]any{"password": "x"}},
		{http.MethodPost, "/auth/login", map[string]any{"email": "bad-email", "password": "x"}},
		{http.MethodPut, "/auth/profile", map[string]any{"name": strings.Repeat("a", 129)}},
		{http.MethodPut, "/auth/profile/avatar", map[string]any{"image": strings.Repeat("a", 513)}},
		{http.MethodPost, "/auth/email/change", map[string]any{"email": "bad-email", "password": "x"}},
		{http.MethodPost, "/auth/password/reset", map[string]any{"token": "t", "newPassword": "1234567"}},
		{http.MethodPost, "/auth/password/reset", map[string]any{"newPassword": "12345678"}},
		{http.MethodPost, "/auth/password", map[string]any{"oldPassword": "x", "newPassword": "short"}},
		{http.MethodGet, "/auth/access", nil},
		{http.MethodDelete, "/auth/sessions/" + tooLongID, nil},
	}
	for _, c := range cases {
		status, payload := callAuthEndpoint(t, base, c.method, c.path, c.body)
		if status != http.StatusBadRequest || payload["code"] != float64(consts.CodeBadRequest.Code()) || payload["data"] != nil {
			t.Fatalf("%s %s 应为 40000/400: %d %v", c.method, c.path, status, payload)
		}
	}
}
