// Package user 暴露用户分页、维护与角色查询接口。
package user

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/convert"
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
		Status:    req.Status,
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

func (c *Controller) List(ctx context.Context, req *v1.AllUsersReq) (*v1.ListUsersRes, error) {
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
	auditUser(ctx, identity.ID, identity.Name, "user.create", "新建账号", fmt.Sprintf("%s <%s>", req.Name, req.Email), err)
	if err != nil {
		return nil, err
	}
	return &v1.CreateUserRes{Id: row.Id, Name: row.Name, Email: row.Email}, nil
}

func (c *Controller) Import(ctx context.Context, req *v1.ImportUsersReq) (*v1.ImportUsersRes, error) {
	identity, err := guard.Require(ctx, "sys:user:add")
	if err != nil {
		return nil, err
	}
	if _, err = guard.Require(ctx, "sys:user:edit"); err != nil {
		return nil, err
	}
	callerAdmin, err := authz.IsAdmin(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	result, err := usersvc.Import(ctx, req.Rows, identity.ID, callerAdmin)
	created := 0
	if result != nil {
		created = result.Created
	}
	auditUser(ctx, identity.ID, identity.Name, "user.import", "批量导入账号", fmt.Sprintf("导入 %d 行,成功 %d", len(req.Rows), created), err)
	if err != nil {
		return nil, err
	}
	errors := make([]v1.ImportFeedback, 0, len(result.Errors))
	for _, item := range result.Errors {
		errors = append(errors, v1.ImportFeedback{Index: item.Index, Message: item.Message})
	}
	duplicates := make([]v1.ImportFeedback, 0, len(result.Duplicates))
	for _, item := range result.Duplicates {
		duplicates = append(duplicates, v1.ImportFeedback{Index: item.Index, Message: item.Message})
	}
	return &v1.ImportUsersRes{
		Total:      result.Total,
		Created:    result.Created,
		Errors:     errors,
		Duplicates: duplicates,
	}, nil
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
	err = usersvc.Update(ctx, usersvc.UpdateInput{
		ID:            req.Id,
		Name:          req.Name,
		Email:         req.Email,
		Phone:         req.Phone,
		Image:         req.Image,
		Status:        req.Status,
		EmailVerified: req.EmailVerified,
		RoleIDs:       req.RoleIds,
		DepartmentIDs: req.DepartmentIds,
		CallerID:      identity.ID,
		CallerIsAdmin: callerAdmin,
	})
	auditUser(ctx, identity.ID, identity.Name, "user.update", "修改账号", req.Id, err)
	if err != nil {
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

func (c *Controller) ResetPassword(ctx context.Context, req *v1.ResetUserPasswordReq) (*v1.ResetUserPasswordRes, error) {
	identity, err := guard.Require(ctx, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	callerAdmin, err := authz.IsAdmin(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	err = usersvc.ResetPassword(ctx, req.Id, req.Password, identity.ID, callerAdmin)
	auditUser(ctx, identity.ID, identity.Name, "user.resetPassword", "重置密码", req.Id, err)
	if err != nil {
		return nil, err
	}
	return &v1.ResetUserPasswordRes{Success: true}, nil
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
	idsValue := strings.Split(req.Ids, ",")
	removed, err := usersvc.Remove(ctx, idsValue, identity.ID, callerAdmin)
	auditUser(ctx, identity.ID, identity.Name, "user.remove", "删除账号", req.Ids, err)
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

func auditUser(ctx context.Context, operatorID, operatorName, path, label, target string, actionErr error) {
	ip := ""
	if request := g.RequestFromCtx(ctx); request != nil {
		ip = request.GetClientIp()
	}
	audit.Write(ctx, audit.Entry{
		Path:         path,
		Label:        label,
		OperatorID:   operatorID,
		OperatorName: operatorName,
		IP:           ip,
		Target:       target,
		Err:          actionErr,
	})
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
		CommonDto:       v1.NewCommon(user.Id, user.Status, user.CreatedBy, user.UpdatedBy, user.CreatedAt, user.UpdatedAt),
		Name:            user.Name,
		Email:           user.Email,
		Phone:           convert.Optional(user.Phone),
		EmailVerified:   user.EmailVerified == 1,
		Image:           convert.Optional(user.Image),
		DepartmentIds:   row.DepartmentIDs,
		DepartmentNames: row.DepartmentNames,
		RoleIds:         row.RoleIDs,
		RoleNames:       row.RoleNames,
	}
}
