// Package task 的填报 Excel 导入导出。
//
// 安全与契约：
//   - 只接受私有桶、file_status=1、扩展名 xlsx、大小 ≤5 MB 的对象；
//   - 读取走 storage.GetObject 并带大小上限，防止对象存储返回超大内容；
//   - Excel 必须严格匹配模板契约（sheet 名、数据起始行、表头），
//     解析失败统一转 400 并返回 issues，不把底层 xlsx 错误直接透出；
//   - 导出模板时样例行只用于推导样式，不输出数据行。
//
// 权限：任务导出要求可读；Excel 导入要求可编辑（创建人/执行人）且无子任务；
// 模板预览允许上传者、管理员，或文件被当前用户可见模板引用。
package task

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/reportspec"
	"stacktpl/server/internal/library/storage"
	"stacktpl/server/internal/library/xlsx"
	"stacktpl/server/internal/model/entity"
	filesvc "stacktpl/server/internal/service/file"
	importparse "stacktpl/server/internal/service/importparse"
)

const (
	reportExcelContentType = "xlsx"
	reportTemplateFileName = "填报模板.xlsx"
	reportDataFileName     = "填报数据.xlsx"
)

// ReportFile 是导出的工作簿。
type ReportFile struct {
	FileBase64 string
	FileName   string
}

// ExportTaskReport 导出任务填报;templateOnly 只出空模版。
// 非 Excel 类型按 schema 现生成工作簿；Excel 类型读取模板与所有已提交子文件，
// 通过 xlsx.MergeExcelWorkbooks 合并且不修改模板原有格式。
func ExportTaskReport(
	ctx context.Context, userID, taskID string, templateOnly bool,
) (*ReportFile, error) {
	task, err := loadReadableTask(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}
	record, err := loadTaskReportRow(ctx, taskID, nil, false)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "任务没有填报")
	}
	binding, schema, _, err := taskReportBindingAndSchema(ctx, nil, task)
	if err != nil {
		return nil, err
	}
	if templateOnly {
		body, name, workbookErr := buildTemplateWorkbook(ctx, schema, reportTemplateFileName)
		if workbookErr != nil {
			return nil, workbookErr
		}
		return &ReportFile{FileBase64: base64.StdEncoding.EncodeToString(body), FileName: name}, nil
	}
	submitted, parentParticipates, composed, err := composeReportView(ctx, nil, task, binding, schema, record)
	if err != nil {
		return nil, err
	}
	if schema.Kind == reportspec.KindExcel {
		config := schema.Excel
		if config == nil {
			return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 填报配置无效")
		}
		snapshot := reportExcelSnapshotOf(
			task.Entity.Id, rawJSONValue(record.Draft), submitted.Children, parentParticipates, submitted.HasChildren,
		)
		fileIDs, _ := snapshot["fileIds"].([]string)
		templateBytes, readErr := readTaskExcelFile(ctx, config.TemplateFileId)
		if readErr != nil {
			return nil, readErr
		}
		children := make([][]byte, 0, len(fileIDs))
		for _, fileID := range fileIDs {
			childBytes, childErr := readTaskExcelFile(ctx, fileID)
			if childErr != nil {
				return nil, childErr
			}
			children = append(children, childBytes)
		}
		merged, mergeErr := xlsx.MergeExcelWorkbooks(
			templateBytes, children, config.SheetName, config.DataStartRow,
		)
		if mergeErr != nil {
			return nil, reportExcelError(mergeErr)
		}
		return &ReportFile{
			FileBase64: base64.StdEncoding.EncodeToString(merged), FileName: reportDataFileName,
		}, nil
	}
	rows := make([]map[string]any, 0, len(composed))
	owners := make([]string, 0, len(composed))
	hasOwners := false
	for _, entry := range composed {
		rows = append(rows, entry.Row)
		owner := ""
		if entry.Owner != nil {
			owner = entry.OwnerName
			hasOwners = true
		} else if submitted.HasChildren {
			owner = entry.OwnerName
			hasOwners = true
		}
		owners = append(owners, owner)
	}
	fileNames, err := attachmentNamesOf(
		ctx,
		reportFamilyFileIDs(schema, rawJSONValue(record.Draft), submitted.Children, nil),
	)
	if err != nil {
		return nil, err
	}
	options := xlsx.CreateOptions{Readable: true, FileNames: fileNames}
	if hasOwners {
		options.Owners = owners
	}
	body, err := xlsx.CreateReportWorkbook(schema, rows, options)
	if err != nil {
		return nil, reportExcelError(err)
	}
	return &ReportFile{
		FileBase64: base64.StdEncoding.EncodeToString(body), FileName: reportDataFileName,
	}, nil
}

