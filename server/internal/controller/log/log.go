// Package log 暴露审计日志只读接口。
package log

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	logsvc "stacktpl/server/internal/service/log"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) List(ctx context.Context, req *v1.ListLogsReq) (*v1.ListLogsRes, error) {
	if _, err := guard.Require(ctx, "sys:log:list"); err != nil {
		return nil, err
	}
	rows, err := logsvc.List(ctx, logsvc.Filter{
		Path:       req.Path,
		OperatorID: req.OperatorId,
		Status:     req.Status,
		Keyword:    req.Keyword,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Limit:      req.Limit,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.LogItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.LogItem{
			CommonDto:    v1.NewCommon(row.Id, row.Status, "", "", row.CreatedAt, nil),
			TraceId:      row.TraceId,
			Path:         row.Path,
			Label:        convert.Optional(row.Label),
			Type:         convert.Optional(row.Type),
			OperatorId:   convert.Optional(row.OperatorId),
			OperatorName: convert.Optional(row.OperatorName),
			Ip:           convert.Optional(row.Ip),
			Target:       convert.Optional(row.Target),
			ErrorCode:    convert.Optional(row.ErrorCode),
			ErrorMessage: convert.Optional(row.ErrorMessage),
			Input:        convert.Optional(row.Input),
			DurationMs:   row.DurationMs,
		})
	}
	return &v1.ListLogsRes{Rows: items}, nil
}
