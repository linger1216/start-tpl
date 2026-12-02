// Package sharelink 暴露访客令牌接口。
package sharelink

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	sharesvc "stacktpl/server/internal/service/sharelink"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) List(ctx context.Context, req *v1.ListShareLinksReq) (*v1.ListShareLinksRes, error) {
	if _, err := guard.Require(ctx, "page:settings_users:view"); err != nil {
		return nil, err
	}
	rows, err := sharesvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.ShareLinkItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return &v1.ListShareLinksRes{Rows: items}, nil
}

func (c *Controller) Create(ctx context.Context, req *v1.CreateShareLinkReq) (*v1.ShareLinkRes, error) {
	identity, err := guard.Require(ctx, "sys:shareLink:add")
	if err != nil {
		return nil, err
	}
	row, err := sharesvc.Create(ctx, sharesvc.Input{Remark: req.Remark, AllowedPaths: req.AllowedPaths, ExpiresAt: req.ExpiresAt}, identity.ID)
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UpdateShareLinkReq) (*v1.ShareLinkRes, error) {
	identity, err := guard.Require(ctx, "sys:shareLink:edit")
	if err != nil {
		return nil, err
	}
	if err := sharesvc.Update(ctx, req.Id, sharesvc.Input{Remark: req.Remark, AllowedPaths: req.AllowedPaths, ExpiresAt: req.ExpiresAt}, identity.ID); err != nil {
		return nil, err
	}
	return &v1.ShareLinkRes{}, nil
}

func (c *Controller) SetStatus(ctx context.Context, req *v1.SetShareLinkStatusReq) (*v1.SetShareLinkStatusRes, error) {
	if _, err := guard.Require(ctx, "sys:shareLink:edit"); err != nil {
		return nil, err
	}
	if err := sharesvc.Toggle(ctx, req.Id, req.Status == 1); err != nil {
		return nil, err
	}
	return &v1.SetShareLinkStatusRes{Status: req.Status}, nil
}

func (c *Controller) Remove(ctx context.Context, req *v1.RemoveShareLinkReq) (*v1.SuccessRes, error) {
	if _, err := guard.Require(ctx, "sys:shareLink:remove"); err != nil {
		return nil, err
	}
	if err := sharesvc.Remove(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.SuccessRes{Success: true}, nil
}

func toItem(row sharesvc.Row) v1.ShareLinkItem {
	return v1.ShareLinkItem{
		CommonDto:    v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		Token:        row.Token,
		Remark:       row.Remark,
		AllowedPaths: row.AllowedPaths,
		ExpiresAt:    convert.TimeString(row.ExpiresAt),
	}
}
