// Package department 暴露部门树与成员维护接口。
package department

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/entity"
	deptsvc "stacktpl/server/internal/service/department"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// List 处理全部部门请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) List(ctx context.Context, req *v1.ListDepartmentsReq) (*v1.ListDepartmentsRes, error) {
	if _, err := guard.Require(ctx,
		"page:settings_departments:view",
		"page:settings_users:view",
		"page:settings_data_scope:view",
		"page:task_close:view",
		"page:demo_grid:view",
	); err != nil {
		return nil, err
	}
	rows, err := deptsvc.Tree(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.DepartmentItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return &v1.ListDepartmentsRes{Rows: items}, nil
}

// Create 处理新增部门请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Create(ctx context.Context, req *v1.CreateDepartmentReq) (*v1.DepartmentRes, error) {
	identity, err := guard.Require(ctx, "sys:department:add")
	if err != nil {
		return nil, err
	}
	row, err := deptsvc.Create(ctx, identity.ID, req.ParentId, req.Name, req.Remark)
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

// Update 处理修改部门请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Update(ctx context.Context, req *v1.UpdateDepartmentReq) (*v1.DepartmentRes, error) {
	identity, err := guard.Require(ctx, "sys:department:edit")
	if err != nil {
		return nil, err
	}
	row, err := deptsvc.Update(ctx, identity.ID, req.Id, req.ParentId, req.Name, req.Status == 1, req.Remark)
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

// Remove 处理删除部门请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Remove(ctx context.Context, req *v1.RemoveDepartmentReq) (*v1.SuccessRes, error) {
	identity, err := guard.Require(ctx, "sys:department:remove")
	if err != nil {
		return nil, err
	}
	if err := deptsvc.Remove(ctx, req.Id, identity.ID); err != nil {
		return nil, err
	}
	return &v1.SuccessRes{Success: true}, nil
}

// Reorder 处理同级重排请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Reorder(ctx context.Context, req *v1.ReorderDepartmentsReq) (*v1.ReorderDepartmentsRes, error) {
	if _, err := guard.Require(ctx, "sys:department:sort"); err != nil {
		return nil, err
	}
	updated, err := deptsvc.Reorder(ctx, req.ParentId, req.OrderedIds)
	if err != nil {
		return nil, err
	}
	return &v1.ReorderDepartmentsRes{Updated: updated}, nil
}

// Members 处理部门成员请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Members(ctx context.Context, req *v1.DepartmentMembersReq) (*v1.DepartmentMembersRes, error) {
	if _, err := guard.Require(ctx, "page:settings_departments:view"); err != nil {
		return nil, err
	}
	rows, err := deptsvc.Members(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	items := make([]v1.DepartmentMember, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.DepartmentMember{
			Id:        row.ID,
			UserId:    row.UserID,
			UserName:  row.UserName,
			UserEmail: row.UserEmail,
			RoleNames: row.RoleNames,
		})
	}
	return &v1.DepartmentMembersRes{Rows: items}, nil
}

// AddMember 处理加入部门请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) AddMember(ctx context.Context, req *v1.AddDepartmentMemberReq) (*v1.SuccessRes, error) {
	identity, err := guard.Require(ctx, "sys:department:member")
	if err != nil {
		return nil, err
	}
	if err := deptsvc.AddMember(ctx, req.Id, req.UserId, identity.ID); err != nil {
		return nil, err
	}
	return &v1.SuccessRes{Success: true}, nil
}

// RemoveMember 处理移出部门请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) RemoveMember(ctx context.Context, req *v1.RemoveDepartmentMemberReq) (*v1.SuccessRes, error) {
	if _, err := guard.Require(ctx, "sys:department:member"); err != nil {
		return nil, err
	}
	if err := deptsvc.RemoveMember(ctx, req.Id, req.UserId); err != nil {
		return nil, err
	}
	return &v1.SuccessRes{Success: true}, nil
}

func toItem(row entity.SysDept) v1.DepartmentItem {
	return v1.DepartmentItem{
		CommonDto: v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ParentId:  convert.Optional(row.ParentId),
		Name:      row.Name,
		Sort:      row.Sort,
		Remark:    convert.Optional(row.Remark),
	}
}
