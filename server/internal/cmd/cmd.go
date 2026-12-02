// Package cmd 是进程入口:决定跑 HTTP 服务还是后台 worker。
package cmd

import (
	"context"
	"flag"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"stacktpl/server/internal/config"
	authctl "stacktpl/server/internal/controller/auth"
	"stacktpl/server/internal/controller/department"
	"stacktpl/server/internal/controller/health"
	"stacktpl/server/internal/controller/menu"
	"stacktpl/server/internal/controller/para"
	"stacktpl/server/internal/controller/role"
	"stacktpl/server/internal/controller/sharetoken"
	"stacktpl/server/internal/controller/user"
	"stacktpl/server/internal/middleware"
	"stacktpl/server/internal/worker"
)

// Main 是单一进程入口,由 main.go 调用。
var Main = &mainCmd{}

type mainCmd struct{}

func (c *mainCmd) Run(ctx context.Context) {
	workerMode := flag.Bool("worker", false, "run background worker instead of HTTP server")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		g.Log().Fatal(ctx, err)
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		g.Log().Fatal(ctx, err)
	}

	if *workerMode {
		worker.Run(ctx)
		return
	}

	s := g.Server()
	s.SetAddr(cfg.Addr)
	s.SetPort(cfg.Port)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response, middleware.Origin(cfg.PublicOrigins))
		group.Bind(health.New())
	})
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response, middleware.Origin(cfg.PublicOrigins))
		group.Bind(authctl.New(), menu.New(), department.New(), role.New(), user.New(), sharetoken.New(), para.New())
	})
	s.Run()
}
