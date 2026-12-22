package bi

import (
	"context"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	service "stacktpl/server/internal/service/bi"
)

func biCommentItem(item service.Comment) v1.BiCommentItem {
	mentions := make([]v1.BiCommentMention, 0, len(item.Mentions))
	for _, mention := range item.Mentions {
		mentions = append(mentions, v1.BiCommentMention{
			Id:   mention.ID,
			User: v1.BiUserBrief{Id: mention.User.ID, Name: mention.User.Name, Email: mention.User.Email},
		})
	}
	replies := make([]v1.BiCommentItem, 0, len(item.Replies))
	for _, reply := range item.Replies {
		replies = append(replies, biCommentItem(reply))
	}
	return v1.BiCommentItem{
		Id:         item.ID,
		TargetType: item.TargetType,
		TargetId:   item.TargetID,
		UserId:     item.UserID,
		Content:    item.Content,
		ParentId:   convert.Optional(item.ParentID),
		CreatedAt:  convert.TimeString(item.CreatedAt),
		UpdatedAt:  convert.TimeString(item.UpdatedAt),
		User:       v1.BiUserBrief{Id: item.User.ID, Name: item.User.Name, Email: item.User.Email},
		Mentions:   mentions,
		Replies:    replies,
	}
}

func (c *Controller) ListBiComments(ctx context.Context, req *v1.ListBiCommentsReq) (*v1.ListBiCommentsRes, error) {
	actor, err := biActor(ctx, "", sharePath, metricPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	items, err := service.ListComments(ctx, actor, req.TargetType, req.TargetId)
	if err != nil {
		return nil, err
	}
	rows := make(v1.ListBiCommentsRes, 0, len(items))
	for _, item := range items {
		rows = append(rows, biCommentItem(item))
	}
	return &rows, nil
}

func (c *Controller) CreateBiComment(ctx context.Context, req *v1.CreateBiCommentReq) (*v1.CreateBiCommentRes, error) {
	actor, err := biActor(ctx, "sys:bi_comment:add", sharePath)
	if err != nil {
		return nil, err
	}
	item, err := service.CreateComment(ctx, actor, service.CommentInput{
		TargetType: req.TargetType, TargetID: req.TargetId, Content: req.Content,
		ParentID: req.ParentId, Mentions: req.Mentions,
	})
	if err != nil {
		return nil, err
	}
	result := biCommentItem(item)
	return &result, nil
}

func (c *Controller) DeleteBiComment(ctx context.Context, req *v1.DeleteBiCommentReq) (*v1.DeleteBiCommentRes, error) {
	actor, err := biActor(ctx, "sys:bi_comment:remove", sharePath)
	if err != nil {
		return nil, err
	}
	if err = service.DeleteComment(ctx, actor, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteBiCommentRes{Removed: 1}, nil
}
