package xlsx

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"stacktpl/server/internal/library/reportspec"
)

// TestEscapeFormulaEdgeCases 验证文本以 = + - @ 开头（含前导空白）时前置单引号
func TestEscapeFormulaEdgeCases(t *testing.T) {
	cases := map[string]string{
		"":      "",
		"   ":   "   ",
		"=1+1":  "'=1+1",
		" =1+1": "' =1+1",
		"\t-1":  "'\t-1",
		"+2":    "'+2",
		"@x":    "'@x",
		"正常文本":  "正常文本",
		"a=b":   "a=b",
	}
	for input, want := range cases {
		if got := escapeFormula(input); got != want {
			t.Fatalf("escapeFormula(%q)=%q, want %q", input, got, want)
		}
	}
}

// TestUnescapeFormulaEdgeCases 验证仅当单引号后跳过空白遇 = + - @ 时才去掉转义引号
func TestUnescapeFormulaEdgeCases(t *testing.T) {
	cases := map[string]string{
		"'=1+1":   "=1+1",
		"'  =1+1": "  =1+1",
		"'abc":    "'abc",
		"abc":     "abc",
		"' -1":    " -1",
		"'":       "'",
	}
	for input, want := range cases {
		if got := unescapeFormula(input); got != want {
			t.Fatalf("unescapeFormula(%q)=%q, want %q", input, got, want)
		}
	}
}

// TestFieldValueOfTypes 验证预览解析时各字段类型的取值、默认值与非法值回退
func TestFieldValueOfTypes(t *testing.T) {
	cases := []struct {
		name  string
		field reportspec.Field
		raw   string
		want  any
	}{
		{name: "整数", field: reportspec.Field{Type: reportspec.TypeInteger}, raw: "42", want: float64(42)},
		{name: "整数非法保留原文", field: reportspec.Field{Type: reportspec.TypeInteger}, raw: "abc", want: "abc"},
		{name: "小数空值", field: reportspec.Field{Type: reportspec.TypeDecimal}, raw: "", want: nil},
		{name: "多选分号拆分", field: reportspec.Field{Type: reportspec.TypeMultiselect}, raw: "甲; 乙；丙", want: []any{"甲", "乙", "丙"}},
		{name: "附件过滤空白", field: reportspec.Field{Type: reportspec.TypeAttachment}, raw: "a;; b ", want: []any{"a", "b"}},
		{name: "日期", field: reportspec.Field{Type: reportspec.TypeDate}, raw: "2026-01-02", want: "2026-01-02"},
		{name: "日期非法保留原文", field: reportspec.Field{Type: reportspec.TypeDate}, raw: "not-date", want: "not-date"},
		{name: "日期时间", field: reportspec.Field{Type: reportspec.TypeDatetime}, raw: "2026-01-02 10:00", want: time.Date(2026, 1, 2, 10, 0, 0, 0, time.Local).UTC().Format(time.RFC3339)},
		{name: "数组JSON", field: reportspec.Field{Type: reportspec.TypeArray}, raw: `[{"a":1}]`, want: []any{map[string]any{"a": float64(1)}}},
		{name: "数组JSON非法保留原文", field: reportspec.Field{Type: reportspec.TypeArray}, raw: "not-json", want: "not-json"},
		{name: "文本原样", field: reportspec.Field{Type: reportspec.TypeText}, raw: "=x", want: "=x"},
		{name: "只读默认值", field: reportspec.Field{Type: reportspec.TypeText, ReadOnly: true, DefaultValue: []byte(`"默认值"`)}, raw: "ignored", want: "默认值"},
		{name: "只读无默认值", field: reportspec.Field{Type: reportspec.TypeText, ReadOnly: true}, raw: "ignored", want: nil},
	}
	for _, item := range cases {
		got := fieldValueOf(item.field, item.raw)
		if !reflect.DeepEqual(got, item.want) {
			t.Fatalf("%s: fieldValueOf=%#v, want %#v", item.name, got, item.want)
		}
	}
}

