// Package exporttask 暴露导出任务中心接口。
package exporttask

import (
	"context"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/convert"
	svc "stacktpl/server/internal/service/exporttask"
)

type Controller struct{}

func New() *Controller { return &Controller{} }

func toItem(row svc.Row) v1.ExportTaskItem {
	return v1.ExportTaskItem{
		Id: row.Id, Name: row.Name, Resource: row.Resource, Filters: row.Filters,
		FileName: row.FileName, FileSize: row.FileSize, TaskStatus: row.TaskStatus, ErrorMessage: row.ErrorMessage,
		CreatedAt: convert.TimeString(row.CreatedAt), UpdatedAt: convert.TimeString(row.UpdatedAt),
	}
}

func (c *Controller) List(ctx context.Context, req *v1.ListExportTasksReq) (*v1.ListExportTasksRes, error) {
	if _, err := guard.Require(ctx, "page:settings_transfer:view", "sys:transfer:export"); err != nil {
		return nil, err
	}
	rows, total, err := svc.Page(ctx, req.Keyword, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	items := make([]v1.ExportTaskItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toItem(row))
	}
	return &v1.ListExportTasksRes{Rows: items, Total: total}, nil
}

func (c *Controller) Create(ctx context.Context, req *v1.CreateExportTaskReq) (*v1.CreateExportTaskRes, error) {
	identity, err := guard.Require(ctx, "sys:transfer:export")
	if err != nil {
		return nil, err
	}
	row, err := svc.Create(ctx, identity.ID, svc.CreateInput{Name: req.Name, Resource: req.Resource, Filters: req.Filters})
	audit.Write(ctx, audit.Entry{
		Path: "/export-tasks", Label: "创建导出任务", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Resource + ":" + req.Name, Err: err,
	})
	if err != nil {
		return nil, err
	}
	item := toItem(*row)
	return &item, nil
}

func (c *Controller) Download(ctx context.Context, req *v1.DownloadExportTaskReq) (*v1.DownloadExportTaskRes, error) {
	if _, err := guard.Require(ctx, "page:settings_transfer:view", "sys:transfer:export"); err != nil {
		return nil, err
	}
	url, fileName, err := svc.Download(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.DownloadExportTaskRes{Url: url, FileName: fileName}, nil
}

func (c *Controller) Remove(ctx context.Context, req *v1.RemoveExportTaskReq) (*v1.RemoveExportTaskRes, error) {
	identity, err := guard.Require(ctx, "sys:transfer:remove")
	if err != nil {
		return nil, err
	}
	err = svc.Remove(ctx, req.Id)
	audit.Write(ctx, audit.Entry{
		Path: "/export-tasks/" + req.Id, Label: "删除导出任务", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Id, Err: err,
	})
	if err != nil {
		return nil, err
	}
	return &v1.RemoveExportTaskRes{Removed: 1}, nil
}
