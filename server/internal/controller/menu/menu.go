// Package menu 暴露当前用户的可见菜单。
package menu

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/library/session"
	authsvc "stacktpl/server/internal/service/auth"
	"stacktpl/server/internal/service/authz"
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
	var items []v1.MenuItem
	if rows != nil {
		items = make([]v1.MenuItem, 0, len(rows))
		for _, row := range rows {
			items = append(items, v1.MenuItem{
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
			})
		}
	}
	return &v1.MineMenusRes{Rows: items, Perms: perms}, nil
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