// ExportTaskReportTemplate 导出空模板;模板可见即可。
func ExportTaskReportTemplate(
	ctx context.Context, userID, templateID string,
) (*ReportFile, error) {
	_, schema, err := loadVisibleReportTemplate(ctx, userID, templateID)
	if err != nil {
		return nil, err
	}
	body, name, err := buildTemplateWorkbook(ctx, schema, reportTemplateFileName)
	if err != nil {
		return nil, err
	}
	return &ReportFile{FileBase64: base64.StdEncoding.EncodeToString(body), FileName: name}, nil
}

// PreviewTaskReportExcel 解析任务上报的 Excel;只有创建人/执行人且无子任务时可导入。
// 父任务禁止整表导入：其数据应来自子任务提交，整表写会绕过汇总口径。
func PreviewTaskReportExcel(
	ctx context.Context, userID, taskID, fileBase64 string,
) (*xlsx.PreviewResult, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if !canEditReport(task, userID) {
		return nil, gerror.NewCode(consts.CodeForbidden, "只有任务创建人或当前执行人可以导入")
	}
	hasChildren, err := hasChildTasks(ctx, nil, taskID)
	if err != nil {
		return nil, err
	}
	if hasChildren {
		return nil, gerror.NewCode(consts.CodeBadRequest, "父任务的填报由各执行人提交,不能整表导入")
	}
	record, err := loadTaskReportRow(ctx, taskID, nil, false)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "没有可编辑的填报")
	}
	_, schema, _, err := taskReportBindingAndSchema(ctx, nil, task)
	if err != nil {
		return nil, err
	}
	result, err := previewTaskReportWorkbook(schema, fileBase64)
	if err != nil {
		return nil, reportExcelError(err)
	}
	return result, nil
}

// PreviewTaskReportTemplateExcel 解析模板视角上传的工作簿;模板可见即可。
// 该接口只预览、不落库，供模板作者校验格式。
func PreviewTaskReportTemplateExcel(
	ctx context.Context, userID, templateID, fileBase64 string,
) (*xlsx.PreviewResult, error) {
	_, schema, err := loadVisibleReportTemplate(ctx, userID, templateID)
	if err != nil {
		return nil, err
	}
	result, err := previewTaskReportWorkbook(schema, fileBase64)
	if err != nil {
		return nil, reportExcelError(err)
	}
	return result, nil
}

// previewTaskReportWorkbook 用导入解析引擎解析上传的填报工作簿，再交给填报校验逻辑。
func previewTaskReportWorkbook(schema *reportspec.Schema, fileBase64 string) (*xlsx.PreviewResult, error) {
	workbook, err := importparse.ParseBusinessWorkbookBase64(fileBase64, xlsx.DefaultLimit)
	if err != nil {
		return nil, err
	}
	return xlsx.PreviewReportWorkbookFromSource(schema, xlsx.PreviewWorkbookSource{
		SheetNames: workbook.SheetNames(),
		Rows: func(sheet string) ([][]string, error) {
			found, findErr := workbook.FindSheet(sheet)
			if findErr != nil {
				return nil, findErr
			}
			rows := make([][]string, 0, len(found.Rows))
			for _, row := range found.Rows {
				rows = append(rows, append([]string{}, row.Raw...))
			}
			return rows, nil
		},
	})
}

// buildTemplateWorkbook 只出空模版:Excel 用原模板文件,其余按 schema 现生成。
// Excel 模板会先合并空子集，借此校验 sheet 名与起始行；失败即模板不可用。
func buildTemplateWorkbook(
	ctx context.Context, schema *reportspec.Schema, fileName string,
) ([]byte, string, error) {
	if schema == nil {
		return nil, "", gerror.NewCode(consts.CodeBadRequest, "填报结构不能为空")
	}
	if schema.Kind == reportspec.KindExcel {
		body, err := readTaskExcelFile(ctx, schema.Excel.TemplateFileId)
		if err != nil {
			return nil, "", err
		}
		// 空模板只保留表头,样例行只用于推导样式,不随模板导出。
		merged, err := xlsx.MergeExcelWorkbooks(
			body, nil, schema.Excel.SheetName, schema.Excel.DataStartRow,
		)
		if err != nil {
			return nil, "", reportExcelError(err)
		}
		return merged, fileName, nil
	}
	body, err := xlsx.CreateReportWorkbook(schema, nil, xlsx.CreateOptions{})
	if err != nil {
		return nil, "", reportExcelError(err)
	}
	return body, fileName, nil
}

