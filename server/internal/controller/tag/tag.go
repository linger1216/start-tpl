// Package tag 暴露标签树维护接口。
package tag

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/entity"
	tagsvc "stacktpl/server/internal/service/tag"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func toItem(row entity.SysTag) v1.TagItem {
	return v1.TagItem{
		CommonDto: v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ParentId:  convert.Optional(row.ParentId),
		Label:     row.Label,
		Value:     convert.Optional(row.Value),
		Desc:      convert.Optional(row.Desc),
		Sort:      row.Sort,
	}
}

func (c *Controller) List(ctx context.Context, req *v1.ListTagsReq) (*v1.ListTagsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_tags:view"); err != nil {
		return nil, err
	}
	rows, err := tagsvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.TagItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row.SysTag))
	}
	return &v1.ListTagsRes{Rows: items}, nil
}

func (c *Controller) Create(ctx context.Context, req *v1.CreateTagReq) (*v1.CreateTagRes, error) {
	identity, err := guard.Require(ctx, "sys:tag:add")
	if err != nil {
		return nil, err
	}
	row, err := tagsvc.Create(ctx, req.ParentId, req.Label, req.Value, req.Desc, identity.ID)
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UpdateTagReq) (*v1.UpdateTagRes, error) {
	identity, err := guard.Require(ctx, "sys:tag:edit")
	if err != nil {
		return nil, err
	}
	row, err := tagsvc.Update(ctx, req.Id, req.Label, req.Value, req.Desc, identity.ID)
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (c *Controller) Remove(ctx context.Context, req *v1.RemoveTagReq) (*v1.RemoveTagRes, error) {
	identity, err := guard.Require(ctx, "sys:tag:remove")
	if err != nil {
		return nil, err
	}
	deleted, removedLinks, err := tagsvc.Remove(ctx, req.Id, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveTagRes{Deleted: deleted, RemovedLinks: removedLinks}, nil
}

func (c *Controller) Move(ctx context.Context, req *v1.MoveTagReq) (*v1.MoveTagRes, error) {
	identity, err := guard.Require(ctx, "sys:tag:move")
	if err != nil {
		return nil, err
	}
	updated, err := tagsvc.Move(ctx, req.Id, req.ParentId, req.OrderedIds, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.MoveTagRes{Updated: updated}, nil
}
