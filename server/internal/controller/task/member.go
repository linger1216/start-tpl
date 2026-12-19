package task

import (
	"context"
	"encoding/json"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	tasksvc "stacktpl/server/internal/service/task"
)

func toTaskMemberInputs(rows []v1.TaskCreateMemberInput) []tasksvc.MemberInput {
	inputs := make([]tasksvc.MemberInput, 0, len(rows))
	for _, row := range rows {
		input := tasksvc.MemberInput{UserId: row.UserId, Role: row.Role}
		if row.Filter != nil {
			if body, err := json.Marshal(row.Filter); err == nil {
				input.Filter = body
			}
		}
		inputs = append(inputs, input)
	}
	return inputs
}

// AddMembers 处理添加任务成员请求。
func (c *Controller) AddMembers(ctx context.Context, req *v1.AddTaskMembersReq) (*v1.AddTaskMembersRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	if err = tasksvc.AddMembers(ctx, identity.ID, identity.Name, req.Id, tasksvc.AddMembersInput{
		UserIds: req.UserIds,
	}); err != nil {
		return nil, err
	}
	return &v1.AddTaskMembersRes{Success: true}, nil
}

// RemoveMember 处理移除任务成员请求。
func (c *Controller) RemoveMember(ctx context.Context, req *v1.RemoveTaskMemberReq) (*v1.RemoveTaskMemberRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	if err = tasksvc.RemoveMember(ctx, identity.ID, identity.Name, req.Id, req.UserId); err != nil {
		return nil, err
	}
	return &v1.RemoveTaskMemberRes{Success: true}, nil
}

// Transfer 处理转交任务执行人请求。
func (c *Controller) Transfer(ctx context.Context, req *v1.TransferTaskReq) (*v1.TransferTaskRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	if err = tasksvc.TransferExecutor(ctx, identity.ID, identity.Name, req.Id, req.UserId); err != nil {
		return nil, err
	}
	return &v1.TransferTaskRes{Success: true}, nil
}
