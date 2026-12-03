// Package cmd 是进程入口:HTTP 服务与内嵌调度器共用同一进程。
package cmd

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/net/ghttp"

	"stacktpl/server/internal/config"
	authctl "stacktpl/server/internal/controller/auth"
	datascopectl "stacktpl/server/internal/controller/datascope"
	democtl "stacktpl/server/internal/controller/demo"
	"stacktpl/server/internal/controller/department"
	"stacktpl/server/internal/controller/dict"
	"stacktpl/server/internal/controller/health"
	logctl "stacktpl/server/internal/controller/log"
	"stacktpl/server/internal/controller/menu"
	"stacktpl/server/internal/controller/para"
	"stacktpl/server/internal/controller/role"
	schedulerctl "stacktpl/server/internal/controller/scheduler"
	tagctl "stacktpl/server/internal/controller/tag"
	"stacktpl/server/internal/controller/user"
	"stacktpl/server/internal/middleware"
	schedulersvc "stacktpl/server/internal/service/scheduler"
)

// Main 是单一进程入口,由 main.go 调用。
var Main = &mainCmd{}

type mainCmd struct{}

// Run 装配进程级依赖：加载配置、连接数据库，再启动调度器和 HTTP 路由。
// API 的参数校验由 GoFrame 执行，Response 中间件负责统一响应格式。
func (c *mainCmd) Run(ctx context.Context) {
	cfg, err := config.Load()
	if err != nil {
		g.Log().Fatal(ctx, err)
	}
	setupValidationMessages(ctx)
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		g.Log().Fatal(ctx, err)
	}

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	go schedulersvc.Run(runCtx)

	s := g.Server()
	s.SetAddr(cfg.Addr)
	s.SetPort(cfg.Port)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response, middleware.Origin(cfg.PublicOrigins))
		group.Bind(health.New())
	})
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response, middleware.Origin(cfg.PublicOrigins))
		group.Bind(authctl.New(), menu.New(), department.New(), role.New(), user.New(), dict.New(), para.New(), tagctl.New(), logctl.New(), datascopectl.New(), democtl.New(), schedulerctl.New())
	})
	s.Run()
}

// setupValidationMessages 让 GoFrame 的 v 标签校验输出中文。
func setupValidationMessages(ctx context.Context) {
	path := "resource/i18n"
	if dir, err := os.Getwd(); err == nil {
		for {
			if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
				path = filepath.Join(dir, "server", "resource", "i18n")
				break
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	manager := gi18n.Instance()
	if err := manager.SetPath(path); err != nil {
		g.Log().Warningf(ctx, "加载校验文案失败(%s): %v", path, err)
		return
	}
	manager.SetLanguage("zh-CN")
}
