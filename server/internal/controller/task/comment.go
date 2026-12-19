package task

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	tasksvc "stacktpl/server/internal/service/task"
)

// ListComments 处理任务评论列表请求。
func (c *Controller) ListComments(
	ctx context.Context, req *v1.ListTaskCommentsReq,
) (*v1.ListTaskCommentsRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.ListComments(ctx, identity.ID, req.Id, tasksvc.CommentFilter{
		Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListTaskCommentsRes{
		Items: toTaskComments(result.Items), Total: result.Total,
		Page: result.Page, PageSize: result.PageSize,
	}, nil
}

// CreateComment 处理新建任务评论请求。
func (c *Controller) CreateComment(
	ctx context.Context, req *v1.CreateTaskCommentReq,
) (*v1.CreateTaskCommentRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.CreateComment(ctx, identity.ID, identity.Name, req.Id, tasksvc.CreateCommentInput{
		Content: req.Content, Attachments: req.Attachments, MentionIds: req.MentionIds,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateTaskCommentRes{
		Id: result.Id, MentionIds: convert.NonNilStrings(result.MentionIds),
	}, nil
}

// RemoveComment 处理删除任务评论请求。
func (c *Controller) RemoveComment(
	ctx context.Context, req *v1.RemoveTaskCommentReq,
) (*v1.RemoveTaskCommentRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	if err = tasksvc.RemoveComment(ctx, identity.ID, identity.Name, req.Id, req.CommentId); err != nil {
		return nil, err
	}
	return &v1.RemoveTaskCommentRes{Success: true}, nil
}

// ListLogs 处理任务活动日志请求。
func (c *Controller) ListLogs(ctx context.Context, req *v1.ListTaskLogsReq) (*v1.ListTaskLogsRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.ListTaskLogs(ctx, identity.ID, req.Id, tasksvc.LogFilter{
		Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListTaskLogsRes{
		Items: toTaskLogs(result.Items), Total: result.Total,
		Page: result.Page, PageSize: result.PageSize,
	}, nil
}

func toTaskComments(rows []tasksvc.CommentItem) []v1.TaskCommentItem {
	items := make([]v1.TaskCommentItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskCommentItem{
			Id: row.Id, TaskId: row.TaskId, AuthorId: row.AuthorId, AuthorName: row.AuthorName,
			Content: row.Content, Attachments: toTaskAttachments(row.Attachments),
			CreatedAt: convert.TimeString(row.CreatedAt),
		})
	}
	return items
}

func toTaskLogs(rows []tasksvc.LogItem) []v1.TaskLogItem {
	items := make([]v1.TaskLogItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskLogItem{
			Id: row.Id, Event: row.Event, FromStatus: row.FromStatus, ToStatus: row.ToStatus,
			TargetId: row.TargetId, TargetName: row.TargetName, ActorId: row.ActorId,
			ActorName: row.ActorName, Detail: row.Detail, Excerpt: row.Excerpt,
			CreatedAt: convert.TimeString(row.CreatedAt),
		})
	}
	return items
}