// loadVisibleReportTemplate 读取模板并校验分享/创建人/管理员可见性。
// 不存在与无权限统一返回 CodeForbidden，避免通过状态码枚举模板 ID。
func loadVisibleReportTemplate(
	ctx context.Context, userID, templateID string,
) (*entity.TcReportTemplate, *reportspec.Schema, error) {
	cols := dao.TcReportTemplate.Columns()
	record, err := dao.TcReportTemplate.Ctx(ctx).
		Where(cols.Id, templateID).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, nil, err
	}
	if record.IsEmpty() {
		return nil, nil, gerror.NewCode(consts.CodeForbidden, "无权使用该填报模板")
	}
	var template entity.TcReportTemplate
	if err = record.Struct(&template); err != nil {
		return nil, nil, err
	}
	admin, err := IsAdmin(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	if template.Shared == 0 && template.CreatorId != userID && !admin {
		return nil, nil, gerror.NewCode(consts.CodeForbidden, "无权使用该填报模板")
	}
	schema, err := reportspec.Parse([]byte(template.Payload))
	if err != nil {
		return nil, nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	return &template, schema, nil
}

// readTaskExcelFile 读取已确认的私有桶 XLSX 对象。
// 三重限制：file_status=1、扩展名 xlsx、大小 ≤5 MB；对象必须位于私有桶，
// 防止模板配置引用公开桶中的任意对象。读取层再次限制长度，抵御元数据与实际
// 对象大小不一致的情况。
func readTaskExcelFile(ctx context.Context, fileID string) ([]byte, error) {
	fileID = strings.TrimSpace(fileID)
	if fileID == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 文件不能为空")
	}
	cols := dao.SysFile.Columns()
	record, err := dao.SysFile.Ctx(ctx).
		Where(cols.Id, fileID).Where(cols.FileStatus, filesvc.FileStatusReady).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 文件不存在、未上传完成或格式不受支持")
	}
	var file entity.SysFile
	if err = record.Struct(&file); err != nil {
		return nil, err
	}
	if strings.ToLower(file.Ext) != reportExcelContentType {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 文件不存在、未上传完成或格式不受支持")
	}
	if file.Size > xlsx.MaxFileBytes {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 文件不能超过 5 MB")
	}
	client, err := storage.Get()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	if file.Bucket != client.Config().BucketPrivate {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 文件不存在、未上传完成或格式不受支持")
	}
	body, err := client.GetObject(ctx, file.Bucket, file.ObjectKey, xlsx.MaxFileBytes)
	if errors.Is(err, storage.ErrObjectTooLarge) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 文件不能超过 5 MB")
	}
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, "读取 Excel 文件失败")
	}
	if len(body) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 文件不存在、未上传完成或格式不受支持")
	}
	return body, nil
}

// attachmentNamesOf 批量解析附件显示名，供导出时写入“附件列”的可读文件名。
func attachmentNamesOf(ctx context.Context, fileIDs []string) (map[string]string, error) {
	files, err := attachmentsByIDs(ctx, fileIDs, false)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(files))
	for _, file := range files {
		names[file.Id] = file.Name
	}
	return names, nil
}

// validateExcelTemplateWorkbook 在事务外校验模板文件可读且目标 sheet/起始行可用。
// 预检不锁行，因此事务内还会再次校验文件归属；这里主要失败在格式/契约问题。
func validateExcelTemplateWorkbook(
	ctx context.Context, actorID string, schema *reportspec.Schema, existing []string,
) error {
	if schema == nil || schema.Kind != reportspec.KindExcel {
		return nil
	}
	if err := assertReportTemplateFile(ctx, nil, actorID, schema, existing); err != nil {
		return err
	}
	body, err := readTaskExcelFile(ctx, schema.Excel.TemplateFileId)
	if err != nil {
		return err
	}
	if err = importparse.ValidateReportWorkbookUpload(
		body, nil, schema.Excel.SheetName, schema.Excel.DataStartRow,
	); err != nil {
		return reportExcelError(err)
	}
	return nil
}

