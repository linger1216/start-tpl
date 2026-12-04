// Package demo 暴露数据权限接入后的网格履职列表。
package demo

import (
	"context"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/service/demo"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// ListGrids 处理网格履职列表(数据范围已应用)请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ListGrids(ctx context.Context, req *v1.ListDemoGridReq) (*v1.ListDemoGridRes, error) {
	identity, err := guard.Require(ctx, "page:demo_grid:view")
	if err != nil {
		return nil, err
	}
	rows, err := demo.List(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	items, err := toDemoGridItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListDemoGridRes{Rows: items}, nil
}
