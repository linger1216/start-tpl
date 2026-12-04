package task_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	tasksvc "stacktpl/server/internal/service/task"
)

func TestTaskReportExportAndPreview(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "导出填报人")
	outsider := insertTaskUser(t, ctx, "导出局外人")
	fileID := insertOwnedTaskFile(t, ctx, "证明材料.txt", creator)
	schemaMap := map[string]any{
		"id": "exportReport", "kind": "TABLE",
		"fields": []map[string]any{
			{"id": "name", "label": "姓名", "type": "text", "required": true},
			{"id": "count", "label": "数量", "type": "integer"},
			{"id": "tags", "label": "标签", "type": "multiselect", "options": []string{"甲", "乙"}},
			{"id": "files", "label": "附件", "type": "attachment"},
			{"id": "items", "label": "明细", "type": "array", "itemFields": []map[string]any{
				{"id": "label", "label": "名称", "type": "text"},
				{"id": "qty", "label": "数量", "type": "integer"},
			}},
		},
		"rules": []any{},
	}
	schema := reportSchemaJSON(t, "exportReport", "TABLE", schemaMap["fields"].([]map[string]any), nil)
	templateID := insertReportTemplate(t, ctx, "导出模板", creator, false, schema)
	taskID := ids.New()
	insertReportBoundTask(t, ctx, taskID, "导出任务", "", creator, creator, schemaMap, templateID, false)
	cleanupTaskRows(t, ctx, taskID)
	draft, err := json.Marshal([]map[string]any{{
		"name":  "=SUM(1,2)",
		"count": 3,
		"tags":  []string{"甲", "乙"},
		"files": []string{fileID},
		"items": []map[string]any{{"label": "子项", "qty": 2}},
	}})
	if err != nil {
		t.Fatalf("序列化草稿: %v", err)
	}
	insertReportDraftRow(t, ctx, taskID, string(draft))

	file, err := tasksvc.ExportTaskReport(ctx, creator, taskID, false)
	if err != nil {
		t.Fatalf("导出任务填报: %v", err)
	}
	if file.FileName != "填报数据.xlsx" || file.FileBase64 == "" {
		t.Fatalf("导出结果不正确: %+v", file)
	}
	body, err := base64.StdEncoding.DecodeString(file.FileBase64)
	if err != nil {
		t.Fatalf("解析导出文件: %v", err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("打开导出工作簿: %v", err)
	}
	defer book.Close()
	machine, err := book.GetRows("填报")
	if err != nil || len(machine) < 2 {
		t.Fatalf("读取机器表: %v %+v", err, machine)
	}
	if machine[1][0] != "'=SUM(1,2)" || machine[1][1] != "3" || machine[1][2] != "甲;乙" {
		t.Fatalf("机器表公式注入或数组渲染不正确: %+v", machine[1])
	}
	readable, err := book.GetRows("填报(可读)")
	if err != nil || len(readable) < 2 {
		t.Fatalf("读取可读表: %v %+v", err, readable)
	}
	readableText := strings.Join(readable[1], "|")
	if !strings.Contains(readableText, "证明材料.txt") || !strings.Contains(readableText, "甲、乙") ||
		!strings.Contains(readableText, "1) 名称:子项，数量:2") {
		t.Fatalf("可读表内容不正确: %s", readableText)
	}

	preview, err := tasksvc.PreviewTaskReportExcel(ctx, creator, taskID, file.FileBase64)
	if err != nil {
		t.Fatalf("预览导出文件: %v", err)
	}
	rows, ok := preview.Value.([]map[string]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("预览结果不是单行表格: %#v", preview.Value)
	}
	row := rows[0]
	if row["name"] != "'=SUM(1,2)" || row["count"] != float64(3) {
		t.Fatalf("预览字段不正确: %+v", row)
	}
	if tags, ok := row["tags"].([]any); !ok || len(tags) != 2 || tags[0] != "甲" || tags[1] != "乙" {
		t.Fatalf("预览多选不正确: %#v", row["tags"])
	}
	if files, ok := row["files"].([]any); !ok || len(files) != 1 || files[0] != fileID {
		t.Fatalf("预览附件不正确: %#v", row["files"])
	}
	if items, ok := row["items"].([]any); !ok || len(items) != 1 {
		t.Fatalf("预览数组不正确: %#v", row["items"])
	}
	if len(preview.Issues) != 0 {
		t.Fatalf("预览不应有校验错误: %+v", preview.Issues)
	}

	templateFile, err := tasksvc.ExportTaskReport(ctx, creator, taskID, true)
	if err != nil {
		t.Fatalf("导出空模板: %v", err)
	}
	templateBook, err := openBase64Workbook(t, templateFile.FileBase64)
	if err != nil {
		t.Fatalf("打开空模板: %v", err)
	}
	if names := templateBook.GetSheetList(); len(names) != 1 || names[0] != "填报" {
		t.Fatalf("空模板应只有机器表: %+v", names)
	}
	_ = templateBook.Close()

	templateExport, err := tasksvc.ExportTaskReportTemplate(ctx, creator, templateID)
	if err != nil {
		t.Fatalf("导出模板: %v", err)
	}
	templatePreview, err := tasksvc.PreviewTaskReportTemplateExcel(
		ctx, creator, templateID, templateExport.FileBase64,
	)
	if err != nil {
		t.Fatalf("预览模板: %v", err)
	}
	if rows, ok := templatePreview.Value.([]map[string]any); !ok || len(rows) != 0 {
		t.Fatalf("空模板预览应为空表: %#v", templatePreview.Value)
	}

	if _, err = tasksvc.ExportTaskReport(ctx, outsider, taskID, false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人导出应 403: %v", err)
	}
	if _, err = tasksvc.ExportTaskReportTemplate(ctx, outsider, templateID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人导出私有模板应 403: %v", err)
	}
	if _, err = tasksvc.PreviewTaskReportExcel(ctx, outsider, taskID, file.FileBase64); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人预览应 403: %v", err)
	}

	childID := ids.New()
	insertReportBoundTask(t, ctx, childID, "导出子任务", taskID, creator, creator, schemaMap, templateID, false)
	cleanupTaskRows(t, ctx, childID)
	if _, err = tasksvc.PreviewTaskReportExcel(ctx, creator, taskID, file.FileBase64); !taskBadRequest(err) ||
		!strings.Contains(err.Error(), "父任务") {
		t.Fatalf("有子任务的任务不能整表导入: %v", err)
	}
}

