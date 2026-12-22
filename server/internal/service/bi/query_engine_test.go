package bi

import (
	"math"
	"strings"
	"testing"
	"time"

	"stacktpl/server/internal/model/bi"
)

func floatValue(t *testing.T, value *float64, label string) float64 {
	t.Helper()
	if value == nil {
		t.Fatalf("%s 不应为 nil", label)
	}
	return *value
}

func assertFloatNear(t *testing.T, got, want float64, label string) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("%s 期望 %v,实际 %v", label, want, got)
	}
}

func TestParseMetricDate(t *testing.T) {
	day, err := parseMetricDate("2026-01-02")
	if err != nil || formatMetricDay(day) != "2026-01-02" {
		t.Fatalf("YYYY-MM-DD: %v %v", day, err)
	}
	fromRFC, err := parseMetricDate("2026-01-02T15:30:00Z")
	if err != nil || formatMetricDay(fromRFC) != "2026-01-02" {
		t.Fatalf("RFC3339: %v %v", fromRFC, err)
	}
	offset, err := parseMetricDate("2026-01-02T23:30:00-05:00")
	if err != nil || formatMetricDay(offset) != "2026-01-03" {
		t.Fatalf("带偏移 RFC3339 应按 UTC 归一: %v %v", offset, err)
	}
	for _, invalid := range []string{"", "2026/01/02", "2026-02-30", "not-a-date"} {
		if _, err = parseMetricDate(invalid); err == nil {
			t.Fatalf("非法时间 %q 应报错", invalid)
		}
	}
	if metricDayStart(day) != "2026-01-02 00:00:00" || metricDayEnd(day) != "2026-01-02 23:59:59" {
		t.Fatalf("日期起止格式不符: %q %q", metricDayStart(day), metricDayEnd(day))
	}
}

func TestShiftMetricRange(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	lyStart, lyEnd := shiftMetricRange(start, end, bi.VariantLY)
	if formatMetricDay(lyStart) != "2025-01-01" || formatMetricDay(lyEnd) != "2025-01-31" {
		t.Fatalf("去年同期不符: %s %s", formatMetricDay(lyStart), formatMetricDay(lyEnd))
	}
	lpStart, lpEnd := shiftMetricRange(start, end, bi.VariantLP)
	if formatMetricDay(lpStart) != "2025-12-01" || formatMetricDay(lpEnd) != "2025-12-31" {
		t.Fatalf("上一周期不符: %s %s", formatMetricDay(lpStart), formatMetricDay(lpEnd))
	}
	singleStart := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	lpStart, lpEnd = shiftMetricRange(singleStart, singleStart, bi.VariantLP)
	if formatMetricDay(lpStart) != "2026-03-09" || formatMetricDay(lpEnd) != "2026-03-09" {
		t.Fatalf("单日上一周期不符: %s %s", formatMetricDay(lpStart), formatMetricDay(lpEnd))
	}
}

func TestApplyGroupMappingRows(t *testing.T) {
	columns := []string{"g0", "val"}
	rows := [][]any{{"a", int64(10)}, {"b", int64(20)}, {"d", int64(5)}}
	rules := []bi.GroupMappingRow{
		{Source: "a", Target: "华东"},
		{Source: "b", Target: "华东"},
		{Source: "c", Target: "华南"},
	}

	filled := applyGroupMappingRows(columns, rows, rules, 0, true)
	if len(filled) != 3 {
		t.Fatalf("补齐后应有 3 行: %v", filled)
	}
	if filled[0][0] != "华东" || toFloat64(filled[0][1]) != 30 {
		t.Fatalf("归并求和错误: %v", filled[0])
	}
	if filled[1][0] != "d" || toFloat64(filled[1][1]) != 5 {
		t.Fatalf("未命中映射应保留原值: %v", filled[1])
	}
	if filled[2][0] != "华南" || toFloat64(filled[2][1]) != 0 {
		t.Fatalf("缺失目标应补 0: %v", filled[2])
	}

	noFill := applyGroupMappingRows(columns, rows, rules, 0, false)
	if len(noFill) != 2 || noFill[1][0] != "d" {
		t.Fatalf("不补齐模式不应有缺失目标行: %v", noFill)
	}

	emptyFilled := applyGroupMappingRows(columns, nil, rules, 0, true)
	if len(emptyFilled) != 2 || emptyFilled[0][0] != "华东" || emptyFilled[1][0] != "华南" {
		t.Fatalf("空结果集补齐不符: %v", emptyFilled)
	}
	if empty := applyGroupMappingRows(columns, nil, rules, 0, false); len(empty) != 0 {
		t.Fatalf("空结果集不补齐应为空: %v", empty)
	}

	multiColumns := []string{"g0", "g1", "val"}
	multiRows := [][]any{{"a", "x", int64(10)}, {"b", "x", int64(20)}, {"a", "y", int64(5)}}
	merged := applyGroupMappingRows(multiColumns, multiRows, rules, 0, false)
	if len(merged) != 2 {
		t.Fatalf("多分组映射应保留两个组合: %v", merged)
	}
	if merged[0][0] != "华东" || merged[0][1] != "x" || toFloat64(merged[0][2]) != 30 {
		t.Fatalf("多分组映射求和错误: %v", merged[0])
	}
	if merged[1][0] != "华东" || merged[1][1] != "y" || toFloat64(merged[1][2]) != 5 {
		t.Fatalf("多分组映射第二组错误: %v", merged[1])
	}
}

