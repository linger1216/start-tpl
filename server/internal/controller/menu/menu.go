// Package menu 暴露菜单的读取与维护接口。
package menu

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/entity"
	authsvc "stacktpl/server/internal/service/auth"
	"stacktpl/server/internal/service/authz"
	menusvc "stacktpl/server/internal/service/menu"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) Mine(ctx context.Context, req *v1.MineMenusReq) (*v1.MineMenusRes, error) {
	identity, err := authsvc.Me(ctx, session.Token(g.RequestFromCtx(ctx)))
	if err != nil {
		return nil, err
	}
	rows, perms, err := authz.MenusFor(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.MineMenusRes{Rows: toItems(rows), Perms: perms}, nil
}

func (c *Controller) List(ctx context.Context, req *v1.ListMenusReq) (*v1.ListMenusRes, error) {
	if _, err := guard.Require(ctx, "page:settings_menus:view", "page:settings_roles:view"); err != nil {
		return nil, err
	}
	rows, err := menusvc.List(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.ListMenusRes{Rows: toItems(rows)}, nil
}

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
	row, err := menusvc.Create(ctx, menusvc.CreateInput{
		ActorID:  identity.ID,
		ParentID: req.ParentId,
		Name:     req.Name,
		Path:     req.Path,
		Icon:     req.Icon,
		Visible:  visible,
		Type:     kind,
		Perm:     req.Perm,
	})
	if err != nil {
		return nil, err
	}
	return &v1.MenuRes{Menu: toItem(*row)}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UpdateMenuReq) (*v1.MenuRes, error) {
	identity, err := guard.Require(ctx, "sys:menu:edit")
	if err != nil {
		return nil, err
	}
	row, err := menusvc.Update(ctx, menusvc.UpdateInput{
		ActorID: identity.ID,
		ID:      req.Id,
		Name:    req.Name,
		Path:    req.Path,
		Icon:    req.Icon,
		Visible: req.Visible,
		Type:    req.Type,
		Perm:    req.Perm,
	})
	if err != nil {
		return nil, err
	}
	return &v1.MenuRes{Menu: toItem(*row)}, nil
}

func (c *Controller) Remove(ctx context.Context, req *v1.RemoveMenuReq) (*v1.RemoveMenuRes, error) {
	identity, err := guard.Require(ctx, "sys:menu:remove")
	if err != nil {
		return nil, err
	}
	if err := menusvc.Remove(ctx, req.Id, identity.ID); err != nil {
		return nil, err
	}
	return &v1.RemoveMenuRes{}, nil
}

func (c *Controller) Reorder(ctx context.Context, req *v1.ReorderMenusReq) (*v1.ReorderMenusRes, error) {
	if _, err := guard.Require(ctx, "sys:menu:sort"); err != nil {
		return nil, err
	}
	updated, rows, err := menusvc.Reorder(ctx, req.ParentId, req.OrderedIds)
	if err != nil {
		return nil, err
	}
	return &v1.ReorderMenusRes{Updated: updated, Rows: toItems(rows)}, nil
}

func toItems(rows []entity.SysMenu) []v1.MenuItem {
	if rows == nil {
		return nil
	}
	items := make([]v1.MenuItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return items
}

func toItem(row entity.SysMenu) v1.MenuItem {
	return v1.MenuItem{
		Id:         row.Id,
		ParentId:   optional(row.ParentId),
		Name:       row.Name,
		Path:       row.Path,
		Icon:       optional(row.Icon),
		Sort:       row.Sort,
		Visible:    row.Visible,
		Type:       row.Type,
		Perm:       optional(row.Perm),
		CreateTime: timeString(row.CreatedAt),
		UpdateTime: timeString(row.UpdatedAt),
	}
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func timeString(value *gtime.Time) *string {
	if value == nil {
		return nil
	}
	text := value.Time.UTC().Format(time.RFC3339)
	return &text
}
