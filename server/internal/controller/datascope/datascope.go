package datascope

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	datascopesvc "stacktpl/server/internal/service/datascope"
	"stacktpl/server/internal/service/permission"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// Resources 处理可配置资源表请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Resources(ctx context.Context, req *v1.DataScopeResourcesReq) (*v1.DataScopeResourcesRes, error) {
	if _, err := guard.Require(ctx, "page:settings_data_scope:view"); err != nil {
		return nil, err
	}
	rows, err := datascopesvc.Resources(ctx)
	if err != nil {
		return nil, err
	}
	items, err := toDataScopeResources(rows)
	if err != nil {
		return nil, err
	}
	return &v1.DataScopeResourcesRes{Rows: items}, nil
}

// Plugins 处理规则可选值域插件请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Plugins(ctx context.Context, req *v1.DataScopePluginsReq) (*v1.DataScopePluginsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_data_scope:view"); err != nil {
		return nil, err
	}
	rows, err := datascopesvc.PluginOptions(ctx)
	if err != nil {
		return nil, err
	}
	items, err := toDataScopePlugins(rows)
	if err != nil {
		return nil, err
	}
	return &v1.DataScopePluginsRes{Rows: items}, nil
}

// ListPolicies 处理数据范围规则请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ListPolicies(ctx context.Context, req *v1.ListDataScopePoliciesReq) (*v1.ListDataScopePoliciesRes, error) {
	if _, err := guard.Require(ctx, "page:settings_data_scope:view"); err != nil {
		return nil, err
	}
	rows, err := datascopesvc.ListPolicies(ctx)
	if err != nil {
		return nil, err
	}
	items, err := toDataScopePolicies(rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListDataScopePoliciesRes{Rows: items}, nil
}

// CreatePolicy 处理新增数据范围规则请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) CreatePolicy(ctx context.Context, req *v1.CreateDataScopePolicyReq) (*v1.CreateDataScopePolicyRes, error) {
	if _, err := guard.Require(ctx, "sys:scope:add"); err != nil {
		return nil, err
	}
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	id, err := datascopesvc.CreatePolicy(ctx, req.Subject, req.Resource, req.Column, req.ValueKey, req.PluginKey, req.Remark, req.Status, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/data-scope/policies", "新增数据范围规则", id, err)
	if err != nil {
		return nil, err
	}
	rows, err := datascopesvc.ListPolicies(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.Id == id {
			item, mapErr := toDataScopePolicy(row)
			if mapErr != nil {
				return nil, mapErr
			}
			return &item, nil
		}
	}
	return nil, gerror.NewCode(consts.CodeNotFound, "新增规则后读取失败")
}

// UpdatePolicy 处理修改数据范围规则请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) UpdatePolicy(ctx context.Context, req *v1.UpdateDataScopePolicyReq) (*v1.UpdateDataScopePolicyRes, error) {
	if _, err := guard.Require(ctx, "sys:scope:edit"); err != nil {
		return nil, err
	}
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	status, demoted, err := datascopesvc.UpdatePolicy(ctx, req.Id, datascopesvc.PolicyUpdate{
		Subject: req.Subject, Resource: req.Resource, Column: req.Column, ValueKey: req.ValueKey,
		PluginKey: req.PluginKey, Remark: req.Remark, Status: req.Status,
	}, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/data-scope/policies", "修改数据范围规则", req.Id, err)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateDataScopePolicyRes{Id: req.Id, Status: status, Demoted: demoted}, nil
}

// RemovePolicies 处理删除数据范围规则请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) RemovePolicies(ctx context.Context, req *v1.RemoveDataScopePoliciesReq) (*v1.RemoveDataScopePoliciesRes, error) {
	if _, err := guard.Require(ctx, "sys:scope:remove"); err != nil {
		return nil, err
	}
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	keys := splitCSV(req.Ids)
	removed, err := datascopesvc.RemovePolicies(ctx, keys, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/data-scope/policies", "删除数据范围规则", strings.Join(keys, ","), err)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDataScopePoliciesRes{Removed: removed}, nil
}

// Preview 处理预览数据范围请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Preview(ctx context.Context, req *v1.PreviewDataScopeReq) (*v1.PreviewDataScopeRes, error) {
	if _, err := guard.Require(ctx, "page:settings_data_scope:view"); err != nil {
		return nil, err
	}
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	targetID := identity.ID
	if req.UserId != "" && req.UserId != identity.ID {
		if _, err = guard.Require(ctx, "sys:scope:edit"); err != nil {
			return nil, err
		}
		targetID = req.UserId
	}
	result, err := datascopesvc.Preview(ctx, targetID, req.Resource, req.RuleId, req.SampleLimit, req.WithRows)
	if err != nil {
		return nil, err
	}
	result.IsMe = targetID == identity.ID
	preview, err := toDataScopePreview(result)
	if err != nil {
		return nil, err
	}
	return &v1.PreviewDataScopeRes{DataScopePreview: preview}, nil
}

