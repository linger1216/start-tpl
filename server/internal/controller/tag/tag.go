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

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

func toItem(row entity.SysTag) (v1.TagItem, error) {
	item, err := convert.MapStruct[v1.TagItem](row)
	if err != nil {
		return item, err
	}
	item.CommonDto = v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt)
	item.ParentId = convert.Optional(row.ParentId)
	item.Label = row.Label
	item.Value = convert.Optional(row.Value)
	item.Desc = convert.Optional(row.Desc)
	item.Sort = row.Sort
	return item, nil
}

// List 处理标签列表请求，权限和业务错误交由统一响应中间件处理。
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
		item, mapErr := toItem(row.SysTag)
		if mapErr != nil {
			return nil, mapErr
		}
		items = append(items, item)
	}
	return &v1.ListTagsRes{Rows: items}, nil
}

// Create 处理新建标签维度/标签请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Create(ctx context.Context, req *v1.CreateTagReq) (*v1.CreateTagRes, error) {
	identity, err := guard.Require(ctx, "sys:tag:add")
	if err != nil {
		return nil, err
	}
	row, err := tagsvc.Create(ctx, req.ParentId, req.Label, req.Value, req.Desc, identity.ID)
	if err != nil {
		return nil, err
	}
	item, err := toItem(*row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Update 处理修改标签请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Update(ctx context.Context, req *v1.UpdateTagReq) (*v1.UpdateTagRes, error) {
	identity, err := guard.Require(ctx, "sys:tag:edit")
	if err != nil {
		return nil, err
	}
	row, err := tagsvc.Update(ctx, req.Id, req.Label, req.Value, req.Desc, identity.ID)
	if err != nil {
		return nil, err
	}
	item, err := toItem(*row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Remove 处理删除标签子树请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Remove(ctx context.Context, req *v1.RemoveTagReq) (*v1.RemoveTagRes, error) {
	identity, err := guard.Require(ctx, "sys:tag:remove")
	if err != nil {
		return nil, err
	}
	deleted, removedLinks, err := tagsvc.Remove(ctx, req.Id, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveTagRes{Removed: deleted, RemovedLinks: removedLinks}, nil
}

// Move 处理移动/排序标签请求，权限和业务错误交由统一响应中间件处理。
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
