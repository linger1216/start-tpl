// Package health 提供存活与就绪探针。
package health

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) Health(ctx context.Context, req *v1.HealthReq) (*v1.HealthRes, error) {
	return &v1.HealthRes{Status: "ok"}, nil
}

func (c *Controller) Ready(ctx context.Context, req *v1.ReadyReq) (*v1.ReadyRes, error) {
	if err := g.DB().PingMaster(); err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, "服务不可用")
	}
	return &v1.ReadyRes{Status: "ok"}, nil
}
