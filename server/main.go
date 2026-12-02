package main

import (
	"flag"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/web"
	"stacktpl/server/internal/worker"
)

func main() {
	workerMode := flag.Bool("worker", false, "run background worker instead of HTTP server")
	flag.Parse()

	ctx := gctx.GetInitCtx()
	cfg := config.Load()
	config.ApplyDB(cfg.DatabaseURL)

	if *workerMode {
		worker.Run(ctx)
		return
	}

	s := g.Server()
	s.SetAddr(cfg.Addr)
	s.SetPort(cfg.Port)
	web.Register(s)
	s.Run()
}
