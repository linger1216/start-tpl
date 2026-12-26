// Package cmd 是进程入口:HTTP 服务、内嵌调度器与通知投递 worker 共用同一进程。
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
	bictl "stacktpl/server/internal/controller/bi"
	databureauctl "stacktpl/server/internal/controller/databureau"
	datascopectl "stacktpl/server/internal/controller/datascope"
	datasystemctl "stacktpl/server/internal/controller/datasystem"
	democtl "stacktpl/server/internal/controller/demo"
	"stacktpl/server/internal/controller/department"
	"stacktpl/server/internal/controller/dict"
	exporttaskctl "stacktpl/server/internal/controller/exporttask"
	filectl "stacktpl/server/internal/controller/file"
	gisctl "stacktpl/server/internal/controller/gis"
	globaleyectl "stacktpl/server/internal/controller/globaleye"
	"stacktpl/server/internal/controller/health"
	importparsectl "stacktpl/server/internal/controller/importparse"
	logctl "stacktpl/server/internal/controller/log"
	"stacktpl/server/internal/controller/menu"
	noticectl "stacktpl/server/internal/controller/notice"
	noticetemplatetctl "stacktpl/server/internal/controller/noticetemplate"
	"stacktpl/server/internal/controller/para"
	qualityctl "stacktpl/server/internal/controller/quality"
	"stacktpl/server/internal/controller/role"
	schedulerctl "stacktpl/server/internal/controller/scheduler"
	tagctl "stacktpl/server/internal/controller/tag"
	taskctl "stacktpl/server/internal/controller/task"
	"stacktpl/server/internal/controller/user"
	"stacktpl/server/internal/middleware"
	datasystemsvc "stacktpl/server/internal/service/datasystem"
	filesvc "stacktpl/server/internal/service/file"
	noticesvc "stacktpl/server/internal/service/notice"
	qualitysvc "stacktpl/server/internal/service/quality"
	schedulersvc "stacktpl/server/internal/service/scheduler"
	tasksvc "stacktpl/server/internal/service/task"
	"stacktpl/server/internal/webui"
)

// Main 是单一进程入口,由 main.go 调用。
var Main = &mainCmd{}

type mainCmd struct{}

// Run 装配进程级依赖：加载配置、连接数据库，再启动调度/投递 worker 和 HTTP 路由。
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
	if err = schedulersvc.Register("notice.delivery", noticesvc.ProcessDue); err != nil {
		g.Log().Fatal(ctx, err)
	}
	if err = schedulersvc.Register("file.cleanup", filesvc.CleanupJob); err != nil {
		g.Log().Fatal(ctx, err)
	}
	if err = schedulersvc.Register("task-close.reminders", tasksvc.ProcessDueReminders); err != nil {
		g.Log().Fatal(ctx, err)
	}
	if err = schedulersvc.Register("data.source.syncs", datasystemsvc.ProcessDueSyncs); err != nil {
		g.Log().Fatal(ctx, err)
	}
	if err = schedulersvc.Register("data.source.health", datasystemsvc.ProcessSourceHealth); err != nil {
		g.Log().Fatal(ctx, err)
	}
	if err = schedulersvc.Seed(ctx, []schedulersvc.Definition{
		{
			Name: "通知投递", Handler: "notice.delivery", IntervalSeconds: 10,
			TimeoutSeconds: 30, MaxAttempts: 3, RetryDelaySeconds: 30, Timezone: "Asia/Shanghai",
		},
		{
			Name: "文件清理", Handler: "file.cleanup", IntervalSeconds: 3600,
			TimeoutSeconds: 120, MaxAttempts: 3, RetryDelaySeconds: 60, Timezone: "UTC",
		},
		{
			Name: "任务提醒", Handler: "task-close.reminders", IntervalSeconds: 60,
			TimeoutSeconds: 60, MaxAttempts: 3, RetryDelaySeconds: 30, Timezone: "Asia/Shanghai",
		},
		{
			Name: "数据源同步", Handler: "data.source.syncs", IntervalSeconds: 30,
			TimeoutSeconds: 300, MaxAttempts: 3, RetryDelaySeconds: 60, Timezone: "Asia/Shanghai",
		},
		{
			Name: "数据源健康检查", Handler: "data.source.health", IntervalSeconds: 60,
			TimeoutSeconds: 120, MaxAttempts: 1, RetryDelaySeconds: 30, Timezone: "Asia/Shanghai",
		},
	}); err != nil {
		g.Log().Fatal(ctx, err)
	}
	go schedulersvc.Run(runCtx)
	if err := qualitysvc.RecoverInterruptedRuns(ctx); err != nil {
		g.Log().Warningf(ctx, "恢复中断的质量运行记录失败: %v", err)
	}
	if err := qualitysvc.BackfillQualityTestStats(ctx); err != nil {
		g.Log().Warningf(ctx, "补记历史测试用例统计失败: %v", err)
	}

	s := g.Server()
	s.SetAddr(cfg.Addr)
	s.SetPort(cfg.Port)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response, middleware.Origin(cfg.PublicOrigins))
		group.Bind(health.New())
	})
	webui.Register(s)
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response, middleware.Origin(cfg.PublicOrigins))
		group.Bind(authctl.New(), bictl.New(), menu.New(), department.New(), role.New(), user.New(), dict.New(), para.New(), tagctl.New(), logctl.New(), datascopectl.New(), democtl.New(), importparsectl.New(), schedulerctl.New(), filectl.New(), noticectl.New(), noticetemplatetctl.New(), exporttaskctl.New(), globaleyectl.New(), gisctl.New(), databureauctl.New(), taskctl.New(), datasystemctl.New(), qualityctl.New())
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
