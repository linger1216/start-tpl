package datasystem

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 校验窗口范围按数据源类型读取对应配置的分钟数。
func TestSourceWindowDerivesRangeBySourceType(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	httpSource := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{HTTP: &HTTPSource{WindowMinutes: 60}}}
	window := sourceWindow(httpSource, now)
	if window == nil || !window.To.Equal(now) || !window.From.Equal(now.Add(-60*time.Minute)) {
		t.Fatalf("接口窗口不对: %+v", window)
	}
	dbSource := Source{SourceType: SourceTypeDatabase, Config: SourceConfig{Database: &DatabaseSource{WindowMinutes: 15}}}
	window = sourceWindow(dbSource, now)
	if window == nil || !window.From.Equal(now.Add(-15*time.Minute)) {
		t.Fatalf("数据库窗口不对: %+v", window)
	}
	for _, source := range []Source{
		{SourceType: SourceTypeHTTP, Config: SourceConfig{}},
		{SourceType: SourceTypeHTTP, Config: SourceConfig{HTTP: &HTTPSource{WindowMinutes: 0}}},
		{SourceType: SourceTypeDatabase, Config: SourceConfig{Database: &DatabaseSource{WindowMinutes: -1}}},
		{SourceType: SourceTypeExcel, Config: SourceConfig{Excel: &ExcelSource{Sheet: "s"}}},
	} {
		if sourceWindow(source, now) != nil {
			t.Fatalf("未启用窗口应返回 nil: %+v", source)
		}
	}
}

// 校验窗口时间按 datetime、unix、unix_ms 三种格式格式化。
func TestFormatWindowTimeSupportsConfiguredFormats(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 123_000_000, time.Local)
	if got := formatWindowTime(at, "unix"); got != strconv.FormatInt(at.Unix(), 10) {
		t.Fatalf("unix 格式错误: %q", got)
	}
	if got := formatWindowTime(at, "unix_ms"); got != strconv.FormatInt(at.UnixMilli(), 10) {
		t.Fatalf("unix_ms 格式错误: %q", got)
	}
	if got := formatWindowTime(at, "datetime"); got != "2026-01-02 03:04:05" {
		t.Fatalf("datetime 格式错误: %q", got)
	}
	if got := formatWindowTime(at, ""); got != "2026-01-02 03:04:05" {
		t.Fatalf("默认应使用 datetime 格式: %q", got)
	}
}

// 校验窗口行时间与唯一键从嵌套 JSON 字段读取并处理空值。
func TestRecordWindowTimeAndKeyReadNestedValues(t *testing.T) {
	record := map[string]any{
		"meta": map[string]any{"ts": "2026-12-01 10:00:00"},
		"id":   " 7 ",
		"num":  json.Number("8"),
		"ok":   true,
	}
	config := &HTTPSource{WindowColumn: "meta.ts", TimeFormat: "datetime"}
	at, ok := recordWindowTime(record, config)
	want := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	if !ok || !at.Equal(want) {
		t.Fatalf("时间解析错误: %v %v", at, ok)
	}
	if _, ok = recordWindowTime(record, &HTTPSource{WindowColumn: "meta.missing"}); ok {
		t.Fatal("缺少时间字段应失败")
	}
	if _, ok = recordWindowTime(record, &HTTPSource{WindowColumn: "meta.ts", TimeFormat: "unix"}); ok {
		t.Fatal("时间格式不匹配应失败")
	}
	if _, ok = recordWindowTime("not-object", config); ok {
		t.Fatal("非对象行不应解析出时间")
	}
	if key, ok := recordKey(record, "id"); !ok || key != "7" {
		t.Fatalf("唯一键应去除空白: %q %v", key, ok)
	}
	if key, ok := recordKey(record, "num"); !ok || key != "8" {
		t.Fatalf("数字唯一键应转文本: %q %v", key, ok)
	}
	if _, ok := recordKey(record, "missing"); ok {
		t.Fatal("缺少唯一列应失败")
	}
	blank := map[string]any{"id": "   "}
	if _, ok := recordKey(blank, "id"); ok {
		t.Fatal("空白唯一键应失败")
	}
}

