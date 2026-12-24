// Package audit 把关键写操作落到 sys_log;失败只记应用日志,不影响业务。
package audit

import (
	"context"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/library/ids"
)

type Entry struct {
	Path         string
	Label        string
	OperatorID   string
	OperatorName string
	IP           string
	Target       string
	Input        string
	BeforeData   string
	AfterData    string
	Err          error
	Duration     time.Duration
}

// Write 写入一条审计;任何错误都吞掉并打应用日志。
func Write(ctx context.Context, entry Entry) {
	if entry.IP == "" {
		if request := g.RequestFromCtx(ctx); request != nil {
			entry.IP = request.GetRemoteIp()
		}
	}
	status := 1
	errorCode := ""
	errorMessage := ""
	if entry.Err != nil {
		status = 0
		errorCode = strconv.Itoa(gerror.Code(entry.Err).Code())
		errorMessage = truncateRunes(entry.Err.Error(), 500)
	}
	data := g.Map{
		"id":            ids.New(),
		"trace_id":      gctx.CtxId(ctx),
		"path":          entry.Path,
		"label":         entry.Label,
		"type":          "mutation",
		"operator_id":   entry.OperatorID,
		"operator_name": entry.OperatorName,
		"ip":            entry.IP,
		"target":        truncateRunes(entry.Target, 255),
		"status":        status,
		"error_code":    errorCode,
		"error_message": errorMessage,
		"input":         truncateRunes(entry.Input, 2000),
		"duration_ms":   int(entry.Duration.Milliseconds()),
	}
	if entry.BeforeData != "" {
		data["before_data"] = truncateRunes(entry.BeforeData, 4000)
	}
	if entry.AfterData != "" {
		data["after_data"] = truncateRunes(entry.AfterData, 4000)
	}
	if _, err := g.DB().Model("sys_log").Ctx(ctx).Data(data).Insert(); err != nil {
		g.Log().Errorf(ctx, "写审计日志失败: %v", err)
	}
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}
