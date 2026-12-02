// Package worker 负责后台调度与通知投递。
package worker

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/gogf/gf/v2/frame/g"
)

func Run(ctx context.Context) {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	g.Log().Info(ctx, "worker started")
	<-ctx.Done()
	g.Log().Info(ctx, "worker stopped")
}
