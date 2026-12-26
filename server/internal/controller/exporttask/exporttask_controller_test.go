package exporttask

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/convert"
	svc "stacktpl/server/internal/service/exporttask"
)

// TestExportTaskToItemMapping 验证导出任务行到接口项的字段与时间映射
func TestExportTaskToItemMapping(t *testing.T) {
	created := gtime.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	updated := gtime.New(time.Date(2026, 1, 3, 4, 5, 6, 0, time.UTC))
	row := svc.Row{
		Id: "e1", Name: "导出", Resource: "users", Filters: `{"a":"b"}`,
		FileName: "导出.xlsx", FileSize: 123, TaskStatus: svc.StatusSuccess,
		ErrorMessage: "", CreatedAt: created, UpdatedAt: updated,
	}
	item := toItem(row)
	if item.Id != "e1" || item.Name != "导出" || item.Resource != "users" || item.Filters != `{"a":"b"}` ||
		item.FileName != "导出.xlsx" || item.FileSize != 123 || item.TaskStatus != svc.StatusSuccess {
		t.Fatalf("字段映射不正确: %+v", item)
	}
	createdText := convert.TimeString(created)
	updatedText := convert.TimeString(updated)
	if item.CreatedAt == nil || createdText == nil || *item.CreatedAt != *createdText ||
		item.UpdatedAt == nil || updatedText == nil || *item.UpdatedAt != *updatedText {
		t.Fatalf("时间映射不正确: createdAt=%v updatedAt=%v", item.CreatedAt, item.UpdatedAt)
	}
}
