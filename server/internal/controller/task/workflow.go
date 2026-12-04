// Package task 暴露任务闭环接口。
package task

import (
	"context"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	workflowsvc "stacktpl/server/internal/service/workflow"
)

// ListWorkflows 处理流程模板列表请求。
func (c *Controller) ListWorkflows(ctx context.Context, req *v1.ListTaskWorkflowsReq) (*v1.ListTaskWorkflowsRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	rows, err := workflowsvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.TaskWorkflowItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toTaskWorkflowItem(row))
	}
	return &v1.ListTaskWorkflowsRes{Rows: items}, nil
}

// CreateWorkflow 处理新增流程模板请求。
func (c *Controller) CreateWorkflow(ctx context.Context, req *v1.CreateTaskWorkflowReq) (*v1.CreateTaskWorkflowRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_workflow:add", "sys:tcWorkflow:add")
	if err != nil {
		return nil, err
	}
	id, err := workflowsvc.Create(ctx, toWorkflowInput(req.Name, req.Statuses, req.Initial, req.Edges), identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.CreateTaskWorkflowRes{Id: id}, nil
}

// UpdateWorkflow 处理修改流程模板请求。
func (c *Controller) UpdateWorkflow(ctx context.Context, req *v1.UpdateTaskWorkflowReq) (*v1.UpdateTaskWorkflowRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_workflow:edit", "sys:tcWorkflow:edit")
	if err != nil {
		return nil, err
	}
	if err = workflowsvc.Update(ctx, req.Id, toWorkflowInput(req.Name, req.Statuses, req.Initial, req.Edges), identity.ID); err != nil {
		return nil, err
	}
	return &v1.UpdateTaskWorkflowRes{Success: true}, nil
}

// RemoveWorkflow 处理删除流程模板请求。
func (c *Controller) RemoveWorkflow(ctx context.Context, req *v1.RemoveTaskWorkflowReq) (*v1.RemoveTaskWorkflowRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_workflow:remove", "sys:tcWorkflow:remove")
	if err != nil {
		return nil, err
	}
	if err = workflowsvc.Remove(ctx, req.Id, identity.ID); err != nil {
		return nil, err
	}
	return &v1.RemoveTaskWorkflowRes{Success: true}, nil
}
