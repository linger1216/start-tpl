package scheduler

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	schedulersvc "stacktpl/server/internal/service/scheduler"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// ListJobs 处理调度任务列表请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ListJobs(ctx context.Context, req *v1.ListScheduledJobsReq) (*v1.ListScheduledJobsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_scheduler:view"); err != nil {
		return nil, err
	}
	rows, err := schedulersvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items, err := toScheduledJobItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListScheduledJobsRes{Rows: items}, nil
}

// Executions 处理调度执行记录请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Executions(ctx context.Context, req *v1.ListJobExecutionsReq) (*v1.ListJobExecutionsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_scheduler:view"); err != nil {
		return nil, err
	}
	rows, err := schedulersvc.Executions(ctx, req.Id, req.Limit)
	if err != nil {
		return nil, err
	}
	items, err := toScheduledExecutionItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListJobExecutionsRes{Rows: items}, nil
}

// SetEnabled 处理启停调度任务请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) SetEnabled(ctx context.Context, req *v1.SetJobEnabledReq) (*v1.SetJobEnabledRes, error) {
	identity, err := guard.Require(ctx, "sys:scheduler:manage")
	if err != nil {
		return nil, err
	}
	err = schedulersvc.SetEnabled(ctx, req.Id, req.Enabled, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/scheduler/jobs/"+req.Id+"/enabled", "启停调度任务", req.Id, err)
	if err != nil {
		return nil, err
	}
	return &v1.SetJobEnabledRes{Success: true, Enabled: req.Enabled}, nil
}

// Configure 处理修改调度计划请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Configure(ctx context.Context, req *v1.ConfigureJobScheduleReq) (*v1.ConfigureJobScheduleRes, error) {
	identity, err := guard.Require(ctx, "sys:scheduler:manage")
	if err != nil {
		return nil, err
	}
	next, err := schedulersvc.Configure(ctx, req.Id, req.Mode, req.IntervalSeconds, req.CronExpression, req.Timezone, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/scheduler/jobs/"+req.Id+"/schedule", "修改调度计划", req.Id, err)
	if err != nil {
		return nil, err
	}
	return &v1.ConfigureJobScheduleRes{Success: true, NextRunAt: next}, nil
}

// Trigger 处理手动安排执行请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Trigger(ctx context.Context, req *v1.TriggerJobReq) (*v1.TriggerJobRes, error) {
	identity, err := guard.Require(ctx, "sys:scheduler:manage")
	if err != nil {
		return nil, err
	}
	at, err := schedulersvc.Trigger(ctx, req.Id, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/scheduler/jobs/"+req.Id+"/trigger", "手动触发调度任务", req.Id, err)
	if err != nil {
		return nil, err
	}
	// 手动触发只是把任务排到队首,真正执行由内嵌调度器异步完成。
	g.RequestFromCtx(ctx).Response.WriteHeader(http.StatusAccepted)
	return &v1.TriggerJobRes{Success: true, ScheduledAt: at}, nil
}

func writeAudit(ctx context.Context, operatorID, operatorName, path, label, target string, actionErr error) {
	audit.Write(ctx, audit.Entry{
		Path: path, Label: label, OperatorID: operatorID, OperatorName: operatorName,
		Target: target, Err: actionErr,
	})
}
