// Package sharetoken 暴露访客令牌接口。
package sharetoken

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	sharesvc "stacktpl/server/internal/service/sharetoken"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) List(ctx context.Context, req *v1.ListShareTokensReq) (*v1.ListShareTokensRes, error) {
	if _, err := guard.Require(ctx, "page:settings_users:view"); err != nil {
		return nil, err
	}
	rows, err := sharesvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.ShareTokenItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return &v1.ListShareTokensRes{Rows: items}, nil
}

func (c *Controller) Create(ctx context.Context, req *v1.CreateShareTokenReq) (*v1.ShareTokenRes, error) {
	identity, err := guard.Require(ctx, "sys:shareToken:add")
	if err != nil {
		return nil, err
	}
	row, err := sharesvc.Create(ctx, sharesvc.Input{Remark: req.Remark, AllowedPaths: req.AllowedPaths, ExpiresAt: req.ExpiresAt}, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.ShareTokenRes{Token: toItem(*row)}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UpdateShareTokenReq) (*v1.ShareTokenRes, error) {
	identity, err := guard.Require(ctx, "sys:shareToken:edit")
	if err != nil {
		return nil, err
	}
	if err := sharesvc.Update(ctx, req.Id, sharesvc.Input{Remark: req.Remark, AllowedPaths: req.AllowedPaths, ExpiresAt: req.ExpiresAt}, identity.ID); err != nil {
		return nil, err
	}
	return &v1.ShareTokenRes{}, nil
}

func (c *Controller) Toggle(ctx context.Context, req *v1.ToggleShareTokenReq) (*v1.ToggleShareTokenRes, error) {
	if _, err := guard.Require(ctx, "sys:shareToken:edit"); err != nil {
		return nil, err
	}
	if err := sharesvc.Toggle(ctx, req.Id, req.Enabled); err != nil {
		return nil, err
	}
	return &v1.ToggleShareTokenRes{Enabled: req.Enabled}, nil
}

func (c *Controller) Remove(ctx context.Context, req *v1.RemoveShareTokenReq) (*v1.SuccessRes, error) {
	if _, err := guard.Require(ctx, "sys:shareToken:remove"); err != nil {
		return nil, err
	}
	if err := sharesvc.Remove(ctx, req.Id); err != nil {
		return nil, err
	}
	return &v1.SuccessRes{Success: true}, nil
}

func toItem(row sharesvc.Row) v1.ShareTokenItem {
	return v1.ShareTokenItem{
		Id:           row.Id,
		Token:        row.Token,
		Remark:       row.Remark,
		AllowedPaths: row.AllowedPaths,
		ExpiresAt:    timeString(row.ExpiresAt),
		Enabled:      row.Status == 1,
		CreatedAt:    timeString(row.CreatedAt),
		UpdatedAt:    timeString(row.UpdatedAt),
	}
}

func timeString(value *gtime.Time) *string {
	if value == nil {
		return nil
	}
	text := value.Time.UTC().Format(time.RFC3339)
	return &text
}
