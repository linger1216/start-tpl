// Package department 暴露部门树与成员维护接口。
package department

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/model/entity"
	deptsvc "stacktpl/server/internal/service/department"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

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

func (c *Controller) Create(ctx context.Context, req *v1.CreateDepartmentReq) (*v1.DepartmentRes, error) {
	identity, err := guard.Require(ctx, "sys:department:add")
	if err != nil {
		return nil, err
	}
	row, err := deptsvc.Create(ctx, deptsvc.CreateInput{ActorID: identity.ID, ParentID: req.ParentId, Name: req.Name, Remark: req.Remark})
	if err != nil {
		return nil, err
	}
	return &v1.DepartmentRes{Department: toItem(*row)}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UpdateDepartmentReq) (*v1.DepartmentRes, error) {
	identity, err := guard.Require(ctx, "sys:department:edit")
	if err != nil {
		return nil, err
	}
	row, err := deptsvc.Update(ctx, deptsvc.UpdateInput{
		ActorID:  identity.ID,
		ID:       req.Id,
		ParentID: req.ParentId,
		Name:     req.Name,
		Status:   req.Status,
		Remark:   req.Remark,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DepartmentRes{Department: toItem(*row)}, nil
}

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
		Id:         row.Id,
		ParentId:   optional(row.ParentId),
		Name:       row.Name,
		Sort:       row.Sort,
		Status:     row.Status,
		Remark:     optional(row.Remark),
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
