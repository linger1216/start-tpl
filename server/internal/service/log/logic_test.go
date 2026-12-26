package log

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
)

// 日志时间解析支持 RFC3339、日期时间与纯日期格式
func TestParseLogTimeFormats(t *testing.T) {
	if parsed, err := parseTime("  "); err != nil || parsed != nil {
		t.Fatalf("空白时间应返回 nil: %v %v", parsed, err)
	}
	rfc, err := parseTime("2026-01-02T03:04:05Z")
	if err != nil || rfc == nil || rfc.Time.UTC().Format(time.RFC3339) != "2026-01-02T03:04:05Z" {
		t.Fatalf("RFC3339 解析不正确: %v %v", rfc, err)
	}
	datetime, err := parseTime(" 2026-01-02 03:04:05 ")
	if err != nil || datetime == nil || datetime.Time.Format("2006-01-02 15:04:05") != "2026-01-02 03:04:05" {
		t.Fatalf("日期时间解析不正确: %v %v", datetime, err)
	}
	day, err := parseTime("2026-01-02")
	if err != nil || day == nil || day.Time.Format("2006-01-02") != "2026-01-02" {
		t.Fatalf("纯日期解析不正确: %v %v", day, err)
	}
	if _, err := parseTime("bad-time"); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法时间应 400,得到 %v", err)
	}
}

// 日志记录映射转换文本字段并把空快照归一为 nil
func TestRowFromLogRecord(t *testing.T) {
	record := gdb.Record{
		"id":            gvar.New("l1"),
		"trace_id":      gvar.New("trace-1"),
		"path":          gvar.New("/api/v1/dicts"),
		"label":         gvar.New("新增字典"),
		"type":          gvar.New("mutation"),
		"operator_id":   gvar.New("u1"),
		"operator_name": gvar.New("张三"),
		"ip":            gvar.New("127.0.0.1"),
		"target":        gvar.New("dict:demo"),
		"status":        gvar.New(1),
		"error_code":    gvar.New(""),
		"error_message": gvar.New(""),
		"input":         gvar.New(`{"code":"demo"}`),
		"before_data":   gvar.New(nil),
		"after_data":    gvar.New(`{"name":"新"}`),
		"duration_ms":   gvar.New(12),
		"created_at":    gvar.New(gtime.New("2026-01-02 03:04:05")),
	}
	row := rowFromRecord(record)
	if row.Id != "l1" || row.TraceId != "trace-1" || row.Path != "/api/v1/dicts" || row.Label != "新增字典" ||
		row.Type != "mutation" || row.OperatorId != "u1" || row.OperatorName != "张三" || row.Ip != "127.0.0.1" ||
		row.Target != "dict:demo" || row.Status != 1 || row.Input != `{"code":"demo"}` || row.DurationMs != 12 {
		t.Fatalf("日志行映射不正确: %+v", row)
	}
	if row.ErrorCode != "" || row.ErrorMessage != "" || row.BeforeData != nil {
		t.Fatalf("空文本与空快照应归一: %+v", row)
	}
	if row.AfterData == nil || *row.AfterData != `{"name":"新"}` {
		t.Fatalf("非空快照应保留: %+v", row.AfterData)
	}
	if row.CreatedAt == nil {
		t.Fatal("创建时间映射丢失")
	}
	rows := scanRows([]gdb.Record{record})
	if len(rows) != 1 || rows[0].Id != "l1" {
		t.Fatalf("批量映射不正确: %+v", rows)
	}
	if got := scanRows(nil); got == nil || len(got) != 0 {
		t.Fatalf("空记录集应返回空切片: %#v", got)
	}
	if got := recordText(gdb.Record{"x": gvar.New(nil)}, "x"); got != "" {
		t.Fatalf("nil 文本应返回空串: %q", got)
	}
	if got := recordText(gdb.Record{}, "missing"); got != "" {
		t.Fatalf("缺失字段应返回空串: %q", got)
	}
	if got := optionalText(gdb.Record{"x": gvar.New(" ")}, "x"); got == nil || *got != " " {
		t.Fatalf("空白文本应视为存在: %v", got)
	}
}
