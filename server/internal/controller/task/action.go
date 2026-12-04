package task

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	tasksvc "stacktpl/server/internal/service/task"
)

// Transit 处理直接改状态请求。
func (c *Controller) Transit(ctx context.Context, req *v1.TransitTaskReq) (*v1.TransitTaskRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if err = tasksvc.Transit(ctx, identity.ID, identity.Name, req.Id, req.ToStatus); err != nil {
		return nil, err
	}
	return &v1.TransitTaskRes{Success: true}, nil
}

// CreateAction 处理发起审批 / 征询请求。
func (c *Controller) CreateAction(
	ctx context.Context, req *v1.CreateTaskActionReq,
) (*v1.CreateTaskActionRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	id, err := tasksvc.CreateAction(ctx, identity.ID, identity.Name, req.Id, tasksvc.CreateActionInput{
		ToStatus: req.ToStatus, AssigneeId: req.AssigneeId,
		NextAssigneeIds: req.NextAssigneeIds, FlowMode: req.FlowMode,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateTaskActionRes{Id: id}, nil
}

// ViewAction 处理查看待处理动作请求。
func (c *Controller) ViewAction(
	ctx context.Context, req *v1.ViewTaskActionReq,
) (*v1.ViewTaskActionRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if err = tasksvc.ViewAction(ctx, identity.ID, req.Id, req.ActionId); err != nil {
		return nil, err
	}
	return &v1.ViewTaskActionRes{Success: true}, nil
}

// RespondAction 处理审批答复请求。
func (c *Controller) RespondAction(
	ctx context.Context, req *v1.RespondTaskActionReq,
) (*v1.RespondTaskActionRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if req.Approved == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "是否通过不能为空")
	}
	commentID, err := tasksvc.RespondAction(
		ctx, identity.ID, identity.Name, req.Id, req.ActionId, *req.Approved, req.Reason,
	)
	if err != nil {
		return nil, err
	}
	return &v1.RespondTaskActionRes{Success: true, CommentId: convert.Optional(commentID)}, nil
}

// ReplyAction 处理征询答复请求。
func (c *Controller) ReplyAction(
	ctx context.Context, req *v1.ReplyTaskActionReq,
) (*v1.ReplyTaskActionRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	commentID, err := tasksvc.ReplyActionWithMedia(
		ctx, identity.ID, identity.Name, req.Id, req.ActionId, req.Content, req.Attachments, req.MentionIds,
	)
	if err != nil {
		return nil, err
	}
	return &v1.ReplyTaskActionRes{Success: true, CommentId: convert.Optional(commentID)}, nil
}

// WithdrawAction 处理撤回动作请求。
func (c *Controller) WithdrawAction(
	ctx context.Context, req *v1.WithdrawTaskActionReq,
) (*v1.WithdrawTaskActionRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if err = tasksvc.WithdrawAction(ctx, identity.ID, identity.Name, req.Id, req.ActionId); err != nil {
		return nil, err
	}
	return &v1.WithdrawTaskActionRes{Success: true}, nil
}
