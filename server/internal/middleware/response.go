// Package middleware 放 HTTP 横切逻辑:统一响应、来源校验、认证等。
package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/consts"
)

// Response 把控制器返回值与错误统一包成 {code,message,data},
// 并按错误码映射 HTTP 状态。追踪号只放响应头 X-Trace-Id,不重复进 body。
func Response(r *ghttp.Request) {
	for name, value := range securityHeaders() {
		r.Response.Header().Set(name, value)
	}
	r.Middleware.Next()

	// 先写头:错误分支(包括 Origin 中间件直接返回的 403)也要带上。
	if traceID := gctx.CtxId(r.Context()); traceID != "" {
		r.Response.Header().Set("X-Trace-Id", traceID)
	}
	// SSE 流已自行写明 Content-Type 与数据帧,不能再包一层 JSON envelope。
	if strings.HasPrefix(r.Response.Header().Get("Content-Type"), "text/event-stream") {
		return
	}
	if r.Response.BufferLength() > 0 {
		return
	}
	if err := r.GetError(); err != nil {
		// 浏览器取消请求(切页 / 重新取数)会让正在执行的 SQL 以 context canceled 结束。
		// 客户端已经走了,再记 500、再写响应都没有意义。
		if errors.Is(r.Context().Err(), context.Canceled) || errors.Is(err, context.Canceled) {
			// 清掉错误,否则请求日志仍会把这次取消打印成 Database Operation Error。
			r.SetError(nil)
			return
		}
		// GoFrame 参数校验失败统一按业务 400 返回。
		if code := gerror.Code(err).Code(); code == gcode.CodeValidationFailed.Code() || code == gcode.CodeInvalidParameter.Code() {
			err = gerror.NewCode(consts.CodeBadRequest, err.Error())
		}
		code, message := publicError(err)
		if httpStatusOf(code) >= 500 {
			g.Log().Errorf(r.Context(), "请求处理失败: %+v", err)
		}
		r.Response.WriteHeader(httpStatusOf(code))
		r.Response.WriteJson(g.Map{
			"code":    code,
			"message": message,
			"data":    nil,
		})
		return
	}
	r.Response.WriteJson(g.Map{
		"code":    0,
		"message": "OK",
		"data":    r.GetHandlerResponse(),
	})
}

// securityHeaders 是全站响应统一附带的基础安全头（OWASP 安全响应头基线）。
func securityHeaders() map[string]string {
	return map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "SAMEORIGIN",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
}

// statusOf 把业务码(40000/40100/…)映射为 HTTP 状态;未知码按 500。
func httpStatusOf(code int) int {
	status := code / 100
	if status < 400 || status > 599 {
		return 500
	}
	return status
}

// publicError 避免将基础设施错误详情泄露给客户端。
func publicError(err error) (int, string) {
	code := gerror.Code(err).Code()
	if httpStatusOf(code) >= 500 {
		if httpStatusOf(code) == 500 {
			code = 50000
		}
		return code, "服务器内部错误"
	}
	return code, err.Error()
}
