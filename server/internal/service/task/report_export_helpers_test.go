package task

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/reportspec"
)

// TestReportExcelErrorWrapsUnknownAsBadRequest 验证 Excel 解析错误保留已有业务错误码、未知错误归一为 400。
func TestReportExcelErrorWrapsUnknownAsBadRequest(t *testing.T) {
	if got := reportExcelError(nil); got != nil {
		t.Fatalf("nil 错误应原样返回 nil: %v", got)
	}
	badRequest := gerror.NewCode(consts.CodeBadRequest, "模板无效")
	if got := reportExcelError(badRequest); got != badRequest {
		t.Fatalf("已有 400 错误应原样返回: %v", got)
	}
	notFound := gerror.NewCode(consts.CodeNotFound, "模板不存在")
	if got := reportExcelError(notFound); got != notFound || gerror.Code(got).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("已有 404 错误应原样返回: %v", got)
	}
	got := reportExcelError(errors.New("解析工作簿失败"))
	if got == nil || gerror.Code(got).Code() != consts.CodeBadRequest.Code() || got.Error() != "解析工作簿失败" {
		t.Fatalf("未知错误应归一为 400 并保留文案: %v", got)
	}
}

// TestValidateExcelTemplateWorkbookSkipsNonExcelSchema 验证仅 Excel 类型需要校验模板工作簿，其余结构直接放行。
func TestValidateExcelTemplateWorkbookSkipsNonExcelSchema(t *testing.T) {
	ctx := context.Background()
	if err := validateExcelTemplateWorkbook(ctx, "actor-1", nil, nil); err != nil {
		t.Fatalf("nil 结构应跳过校验: %v", err)
	}
	objectSchema := &reportspec.Schema{
		Id: "form", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{{Id: "name", Label: "名称", Type: reportspec.TypeText}},
	}
	if err := validateExcelTemplateWorkbook(ctx, "actor-1", objectSchema, nil); err != nil {
		t.Fatalf("非 Excel 结构应跳过校验: %v", err)
	}
}

// TestValidateExcelDraftFileSkipsNonExcelDraft 验证保存草稿前的 Excel 预检对非对象与空文件句柄直接放行。
func TestValidateExcelDraftFileSkipsNonExcelDraft(t *testing.T) {
	ctx := context.Background()
	for _, draft := range []any{
		"bad", nil, map[string]any{}, map[string]any{"fileId": ""}, map[string]any{"fileId": "  "},
		map[string]any{"fileId": 123},
	} {
		if err := validateExcelDraftFile(ctx, "actor-1", "task-1", draft); err != nil {
			t.Fatalf("草稿 %#v 应跳过 Excel 预检: %v", draft, err)
		}
	}
}

// TestReadTaskExcelFileRejectsBlankID 验证读取 Excel 工作簿对空白文件 ID 直接报 400。
func TestReadTaskExcelFileRejectsBlankID(t *testing.T) {
	for _, fileID := range []string{"", "   "} {
		_, err := readTaskExcelFile(context.Background(), fileID)
		if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "Excel 文件不能为空") {
			t.Fatalf("空白文件 ID %q 应报 400: %v", fileID, err)
		}
	}
}

// TestGetTaskReportFileURLRejectsBlankFileID 验证填报模板文件预览接口对空白文件 ID 直接报 400。
func TestGetTaskReportFileURLRejectsBlankFileID(t *testing.T) {
	for _, fileID := range []string{"", "   "} {
		_, err := GetTaskReportFileURL(context.Background(), "user-1", fileID)
		if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "文件不能为空") {
			t.Fatalf("空白文件 ID %q 应报 400: %v", fileID, err)
		}
	}
}
