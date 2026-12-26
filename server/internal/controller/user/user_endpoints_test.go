package user

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/middleware"
)

// newUserControllerTestServer 启动绑定用户控制器与统一响应中间件的本地服务。
func newUserControllerTestServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("user-controller-test-%d", port))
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

// callUserEndpoint 向用户测试服务发送 JSON 请求并解析统一响应体。
func callUserEndpoint(t *testing.T, base, method, path string, body any) (int, map[string]any) {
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

// 未携带令牌访问用户管理与查询接口时应统一返回 401。
func TestUserEndpointsRejectAnonymous(t *testing.T) {
	base := newUserControllerTestServer(t)
	cases := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/users?page=1&pageSize=5", nil},
		{http.MethodGet, "/users/all", nil},
		{http.MethodPost, "/users", map[string]any{"name": "新用户", "email": "new@example.com", "password": "Passw0rd!123"}},
		{http.MethodPost, "/users/import", map[string]any{"rows": []map[string]string{{"name": "甲", "email": "a@example.com", "password": "Passw0rd!123"}}}},
		{http.MethodPatch, "/users/u1", map[string]any{"name": "张三", "email": "a@b.co"}},
		{http.MethodDelete, "/users?ids=u1", nil},
		{http.MethodGet, "/users/u1/roles", nil},
		{http.MethodPut, "/users/u1/password", map[string]any{"password": "Passw0rd!123"}},
		{http.MethodPost, "/users/u1/token", map[string]any{}},
		{http.MethodDelete, "/users/u1/lockout", nil},
		{http.MethodGet, "/users/u1/sessions", nil},
		{http.MethodDelete, "/users/u1/sessions", nil},
		{http.MethodDelete, "/users/u1/sessions/s1", nil},
	}
	for _, c := range cases {
		status, payload := callUserEndpoint(t, base, c.method, c.path, c.body)
		if status != http.StatusUnauthorized || payload["code"] != float64(consts.CodeUnauthorized.Code()) || payload["message"] != "请先登录" {
			t.Fatalf("%s %s 应 401: %d %v", c.method, c.path, status, payload)
		}
	}
}

// 用户接口的请求校验标签应统一转为 40000/400，且不进入控制器业务逻辑。
func TestUserEndpointsValidateRequestInputs(t *testing.T) {
	base := newUserControllerTestServer(t)
	cases := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/users?status=2", nil},
		{http.MethodGet, "/users?pageSize=101", nil},
		{http.MethodGet, "/users?page=-1", nil},
		{http.MethodPost, "/users", map[string]any{"name": "", "email": "bad", "password": "123"}},
		{http.MethodPost, "/users", map[string]any{"name": "甲", "email": "a@b.co", "password": "1234567"}},
		{http.MethodPost, "/users/import", map[string]any{"rows": []map[string]string{}}},
		{http.MethodPatch, "/users/u1", map[string]any{"name": "甲"}},
		{http.MethodDelete, "/users", nil},
		{http.MethodPut, "/users/u1/password", map[string]any{"password": "short"}},
		{http.MethodPost, "/users/u1/token", map[string]any{"days": 0}},
		{http.MethodDelete, "/users/u1/sessions/" + strings.Repeat("s", 37), nil},
	}
	for _, c := range cases {
		status, payload := callUserEndpoint(t, base, c.method, c.path, c.body)
		if status != http.StatusBadRequest || payload["code"] != float64(consts.CodeBadRequest.Code()) || payload["data"] != nil {
			t.Fatalf("%s %s 应为 40000/400: %d %v", c.method, c.path, status, payload)
		}
	}
}
