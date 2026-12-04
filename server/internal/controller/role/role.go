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

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// List 处理全部角色请求，权限和业务错误交由统一响应中间件处理。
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
		item, mapErr := toItem(row.Role, row.MemberCount)
		if mapErr != nil {
			return nil, mapErr
		}
		items = append(items, item)
	}
	return &v1.ListRolesRes{Rows: items}, nil
}

// Create 处理新增角色请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Create(ctx context.Context, req *v1.CreateRoleReq) (*v1.RoleRes, error) {
	identity, err := guard.Require(ctx, "sys:role:add")
	if err != nil {
		return nil, err
	}
	row, err := rolesvc.Create(ctx, req.Name, req.Sort, req.Remark, identity.ID)
	if err != nil {
		return nil, err
	}
	item, err := toItem(*row, 0)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Update 处理修改角色请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Update(ctx context.Context, req *v1.UpdateRoleReq) (*v1.RoleRes, error) {
	identity, err := guard.Require(ctx, "sys:role:edit")
	if err != nil {
		return nil, err
	}
	row, err := rolesvc.Update(ctx, req.Id, req.Name, req.Sort, req.Status == 1, req.Remark, identity.ID)
	if err != nil {
		return nil, err
	}
	item, err := toItem(*row, 0)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Remove 处理批量删除角色请求，权限和业务错误交由统一响应中间件处理。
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

// Users 处理角色成员请求，权限和业务错误交由统一响应中间件处理。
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
		item, err := convert.MapStruct[v1.RoleUserItem](row)
		if err != nil {
			return nil, err
		}
		item.Id = row.ID
		item.UserId = row.UserID
		item.UserName = row.UserName
		item.UserEmail = row.UserEmail
		item.DepartmentNames = row.DepartmentNames
		items = append(items, item)
	}
	return &v1.RoleUsersRes{Rows: items}, nil
}

// AddUser 处理加入角色请求，权限和业务错误交由统一响应中间件处理。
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

// RemoveUser 处理移出角色请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) RemoveUser(ctx context.Context, req *v1.RemoveRoleUserReq) (*v1.RemovedRes, error) {
	identity, err := guard.Require(ctx, "sys:role:user")
	if err != nil {
		return nil, err
	}
	if err := rolesvc.RemoveUser(ctx, req.Id, req.UserId, identity.ID); err != nil {
		return nil, err
	}
	return &v1.RemovedRes{Removed: 1}, nil
}

// MenuIDs 处理角色已授权菜单请求，权限和业务错误交由统一响应中间件处理。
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

// SetMenus 处理全量替换菜单授权请求，权限和业务错误交由统一响应中间件处理。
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

func toItem(row entity.SysRole, memberCount int) (v1.RoleItem, error) {
	item, err := convert.MapStruct[v1.RoleItem](row)
	if err != nil {
		return item, err
	}
	item.CommonDto = v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt)
	item.Name = row.Name
	item.Sort = row.Sort
	item.Remark = convert.Optional(row.Remark)
	item.MemberCount = memberCount
	return item, nil
}