func TestExcelTaskReportExportMerge(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "Excel 导出人")
	templateFileID := insertOwnedExcelFile(t, ctx, "模板.xlsx", creator, excelWorkbookBytes(t, "Sheet1", [][]any{
		{"姓名", "数量"}, {"样例", 0},
	}))
	uploadFileID := insertOwnedExcelFile(t, ctx, "填报.xlsx", creator, excelWorkbookBytes(t, "Sheet1", [][]any{
		{"姓名", "数量"}, {"张三", 1},
	}))
	schemaMap := map[string]any{
		"id": "excelExport", "kind": "EXCEL", "fields": []map[string]any{},
		"excel": map[string]any{
			"templateFileId": templateFileID, "sheetName": "Sheet1", "dataStartRow": 2,
		},
	}
	schema := reportSchemaJSON(t, "excelExport", "EXCEL", []map[string]any{}, map[string]any{
		"excel": schemaMap["excel"],
	})
	templateID, err := tasksvc.CreateReportTemplate(ctx, creator, tasksvc.ReportTemplateInput{
		Name: "Excel 导出模板", Payload: schema, Shared: false,
	})
	if err != nil {
		t.Fatalf("创建 Excel 模板: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.TcReportTemplate.Ctx(ctx).
			Where(dao.TcReportTemplate.Columns().Id, templateID).Unscoped().Delete()
	})
	taskID := ids.New()
	insertReportBoundTask(t, ctx, taskID, "Excel 导出任务", "", creator, creator, schemaMap, templateID, false)
	cleanupTaskRows(t, ctx, taskID)
	insertReportDraftRow(t, ctx, taskID, `{"fileId":null}`)
	if _, err = tasksvc.SaveTaskReportDraft(ctx, creator, taskID, tasksvc.ReportDraftInput{
		Revision: 0, Draft: json.RawMessage(`{"fileId":"` + uploadFileID + `"}`),
	}); err != nil {
		t.Fatalf("保存 Excel 填报: %v", err)
	}

	templateFile, err := tasksvc.ExportTaskReport(ctx, creator, taskID, true)
	if err != nil {
		t.Fatalf("导出 Excel 空模板: %v", err)
	}
	templateBook, err := openBase64Workbook(t, templateFile.FileBase64)
	if err != nil {
		t.Fatalf("打开 Excel 空模板: %v", err)
	}
	templateRows, err := templateBook.GetRows("Sheet1")
	_ = templateBook.Close()
	if err != nil || len(templateRows) != 1 {
		t.Fatalf("Excel 空模板应只有表头: %v %+v", err, templateRows)
	}

	file, err := tasksvc.ExportTaskReport(ctx, creator, taskID, false)
	if err != nil {
		t.Fatalf("导出 Excel 填报: %v", err)
	}
	book, err := openBase64Workbook(t, file.FileBase64)
	if err != nil {
		t.Fatalf("打开合并结果: %v", err)
	}
	rows, err := book.GetRows("Sheet1")
	_ = book.Close()
	if err != nil || len(rows) != 2 || rows[1][0] != "张三" || rows[1][1] != "1" {
		t.Fatalf("Excel 合并结果不正确: %v %+v", err, rows)
	}
}

func openBase64Workbook(t *testing.T, value string) (*excelize.File, error) {
	t.Helper()
	body, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	return excelize.OpenReader(bytes.NewReader(body))
}
