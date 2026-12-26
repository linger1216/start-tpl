package noticetemplate

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	svc "stacktpl/server/internal/service/noticetemplate"
)

// 通知模板响应映射会格式化时间并保留空值字段
func TestNoticeTemplateToItem(t *testing.T) {
	created := gtime.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local))
	updated := gtime.New(time.Date(2026, 1, 2, 4, 5, 6, 0, time.Local))
	item := toItem(svc.Row{
		Id: "tpl1", Code: "notice_ok", Name: "模板", Title: "标题", Body: "正文",
		Path: "/notices", Level: "info", Remark: "备注", Status: 1,
		CreatedAt: created, UpdatedAt: updated,
	})
	if item.Id != "tpl1" || item.Code != "notice_ok" || item.Name != "模板" || item.Title != "标题" ||
		item.Body != "正文" || item.Path != "/notices" || item.Level != "info" || item.Remark != "备注" || item.Status != 1 {
		t.Fatalf("模板字段映射不正确: %+v", item)
	}
	if item.CreatedAt == nil || *item.CreatedAt != created.Time.UTC().Format(time.RFC3339) ||
		item.UpdatedAt == nil || *item.UpdatedAt != updated.Time.UTC().Format(time.RFC3339) {
		t.Fatalf("时间字段格式化不正确: %+v", item)
	}
	empty := toItem(svc.Row{Id: "tpl2"})
	if empty.CreatedAt != nil || empty.UpdatedAt != nil {
		t.Fatalf("空时间应返回 nil: %+v", empty)
	}
}

// 通知模板审计快照序列化字段并在空行时返回空串
func TestNoticeTemplateSnapshot(t *testing.T) {
	if got := snapshot(nil); got != "" {
		t.Fatalf("nil 行快照应为空串: %q", got)
	}
	raw := snapshot(&svc.Row{
		Id: "tpl1", Code: "notice_ok", Name: "模板", Title: "标题", Body: "正文",
		Path: "/notices", Level: "info", Remark: "备注", Status: 1,
	})
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("快照应为合法 JSON: %v raw=%s", err, raw)
	}
	if parsed["code"] != "notice_ok" || parsed["name"] != "模板" || parsed["title"] != "标题" ||
		parsed["body"] != "正文" || parsed["path"] != "/notices" || parsed["level"] != "info" ||
		parsed["remark"] != "备注" || parsed["status"] != float64(1) {
		t.Fatalf("快照字段不正确: %v", parsed)
	}
	if _, exists := parsed["id"]; exists {
		t.Fatalf("快照不应包含 id: %v", parsed)
	}
}