// TestParseDateTextVariants 验证日期文本与 Excel 日期序列号的解析边界
func TestParseDateTextVariants(t *testing.T) {
	if got, ok := parseDateText("2026-01-02"); !ok || got != "2026-01-02" {
		t.Fatalf("标准日期解析错误: %q %v", got, ok)
	}
	if got, ok := parseDateText(" 2026/1/2 "); !ok || got != "2026-01-02" {
		t.Fatalf("斜杠日期解析错误: %q %v", got, ok)
	}
	if _, ok := parseDateText("2026-02-30"); ok {
		t.Fatal("无效日期不应解析成功")
	}
	if _, ok := parseDateText("2026-01"); ok {
		t.Fatal("缺日期的文本不应解析成功")
	}
	want := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 45000).Format("2006-01-02")
	if got, ok := parseDateText("45000"); !ok || got != want {
		t.Fatalf("Excel 日期序列号解析错误: %q %v want %q", got, ok, want)
	}
	if _, ok := parseDateText("0"); ok {
		t.Fatal("零序列号不应解析成功")
	}
	if _, ok := parseDateText("3000000"); ok {
		t.Fatal("超界序列号不应解析成功")
	}
	if _, ok := parseDateText("abc"); ok {
		t.Fatal("非日期文本不应解析成功")
	}
}

// TestParseDateTimeTextVariants 验证日期时间文本、RFC3339 与 Excel 序列号的解析边界
func TestParseDateTimeTextVariants(t *testing.T) {
	want := time.Date(2026, 1, 2, 10, 0, 0, 0, time.Local).UTC().Format(time.RFC3339)
	if got, ok := parseDateTimeText("2026-01-02 10:00"); !ok || got != want {
		t.Fatalf("本地日期时间解析错误: %q %v want %q", got, ok, want)
	}
	if got, ok := parseDateTimeText("2026-01-02T10:00:00+08:00"); !ok || got != "2026-01-02T10:00:00+08:00" {
		t.Fatalf("RFC3339 日期时间解析错误: %q %v", got, ok)
	}
	if _, ok := parseDateTimeText("2026-02-30 10:00"); ok {
		t.Fatal("无效日期时间不应解析成功")
	}
	if _, ok := parseDateTimeText("2026-01-02 25:00"); ok {
		t.Fatal("非法小时不应解析成功")
	}
	if _, ok := parseDateTimeText("abc"); ok {
		t.Fatal("非日期时间文本不应解析成功")
	}
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 45000)
	serialWant := time.Date(base.Year(), base.Month(), base.Day(), 0, 0, 0, 0, time.Local).
		Add(12 * time.Hour).UTC().Format(time.RFC3339)
	if got, ok := parseDateTimeText("45000.5"); !ok || got != serialWant {
		t.Fatalf("Excel 日期时间序列号解析错误: %q %v want %q", got, ok, serialWant)
	}
}

// TestStructuredSheetNameResolution 验证填报结构化预览的工作表名解析规则
func TestStructuredSheetNameResolution(t *testing.T) {
	if got, err := structuredSheetName([]string{SheetData}); err != nil || got != SheetData {
		t.Fatalf("填报表解析错误: %q %v", got, err)
	}
	if got, err := structuredSheetName([]string{"其它", SheetData}); err != nil || got != SheetData {
		t.Fatalf("含填报表解析错误: %q %v", got, err)
	}
	if got, err := structuredSheetName([]string{"唯一表"}); err != nil || got != "唯一表" {
		t.Fatalf("单表回退错误: %q %v", got, err)
	}
	if _, err := structuredSheetName([]string{"a", "b"}); err == nil || !strings.Contains(err.Error(), SheetData) {
		t.Fatalf("多表缺填报表应报错: %v", err)
	}
	if _, err := structuredSheetName(nil); err == nil {
		t.Fatal("空工作表列表应报错")
	}
}

