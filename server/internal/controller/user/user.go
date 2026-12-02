// Package user 暴露用户分页、维护与角色查询接口。
package user

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/service/authz"
	usersvc "stacktpl/server/internal/service/user"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) Page(ctx context.Context, req *v1.PageUsersReq) (*v1.PageUsersRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	showPhone, err := authz.Allowed(ctx, identity.ID, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	result, err := usersvc.Page(ctx, usersvc.PageInput{
		Keyword:   req.Keyword,
		Page:      req.Page,
		PageSize:  req.PageSize,
		ShowPhone: showPhone,
	})
	if err != nil {
		return nil, err
	}
	return &v1.PageUsersRes{
		Items: toItems(result.Items),
		Total: result.Total,
		Stats: v1.UserStats{Total: result.Stats.Total, Assigned: result.Stats.Assigned},
	}, nil
}

func (c *Controller) List(ctx context.Context, req *v1.ListUsersReq) (*v1.ListUsersRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	showPhone, err := authz.Allowed(ctx, identity.ID, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	rows, err := usersvc.List(ctx, showPhone)
	if err != nil {
		return nil, err
	}
	return &v1.ListUsersRes{Rows: toItems(rows)}, nil
}

func (c *Controller) Create(ctx context.Context, req *v1.CreateUserReq) (*v1.CreateUserRes, error) {
	identity, err := guard.Require(ctx, "sys:user:add")
	if err != nil {
		return nil, err
	}
	row, err := usersvc.Create(ctx, req.Name, req.Email, req.Password, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.CreateUserRes{Id: row.Id, Name: row.Name, Email: row.Email}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UpdateUserReq) (*v1.UpdateUserRes, error) {
	identity, err := guard.Require(ctx, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	callerAdmin, err := authz.IsAdmin(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	if err = usersvc.Update(ctx, usersvc.UpdateInput{
		ID:            req.Id,
		Name:          req.Name,
		Email:         req.Email,
		Phone:         req.Phone,
		Image:         req.Image,
		EmailVerified: req.EmailVerified,
		RoleIDs:       req.RoleIds,
		DepartmentIDs: req.DepartmentIds,
		CallerID:      identity.ID,
		CallerIsAdmin: callerAdmin,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateUserRes{
		Id:            req.Id,
		Name:          req.Name,
		Email:         req.Email,
		RoleIds:       req.RoleIds,
		DepartmentIds: req.DepartmentIds,
	}, nil
}

func (c *Controller) Remove(ctx context.Context, req *v1.RemoveUsersReq) (*v1.RemoveUsersRes, error) {
	identity, err := guard.Require(ctx, "sys:user:remove")
	if err != nil {
		return nil, err
	}
	callerAdmin, err := authz.IsAdmin(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	removed, err := usersvc.Remove(ctx, req.Ids, identity.ID, callerAdmin)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveUsersRes{Removed: removed}, nil
}

func (c *Controller) Roles(ctx context.Context, req *v1.UserRolesReq) (*v1.UserRolesRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	rows, err := usersvc.Roles(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	items := make([]v1.UserRoleItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.UserRoleItem{RoleId: row.RoleID, RoleName: row.RoleName})
	}
	return &v1.UserRolesRes{Rows: items}, nil
}

func toItems(rows []usersvc.Row) []v1.UserItem {
	items := make([]v1.UserItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return items
}

func toItem(row usersvc.Row) v1.UserItem {
	user := row.User
	return v1.UserItem{
		Id:              user.Id,
		Name:            user.Name,
		Email:           user.Email,
		Phone:           optional(user.Phone),
		EmailVerified:   user.EmailVerified == 1,
		Image:           optional(user.Image),
		CreatedAt:       timeString(user.CreatedAt),
		UpdatedAt:       timeString(user.UpdatedAt),
		DepartmentIds:   row.DepartmentIDs,
		DepartmentNames: row.DepartmentNames,
		RoleIds:         row.RoleIDs,
		RoleNames:       row.RoleNames,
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
