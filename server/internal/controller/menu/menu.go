// Package menu 暴露菜单的读取与维护接口。
package menu

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/entity"
	authsvc "stacktpl/server/internal/service/auth"
	menusvc "stacktpl/server/internal/service/menu"
	"stacktpl/server/internal/service/permission"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// Mine 处理当前用户可见菜单与权限码请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Mine(ctx context.Context, req *v1.MineMenusReq) (*v1.MineMenusRes, error) {
	identity, err := authsvc.CurrentIdentity(ctx, session.TokenFromRequest(g.RequestFromCtx(ctx)))
	if err != nil {
		return nil, err
	}
	rows, perms, err := permission.VisibleMenusAndPermissions(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	items, err := toItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.MineMenusRes{Rows: items, Perms: perms}, nil
}

// List 处理全部菜单请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) List(ctx context.Context, req *v1.ListMenusReq) (*v1.ListMenusRes, error) {
	if _, err := guard.Require(ctx, "page:settings_menus:view", "page:settings_roles:view"); err != nil {
		return nil, err
	}
	rows, err := menusvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items, err := toItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListMenusRes{Rows: items}, nil
}

// Create 处理新增菜单请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Create(ctx context.Context, req *v1.CreateMenuReq) (*v1.MenuRes, error) {
	identity, err := guard.Require(ctx, "sys:menu:add")
	if err != nil {
		return nil, err
	}
	visible := true
	if req.Visible != nil {
		visible = *req.Visible
	}
	kind := 2
	if req.Type != nil {
		kind = *req.Type
	}
	row, err := menusvc.Create(ctx, identity.ID, req.ParentId, req.Name, req.Path, req.Icon, visible, kind, req.Perm)
	if err != nil {
		return nil, err
	}
	item, err := toItem(*row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Update 处理修改菜单请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Update(ctx context.Context, req *v1.UpdateMenuReq) (*v1.MenuRes, error) {
	identity, err := guard.Require(ctx, "sys:menu:edit")
	if err != nil {
		return nil, err
	}
	row, err := menusvc.Update(ctx, identity.ID, req.Id, req.Name, req.Path, req.Icon, req.Visible, req.Type, req.Perm)
	if err != nil {
		return nil, err
	}
	item, err := toItem(*row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Remove 处理删除菜单请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Remove(ctx context.Context, req *v1.RemoveMenuReq) (*v1.RemoveMenuRes, error) {
	identity, err := guard.Require(ctx, "sys:menu:remove")
	if err != nil {
		return nil, err
	}
	if err := menusvc.Remove(ctx, req.Id, identity.ID); err != nil {
		return nil, err
	}
	return &v1.RemovedRes{Removed: 1}, nil
}

// Reorder 处理同级重排请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Reorder(ctx context.Context, req *v1.ReorderMenusReq) (*v1.ReorderMenusRes, error) {
	if _, err := guard.Require(ctx, "sys:menu:sort"); err != nil {
		return nil, err
	}
	updated, rows, err := menusvc.Reorder(ctx, req.ParentId, req.OrderedIds)
	if err != nil {
		return nil, err
	}
	items, err := toItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.ReorderMenusRes{Updated: updated, Rows: items}, nil
}

func toItems(rows []entity.SysMenu) ([]v1.MenuItem, error) {
	items := make([]v1.MenuItem, 0, len(rows))
	for _, row := range rows {
		item, err := toItem(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func toItem(row entity.SysMenu) (v1.MenuItem, error) {
	item, err := convert.MapStruct[v1.MenuItem](row)
	if err != nil {
		return item, err
	}
	item.CommonDto = v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt)
	item.ParentId = convert.Optional(row.ParentId)
	item.Name = row.Name
	item.Path = row.Path
	item.Sort = row.Sort
	item.Visible = row.Visible
	item.Type = row.Type
	item.Icon = convert.Optional(row.Icon)
	item.Perm = convert.Optional(row.Perm)
	return item, nil
}