// TestInspectArchiveRejectsMalformed 验证归档预检拒绝过短内容、非 ZIP、超大文件与 XML 危险声明
func TestInspectArchiveRejectsMalformed(t *testing.T) {
	if err := inspectArchive([]byte{1, 2, 3}, DefaultLimit); err == nil || !strings.Contains(err.Error(), "XLSX") {
		t.Fatalf("过短内容应被拒绝: %v", err)
	}
	if err := inspectArchive([]byte("not a zip file"), DefaultLimit); err == nil || !strings.Contains(err.Error(), "XLSX") {
		t.Fatalf("非 ZIP 内容应被拒绝: %v", err)
	}
	tooBig := bytes.Repeat([]byte("a"), int(MaxFileBytes)+1)
	if err := inspectArchive(tooBig, DefaultLimit); err == nil || !strings.Contains(err.Error(), "文件大小") {
		t.Fatalf("超大文件应被拒绝: %v", err)
	}
	doctype := zipWithTextFiles(t, map[string]string{
		"xl/workbook.xml": `<!DOCTYPE x [<!ENTITY a "b">]><workbook/>`,
	})
	if err := inspectArchive(doctype, DefaultLimit); err == nil || !strings.Contains(err.Error(), "XML 声明") {
		t.Fatalf("DOCTYPE 声明应被拒绝: %v", err)
	}
	entity := zipWithTextFiles(t, map[string]string{
		"xl/workbook.xml": `<workbook><!ENTITY x "y"></workbook>`,
	})
	if err := inspectArchive(entity, DefaultLimit); err == nil || !strings.Contains(err.Error(), "XML 声明") {
		t.Fatalf("ENTITY 声明应被拒绝: %v", err)
	}
}

// TestImportSheetHeaderLabelsAndTitleText 验证按探测结果生成列名与标题文本并支持预览行数限制
func TestImportSheetHeaderLabelsAndTitleText(t *testing.T) {
	workbook, err := LoadImportWorkbook(buildImportTestWorkbook(t))
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheetByName(t, workbook, "明细")
	detection := sheet.DetectLayout()
	if title := sheet.TitleText(detection); title != "汇总表" {
		t.Fatalf("标题文本不正确: %q", title)
	}
	labels := sheet.HeaderLabels(detection)
	want := []string{"序号", "上半年 / 数量", "上半年 / 金额", "备注"}
	if !slices.Equal(labels, want) {
		t.Fatalf("表头列名不正确: %+v", labels)
	}
	settings := sheet.DefaultSettings()
	if !settings.FillMerged || settings.HeaderStartRow != 2 || settings.DataStartRow != 4 {
		t.Fatalf("默认设置不正确: %+v", settings)
	}
	preview, err := sheet.Preview(settings, 1)
	if err != nil || len(preview.Rows) != 1 || preview.Rows[0].ExcelRow != 4 {
		t.Fatalf("预览行数限制不正确: %+v %v", preview.Rows, err)
	}
}

// TestImportTypedAndSummaryDetection 验证数字/日期识别与合计行关键词判定边界
func TestImportTypedAndSummaryDetection(t *testing.T) {
	for _, value := range []string{"123", "1,234.5", "50%", "2026-01-02", "2026年1月2日", "2026-01-02 10:00"} {
		if !looksLikeImportTyped(value) {
			t.Fatalf("%q 应识别为数字或日期", value)
		}
	}
	for _, value := range []string{"", "abc", "第1名", `=DISPIMG("ID",1)`} {
		if looksLikeImportTyped(value) {
			t.Fatalf("%q 不应识别为数字或日期", value)
		}
	}
	if !hasSummaryKeyword(map[string]string{"col_1": "合 计"}) {
		t.Fatal("首列合计应被识别")
	}
	if !hasSummaryKeyword(map[string]string{"col_2": "总计:30"}) {
		t.Fatal("前三列总计应被识别")
	}
	if hasSummaryKeyword(map[string]string{"col_1": "3", "col_4": "合计"}) {
		t.Fatal("首列为普通值且合计在备注列时不应误判")
	}
	if hasSummaryKeyword(map[string]string{}) {
		t.Fatal("空行不应被识别为合计行")
	}
	if !startsWithSummaryKeyword(" 小计：5") || startsWithSummaryKeyword("正常") || startsWithSummaryKeyword("") {
		t.Fatal("合计关键词前缀判定边界不正确")
	}
}
