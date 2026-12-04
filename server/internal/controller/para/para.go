// Package para 暴露参数维护接口。
package para

import (
	"context"
	"strings"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	parasvc "stacktpl/server/internal/service/para"
)

// Controller 承接 HTTP 请求，负责权限检查、调用业务服务和组装响应。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller {
	return &Controller{}
}

func toOptions(options *parasvc.Options) (*v1.ParaOptions, error) {
	out, err := convert.MapStructPtr[v1.ParaOptions](options)
	if err != nil || out == nil {
		return out, err
	}
	if out.Values == nil {
		out.Values = []v1.ParaOption{}
	}
	return out, nil
}

func fromOptions(options *v1.ParaOptions) (*parasvc.Options, error) {
	out, err := convert.MapStructPtr[parasvc.Options](options)
	if err != nil || out == nil {
		return out, err
	}
	if out.Values == nil {
		out.Values = []parasvc.Option{}
	}
	return out, nil
}

// List 处理参数列表请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) List(ctx context.Context, req *v1.ListParamsReq) (*v1.ListParamsRes, error) {
	if _, err := guard.Require(ctx, "page:settings_parameters:view"); err != nil {
		return nil, err
	}
	rows, err := parasvc.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]v1.ParaItem, 0, len(rows))
	for _, row := range rows {
		item, mapErr := toItem(row)
		if mapErr != nil {
			return nil, mapErr
		}
		items = append(items, item)
	}
	return &v1.ListParamsRes{Rows: items}, nil
}

func toItem(row parasvc.Row) (v1.ParaItem, error) {
	item, err := convert.MapStruct[v1.ParaItem](row)
	if err != nil {
		return item, err
	}
	// 字段名不一致(para_key → key 等)不能靠 gconv,先转换公共字段再显式覆盖。
	item.CommonDto = v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt)
	item.Key = row.ParaKey
	item.Value = row.ParaValue
	item.Type = row.ParaType
	item.Group = convert.Optional(row.ParaGroup)
	item.Remark = convert.Optional(row.Remark)
	item.Editable = row.Editable == 1
	options, err := toOptions(row.Options)
	if err != nil {
		return item, err
	}
	item.Options = options
	return item, nil
}

// ByKey 处理按键读取参数请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) ByKey(ctx context.Context, req *v1.ParaByKeyReq) (*v1.ParaByKeyRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	value, err := parasvc.ByKey(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	return &v1.ParaByKeyRes{Value: value}, nil
}

// Create 处理新建参数请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Create(ctx context.Context, req *v1.CreateParaReq) (*v1.CreateParaRes, error) {
	identity, err := guard.Require(ctx, "sys:para:add")
	if err != nil {
		return nil, err
	}
	editable := 1
	if req.Editable != nil {
		editable = *req.Editable
	}
	status := req.Status
	if status != 0 && status != 1 {
		status = 1
	}
	options, err := fromOptions(req.Options)
	if err != nil {
		return nil, err
	}
	if err = parasvc.Create(ctx, req.Key, req.Value, req.Type, req.Group, req.Remark, status, editable, options, identity.ID); err != nil {
		return nil, err
	}
	row, err := parasvc.GetByKey(ctx, req.Key)
	if err != nil {
		return nil, err
	}
	item, err := toItem(*row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Update 处理更新参数值请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Update(ctx context.Context, req *v1.ParaUpdateReq) (*v1.ParaUpdateRes, error) {
	identity, err := guard.Require(ctx, "sys:para:edit")
	if err != nil {
		return nil, err
	}
	options, err := fromOptions(req.Options)
	if err != nil {
		return nil, err
	}
	if err = parasvc.Update(ctx, req.Key, req.Value, req.Type, req.Group, req.Remark, req.Status, req.Editable, options, identity.ID); err != nil {
		return nil, err
	}
	return &v1.ParaUpdateRes{Key: req.Key, Value: req.Value}, nil
}

// Remove 处理批量删除参数请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Remove(ctx context.Context, req *v1.RemoveParamsReq) (*v1.RemoveParamsRes, error) {
	identity, err := guard.Require(ctx, "sys:para:remove")
	if err != nil {
		return nil, err
	}
	removed, err := parasvc.Remove(ctx, strings.Split(req.Keys, ","), identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveParamsRes{Removed: removed}, nil
}

// Import 处理批量导入参数请求，权限和业务错误交由统一响应中间件处理。
func (c *Controller) Import(ctx context.Context, req *v1.ImportParamsReq) (*v1.ImportParamsRes, error) {
	identity, err := guard.Require(ctx, "sys:para:add")
	if err != nil {
		return nil, err
	}
	result, err := parasvc.Import(ctx, req.Rows, identity.ID)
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
	return &v1.ImportParamsRes{
		Total: result.Total, Created: result.Created, Errors: errors, Duplicates: duplicates,
	}, nil
}
