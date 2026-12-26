package bi

import (
	"reflect"
	"testing"
	"time"

	"stacktpl/server/internal/model/bi"
)

func TestPreviewColumnsAndConversionHelpers(t *testing.T) {
	if got := previewColumns(); !reflect.DeepEqual(got, []string{"group", "current", "ly", "lp", "yoy", "mom", "share"}) {
		t.Fatalf("预览列顺序不符: %v", got)
	}
	at := time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
	if cellText(nil) != "" || cellText([]byte("bytes")) != "bytes" || cellText("text") != "text" ||
		cellText(at) != "2026-05-06 07:08:09" || cellText(12) != "12" {
		t.Fatal("cellText 转换结果不符")
	}
	if groupPartText(nil) != "-" || groupPartText(at) != "2026-05-06 07:08:09" ||
		groupPartText([]byte("x")) != "x" || groupPartText(3.5) != "3.5" {
		t.Fatal("groupPartText 转换结果不符")
	}

	floatCases := []struct {
		value any
		want  float64
	}{
		{nil, 0}, {int(1), 1}, {int64(2), 2}, {uint8(3), 3}, {float32(1.5), 1.5},
		{float64(2.5), 2.5}, {true, 1}, {false, 0}, {[]byte(" 4.25 "), 4.25},
		{"-5.5", -5.5}, {"bad", 0}, {struct{}{}, 0},
	}
	for _, testCase := range floatCases {
		if got := toFloat64(testCase.value); got != testCase.want {
			t.Fatalf("toFloat64(%#v)=%v, want %v", testCase.value, got, testCase.want)
		}
	}
}

func TestRatioHelpersEdgeCases(t *testing.T) {
	if got := roundRatio(1.23456789); got != 1.234568 {
		t.Fatalf("roundRatio 保留 6 位不符: %v", got)
	}
	if got := roundRatio(-0.0000004); got != 0 {
		t.Fatalf("负小数四舍五入不符: %v", got)
	}
	if got := ratioValue(1, 2); got == nil || *got != 0.5 {
		t.Fatalf("ratioValue 正常比率不符: %v", got)
	}
	if got := ratioValue(1, 0); got != nil {
		t.Fatalf("分母为 0 应返回 nil: %v", *got)
	}
	if got := ratioValue(-1, 4); got == nil || *got != -0.25 {
		t.Fatalf("ratioValue 负比率不符: %v", got)
	}
	if pointer := floatPointer(7.5); pointer == nil || *pointer != 7.5 {
		t.Fatalf("floatPointer 不符: %v", pointer)
	}
}

func TestGroupValueMapSkipsShortRows(t *testing.T) {
	rows := [][]any{
		{"east", []byte("10")},
		{"west"},
		{"north", "4.5"},
		{"south", 2},
	}
	got := buildGroupValueMap(rows, 1)
	if len(got) != 3 || got["east"] != 10 || got["north"] != 4.5 || got["south"] != 2 {
		t.Fatalf("分组值映射不符: %v", got)
	}
	multi := buildGroupValueMap([][]any{{"east", "a", 3}, {"east", nil, 4}}, 2)
	if multi["east"+bi.SEP+"a"] != 3 || multi["east"+bi.SEP+"-"] != 4 {
		t.Fatalf("多分组值映射不符: %v", multi)
	}
}

func TestVariantRowsZeroTotalShareNil(t *testing.T) {
	rows := computeVariantRows([][]any{{"a", 0}, {"b", 0}}, nil, nil, 1)
	if len(rows) != 2 {
		t.Fatalf("应有 2 行: %v", rows)
	}
	for _, row := range rows {
		if row.Current == nil || *row.Current != 0 || row.Share != nil {
			t.Fatalf("总计为 0 时 share 应为 nil: %+v", row)
		}
	}
	short := computeVariantRows([][]any{{"a", 1}, {"b"}}, nil, nil, 1)
	if len(short) != 1 || short[0].Group != "a" || short[0].Share == nil || *short[0].Share != 1 {
		t.Fatalf("列数不足的行应被跳过: %+v", short)
	}
	empty := computeVariantRows(nil, nil, nil, 1)
	if empty == nil || len(empty) != 0 {
		t.Fatalf("空结果应返回非 nil 空切片: %#v", empty)
	}
}

func TestApplyMetricViewNormalizesNilRows(t *testing.T) {
	normalized := applyMetricView(bi.PreviewResult{}, MetricView{})
	if normalized.Rows == nil || len(normalized.Rows) != 0 {
		t.Fatalf("nil 行应归一为空切片: %#v", normalized.Rows)
	}
	combined := applyMetricView(bi.PreviewResult{Rows: []bi.PreviewRow{
		{Group: "A"}, {Group: "B"}, {Group: "C"},
	}}, MetricView{GroupValue: "C", Page: 1, PageSize: 2})
	if len(combined.Rows) != 1 || combined.Rows[0].Group != "C" {
		t.Fatalf("先按分组筛选再分页结果不符: %+v", combined.Rows)
	}
}