// existingReportTemplateFileIDs 读取模板当前引用的 Excel 文件，用于编辑时放行旧文件。
// 查询失败按无旧文件处理，不阻塞后续归属校验。
func existingReportTemplateFileIDs(ctx context.Context, templateID string) []string {
	cols := dao.TcReportTemplate.Columns()
	record, err := dao.TcReportTemplate.Ctx(ctx).Where(cols.Id, templateID).One()
	if err != nil || record.IsEmpty() {
		return nil
	}
	schema, err := reportspec.Parse([]byte(record[cols.Payload].String()))
	if err != nil || schema.Excel == nil {
		return nil
	}
	return []string{schema.Excel.TemplateFileId}
}

// reportExcelError 把 xlsx 解析错误归一化为 400；已有业务错误码的原样返回。
func reportExcelError(err error) error {
	if err == nil {
		return nil
	}
	if gerror.Code(err).Code() != gcode.CodeNil.Code() {
		return err
	}
	return gerror.NewCode(consts.CodeBadRequest, err.Error())
}

// validateExcelDraftFile 在事务外校验上传的 Excel 结构,避免保存成功、导出才失败。
// 只处理 Excel 种类且 draft 带 fileId 的情况；模板+上传文件做一次内存合并，
// 从而提前发现 sheet 名/表头/起始行不匹配。真正保存仍在事务内重新校验归属。
func validateExcelDraftFile(ctx context.Context, actorID, taskID string, draft any) error {
	record, ok := draft.(map[string]any)
	if !ok {
		return nil
	}
	fileID, _ := record["fileId"].(string)
	if strings.TrimSpace(fileID) == "" {
		return nil
	}
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return err
	}
	if !canEditReport(task, actorID) {
		return gerror.NewCode(consts.CodeForbidden, "只有任务创建人或当前执行人可以填写")
	}
	_, schema, _, err := taskReportBindingAndSchema(ctx, nil, task)
	if err != nil {
		return err
	}
	if schema.Kind != reportspec.KindExcel || schema.Excel == nil {
		return nil
	}
	template, err := readTaskExcelFile(ctx, schema.Excel.TemplateFileId)
	if err != nil {
		return err
	}
	uploaded, err := readTaskExcelFile(ctx, fileID)
	if err != nil {
		return err
	}
	err = importparse.ValidateReportWorkbookUpload(
		template, uploaded, schema.Excel.SheetName, schema.Excel.DataStartRow,
	)
	return reportExcelError(err)
}

// GetTaskReportFileURL 为填报模板的 Excel 预览签地址:
// 允许上传者本人、管理员,或文件被当前用户可见的模板引用。
// 模板引用同时兼容 camelCase/snake_case 两种历史 JSON 键，避免旧模板无法预览。
func GetTaskReportFileURL(ctx context.Context, userID, fileID string) (*FileURLResult, error) {
	fileID = strings.TrimSpace(fileID)
	if fileID == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "文件不能为空")
	}
	fileCols := dao.SysFile.Columns()
	file, err := dao.SysFile.Ctx(ctx).Where(fileCols.Id, fileID).One()
	if err != nil {
		return nil, err
	}
	if file.IsEmpty() || file[fileCols.FileStatus].Int() != filesvc.FileStatusReady {
		return nil, gerror.NewCode(consts.CodeNotFound, "文件不存在或还没上传完成")
	}
	admin, err := IsAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	allowed := admin || file[fileCols.CreatedBy].String() == userID
	if !allowed {
		templateCols := dao.TcReportTemplate.Columns()
		count, countErr := dao.TcReportTemplate.Ctx(ctx).
			WhereNull(templateCols.DeletedAt).
			Where("(json_extract(payload, '$.excel.templateFileId') = ? OR json_extract(payload, '$.excel.template_file_id') = ?)", fileID, fileID).
			Where("(shared = 1 OR creator_id = ?)", userID).
			Count()
		if countErr != nil {
			return nil, countErr
		}
		allowed = count > 0
	}
	if !allowed {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权预览这个文件")
	}
	return fileURLResultOf(ctx, fileID, file, false)
}

// FileURLResult 是任务域文件访问地址与元数据。
type FileURLResult struct {
	URL         string  `json:"url"`
	OriginName  string  `json:"originName"`
	ContentType *string `json:"contentType"`
	Size        int64   `json:"size"`
	Ext         *string `json:"ext"`
}
