// Package user 暴露用户分页、维护与角色查询接口。
package user

import (
	"context"
	"encoding/json"
	"fmt"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/service/permission"
	usersvc "stacktpl/server/internal/service/user"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// Page 处理用户分页请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Page(ctx context.Context, req *v1.PageUsersReq) (*v1.PageUsersRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	showPhone, err := permission.HasAnyPermission(ctx, identity.ID, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	result, err := usersvc.Page(ctx, req.Keyword, req.Page, req.PageSize, req.Status, showPhone)
	if err != nil {
		return nil, err
	}
	items, err := toItems(result.Items)
	if err != nil {
		return nil, err
	}
	return &v1.PageUsersRes{
		Rows:     items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
		Stats:    v1.UserStats{Total: result.Stats.Total, Assigned: result.Stats.Assigned},
	}, nil
}

// List 处理全部用户请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) List(ctx context.Context, req *v1.AllUsersReq) (*v1.ListUsersRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	showPhone, err := permission.HasAnyPermission(ctx, identity.ID, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	rows, err := usersvc.List(ctx, showPhone)
	if err != nil {
		return nil, err
	}
	items, err := toItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListUsersRes{Rows: items}, nil
}

// Create 处理新建账号请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Create(ctx context.Context, req *v1.CreateUserReq) (*v1.CreateUserRes, error) {
	identity, err := guard.Require(ctx, "sys:user:add")
	if err != nil {
		return nil, err
	}
	row, err := usersvc.Create(ctx, req.Name, req.Email, req.Password, identity.ID)
	writeUserAuditLog(ctx, identity.ID, identity.Name, "user.create", "新建账号", fmt.Sprintf("%s <%s>", req.Name, req.Email), err)
	if err != nil {
		return nil, err
	}
	item, err := toItem(usersvc.Row{User: *row})
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Import 处理批量导入账号请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Import(ctx context.Context, req *v1.ImportUsersReq) (*v1.ImportUsersRes, error) {
	identity, err := guard.Require(ctx, "sys:user:add")
	if err != nil {
		return nil, err
	}
	if _, err = guard.Require(ctx, "sys:user:edit"); err != nil {
		return nil, err
	}
	result, err := usersvc.Import(ctx, req.Rows, identity.ID)
	created := 0
	if result != nil {
		created = result.Created
	}
	writeUserAuditLog(ctx, identity.ID, identity.Name, "user.import", "批量导入账号", fmt.Sprintf("导入 %d 行,成功 %d", len(req.Rows), created), err)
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

// Update 处理修改账号请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Update(ctx context.Context, req *v1.UpdateUserReq) (*v1.UpdateUserRes, error) {
	identity, err := guard.Require(ctx, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	callerAdmin, err := permission.IsAdmin(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	before, _ := usersvc.GetByID(ctx, req.Id, true)
	err = usersvc.Update(
		ctx,
		req.Id, req.Name, req.Email,
		req.Phone, req.Image,
		req.Status,
		req.EmailVerified,
		req.RoleIds, req.DepartmentIds,
		identity.ID,
		callerAdmin,
	)
	after, _ := usersvc.GetByID(ctx, req.Id, true)
	audit.Write(ctx, audit.Entry{
		Path: "user.update", Label: "修改账号", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Id, BeforeData: userSnapshot(before), AfterData: userSnapshot(after), Err: err,
	})
	if err != nil {
		return nil, err
	}
	if after != nil {
		return &v1.UpdateUserRes{
			Id:            after.User.Id,
			Name:          after.User.Name,
			Email:         after.User.Email,
			RoleIds:       convert.NonNilStrings(after.RoleIDs),
			DepartmentIds: convert.NonNilStrings(after.DepartmentIDs),
		}, nil
	}
	return &v1.UpdateUserRes{
		Id:            req.Id,
		Name:          req.Name,
		Email:         req.Email,
		RoleIds:       convert.NonNilStrings(req.RoleIds),
		DepartmentIds: convert.NonNilStrings(req.DepartmentIds),
	}, nil
}

// ResetPassword 处理重置用户密码请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ResetPassword(ctx context.Context, req *v1.ResetUserPasswordReq) (*v1.ResetUserPasswordRes, error) {
	identity, err := guard.Require(ctx, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	callerAdmin, err := permission.IsAdmin(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	err = usersvc.ResetPassword(ctx, req.Id, req.Password, identity.ID, callerAdmin)
	writeUserAuditLog(ctx, identity.ID, identity.Name, "user.resetPassword", "重置密码", req.Id, err)
	if err != nil {
		return nil, err
	}
	return &v1.ResetUserPasswordRes{Success: true}, nil
}

// IssueToken 处理签发演示外链 token请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) IssueToken(ctx context.Context, req *v1.IssueUserTokenReq) (*v1.IssueUserTokenRes, error) {
	identity, err := guard.Require(ctx, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	callerAdmin, err := permission.IsAdmin(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	days := 0
	if req.Days != nil {
		days = *req.Days
	}
	token, expiresAt, err := usersvc.IssueAccessToken(ctx, req.Id, identity.ID, callerAdmin, days)
	writeUserAuditLog(ctx, identity.ID, identity.Name, "user.issueToken", "签发外链令牌", req.Id, err)
	if err != nil {
		return nil, err
	}
	return &v1.IssueUserTokenRes{Token: token, ExpiresAt: convert.TimeString(expiresAt)}, nil
}

// Remove 处理批量删除账号请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Remove(ctx context.Context, req *v1.RemoveUsersReq) (*v1.RemoveUsersRes, error) {
	identity, err := guard.Require(ctx, "sys:user:remove")
	if err != nil {
		return nil, err
	}
	callerAdmin, err := permission.IsAdmin(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	idsValue := convert.SplitIDs(req.Ids)
	removed, err := usersvc.Remove(ctx, idsValue, identity.ID, callerAdmin)
	writeUserAuditLog(ctx, identity.ID, identity.Name, "user.remove", "删除账号", req.Ids, err)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveUsersRes{Removed: removed}, nil
}

// Roles 处理用户的直接角色请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Roles(ctx context.Context, req *v1.UserRolesReq) (*v1.UserRolesRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	rows, err := usersvc.DirectRoles(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	items := make([]v1.UserRoleItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.UserRoleItem{RoleId: row.RoleID, RoleName: row.RoleName})
	}
	return &v1.UserRolesRes{Rows: items}, nil
}

// Unlock 解除用户登录失败锁定。
func (c *Controller) Unlock(ctx context.Context, req *v1.UnlockUserReq) (*v1.UnlockUserRes, error) {
	identity, err := guard.Require(ctx, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	ok, err := usersvc.Unlock(ctx, req.Id)
	writeUserAuditLog(ctx, identity.ID, identity.Name, "user.unlock", "解除账号锁定", req.Id, err)
	if err != nil {
		return nil, err
	}
	return &v1.UnlockUserRes{Success: ok}, nil
}

// Sessions 列出用户登录设备。
func (c *Controller) Sessions(ctx context.Context, req *v1.ListUserSessionsReq) (*v1.ListUserSessionsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_users:view", "sys:user:edit"); err != nil {
		return nil, err
	}
	rows, err := usersvc.Sessions(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	items := make([]v1.UserSessionItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.UserSessionItem{
			Id: row.Id, Ip: row.IP, UserAgent: row.UserAgent,
			CreatedAt: convert.TimeString(row.CreatedAt), ExpiresAt: convert.TimeString(row.ExpiresAt),
			RiskLevel: row.RiskLevel, RiskReasons: row.RiskReasons,
		})
	}
	return &v1.ListUserSessionsRes{Rows: items}, nil
}

// RevokeSessions 强制下线用户全部设备。
func (c *Controller) RevokeSessions(ctx context.Context, req *v1.RevokeUserSessionsReq) (*v1.RevokeUserSessionsRes, error) {
	identity, err := guard.Require(ctx, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	removed, err := usersvc.RevokeAllSessions(ctx, req.Id)
	writeUserAuditLog(ctx, identity.ID, identity.Name, "user.sessions.revoke", "强制下线全部设备", req.Id, err)
	if err != nil {
		return nil, err
	}
	return &v1.RevokeUserSessionsRes{Removed: removed}, nil
}

// RevokeSession 强制下线用户指定设备。
func (c *Controller) RevokeSession(ctx context.Context, req *v1.RevokeUserSessionReq) (*v1.RevokeUserSessionRes, error) {
	identity, err := guard.Require(ctx, "sys:user:edit")
	if err != nil {
		return nil, err
	}
	ok, err := usersvc.RevokeSession(ctx, req.Id, req.SessionId)
	writeUserAuditLog(ctx, identity.ID, identity.Name, "user.session.revoke", "强制下线指定设备", req.SessionId, err)
	if err != nil {
		return nil, err
	}
	return &v1.RevokeUserSessionRes{Success: ok}, nil
}

func userSnapshot(row *usersvc.Row) string {
	if row == nil {
		return ""
	}
	raw, _ := json.Marshal(map[string]any{
		"name": row.User.Name, "email": row.User.Email, "phone": row.User.Phone,
		"image": row.User.Image, "status": row.User.Status, "emailVerified": row.User.EmailVerified,
		"roleIds": row.RoleIDs, "roleNames": row.RoleNames,
		"departmentIds": row.DepartmentIDs, "departmentNames": row.DepartmentNames,
	})
	return string(raw)
}

func writeUserAuditLog(ctx context.Context, operatorID, operatorName, path, label, target string, actionErr error) {
	audit.Write(ctx, audit.Entry{
		Path:         path,
		Label:        label,
		OperatorID:   operatorID,
		OperatorName: operatorName,
		Target:       target,
		Err:          actionErr,
	})
}

func toItems(rows []usersvc.Row) ([]v1.UserItem, error) {
	items := make([]v1.UserItem, 0, len(rows))
	for _, row := range rows {
		item, err := toItem(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func toItem(row usersvc.Row) (v1.UserItem, error) {
	item, err := convert.MapStruct[v1.UserItem](row)
	if err != nil {
		return item, err
	}
	user := row.User
	// gconv 负责同名字段,这里只覆盖 DTO 的公共字段和语义转换。
	item.CommonDto = v1.NewCommon(user.Id, user.Status, user.CreatedBy, user.UpdatedBy, user.CreatedAt, user.UpdatedAt)
	item.Name = user.Name
	item.Email = user.Email
	item.Phone = convert.Optional(user.Phone)
	item.EmailVerified = user.EmailVerified == 1
	item.Image = convert.Optional(user.Image)
	item.DepartmentIds = row.DepartmentIDs
	item.DepartmentNames = row.DepartmentNames
	item.RoleIds = row.RoleIDs
	item.RoleNames = row.RoleNames
	item.LockedUntil = convert.TimeString(row.LockedUntil)
	return item, nil
}
