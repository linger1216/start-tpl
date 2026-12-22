package bi

import (
	"context"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	service "stacktpl/server/internal/service/bi"
)

func biUserBriefPointer(item *service.UserBrief) *v1.BiUserBrief {
	if item == nil {
		return nil
	}
	return &v1.BiUserBrief{Id: item.ID, Name: item.Name, Email: item.Email}
}

func biShareRow(item service.Share) v1.BiShareRow {
	return v1.BiShareRow{
		Id:            item.ID,
		TargetType:    item.TargetType,
		TargetId:      item.TargetID,
		TargetName:    item.TargetName,
		ToUser:        biUserBriefPointer(item.ToUser),
		FromUser:      biUserBriefPointer(item.FromUser),
		Permission:    item.Permission,
		ParentShareId: convert.Optional(item.ParentShareID),
		ChildCount:    item.ChildCount,
		CreatedAt:     convert.TimeString(item.CreatedAt),
	}
}

func (c *Controller) ListBiShares(ctx context.Context, req *v1.ListBiSharesReq) (*v1.ListBiSharesRes, error) {
	actor, err := biActor(ctx, "", sharePath, metricPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	items, err := service.ListShares(ctx, actor, req.Direction)
	if err != nil {
		return nil, err
	}
	rows := make(v1.ListBiSharesRes, 0, len(items))
	for _, item := range items {
		rows = append(rows, biShareRow(item))
	}
	return &rows, nil
}

func (c *Controller) CreateBiShare(ctx context.Context, req *v1.CreateBiShareReq) (*v1.CreateBiShareRes, error) {
	actor, err := biActor(ctx, "sys:bi_share:add", sharePath)
	if err != nil {
		return nil, err
	}
	items, err := service.CreateShares(ctx, actor, service.ShareInput{
		TargetType: req.TargetType, TargetID: req.TargetId, ToUserIDs: req.ToUserIds,
		Permission: req.Permission, ParentShareID: req.ParentShareId,
	})
	if err != nil {
		return nil, err
	}
	rows := make(v1.CreateBiShareRes, 0, len(items))
	for _, item := range items {
		rows = append(rows, biShareRow(item))
	}
	return &rows, nil
}

func (c *Controller) DeleteBiShare(ctx context.Context, req *v1.DeleteBiShareReq) (*v1.DeleteBiShareRes, error) {
	actor, err := biActor(ctx, "sys:bi_share:remove", sharePath)
	if err != nil {
		return nil, err
	}
	removed, err := service.RevokeShare(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.DeleteBiShareRes{Removed: removed}, nil
}

func (c *Controller) ListBiShareGrantees(ctx context.Context, req *v1.ListBiShareGranteesReq) (*v1.ListBiShareGranteesRes, error) {
	actor, err := biActor(ctx, "", sharePath, metricPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	items, err := service.ListShareGrantees(ctx, actor, req.TargetType, req.TargetId)
	if err != nil {
		return nil, err
	}
	rows := make(v1.ListBiShareGranteesRes, 0, len(items))
	for _, item := range items {
		rows = append(rows, v1.BiShareGrantee{
			ShareId:    item.ShareID,
			UserId:     item.UserID,
			UserName:   item.UserName,
			UserEmail:  item.UserEmail,
			Permission: item.Permission,
			CreatedAt:  convert.TimeString(item.CreatedAt),
		})
	}
	return &rows, nil
}

func (c *Controller) RevokeBiShareGrant(ctx context.Context, req *v1.RevokeBiShareGrantReq) (*v1.RevokeBiShareGrantRes, error) {
	actor, err := biActor(ctx, "sys:bi_share:remove", sharePath)
	if err != nil {
		return nil, err
	}
	removed, err := service.RevokeShareGrant(ctx, actor, req.TargetType, req.TargetId, req.ToUserId)
	if err != nil {
		return nil, err
	}
	return &v1.RevokeBiShareGrantRes{Removed: removed}, nil
}
