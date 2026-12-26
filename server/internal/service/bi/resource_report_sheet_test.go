package bi

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"

	"stacktpl/server/internal/model/bi"
)

func TestSheetConfigNormalizeAndValidate(t *testing.T) {
	normalized := normalizeSheetConfig(bi.SheetConfig{})
	if normalized.Columns == nil || normalized.Total.Strategies == nil || normalized.Appearance == nil {
		t.Fatalf("空报表配置应补齐空集合: %+v", normalized)
	}
	if len(normalized.Columns) != 0 || len(normalized.Total.Strategies) != 0 || len(normalized.Appearance) != 0 {
		t.Fatalf("补齐后应为空集合: %+v", normalized)
	}
	existing := normalizeSheetConfig(bi.SheetConfig{
		Columns:    []bi.SheetColumnConfig{{ID: "c1"}},
		Total:      bi.SheetTotalConfig{Enabled: true, Strategies: map[string]string{"current": "SUM"}},
		Appearance: map[string]any{"theme": "light"},
	})
	if len(existing.Columns) != 1 || existing.Columns[0].ID != "c1" || !existing.Total.Enabled ||
		existing.Total.Strategies["current"] != "SUM" || existing.Appearance["theme"] != "light" {
		t.Fatalf("已有报表配置不应被覆盖: %+v", existing)
	}

	if err := validateSheetConfig(bi.SheetConfig{}); err == nil || err.Error() != "报表至少需要一列" {
		t.Fatalf("无列报表应报错: %v", err)
	}
	if err := validateSheetConfig(bi.SheetConfig{Columns: []bi.SheetColumnConfig{{ID: "  "}}}); err == nil || err.Error() != "报表列 ID 不能为空" {
		t.Fatalf("列 ID 为空应报错: %v", err)
	}
	if err := validateSheetConfig(bi.SheetConfig{Columns: []bi.SheetColumnConfig{{ID: "c1"}, {ID: "c2"}}}); err != nil {
		t.Fatalf("合法报表配置被拒绝: %v", err)
	}
}

func TestDecodeSheetRecordNormalizesConfig(t *testing.T) {
	record := gdb.Record{
		"id":          gvar.New("sheet-1"),
		"name":        gvar.New("报表"),
		"config_json": gvar.New("{}"),
	}
	item, err := decodeSheetRecord(record)
	if err != nil {
		t.Fatalf("解码报表记录失败: %v", err)
	}
	if item.ID != "sheet-1" || item.Name != "报表" || item.Config.Columns == nil ||
		item.Config.Total.Strategies == nil || item.Config.Appearance == nil {
		t.Fatalf("报表记录解码后配置未归一: %+v", item)
	}
	record["config_json"] = gvar.New("{")
	if _, err = decodeSheetRecord(record); err == nil || !strings.Contains(err.Error(), "报表配置格式无效") {
		t.Fatalf("非法报表配置应报格式错误: %v", err)
	}
}

func TestReportConfigNormalizeValidateAndTruncate(t *testing.T) {
	normalized := normalizeReportConfig(bi.ReportConfig{})
	if normalized.Components == nil || len(normalized.Components) != 0 {
		t.Fatalf("空报告配置应补齐空组件数组: %+v", normalized)
	}
	existing := normalizeReportConfig(bi.ReportConfig{
		Canvas: "grid", Components: []map[string]any{{"type": "text"}}, Width: 1200, Height: 800,
	})
	if existing.Canvas != "grid" || len(existing.Components) != 1 || existing.Width != 1200 || existing.Height != 800 {
		t.Fatalf("已有报告配置不应被覆盖: %+v", existing)
	}

	if err := validateReportConfig(bi.ReportConfig{}); err != nil {
		t.Fatalf("空画布应允许: %v", err)
	}
	for _, canvas := range []string{" grid ", "white", "dot", "transparent"} {
		if err := validateReportConfig(bi.ReportConfig{Canvas: canvas}); err != nil {
			t.Fatalf("受支持画布 %q 被拒绝: %v", canvas, err)
		}
	}
	for _, canvas := range []string{"GRID", "solid", "grid-dark"} {
		if err := validateReportConfig(bi.ReportConfig{Canvas: canvas}); err == nil || !strings.Contains(err.Error(), "不支持的画布类型") {
			t.Fatalf("非法画布 %q 应报错: %v", canvas, err)
		}
	}

	if got := truncateReportName("短名称"); got != "短名称" {
		t.Fatalf("短名称应原样返回: %q", got)
	}
	exact := strings.Repeat("a", 191)
	if got := truncateReportName(exact); got != exact {
		t.Fatalf("191 个字符不应截断: len=%d", len(got))
	}
	over := strings.Repeat("中", 195)
	got := truncateReportName(over)
	if got != strings.Repeat("中", 191) || len([]rune(got)) != 191 {
		t.Fatalf("超长名称应按 rune 截断到 191: runes=%d", len([]rune(got)))
	}
}

