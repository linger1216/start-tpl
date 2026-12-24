// Package noticetemplate 暴露通知模板维护接口。
package noticetemplate

import (
	"context"
	"encoding/json"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/convert"
	svc "stacktpl/server/internal/service/noticetemplate"
)

type Controller struct{}

func New() *Controller { return &Controller{} }

func toItem(row svc.Row) v1.NoticeTemplateItem {
	return v1.NoticeTemplateItem{
		Id: row.Id, Code: row.Code, Name: row.Name, Title: row.Title, Body: row.Body, Path: row.Path,
		Level: row.Level, Remark: row.Remark, Status: row.Status,
		CreatedAt: convert.TimeString(row.CreatedAt), UpdatedAt: convert.TimeString(row.UpdatedAt),
	}
}

func snapshot(row *svc.Row) string {
	if row == nil {
		return ""
	}
	raw, _ := json.Marshal(map[string]any{
		"code": row.Code, "name": row.Name, "title": row.Title, "body": row.Body,
		"path": row.Path, "level": row.Level, "remark": row.Remark, "status": row.Status,
	})
	return string(raw)
}

func (c *Controller) List(ctx context.Context, req *v1.ListNoticeTemplatesReq) (*v1.ListNoticeTemplatesRes, error) {
	if _, err := guard.Require(ctx, "page:settings_notice_templates:view", "sys:notice:add"); err != nil {
		return nil, err
	}
	rows, err := svc.List(ctx, req.Keyword, req.Status)
	if err != nil {
		return nil, err
	}
	items := make([]v1.NoticeTemplateItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return &v1.ListNoticeTemplatesRes{Rows: items}, nil
}

func (c *Controller) Create(ctx context.Context, req *v1.CreateNoticeTemplateReq) (*v1.CreateNoticeTemplateRes, error) {
	identity, err := guard.Require(ctx, "sys:notice_template:add")
	if err != nil {
		return nil, err
	}
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	row, err := svc.Create(ctx, identity.ID, svc.Input{
		Code: req.Code, Name: req.Name, Title: req.Title, Body: req.Body, Path: req.Path,
		Level: req.Level, Remark: req.Remark, Status: status,
	})
	audit.Write(ctx, audit.Entry{
		Path: "/notice-templates", Label: "新增通知模板", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Code, AfterData: snapshot(row), Err: err,
	})
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UpdateNoticeTemplateReq) (*v1.UpdateNoticeTemplateRes, error) {
	identity, err := guard.Require(ctx, "sys:notice_template:edit")
	if err != nil {
		return nil, err
	}
	before, _ := svc.Get(ctx, req.Id)
	status := 1
	if req.Status != nil {
		status = *req.Status
	}
	row, err := svc.Update(ctx, req.Id, identity.ID, svc.Input{
		Code: req.Code, Name: req.Name, Title: req.Title, Body: req.Body, Path: req.Path,
		Level: req.Level, Remark: req.Remark, Status: status,
	})
	audit.Write(ctx, audit.Entry{
		Path: "/notice-templates/" + req.Id, Label: "编辑通知模板", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Code, BeforeData: snapshot(before), AfterData: snapshot(row), Err: err,
	})
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (c *Controller) Remove(ctx context.Context, req *v1.RemoveNoticeTemplateReq) (*v1.RemoveNoticeTemplateRes, error) {
	identity, err := guard.Require(ctx, "sys:notice_template:remove")
	if err != nil {
		return nil, err
	}
	before, _ := svc.Get(ctx, req.Id)
	err = svc.Remove(ctx, req.Id)
	audit.Write(ctx, audit.Entry{
		Path: "/notice-templates/" + req.Id, Label: "删除通知模板", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Id, BeforeData: snapshot(before), Err: err,
	})
	if err != nil {
		return nil, err
	}
	return &v1.RemoveNoticeTemplateRes{Removed: 1}, nil
}
