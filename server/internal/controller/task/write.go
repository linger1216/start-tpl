package task

import (
	"context"
	"encoding/json"
	"strings"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	tasksvc "stacktpl/server/internal/service/task"
)

// Create 处理新建任务请求。
func (c *Controller) Create(ctx context.Context, req *v1.CreateTaskReq) (*v1.CreateTaskRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:add")
	if err != nil {
		return nil, err
	}
	dueAt, err := parseTime(req.DueAt)
	if err != nil {
		return nil, err
	}
	id, err := tasksvc.Create(ctx, identity.ID, identity.Name, tasksvc.CreateInput{
		Name: req.Name, Description: req.Description, DueAt: dueAt, Priority: req.Priority,
		WorkflowId: req.WorkflowId, ExecutorId: req.ExecutorId,
		Members: toTaskMemberInputs(req.Members), Payload: toContentInput(req.Payload),
		Report: toReportCreateInput(req.Report), ReminderConfig: toTaskReminderConfigInput(req.Reminders),
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateTaskRes{Id: id}, nil
}

// Update 处理修改任务请求。
func (c *Controller) Update(ctx context.Context, req *v1.UpdateTaskReq) (*v1.UpdateTaskRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	input := tasksvc.UpdateInput{
		Name: req.Name, Priority: req.Priority, ClearPriority: req.ClearPriority,
		Payload:         toContentInput(req.Payload),
		ExpectedPayload: toContentInput(req.ExpectedPayload),
		ReminderConfig:  toTaskReminderConfigInput(req.Reminders),
	}
	if req.Description != nil {
		input.Description = req.Description
	}
	if req.DueAt != nil {
		if strings.TrimSpace(*req.DueAt) == "" {
			input.ClearDueAt = true
		} else {
			dueAt, parseErr := parseTime(*req.DueAt)
			if parseErr != nil {
				return nil, parseErr
			}
			input.DueAt = dueAt
		}
	}
	syncedChildren, err := tasksvc.UpdateWithSync(ctx, identity.ID, identity.Name, req.Id, input)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateTaskRes{Success: true, SyncedChildren: syncedChildren}, nil
}

// Remove 处理删除任务请求。
func (c *Controller) Remove(ctx context.Context, req *v1.RemoveTaskReq) (*v1.RemoveTaskRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:remove")
	if err != nil {
		return nil, err
	}
	deletedCount, err := tasksvc.Remove(ctx, identity.ID, identity.Name, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveTaskRes{Success: true, DeletedCount: deletedCount}, nil
}

// Attach 处理维护任务附件请求。
func (c *Controller) Attach(ctx context.Context, req *v1.AttachTaskReq) (*v1.AttachTaskRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	input := tasksvc.AttachInput{Attachments: req.Attachments}
	if req.ExpectedAttachments != nil {
		input.HasExpected = true
		input.Expected = *req.ExpectedAttachments
	}
	syncedChildren, err := tasksvc.AttachWithSync(ctx, identity.ID, identity.Name, req.Id, input)
	if err != nil {
		return nil, err
	}
	return &v1.AttachTaskRes{Success: true, SyncedChildren: syncedChildren}, nil
}

// Dispatch 处理任务下发请求;权限(当前执行人或管理员)由 service 判定。
func (c *Controller) Dispatch(ctx context.Context, req *v1.DispatchTaskReq) (*v1.DispatchTaskRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	childIDs, err := tasksvc.Dispatch(ctx, identity.ID, identity.Name, req.Id, tasksvc.DispatchInput{
		Targets:          toDispatchTargets(req.Targets),
		ExpectedRevision: req.ExpectedRevision,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DispatchTaskRes{ChildIds: childIDs}, nil
}

func toDispatchTargets(rows []v1.TaskDispatchTargetInput) []tasksvc.DispatchTarget {
	targets := make([]tasksvc.DispatchTarget, 0, len(rows))
	for _, row := range rows {
		target := tasksvc.DispatchTarget{
			UserId: row.UserId, Mode: row.Mode, RowIndexes: row.RowIndexes,
		}
		if row.Filter != nil {
			if body, err := json.Marshal(row.Filter); err == nil {
				target.Filter = body
			}
		}
		targets = append(targets, target)
	}
	return targets
}

func toContentInput(input *v1.TaskContentInput) *tasksvc.ContentInput {
	if input == nil {
		return nil
	}
	links := make([]tasksvc.LinkBlock, 0, len(input.Links))
	for _, link := range input.Links {
		links = append(links, tasksvc.LinkBlock{Kind: link.Kind, URL: link.URL})
	}
	return &tasksvc.ContentInput{
		Links: links, Attachments: append([]string(nil), input.Attachments...),
	}
}
