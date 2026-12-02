// Package middleware 放 HTTP 横切逻辑:统一响应、来源校验、认证等。
package middleware

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
)

// Response 把控制器返回值与错误统一包成 {code,message,data,traceId},
// 并按错误码映射 HTTP 状态。
func Response(r *ghttp.Request) {
	r.Middleware.Next()
	if r.Response.BufferLength() > 0 {
		return
	}
	traceID := gctx.CtxId(r.Context())
	if err := r.GetError(); err != nil {
		code := gerror.Code(err)
		r.Response.WriteHeader(statusOf(code.Code()))
		r.Response.WriteJson(g.Map{
			"code":    code.Code(),
			"message": err.Error(),
			"data":    nil,
			"traceId": traceID,
		})
		return
	}
	r.Response.WriteJson(g.Map{
		"code":    0,
		"message": "OK",
		"data":    r.GetHandlerResponse(),
		"traceId": traceID,
	})
}

// statusOf 把业务码(40000/40100/…)映射为 HTTP 状态;未知码按 500。
func statusOf(code int) int {
	status := code / 100
	if status < 400 || status > 599 {
		return 500
	}
	return status
}
