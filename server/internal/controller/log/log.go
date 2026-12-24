// Package log 暴露审计日志只读接口。
package log

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	logsvc "stacktpl/server/internal/service/log"
)

// Controller 承接审计日志 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// List 处理审计日志分页请求。
func (c *Controller) List(ctx context.Context, req *v1.ListLogsReq) (*v1.ListLogsRes, error) {
	if _, err := guard.Require(ctx, "sys:log:list"); err != nil {
		return nil, err
	}
	rows, total, err := logsvc.Page(ctx, logsvc.Filter{
		Path:       req.Path,
		OperatorID: req.OperatorId,
		Status:     req.Status,
		Keyword:    req.Keyword,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Page:       req.Page,
		PageSize:   req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.LogItem, 0, len(rows))
	for _, row := range rows {
		item := v1.LogItem{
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
			BeforeData:   row.BeforeData,
			AfterData:    row.AfterData,
			DurationMs:   row.DurationMs,
		}
		item.CommonDto = v1.NewCommon(row.Id, row.Status, "", "", row.CreatedAt, nil)
		items = append(items, item)
	}
	return &v1.ListLogsRes{Rows: items, Total: total}, nil
}
