// Package web 负责 HTTP 路由注册与统一响应/错误处理。
package web

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func Register(s *ghttp.Server) {
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.GET("/healthz", func(r *ghttp.Request) {
			r.Response.WriteJson(g.Map{"status": "ok"})
		})
		group.GET("/readyz", func(r *ghttp.Request) {
			if err := g.DB().PingMaster(); err != nil {
				r.Response.WriteStatus(503, `{"status":"unavailable"}`)
				return
			}
			r.Response.WriteJson(g.Map{"status": "ok"})
		})
	})
}