// ListPlugins 处理值域插件清单请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ListPlugins(ctx context.Context, req *v1.ListDataPluginsReq) (*v1.ListDataPluginsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_data_plugins:view"); err != nil {
		return nil, err
	}
	custom, err := datascopesvc.CustomPlugins(ctx)
	if err != nil {
		return nil, err
	}
	builtin, err := toDataScopePlugins(datascopesvc.BuiltinPlugins())
	if err != nil {
		return nil, err
	}
	rows, err := toDataScopePluginRows(custom)
	if err != nil {
		return nil, err
	}
	return &v1.ListDataPluginsRes{Builtin: builtin, Custom: rows}, nil
}

// TestPlugin 处理试跑值域插件请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) TestPlugin(ctx context.Context, req *v1.TestDataPluginReq) (*v1.TestDataPluginRes, error) {
	if _, err := guard.Require(ctx, "sys:plugin:test"); err != nil {
		return nil, err
	}
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := datascopesvc.TestPlugin(ctx, identity.ID, req.PluginKey)
	if err != nil {
		return nil, err
	}
	pluginTest, err := toDataScopePluginTest(result)
	if err != nil {
		return nil, err
	}
	return &v1.TestDataPluginRes{DataScopePluginTest: pluginTest}, nil
}

// CreatePlugin 处理新增值域插件请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) CreatePlugin(ctx context.Context, req *v1.CreateDataPluginReq) (*v1.CreateDataPluginRes, error) {
	if _, err := guard.Require(ctx, "sys:plugin:add"); err != nil {
		return nil, err
	}
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	outputs, err := fromDataScopeOutputs(req.OutputValues)
	if err != nil {
		return nil, err
	}
	err = datascopesvc.CreatePlugin(ctx, req.PluginKey, req.Label, outputs, deref(req.Remark), status, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/data-plugins", "新增值域插件", req.PluginKey, err)
	if err != nil {
		return nil, err
	}
	rows, err := datascopesvc.CustomPlugins(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.PluginKey == req.PluginKey {
			item, mapErr := toDataScopePluginRow(row)
			if mapErr != nil {
				return nil, mapErr
			}
			return &item, nil
		}
	}
	return nil, gerror.NewCode(consts.CodeNotFound, "新增插件后读取失败")
}

// UpdatePlugin 处理修改值域插件请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) UpdatePlugin(ctx context.Context, req *v1.UpdateDataPluginReq) (*v1.UpdateDataPluginRes, error) {
	if _, err := guard.Require(ctx, "sys:plugin:edit"); err != nil {
		return nil, err
	}
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	outputs, err := fromDataScopeOutputsPtr(req.OutputValues)
	if err != nil {
		return nil, err
	}
	err = datascopesvc.UpdatePlugin(ctx, req.PluginKey, req.Label, outputs, req.Remark, req.Status, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/data-plugins", "修改值域插件", req.PluginKey, err)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateDataPluginRes{PluginKey: req.PluginKey}, nil
}

// RemovePlugins 处理删除值域插件请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) RemovePlugins(ctx context.Context, req *v1.RemoveDataPluginsReq) (*v1.RemoveDataPluginsRes, error) {
	if _, err := guard.Require(ctx, "sys:plugin:remove"); err != nil {
		return nil, err
	}
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if req.Force {
		admin, err := permission.IsAdmin(ctx, identity.ID)
		if err != nil {
			return nil, err
		}
		if !admin {
			return nil, gerror.NewCode(consts.CodeForbidden, "只有管理员可以强制删除")
		}
	}
	keys := splitCSV(req.PluginKeys)
	removed, err := datascopesvc.RemovePlugins(ctx, keys, req.Force, identity.ID)
	writeAudit(ctx, identity.ID, identity.Name, "/data-plugins", "删除值域插件", strings.Join(keys, ","), err)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDataPluginsRes{Removed: removed}, nil
}

func writeAudit(ctx context.Context, operatorID, operatorName, path, label, target string, actionErr error) {
	audit.Write(ctx, audit.Entry{
		Path: path, Label: label, OperatorID: operatorID, OperatorName: operatorName,
		Target: target, Err: actionErr,
	})
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
