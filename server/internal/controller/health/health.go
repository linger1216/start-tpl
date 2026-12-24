// Package health 提供存活与就绪探针。
package health

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/library/storage"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// Health 处理存活探针请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Health(ctx context.Context, req *v1.HealthReq) (*v1.HealthRes, error) {
	return &v1.HealthRes{Status: "ok"}, nil
}

// Ready 处理就绪探针请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Ready(ctx context.Context, req *v1.ReadyReq) (*v1.ReadyRes, error) {
	if err := g.DB().PingMaster(); err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, "服务不可用")
	}
	return &v1.ReadyRes{Status: "ok"}, nil
}

// Detail 返回数据库、对象存储配置与已启用调度任务数量；不暴露连接串等敏感信息。
func (c *Controller) Detail(ctx context.Context, req *v1.HealthDetailReq) (*v1.HealthDetailRes, error) {
	res := &v1.HealthDetailRes{Status: "ok"}
	if err := g.DB().PingMaster(); err != nil {
		res.Status = "degraded"
		res.Message = "数据库不可用"
	} else {
		res.Database = true
		value, err := g.DB().GetValue(ctx, "SELECT COUNT(*) FROM sys_scheduled_job WHERE status = 1")
		if err == nil {
			res.ScheduledJob = value.Int()
		}
	}
	if client, err := storage.Get(); err == nil && client.Config().BucketFor("private") != "" {
		res.Storage = true
	}
	if res.Status == "ok" && !res.Storage {
		res.Status = "degraded"
		res.Message = "对象存储未配置"
	}
	return res, nil
}
