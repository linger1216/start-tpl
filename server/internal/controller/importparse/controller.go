// Package importparse 暴露通用导入解析接口（当前仅内存展示，不落库）。
package importparse

import (
	"context"
	"io"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/xlsx"
	importparsesvc "stacktpl/server/internal/service/importparse"
)

// Controller 承接导入解析 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// ParseWorkbook 接收 multipart 上传的 .xlsx，探测结构并保存解析会话。
func (c *Controller) ParseWorkbook(ctx context.Context, req *v1.ParseImportWorkbookReq) (*v1.ParseImportWorkbookRes, error) {
	if _, err := guard.Require(ctx, "sys:import_parse:parse"); err != nil {
		return nil, err
	}
	upload := g.RequestFromCtx(ctx).GetUploadFile("file")
	if upload == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "请选择 .xlsx 文件")
	}
	if upload.Size > xlsx.ImportParseLimit.FileBytes {
		return nil, gerror.NewCode(consts.CodeBadRequest,
			"Excel 文件不能超过 "+sizeMB(xlsx.ImportParseLimit.FileBytes)+" MB")
	}
	stream, err := upload.Open()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "无法读取上传文件")
	}
	data, err := io.ReadAll(io.LimitReader(stream, xlsx.ImportParseLimit.FileBytes+1))
	_ = stream.Close()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "无法读取上传文件")
	}
	result, err := importparsesvc.ParseUpload(upload.Filename, data)
	if err != nil {
		return nil, err
	}
	return toParseResult(result), nil
}

// PreviewDataset 按用户确认的设置提取结构化数据预览，不视为正式导入。
func (c *Controller) PreviewDataset(ctx context.Context, req *v1.PreviewImportDatasetReq) (*v1.PreviewImportDatasetRes, error) {
	identity, err := guard.Require(ctx, "sys:import_parse:parse")
	if err != nil {
		return nil, err
	}
	settings := make([]importparsesvc.SheetSetting, 0, len(req.Sheets))
	for _, sheet := range req.Sheets {
		settings = append(settings, importparsesvc.SheetSetting{
			Index: sheet.Index, Included: sheet.Included,
			HeaderStartRow: sheet.HeaderStartRow, HeaderEndRow: sheet.HeaderEndRow,
			DataStartRow: sheet.DataStartRow, FillMerged: sheet.FillMerged,
		})
	}
	overrides := make([]importparsesvc.MergeOverride, 0, len(req.MergeOverrides))
	for _, item := range req.MergeOverrides {
		overrides = append(overrides, importparsesvc.MergeOverride{
			SheetIndex: item.SheetIndex, ColumnIndex: item.ColumnIndex,
			Action: item.Action, TargetLabel: item.TargetLabel,
		})
	}
	view, err := importparsesvc.PreviewSession(
		ctx, identity.ID, req.SessionID, settings, req.MergeSheets, req.ExcludeSummaryRows, overrides,
	)
	if err != nil {
		return nil, err
	}
	return toImportParseDatasetView(ctx, view), nil
}

// ConfirmDataset 用户核对数据预览无误后确认开始导入。
func (c *Controller) ConfirmDataset(ctx context.Context, req *v1.ConfirmImportDatasetReq) (*v1.ConfirmImportDatasetRes, error) {
	if _, err := guard.Require(ctx, "sys:import_parse:parse"); err != nil {
		return nil, err
	}
	view, err := importparsesvc.ConfirmDataset(req.DatasetID, req.SheetIndex, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	return toImportParseDatasetView(ctx, view), nil
}

// ExportDataset 把当前解析数据集导出为 Excel 文件（Base64），供前端下载。
func (c *Controller) ExportDataset(ctx context.Context, req *v1.ExportImportDatasetReq) (*v1.ExportImportDatasetRes, error) {
	if _, err := guard.Require(ctx, "sys:import_parse:parse"); err != nil {
		return nil, err
	}
	file, err := importparsesvc.ExportDataset(ctx, req.DatasetID)
	if err != nil {
		return nil, err
	}
	return &v1.ExportImportDatasetRes{FileBase64: file.FileBase64, FileName: file.FileName}, nil
}

// GetDataset 查看内存中已结构化数据集的工作表分页。
func (c *Controller) GetDataset(ctx context.Context, req *v1.GetImportDatasetReq) (*v1.GetImportDatasetRes, error) {
	if _, err := guard.Require(ctx, "page:demo_import_parse:view"); err != nil {
		return nil, err
	}
	view, err := importparsesvc.GetDatasetView(req.DatasetID, req.SheetIndex, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	return toImportParseDatasetView(ctx, view), nil
}

func sizeMB(bytes int64) string {
	return g.NewVar(bytes / (1024 * 1024)).String()
}
