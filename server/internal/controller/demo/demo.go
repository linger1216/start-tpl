// Package demo 暴露数据权限接入后的网格履职列表。
package demo

import (
	"context"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/service/demo"
)

type Controller struct{}

func New() *Controller { return &Controller{} }

func (c *Controller) ListGrids(ctx context.Context, req *v1.ListDemoGridReq) (*v1.ListDemoGridRes, error) {
	identity, err := guard.Require(ctx, "page:demo_grid:view")
	if err != nil {
		return nil, err
	}
	rows, err := demo.List(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.ListDemoGridRes{Rows: rows}, nil
}
