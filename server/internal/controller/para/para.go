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

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func toOptions(options *parasvc.Options) *v1.ParaOptions {
	if options == nil {
		return nil
	}
	values := make([]v1.ParaOption, 0, len(options.Values))
	for _, item := range options.Values {
		values = append(values, v1.ParaOption{Label: item.Label, Value: item.Value})
	}
	return &v1.ParaOptions{Source: options.Source, Values: values, Code: options.Code}
}

func fromOptions(options *v1.ParaOptions) *parasvc.Options {
	if options == nil {
		return nil
	}
	values := make([]parasvc.Option, 0, len(options.Values))
	for _, item := range options.Values {
		values = append(values, parasvc.Option{Label: item.Label, Value: item.Value})
	}
	return &parasvc.Options{Source: options.Source, Values: values, Code: options.Code}
}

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
		items = append(items, v1.ParaItem{
			CommonDto: v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
			Key:       row.ParaKey,
			Value:     row.ParaValue,
			Type:      row.ParaType,
			Group:     convert.Optional(row.ParaGroup),
			Remark:    convert.Optional(row.Remark),
			Editable:  row.Editable == 1,
			Options:   toOptions(row.Options),
		})
	}
	return &v1.ListParamsRes{Rows: items}, nil
}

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
	if err = parasvc.Create(ctx, req.Key, req.Value, req.Type, req.Group, req.Remark, status, editable, fromOptions(req.Options), identity.ID); err != nil {
		return nil, err
	}
	return &v1.CreateParaRes{Key: req.Key}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.ParaUpdateReq) (*v1.ParaUpdateRes, error) {
	identity, err := guard.Require(ctx, "sys:para:edit")
	if err != nil {
		return nil, err
	}
	if err = parasvc.Update(ctx, req.Key, req.Value, req.Type, req.Group, req.Remark, req.Status, req.Editable, fromOptions(req.Options), identity.ID); err != nil {
		return nil, err
	}
	return &v1.ParaUpdateRes{Key: req.Key, Value: req.Value}, nil
}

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
