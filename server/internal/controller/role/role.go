// Package role 暴露角色与授权接口。
package role

import (
	"context"
	"strings"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/entity"
	rolesvc "stacktpl/server/internal/service/role"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) List(ctx context.Context, req *v1.ListRolesReq) (*v1.ListRolesRes, error) {
	if _, err := guard.Require(ctx,
		"page:settings_roles:view",
		"page:settings_users:view",
		"page:settings_departments:view",
		"page:settings_data_scope:view",
	); err != nil {
		return nil, err
	}
	rows, err := rolesvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.RoleItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row.Role, row.MemberCount))
	}
	return &v1.ListRolesRes{Rows: items}, nil
}

func (c *Controller) Create(ctx context.Context, req *v1.CreateRoleReq) (*v1.RoleRes, error) {
	identity, err := guard.Require(ctx, "sys:role:add")
	if err != nil {
		return nil, err
	}
	row, err := rolesvc.Create(ctx, req.Name, req.Sort, req.Remark, identity.ID)
	if err != nil {
		return nil, err
	}
	item := toItem(*row, 0)
	return &item, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UpdateRoleReq) (*v1.RoleRes, error) {
	identity, err := guard.Require(ctx, "sys:role:edit")
	if err != nil {
		return nil, err
	}
	row, err := rolesvc.Update(ctx, req.Id, req.Name, req.Sort, req.Status == 1, req.Remark, identity.ID)
	if err != nil {
		return nil, err
	}
	item := toItem(*row, 0)
	return &item, nil
}

func (c *Controller) Remove(ctx context.Context, req *v1.RemoveRolesReq) (*v1.RemoveRolesRes, error) {
	identity, err := guard.Require(ctx, "sys:role:remove")
	if err != nil {
		return nil, err
	}
	idsValue := strings.Split(req.Ids, ",")
	removed, err := rolesvc.Remove(ctx, idsValue, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveRolesRes{Removed: removed}, nil
}

func (c *Controller) Users(ctx context.Context, req *v1.RoleUsersReq) (*v1.RoleUsersRes, error) {
	if _, err := guard.Require(ctx, "page:settings_roles:view"); err != nil {
		return nil, err
	}
	rows, err := rolesvc.Users(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	items := make([]v1.RoleUserItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.RoleUserItem{
			Id:              row.ID,
			UserId:          row.UserID,
			UserName:        row.UserName,
			UserEmail:       row.UserEmail,
			DepartmentNames: row.DepartmentNames,
		})
	}
	return &v1.RoleUsersRes{Rows: items}, nil
}

func (c *Controller) AddUser(ctx context.Context, req *v1.AddRoleUserReq) (*v1.SuccessRes, error) {
	identity, err := guard.Require(ctx, "sys:role:user")
	if err != nil {
		return nil, err
	}
	if err := rolesvc.AddUser(ctx, req.Id, req.UserId, identity.ID); err != nil {
		return nil, err
	}
	return &v1.SuccessRes{Success: true}, nil
}

func (c *Controller) RemoveUser(ctx context.Context, req *v1.RemoveRoleUserReq) (*v1.SuccessRes, error) {
	if _, err := guard.Require(ctx, "sys:role:user"); err != nil {
		return nil, err
	}
	if err := rolesvc.RemoveUser(ctx, req.Id, req.UserId); err != nil {
		return nil, err
	}
	return &v1.SuccessRes{Success: true}, nil
}

func (c *Controller) MenuIDs(ctx context.Context, req *v1.RoleMenuIdsReq) (*v1.RoleMenuIdsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_roles:view"); err != nil {
		return nil, err
	}
	idsValue, err := rolesvc.MenuIDs(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.RoleMenuIdsRes{Ids: idsValue}, nil
}

func (c *Controller) SetMenus(ctx context.Context, req *v1.SetRoleMenusReq) (*v1.SetRoleMenusRes, error) {
	identity, err := guard.Require(ctx, "sys:role:perm")
	if err != nil {
		return nil, err
	}
	count, err := rolesvc.SetMenus(ctx, req.Id, req.MenuIds, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.SetRoleMenusRes{Count: count}, nil
}

func toItem(row entity.SysRole, memberCount int) v1.RoleItem {
	return v1.RoleItem{
		CommonDto:   v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		Name:        row.Name,
		Sort:        row.Sort,
		Remark:      convert.Optional(row.Remark),
		MemberCount: memberCount,
	}
}