// 校验请求地址构造会覆盖粘贴地址里的旧分页与时间参数。
func TestRequestURLReplacesExistingPageAndWindowParams(t *testing.T) {
	config := &HTTPSource{
		URL:            "https://example.com/api?page=9&size=1&start=old&end=old&keep=1",
		PageParam:      "page",
		PageSizeParam:  "size",
		StartTimeParam: "start",
		EndTimeParam:   "end",
		TimeFormat:     "unix",
	}
	window := &timeWindow{From: time.Unix(100, 0), To: time.Unix(200, 0)}
	raw := requestURL(config, 3, 50, window)
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("地址解析失败: %v", err)
	}
	query := parsed.Query()
	if query.Get("page") != "3" || query.Get("size") != "50" || query.Get("start") != "100" || query.Get("end") != "200" || query.Get("keep") != "1" {
		t.Fatalf("查询参数不对: %s", raw)
	}
	if len(query["page"]) != 1 || len(query["start"]) != 1 {
		t.Fatalf("旧参数应被覆盖而非追加: %s", raw)
	}

	noPage := requestURL(&HTTPSource{
		URL: "https://example.com/api?tenant=t1", PageParam: "page", PageSizeParam: "size",
	}, 0, 20, nil)
	parsed, err = url.Parse(noPage)
	if err != nil {
		t.Fatalf("地址解析失败: %v", err)
	}
	if parsed.Query().Get("tenant") != "t1" || parsed.Query().Has("page") || parsed.Query().Has("size") {
		t.Fatalf("page=0 不应加分页参数: %s", noPage)
	}
}

// 校验数据库筛选条件的操作符归一化、值切分与合法性检查。
func TestDatabaseConditionHelpersNormalizeSplitAndValidate(t *testing.T) {
	if got := normalizeDatabaseConditionOperator("  In "); got != "in" {
		t.Fatalf("操作符应转小写去空白: %q", got)
	}
	values := splitDatabaseConditionValues(" 1, 2，3 , ,")
	if len(values) != 3 || values[0] != "1" || values[1] != "2" || values[2] != "3" {
		t.Fatalf("IN 值切分错误: %#v", values)
	}
	if !isDatabaseConditionValueOptional("is_null") || !isDatabaseConditionValueOptional("is_not_null") || isDatabaseConditionValueOptional("=") {
		t.Fatal("空值操作符判断错误")
	}
	valid := []DatabaseCondition{
		{Column: "status", Operator: "=", Value: "1"},
		{Column: "name", Operator: "LIKE", Value: "%张%"},
		{Column: "id", Operator: "in", Value: "1,2"},
		{Column: "deleted_at", Operator: "is_null"},
	}
	for index, condition := range valid {
		if err := validateDatabaseCondition(condition, index); err != nil {
			t.Fatalf("合法条件 %d 不应报错: %v", index, err)
		}
	}
	invalid := []struct {
		condition DatabaseCondition
		want      string
	}{
		{DatabaseCondition{Column: "a-b", Operator: "=", Value: "1"}, "字段只能包含"},
		{DatabaseCondition{Column: "a", Operator: " ", Value: "1"}, "缺少操作符"},
		{DatabaseCondition{Column: "a", Operator: "==", Value: "1"}, "操作符无效"},
		{DatabaseCondition{Column: "a", Operator: "=", Value: " "}, "值不能为空"},
		{DatabaseCondition{Column: "a", Operator: "in", Value: " ,， "}, "值不能为空"},
	}
	for index, item := range invalid {
		err := validateDatabaseCondition(item.condition, index)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("非法条件 %d 应包含 %q，得到 %v", index, item.want, err)
		}
	}
}

// 校验窗口时间解析补充 RFC3339、分钟精度和纯日期等常见格式。
func TestParseWindowTimeAdditionalLayouts(t *testing.T) {
	if _, ok := parseWindowTime("2026-12-01T10:00:00+08:00", "datetime"); !ok {
		t.Fatal("RFC3339 应可解析")
	}
	if at, ok := parseWindowTime("2026-12-01 10:30", "datetime"); !ok || at.Hour() != 10 || at.Minute() != 30 {
		t.Fatalf("分钟精度时间解析错误: %v %v", at, ok)
	}
	if at, ok := parseWindowTime("2026-12-01", "datetime"); !ok || at.Day() != 1 {
		t.Fatalf("纯日期解析错误: %v %v", at, ok)
	}
	if _, ok := parseWindowTime("not-a-number", "unix"); ok {
		t.Fatal("非法 Unix 时间戳应失败")
	}
}
