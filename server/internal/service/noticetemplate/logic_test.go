package noticetemplate

import (
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
)

// 通知模板入参校验会 trim 字段并拒绝非法编码、路径与级别
func TestValidateNoticeTemplateInput(t *testing.T) {
	clean, err := validate(Input{
		Code: " notice_ok ", Name: " 名称 ", Title: " 标题 ", Body: " 正文 ", Path: " /notices ",
		Level: " info ", Remark: " 备注 ", Status: 0,
	})
	if err != nil {
		t.Fatalf("合法模板不应报错: %v", err)
	}
	if clean.Code != "notice_ok" || clean.Name != "名称" || clean.Title != "标题" || clean.Body != "正文" ||
		clean.Path != "/notices" || clean.Level != "info" || clean.Remark != "备注" || clean.Status != 0 {
		t.Fatalf("字段 trim 或状态保留不正确: %+v", clean)
	}
	for _, level := range []string{"info", "success", "warn", "danger"} {
		got, err := validate(Input{Code: "ok_code", Name: "n", Title: "t", Level: level, Status: 1})
		if err != nil || got.Level != level || got.Status != 1 {
			t.Fatalf("合法级别 %s 应通过: %+v %v", level, got, err)
		}
	}
	illegal := []Input{
		{Code: "1bad", Name: "n", Title: "t", Level: "info"},
		{Code: "bad space", Name: "n", Title: "t", Level: "info"},
		{Code: "ok_code", Name: " ", Title: "t", Level: "info"},
		{Code: "ok_code", Name: "n", Title: " ", Level: "info"},
		{Code: "ok_code", Name: "n", Title: "t", Path: "no-slash", Level: "info"},
		{Code: "ok_code", Name: "n", Title: "t", Level: "bad"},
		{Code: "ok_code", Name: "n", Title: "t", Level: ""},
	}
	for index, input := range illegal {
		if _, err := validate(input); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("非法输入 #%d 应 400,得到 %v", index, err)
		}
	}
	normalized, err := validate(Input{Code: "ok_code", Name: "n", Title: "t", Level: "info", Status: 2})
	if err != nil || normalized.Status != 1 {
		t.Fatalf("状态非 0/1 应归一为启用: %+v %v", normalized, err)
	}
}

// 模板字段集只输出可写列且不含标识与时间戳
func TestNoticeTemplateTemplateFields(t *testing.T) {
	fields := templateFields(Input{
		Code: "ok_code", Name: "名称", Title: "标题", Body: "正文", Path: "/notices",
		Level: "warn", Remark: "备注", Status: 1,
	})
	if len(fields) != 8 {
		t.Fatalf("字段数量不正确: %v", fields)
	}
	if fields["code"] != "ok_code" || fields["name"] != "名称" || fields["title"] != "标题" ||
		fields["body"] != "正文" || fields["path"] != "/notices" || fields["level"] != "warn" ||
		fields["remark"] != "备注" || fields["status"] != 1 {
		t.Fatalf("字段映射不正确: %v", fields)
	}
	for _, key := range []string{"id", "created_at", "updated_at", "created_by", "updated_by"} {
		if _, exists := fields[key]; exists {
			t.Fatalf("字段集不应包含 %s: %v", key, fields)
		}
	}
}

// 模板行映射把数据库记录转换为带时间的行结构
func TestMapNoticeTemplateRow(t *testing.T) {
	record := gdb.Record{
		"id":         gvar.New("tpl1"),
		"code":       gvar.New("notice_ok"),
		"name":       gvar.New("名称"),
		"title":      gvar.New("标题"),
		"body":       gvar.New("正文"),
		"path":       gvar.New("/notices"),
		"level":      gvar.New("info"),
		"remark":     gvar.New("备注"),
		"status":     gvar.New(1),
		"created_at": gvar.New(gtime.New("2026-01-02 03:04:05")),
		"updated_at": gvar.New(gtime.New("2026-01-02 04:05:06")),
	}
	row := mapRow(record)
	if row.Id != "tpl1" || row.Code != "notice_ok" || row.Name != "名称" || row.Title != "标题" ||
		row.Body != "正文" || row.Path != "/notices" || row.Level != "info" || row.Remark != "备注" || row.Status != 1 {
		t.Fatalf("行映射不正确: %+v", row)
	}
	if row.CreatedAt == nil || row.UpdatedAt == nil {
		t.Fatalf("时间字段映射丢失: %+v", row)
	}
	empty := mapRow(gdb.Record{})
	if empty.Id != "" || empty.Status != 0 || empty.CreatedAt != nil {
		t.Fatalf("空记录应返回零值行: %+v", empty)
	}
}
