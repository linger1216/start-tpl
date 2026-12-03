// Package dict 暴露字典维护接口。
package dict

import (
	"context"
	"strings"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	dictsvc "stacktpl/server/internal/service/dict"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

// List 处理字典列表请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) List(ctx context.Context, req *v1.ListDictsReq) (*v1.ListDictsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_dictionary:view"); err != nil {
		return nil, err
	}
	rows, err := dictsvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.DictItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return &v1.ListDictsRes{Rows: items}, nil
}

// Options 处理可选字典(code/name)请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Options(ctx context.Context, req *v1.ListDictOptionsReq) (*v1.ListDictOptionsRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	rows, err := dictsvc.Options(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.DictOptionRef, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.DictOptionRef{Code: row.Code, Name: row.Name})
	}
	return &v1.ListDictOptionsRes{Rows: items}, nil
}

// ByCode 处理按编码读取启用的字典请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ByCode(ctx context.Context, req *v1.DictByCodeReq) (*v1.DictByCodeRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	row, err := dictsvc.ByCode(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

// Create 处理新建字典请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Create(ctx context.Context, req *v1.CreateDictReq) (*v1.CreateDictRes, error) {
	identity, err := guard.Require(ctx, "sys:dict:add")
	if err != nil {
		return nil, err
	}
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	row, err := dictsvc.Create(ctx, req.Code, req.Name, toItems(req.Items), req.Remark, status, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.CreateDictRes{Id: row.Id, Code: row.Code}, nil
}

// Update 处理修改字典请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Update(ctx context.Context, req *v1.UpdateDictReq) (*v1.UpdateDictRes, error) {
	identity, err := guard.Require(ctx, "sys:dict:edit")
	if err != nil {
		return nil, err
	}
	row, err := dictsvc.Update(ctx, req.Code, req.Name, toItems(req.Items), req.Remark, req.Status, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.UpdateDictRes{Code: row.Code}, nil
}

// Remove 处理批量删除字典请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Remove(ctx context.Context, req *v1.RemoveDictsReq) (*v1.RemoveDictsRes, error) {
	identity, err := guard.Require(ctx, "sys:dict:remove")
	if err != nil {
		return nil, err
	}
	removed, err := dictsvc.Remove(ctx, strings.Split(req.Codes, ","), identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDictsRes{Removed: removed}, nil
}

// Import 处理批量导入字典项请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Import(ctx context.Context, req *v1.ImportDictsReq) (*v1.ImportDictsRes, error) {
	identity, err := guard.Require(ctx, "sys:dict:add")
	if err != nil {
		return nil, err
	}
	result, err := dictsvc.Import(ctx, req.Rows, identity.ID)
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
	return &v1.ImportDictsRes{
		Total: result.Total, Created: result.Created, Errors: errors, Duplicates: duplicates,
	}, nil
}

func toItem(row dictsvc.Row) v1.DictItem {
	items := make([]v1.DictValueItem, 0, len(row.Items))
	for _, item := range row.Items {
		items = append(items, v1.DictValueItem{Label: item.Label, Value: item.Value})
	}
	return v1.DictItem{
		CommonDto: v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		Code:      row.Code,
		Name:      row.Name,
		Items:     items,
		Remark:    convert.Optional(row.Remark),
	}
}

func toItems(items []v1.DictValueItem) []dictsvc.Item {
	out := make([]dictsvc.Item, 0, len(items))
	for _, item := range items {
		out = append(out, dictsvc.Item{Label: item.Label, Value: item.Value})
	}
	return out
}