func TestComputeVariantRows(t *testing.T) {
	currentRows := [][]any{{"华东", []byte("100")}, {"华南", int64(50)}}
	lyRows := [][]any{{"华东", int64(90)}, {"华南", int64(0)}}
	lpRows := [][]any{{"华东", int64(95)}, {"华南", int64(40)}}

	rows := computeVariantRows(currentRows, lyRows, lpRows, 1)
	if len(rows) != 2 {
		t.Fatalf("应有 2 行: %v", rows)
	}
	east := rows[0]
	assertFloatNear(t, floatValue(t, east.Current, "current"), 100, "current")
	assertFloatNear(t, floatValue(t, east.LY, "ly"), 90, "ly")
	assertFloatNear(t, floatValue(t, east.LP, "lp"), 95, "lp")
	assertFloatNear(t, floatValue(t, east.YoY, "yoy"), 0.111111, "yoy")
	assertFloatNear(t, floatValue(t, east.MoM, "mom"), 0.052632, "mom")
	assertFloatNear(t, floatValue(t, east.Share, "share"), 0.666667, "share")

	south := rows[1]
	if south.Group != "华南" || south.YoY != nil {
		t.Fatalf("分母为 0 时同比应为 null: %+v", south)
	}
	assertFloatNear(t, floatValue(t, south.MoM, "mom"), 0.25, "mom")
	assertFloatNear(t, floatValue(t, south.Share, "share"), 0.333333, "share")

	multi := computeVariantRows([][]any{{"华东", "A", int64(10)}}, nil, nil, 2)
	if len(multi) != 1 || multi[0].Group != "华东"+bi.SEP+"A" {
		t.Fatalf("多分组键应以 SEP 连接: %+v", multi)
	}
	if multi[0].Share == nil || *multi[0].Share != 1 {
		t.Fatalf("单行占比应为 1: %+v", multi[0])
	}
	if multi[0].YoY != nil || multi[0].MoM != nil {
		t.Fatalf("无同期数据时同比环比应为 null: %+v", multi[0])
	}
}

func TestComputeTotalRowByStrategy(t *testing.T) {
	rows := []bi.PreviewRow{
		{
			Group: "A", Current: floatPointer(100), LY: floatPointer(90), LP: floatPointer(95),
			YoY: floatPointer(0.1), MoM: floatPointer(0.2), Share: floatPointer(0.4),
		},
		{
			Group: "B", Current: floatPointer(50), LY: nil, LP: floatPointer(40),
			YoY: floatPointer(0.5), MoM: nil, Share: nil,
		},
	}
	totals := []bi.TotalConfig{
		{Variant: "current", Strategy: "SUM"},
		{Variant: "ly", Strategy: "AVG"},
		{Variant: "lp", Strategy: "COUNT"},
		{Variant: "yoy", Strategy: "MAX"},
		{Variant: "mom", Strategy: "MIN"},
		{Variant: "share", Strategy: "NONE"},
	}
	total := computeTotalRowByStrategy(rows, totals)
	if total.Group != "合计" {
		t.Fatalf("合计行分组名: %q", total.Group)
	}
	assertFloatNear(t, floatValue(t, total.Current, "current SUM"), 150, "current")
	assertFloatNear(t, floatValue(t, total.LY, "ly AVG"), 90, "ly")
	assertFloatNear(t, floatValue(t, total.LP, "lp COUNT"), 2, "lp")
	assertFloatNear(t, floatValue(t, total.YoY, "yoy MAX"), 0.5, "yoy")
	assertFloatNear(t, floatValue(t, total.MoM, "mom MIN"), 0.2, "mom")
	if total.Share != nil {
		t.Fatalf("NONE 策略应为 null: %v", *total.Share)
	}

	empty := computeTotalRowByStrategy(nil, totals)
	if empty.Group != "合计" || empty.Current != nil || empty.LY != nil {
		t.Fatalf("空行合计应全为 null: %+v", empty)
	}
	missing := computeTotalRowByStrategy(rows, []bi.TotalConfig{{Variant: "current", Strategy: "SUM"}})
	if missing.Current == nil || missing.LY != nil {
		t.Fatalf("未配置策略的变体应为 null: %+v", missing)
	}
}

