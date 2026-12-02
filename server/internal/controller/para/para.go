// Package para 暴露参数按键读写接口。
package para

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	parasvc "stacktpl/server/internal/service/para"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) ByKey(ctx context.Context, req *v1.ParaByKeyReq) (*v1.ParaByKeyRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	value, err := parasvc.ByKey(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	return &v1.ParaByKeyRes{Value: value}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.ParaUpdateReq) (*v1.ParaUpdateRes, error) {
	identity, err := guard.Require(ctx, "sys:para:edit")
	if err != nil {
		return nil, err
	}
	if err := parasvc.Update(ctx, req.Key, req.Value, identity.ID); err != nil {
		return nil, err
	}
	return &v1.ParaUpdateRes{}, nil
}
