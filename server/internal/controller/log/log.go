// Package log 暴露审计日志只读接口。
package log

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	logsvc "stacktpl/server/internal/service/log"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// List 处理审计日志请求，权限和业务错误交由统一响应中间件处理。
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
		item, err := convert.MapStruct[v1.LogItem](row)
		if err != nil {
			return nil, err
		}
		item.CommonDto = v1.NewCommon(row.Id, row.Status, "", "", row.CreatedAt, nil)
		item.TraceId = row.TraceId
		item.Path = row.Path
		item.DurationMs = row.DurationMs
		item.Label = convert.Optional(row.Label)
		item.Type = convert.Optional(row.Type)
		item.OperatorId = convert.Optional(row.OperatorId)
		item.OperatorName = convert.Optional(row.OperatorName)
		item.Ip = convert.Optional(row.Ip)
		item.Target = convert.Optional(row.Target)
		item.ErrorCode = convert.Optional(row.ErrorCode)
		item.ErrorMessage = convert.Optional(row.ErrorMessage)
		item.Input = convert.Optional(row.Input)
		items = append(items, item)
	}
	return &v1.ListLogsRes{Rows: items}, nil
}
