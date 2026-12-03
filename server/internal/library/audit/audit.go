// Package audit 把关键写操作落到 sys_log;失败只记应用日志,不影响业务。
package audit

import (
	"context"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
)

type Entry struct {
	Path         string
	Label        string
	OperatorID   string
	OperatorName string
	IP           string
	Target       string
	Input        string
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
	_, err := dao.SysLog.Ctx(ctx).Data(do.SysLog{
		Id:           ids.New(),
		TraceId:      gctx.CtxId(ctx),
		Path:         entry.Path,
		Label:        entry.Label,
		Type:         "mutation",
		OperatorId:   entry.OperatorID,
		OperatorName: entry.OperatorName,
		Ip:           entry.IP,
		Target:       truncateRunes(entry.Target, 255),
		Status:       status,
		ErrorCode:    errorCode,
		ErrorMessage: errorMessage,
		Input:        truncateRunes(entry.Input, 2000),
		DurationMs:   int(entry.Duration.Milliseconds()),
	}).Insert()
	if err != nil {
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
