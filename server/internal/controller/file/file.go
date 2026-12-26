// Package file 暴露文件台账、两阶段上传与访问地址接口。
package file

import (
	"context"
	"stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/convert"
	filesvc "stacktpl/server/internal/service/file"
)

// Controller 承接文件 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// Page 处理文件分页请求。
func (c *Controller) Page(ctx context.Context, req *v1.PageFilesReq) (*v1.PageFilesRes, error) {
	if _, err := guard.Require(ctx, "page:settings_files:view"); err != nil {
		return nil, err
	}
	result, err := filesvc.Page(ctx, req.Keyword, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	items, err := toFileItems(result.Items)
	if err != nil {
		return nil, err
	}
	stats, err := toFileStats(result.Stats)
	if err != nil {
		return nil, err
	}
	return &v1.PageFilesRes{Items: items, Total: result.Total, Stats: stats}, nil
}

// List 处理文件有限列表请求。
func (c *Controller) List(ctx context.Context, req *v1.ListFilesReq) (*v1.ListFilesRes, error) {
	if _, err := guard.Require(ctx, "page:settings_files:view"); err != nil {
		return nil, err
	}
	rows, err := filesvc.List(ctx, req.Keyword, req.Status, req.Limit)
	if err != nil {
		return nil, err
	}
	items, err := toFileItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.ListFilesRes{Rows: items}, nil
}

// Presign 处理签发上传地址请求。
func (c *Controller) Presign(ctx context.Context, req *v1.PresignFileReq) (*v1.PresignFileRes, error) {
	identity, err := guard.Require(ctx, "sys:file:upload")
	if err != nil {
		return nil, err
	}
	result, err := filesvc.Presign(ctx, identity.ID, filesvc.PresignInput{
		Name: req.Name, Size: req.Size, ContentType: req.ContentType, Hash: req.Hash, Kind: req.Kind,
	})
	audit.Write(ctx, audit.Entry{
		Path: "/files/presign", Label: "签发上传地址", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Name, Err: err,
	})
	out, mapErr := toFilePresign(result)
	if mapErr != nil {
		return nil, mapErr
	}
	return out, err
}

// Confirm 处理确认上传请求。
func (c *Controller) Confirm(ctx context.Context, req *v1.ConfirmFileReq) (*v1.ConfirmFileRes, error) {
	identity, err := guard.Require(ctx, "sys:file:upload")
	if err != nil {
		return nil, err
	}
	row, err := filesvc.Confirm(ctx, identity.ID, filesvc.ConfirmInput{
		Bucket: req.Bucket, ObjectKey: req.ObjectKey, Hash: req.Hash,
	})
	audit.Write(ctx, audit.Entry{
		Path: "/files/confirm", Label: "确认上传", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.ObjectKey, Err: err,
	})
	item, mapErr := toFileItemPtr(row)
	if mapErr != nil {
		return nil, mapErr
	}
	return item, err
}

// URL 处理文件访问地址请求。
func (c *Controller) URL(ctx context.Context, req *v1.FileURLReq) (*v1.FileURLRes, error) {
	if _, err := guard.Require(ctx, "page:settings_files:view"); err != nil {
		return nil, err
	}
	result, err := filesvc.URL(ctx, req.Id, req.Download)
	if err != nil {
		return nil, err
	}
	return toFileURL(result)
}

// Rename 处理重命名请求。
func (c *Controller) Rename(ctx context.Context, req *v1.RenameFileReq) (*v1.RenameFileRes, error) {
	identity, err := guard.Require(ctx, "sys:file:edit")
	if err != nil {
		return nil, err
	}
	row, err := filesvc.Rename(ctx, req.Id, req.Name, identity.ID)
	audit.Write(ctx, audit.Entry{
		Path: "/files/" + req.Id, Label: "重命名文件", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Id, Err: err,
	})
	item, mapErr := toFileItemPtr(row)
	if mapErr != nil {
		return nil, mapErr
	}
	return item, err
}

// Remove 处理批量删除请求。
func (c *Controller) Remove(ctx context.Context, req *v1.RemoveFilesReq) (*v1.RemoveFilesRes, error) {
	identity, err := guard.Require(ctx, "sys:file:remove")
	if err != nil {
		return nil, err
	}
	removed, err := filesvc.Remove(ctx, convert.SplitIDs(req.Ids), identity.ID)
	audit.Write(ctx, audit.Entry{
		Path: "/files", Label: "删除文件", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: req.Ids, Err: err,
	})
	if err != nil {
		return nil, err
	}
	return &v1.RemoveFilesRes{Removed: removed}, nil
}
