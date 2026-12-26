package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"stacktpl/server/internal/consts"
)

type ResponseEchoReq struct {
	g.Meta `path:"/mw/ok" method:"get"`
	Name   string `json:"name" v:"required"`
}

type ResponseEchoRes struct {
	Value string `json:"value"`
}

type ResponseBizReq struct {
	g.Meta `path:"/mw/biz" method:"get"`
}

type ResponseBizRes struct {
	Ok bool `json:"ok"`
}

type ResponseInternalReq struct {
	g.Meta `path:"/mw/internal" method:"get"`
}

type ResponseInternalRes struct {
	Ok bool `json:"ok"`
}

// ResponseTestController 提供成功、业务错误与内部错误三类测试响应。
type ResponseTestController struct{}

func (c *ResponseTestController) Ok(ctx context.Context, req *ResponseEchoReq) (*ResponseEchoRes, error) {
	return &ResponseEchoRes{Value: "ok:" + req.Name}, nil
}

func (c *ResponseTestController) Biz(ctx context.Context, req *ResponseBizReq) (*ResponseBizRes, error) {
	return nil, gerror.NewCode(consts.CodeBadRequest, "业务参数错误")
}

func (c *ResponseTestController) Internal(ctx context.Context, req *ResponseInternalReq) (*ResponseInternalRes, error) {
	return nil, errors.New("SELECT secret FROM private_table")
}

// newResponseTestServer 启动挂载 Response 中间件的本地测试服务。
func newResponseTestServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("response-test-%d", port))
	s.SetAddr("127.0.0.1")
	s.SetPort(port)
	s.SetDumpRouterMap(false)
	s.Group("/api", func(group *ghttp.RouterGroup) {
		group.Middleware(Response)
		group.Bind(&ResponseTestController{})
		group.GET("/mw/stream", func(r *ghttp.Request) {
			r.Response.Header().Set("Content-Type", "text/event-stream")
			r.Response.Write("data: hi\n\n")
		})
		group.GET("/mw/raw", func(r *ghttp.Request) {
			r.Response.WriteJson(map[string]any{"raw": true})
		})
		group.GET("/mw/canceled", func(r *ghttp.Request) {
			r.SetError(context.Canceled)
		})
	})
	if err = s.Start(); err != nil {
		t.Fatalf("启动测试服务: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })
	return fmt.Sprintf("http://127.0.0.1:%d/api", port)
}

// getResponseTest 请求测试服务并读出原始响应体。
func getResponseTest(t *testing.T, url string) (*http.Response, string) {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatalf("请求 %s: %v", url, err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("读取响应: %v", err)
	}
	return response, string(body)
}

// Response 中间件应把控制器返回值包成统一信封并附带安全响应头。
func TestResponseWrapsHandlerDataAndSecurityHeaders(t *testing.T) {
	base := newResponseTestServer(t)
	response, body := getResponseTest(t, base+"/mw/ok?name=abc")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("成功响应应 200，实际 %d，响应=%s", response.StatusCode, body)
	}
	wantHeaders := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "SAMEORIGIN",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
	for name, want := range wantHeaders {
		if got := response.Header.Get(name); got != want {
			t.Fatalf("响应头 %s=%q，期望 %q", name, got, want)
		}
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("解析响应体: %v", err)
	}
	data, _ := payload["data"].(map[string]any)
	if payload["code"] != float64(0) || payload["message"] != "OK" || data["value"] != "ok:abc" {
		t.Fatalf("统一响应信封不正确: %v", payload)
	}
	if h := response.Header.Get("X-Trace-Id"); h != "" && strings.Contains(body, h) {
		t.Fatalf("追踪号不应重复写入响应体: %s %s", h, body)
	}
}

// 参数校验失败应由 Response 统一转为 40000 业务码与 HTTP 400。
func TestResponseMapsValidationErrorToBadRequest(t *testing.T) {
	base := newResponseTestServer(t)
	response, body := getResponseTest(t, base+"/mw/ok")
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("校验失败应 400，实际 %d，响应=%s", response.StatusCode, body)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("解析响应体: %v", err)
	}
	if payload["code"] != float64(consts.CodeBadRequest.Code()) || payload["data"] != nil {
		t.Fatalf("校验错误响应不正确: %v", payload)
	}
}

// 业务错误应保留原始错误码与可读文案。
func TestResponseKeepsBusinessError(t *testing.T) {
	base := newResponseTestServer(t)
	response, body := getResponseTest(t, base+"/mw/biz")
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("业务错误应 400，实际 %d，响应=%s", response.StatusCode, body)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("解析响应体: %v", err)
	}
	if payload["code"] != float64(consts.CodeBadRequest.Code()) || payload["message"] != "业务参数错误" {
		t.Fatalf("业务错误响应不正确: %v", payload)
	}
}

// 内部错误应脱敏为 50000/500，不泄露 SQL 等基础设施细节。
func TestResponseHidesInternalError(t *testing.T) {
	base := newResponseTestServer(t)
	response, body := getResponseTest(t, base+"/mw/internal")
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("内部错误应 500，实际 %d，响应=%s", response.StatusCode, body)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("解析响应体: %v", err)
	}
	if payload["code"] != float64(50000) || payload["message"] != "服务器内部错误" {
		t.Fatalf("内部错误响应不正确: %v", payload)
	}
	if strings.Contains(body, "private_table") {
		t.Fatalf("内部错误不应泄露 SQL 细节: %s", body)
	}
}

// 已自行缓冲输出或 SSE 流式响应不应再被包一层 JSON 信封。
func TestResponseSkipsBufferedAndStreamResponses(t *testing.T) {
	base := newResponseTestServer(t)
	_, rawBody := getResponseTest(t, base+"/mw/raw")
	var raw map[string]any
	if err := json.Unmarshal([]byte(rawBody), &raw); err != nil {
		t.Fatalf("缓冲响应解析失败: %v，原文=%s", err, rawBody)
	}
	if raw["raw"] != true || raw["code"] != nil {
		t.Fatalf("缓冲响应不应被包装: %s", rawBody)
	}
	response, streamBody := getResponseTest(t, base+"/mw/stream")
	if !strings.HasPrefix(response.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("SSE Content-Type 不正确: %q", response.Header.Get("Content-Type"))
	}
	if streamBody != "data: hi\n\n" {
		t.Fatalf("SSE 数据不应被改写，得到 %q", streamBody)
	}
}

// 客户端取消请求时 Response 应吞掉取消错误，不写 500 错误响应。
func TestResponseSuppressesCanceledError(t *testing.T) {
	base := newResponseTestServer(t)
	response, body := getResponseTest(t, base+"/mw/canceled")
	if response.StatusCode >= 500 || strings.Contains(body, "50000") || strings.Contains(body, "服务器内部错误") {
		t.Fatalf("取消请求不应产生 500: %d %s", response.StatusCode, body)
	}
}
