package task_test

import (
	"bytes"
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/storage"
	"stacktpl/server/internal/model/do"
)

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// excelWorkbookBytes 生成测试用工作簿:每个 []any 是一行。
func excelWorkbookBytes(t *testing.T, sheet string, rows [][]any) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if sheet != "Sheet1" {
		if err := book.SetSheetName("Sheet1", sheet); err != nil {
			t.Fatalf("重命名工作表: %v", err)
		}
	}
	for index, row := range rows {
		axis := "A" + strconv.Itoa(index+1)
		if err := book.SetSheetRow(sheet, axis, &row); err != nil {
			t.Fatalf("写入工作表行: %v", err)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatalf("生成工作簿: %v", err)
	}
	return buffer.Bytes()
}

// insertOwnedExcelFile 把真实 XLSX 写入 MinIO 并登记 sys_file。
func insertOwnedExcelFile(t *testing.T, ctx context.Context, name, uploader string, body []byte) string {
	t.Helper()
	client, err := storage.Get()
	if err != nil {
		t.Skip("未配置 MinIO,跳过 Excel 文件测试")
	}
	id := ids.New()
	bucket := client.Config().BucketPrivate
	objectKey := storage.ObjectKey("xlsx", id, time.Now())
	url, _, err := client.PresignPut(ctx, bucket, objectKey)
	if err != nil {
		t.Fatalf("签发上传地址: %v", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("构造上传请求: %v", err)
	}
	request.Header.Set("Content-Type", xlsxContentType)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("上传 Excel 对象: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		t.Fatalf("上传 Excel 对象失败: %s", response.Status)
	}
	if _, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{
		Id: id, Bucket: bucket, ObjectKey: objectKey, OriginName: name,
		Ext: "xlsx", ContentType: xlsxContentType, Size: int64(len(body)),
		FileStatus: 1, Status: 1, CreatedBy: uploader,
	}).Insert(); err != nil {
		t.Fatalf("登记 Excel 文件: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Remove(ctx, bucket, objectKey)
		_, _ = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, id).Unscoped().Delete()
	})
	return id
}