func TestBuildDefaultTotalRow(t *testing.T) {
	rows := []bi.PreviewRow{
		{Group: "A", Current: floatPointer(100), LY: floatPointer(90), LP: floatPointer(95)},
		{Group: "B", Current: floatPointer(50), LY: floatPointer(0), LP: floatPointer(40)},
	}
	total := buildDefaultTotalRow(rows)
	assertFloatNear(t, floatValue(t, total.Current, "current"), 150, "current")
	assertFloatNear(t, floatValue(t, total.LY, "ly"), 90, "ly")
	assertFloatNear(t, floatValue(t, total.LP, "lp"), 135, "lp")
	assertFloatNear(t, floatValue(t, total.YoY, "yoy"), 0.666667, "yoy")
	assertFloatNear(t, floatValue(t, total.MoM, "mom"), 0.111111, "mom")
	assertFloatNear(t, floatValue(t, total.Share, "share"), 1, "share")
	empty := buildDefaultTotalRow(nil)
	if empty.Group != "合计" || empty.Current != nil {
		t.Fatalf("空行默认合计应为 null: %+v", empty)
	}
}

func TestApplyMetricView(t *testing.T) {
	result := bi.PreviewResult{
		Rows: []bi.PreviewRow{
			{Group: "A", Current: floatPointer(1)},
			{Group: "B", Current: floatPointer(2)},
			{Group: "C", Current: floatPointer(3)},
		},
		Total: bi.PreviewRow{Group: "合计", Current: floatPointer(6)},
	}
	matched := applyMetricView(result, MetricView{GroupValue: "B"})
	if len(matched.Rows) != 1 || matched.Rows[0].Group != "B" || matched.Total.Group != "B" {
		t.Fatalf("groupValue 命中结果不符: %+v", matched)
	}
	missing := applyMetricView(result, MetricView{GroupValue: "Z"})
	if len(missing.Rows) != 0 || missing.Total.Group != "合计" {
		t.Fatalf("groupValue 未命中应返回空行并保留合计: %+v", missing)
	}
	paged := applyMetricView(result, MetricView{Page: 2, PageSize: 1})
	if len(paged.Rows) != 1 || paged.Rows[0].Group != "B" {
		t.Fatalf("分页结果不符: %+v", paged)
	}
	outOfRange := applyMetricView(result, MetricView{Page: 9, PageSize: 10})
	if len(outOfRange.Rows) != 0 {
		t.Fatalf("越界页应返回空行: %+v", outOfRange)
	}
}

func TestScalarAggregateValue(t *testing.T) {
	if value := scalarAggregateValue([][]any{{[]byte("123.5")}}); value != 123.5 {
		t.Fatalf("标量取值: %v", value)
	}
	if value := scalarAggregateValue([][]any{{nil}}); value != 0 {
		t.Fatalf("NULL 标量应为 0: %v", value)
	}
	if value := scalarAggregateValue(nil); value != 0 {
		t.Fatalf("空结果标量应为 0: %v", value)
	}
}

func TestApplyGroupMappingsToTable(t *testing.T) {
	columns := []string{"g0", "val"}
	rows := [][]any{{"a", int64(10)}, {"d", int64(5)}}
	groups := []bi.MetricGroup{
		{Field: "region", GroupMappingID: "m1", ForceFill: true},
		{Field: "ignored", GroupMappingID: ""},
	}
	rules := map[string][]bi.GroupMappingRow{
		"m1": {{Source: "a", Target: "华东"}, {Source: "b", Target: "华南"}},
	}
	result := applyGroupMappingsToTable(columns, rows, groups, rules)
	if len(result) != 3 || result[0][0] != "华东" || result[2][0] != "华南" {
		t.Fatalf("按分组字段应用映射结果不符: %v", result)
	}
}

func TestGroupKeyJoinsWithSeparator(t *testing.T) {
	if got := buildGroupKey([]any{"a", nil, "c"}, 3); got != "a"+bi.SEP+"-"+bi.SEP+"c" {
		t.Fatalf("空值应输出短横线: %q", got)
	}
	if got := buildGroupKey([]any{nil}, 1); got != "-" {
		t.Fatalf("单分组空值应输出短横线: %q", got)
	}
	if !strings.Contains(buildGroupKey([]any{"华东", "A"}, 2), bi.SEP) {
		t.Fatal("多分组应以 SEP 连接")
	}
}
