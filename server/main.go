package main

import (
	"os"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/cmd"
)

func main() {
	ctx := gctx.GetInitCtx()
	if len(os.Args) > 1 {
		cmd.RunMaintenance(ctx, os.Args[1:])
		return
	}
	cmd.Main.Run(ctx)
}