func TestNotificationHelpersAndPaths(t *testing.T) {
	cases := map[string]string{
		"report": "/bi/reports", " REPORT ": "/bi/reports",
		"metric": "/bi/shares", "sheet": "/bi/shares", "": "/bi/shares",
	}
	for input, want := range cases {
		if got := biNotificationPath(input); got != want {
			t.Fatalf("biNotificationPath(%q)=%q want %q", input, got, want)
		}
	}

	if got := truncateCommentPreview("  简短评论  "); got != "简短评论" {
		t.Fatalf("短评论应裁剪首尾空白: %q", got)
	}
	exact := strings.Repeat("字", 100)
	if got := truncateCommentPreview(" " + exact + " "); got != exact {
		t.Fatalf("100 个字符评论不应截断: runes=%d", len([]rune(got)))
	}
	long := strings.Repeat("字", 101) + "尾部"
	if got := truncateCommentPreview(long); got != strings.Repeat("字", 100) {
		t.Fatalf("超长评论应截断为前 100 个 rune: runes=%d", len([]rune(got)))
	}
}

func TestImportedKeyAndConnectionHelpers(t *testing.T) {
	if got := importedDataSourceKey(" MySQL ", " ref-1 "); got != "mysql\x00ref-1" {
		t.Fatalf("导入判重键不符: %q", got)
	}
	if got := normalizeSourceType(" PostgreSQL "); got != "postgresql" {
		t.Fatalf("数据源类型归一不符: %q", got)
	}

	connection := normalizeDataSourceConnection(bi.Connection{
		Host: " 127.0.0.1 ", Port: 3306, Database: " app ", Username: " root ", Password: " pass ",
	})
	if connection.Host != "127.0.0.1" || connection.Database != "app" || connection.Username != "root" ||
		connection.Password != " pass " || connection.Port != 3306 {
		t.Fatalf("连接配置清洗不符: %+v", connection)
	}

	valid := bi.Connection{Host: "127.0.0.1", Port: 3306, Database: "app", Username: "root"}
	if err := validateDataSourceConnection(valid); err != nil {
		t.Fatalf("合法连接配置被拒绝: %v", err)
	}
	invalidCases := []struct {
		connection bi.Connection
		wantSub    string
	}{
		{bi.Connection{Port: 3306, Database: "app", Username: "root"}, "数据库主机不能为空"},
		{bi.Connection{Host: "db", Port: 0, Database: "app", Username: "root"}, "端口"},
		{bi.Connection{Host: "db", Port: 3306, Username: "root"}, "数据库名不能为空"},
		{bi.Connection{Host: "db", Port: 3306, Database: "app"}, "用户名不能为空"},
	}
	for _, testCase := range invalidCases {
		if err := validateDataSourceConnection(testCase.connection); err == nil || !strings.Contains(err.Error(), testCase.wantSub) {
			t.Fatalf("非法连接配置应包含 %q: %v", testCase.wantSub, err)
		}
	}
}
