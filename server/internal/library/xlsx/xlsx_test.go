package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/library/reportspec"
)

func testTableSchema() *reportspec.Schema {
	return &reportspec.Schema{
		Id: "testReport", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{
			{Id: "name", Label: "姓名", Type: reportspec.TypeText},
			{Id: "count", Label: "数量", Type: reportspec.TypeInteger},
			{Id: "tags", Label: "标签", Type: reportspec.TypeMultiselect, Options: []string{"甲", "乙"}},
			{Id: "files", Label: "附件", Type: reportspec.TypeAttachment},
			{Id: "items", Label: "明细", Type: reportspec.TypeArray, ItemFields: []reportspec.Field{
				{Id: "label", Label: "名称", Type: reportspec.TypeText},
				{Id: "qty", Label: "数量", Type: reportspec.TypeInteger},
			}},
			{Id: "when", Label: "时间", Type: reportspec.TypeDatetime},
			{Id: "day", Label: "日期", Type: reportspec.TypeDate},
		},
	}
}

func buildWorkbook(t *testing.T, sheet string, rows [][]any) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if sheet != "Sheet1" {
		if err := book.SetSheetName("Sheet1", sheet); err != nil {
			t.Fatalf("重命名工作表: %v", err)
		}
	}
	for index, row := range rows {
		axis, err := excelize.CoordinatesToCellName(1, index+1)
		if err != nil {
			t.Fatalf("拼单元格: %v", err)
		}
		if err = book.SetSheetRow(sheet, axis, &row); err != nil {
			t.Fatalf("写行: %v", err)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatalf("保存工作簿: %v", err)
	}
	return buffer.Bytes()
}

func TestCreateAndPreviewRoundTrip(t *testing.T) {
	schema := testTableSchema()
	rows := []map[string]any{{
		"name":  "=SUM(1,2)",
		"count": 3,
		"tags":  []string{"甲", "乙"},
		"files": []string{"file-a"},
		"items": []any{map[string]any{"label": "子项", "qty": 2}},
		"when":  "2026-01-02T10:00:00+08:00",
		"day":   "2026-01-02",
	}}
	body, err := CreateReportWorkbook(schema, rows, CreateOptions{
		Readable: true, FileNames: map[string]string{"file-a": "证明材料.txt"},
		Owners: []string{"执行人甲"},
	})
	if err != nil {
		t.Fatalf("生成工作簿: %v", err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("打开工作簿: %v", err)
	}
	defer book.Close()
	machine, err := book.GetRows(SheetData)
	if err != nil || len(machine) < 2 {
		t.Fatalf("读取机器表: %v %+v", err, machine)
	}
	if machine[0][0] != OwnerColumn || machine[1][0] != "执行人甲" {
		t.Fatalf("执行人列不正确: %+v", machine[:2])
	}
	if machine[1][1] != "'=SUM(1,2)" || machine[1][2] != "3" || machine[1][3] != "甲;乙" ||
		machine[1][4] != "file-a" {
		t.Fatalf("机器表渲染不正确: %+v", machine[1])
	}
	readable, err := book.GetRows(SheetReadable)
	if err != nil || len(readable) < 2 {
		t.Fatalf("读取可读表: %v %+v", err, readable)
	}
	text := strings.Join(readable[1], "|")
	if !strings.Contains(text, "证明材料.txt") || !strings.Contains(text, "甲、乙") ||
		!strings.Contains(text, "1) 名称:子项，数量:2") || !strings.Contains(text, "2026-01-02 10:00:00") {
		t.Fatalf("可读表渲染不正确: %s", text)
	}

	preview, err := PreviewReportWorkbook(schema, base64.StdEncoding.EncodeToString(body))
	if err != nil {
		t.Fatalf("预览工作簿: %v", err)
	}
	parsed, ok := preview.Value.([]map[string]any)
	if !ok || len(parsed) != 1 {
		t.Fatalf("预览结果不是单行表格: %#v", preview.Value)
	}
	row := parsed[0]
	if row["name"] != "=SUM(1,2)" || row["count"] != float64(3) ||
		row["when"] != "2026-01-02T10:00:00+08:00" || row["day"] != "2026-01-02" {
		t.Fatalf("预览字段不正确: %+v", row)
	}
	if tags, ok := row["tags"].([]any); !ok || len(tags) != 2 || tags[0] != "甲" {
		t.Fatalf("预览多选不正确: %#v", row["tags"])
	}
	if files, ok := row["files"].([]any); !ok || len(files) != 1 || files[0] != "file-a" {
		t.Fatalf("预览附件不正确: %#v", row["files"])
	}
	if len(preview.Issues) != 0 {
		t.Fatalf("预览不应有校验错误: %+v", preview.Issues)
	}
}

func TestCreateEscapesFormula(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "formulaReport", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{{Id: "text", Label: "文本", Type: reportspec.TypeText}},
	}
	body, err := CreateReportWorkbook(schema, []map[string]any{{"text": "  =1+1"}}, CreateOptions{})
	if err != nil {
		t.Fatalf("生成工作簿: %v", err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("打开工作簿: %v", err)
	}
	defer book.Close()
	value, err := book.GetCellValue(SheetData, "A2")
	if err != nil {
		t.Fatalf("读取单元格: %v", err)
	}
	if value != "'  =1+1" {
		t.Fatalf("公式注入未转义: %q", value)
	}
	for _, text := range []string{"=1", "+1", "-1", "@x"} {
		body, err = CreateReportWorkbook(schema, []map[string]any{{"text": text}}, CreateOptions{})
		if err != nil {
			t.Fatalf("生成 %q: %v", text, err)
		}
		book, err = excelize.OpenReader(bytes.NewReader(body))
		if err != nil {
			t.Fatalf("打开 %q: %v", text, err)
		}
		value, err = book.GetCellValue(SheetData, "A2")
		_ = book.Close()
		if err != nil || !strings.HasPrefix(value, "'") {
			t.Fatalf("%q 未转义: %q %v", text, value, err)
		}
	}
}

func TestPreviewUnescapesFormula(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "formulaReport", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{
			{Id: "text", Label: "文本", Type: reportspec.TypeText},
			{Id: "files", Label: "附件", Type: reportspec.TypeAttachment},
		},
	}
	previewRow := func(t *testing.T, row map[string]any) map[string]any {
		t.Helper()
		body, err := CreateReportWorkbook(schema, []map[string]any{row}, CreateOptions{})
		if err != nil {
			t.Fatalf("生成工作簿: %v", err)
		}
		preview, err := PreviewReportWorkbook(schema, base64.StdEncoding.EncodeToString(body))
		if err != nil {
			t.Fatalf("预览工作簿: %v", err)
		}
		parsed, ok := preview.Value.(map[string]any)
		if !ok {
			t.Fatalf("预览结果不是单行表单: %#v", preview.Value)
		}
		return parsed
	}
	for _, text := range []string{"-1", "=1+1", "  =1+1"} {
		if got := previewRow(t, map[string]any{"text": text})["text"]; got != text {
			t.Fatalf("%q 往返不一致: %q", text, got)
		}
	}
	files, ok := previewRow(t, map[string]any{"files": []string{"-A", "B"}})["files"].([]any)
	if !ok || len(files) != 2 || files[0] != "-A" || files[1] != "B" {
		t.Fatalf("附件往返不一致: %#v", files)
	}
}

func TestMergeExcelWorkbooks(t *testing.T) {
	template := buildWorkbook(t, "数据", [][]any{
		{"填报明细"}, {"姓名", "数量"}, {"样例", 0},
	})
	childA := buildWorkbook(t, "数据", [][]any{
		{"填报明细"}, {"姓名", "数量"}, {"张三", 1}, {"李四", 2},
	})
	childB := buildWorkbook(t, "数据", [][]any{
		{"填报明细"}, {"姓名", "数量"}, {"王五", 3}, {"", ""},
	})
	merged, err := MergeExcelWorkbooks(template, [][]byte{childA, childB}, "数据", 3)
	if err != nil {
		t.Fatalf("合并工作簿: %v", err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(merged))
	if err != nil {
		t.Fatalf("打开合并结果: %v", err)
	}
	defer book.Close()
	rows, err := book.GetRows("数据")
	if err != nil {
		t.Fatalf("读取合并结果: %v", err)
	}
	if len(rows) != 5 || rows[2][0] != "张三" || rows[3][0] != "李四" || rows[4][0] != "王五" {
		t.Fatalf("合并结果不正确: %+v", rows)
	}

	badHeader := buildWorkbook(t, "数据", [][]any{
		{"填报明细"}, {"名字", "数量"}, {"张三", 1},
	})
	if _, err = MergeExcelWorkbooks(template, [][]byte{badHeader}, "数据", 3); err == nil ||
		!strings.Contains(err.Error(), "结构") {
		t.Fatalf("表头不一致应报错: %v", err)
	}
	badColumns := buildWorkbook(t, "数据", [][]any{
		{"填报明细"}, {"姓名", "数量", "备注"}, {"张三", 1, "x"},
	})
	if _, err = MergeExcelWorkbooks(template, [][]byte{badColumns}, "数据", 3); err == nil ||
		!strings.Contains(err.Error(), "结构") {
		t.Fatalf("列数不一致应报错: %v", err)
	}
}

func TestMergeLimits(t *testing.T) {
	template := buildWorkbook(t, "Sheet1", [][]any{{"姓名"}, {"样例"}})
	rows := make([][]any, 0, 5001)
	rows = append(rows, []any{"姓名"})
	for index := 0; index < 5000; index++ {
		rows = append(rows, []any{"乙"})
	}
	child := buildWorkbook(t, "Sheet1", rows)
	if _, err := MergeExcelWorkbooks(template, [][]byte{child, child}, "Sheet1", 2); err == nil ||
		!strings.Contains(err.Error(), "行数上限") {
		t.Fatalf("超过行数上限应报错: %v", err)
	}
	if _, err := MergeExcelWorkbooks(bytes.Repeat([]byte("a"), MaxFileBytes+1), nil, "Sheet1", 2); err == nil ||
		!strings.Contains(err.Error(), "5 MB") {
		t.Fatalf("超过文件大小应报错: %v", err)
	}
}

func TestImportLimitAllowsBiggerFiles(t *testing.T) {
	// 4 个条目 × 6 MB 的不可压缩内容(压缩后约 24 MB):默认限制(5 MB 文件 / 20 MB 解压)必拒,
	// 导入限制(250 MB / 400 MB)放行 —— 原始数据导入放宽的就是这一档。
	big := unsafeZipWithNoise(t, 4, 6*1024*1024)
	if int64(len(big)) <= MaxFileBytes {
		t.Fatalf("样本压缩后应超过默认上限,实际 %d 字节", len(big))
	}
	if err := inspectArchive(big, DefaultLimit); err == nil {
		t.Fatal("默认限制应拒绝该文件")
	}
	if err := inspectArchive(big, ImportLimit); err != nil {
		t.Fatalf("导入限制应接受该文件: %v", err)
	}
	// 解压总量仍受保护:超过 ImportUnpackedBytes 一律拒绝。
	// 炸弹用可压缩内容:压缩后很小(过得了文件大小这一关),解压后超上限。
	bomb := unsafeZipWithEntries(t, 1, ImportUnpackedBytes+1024)
	if err := inspectArchive(bomb, ImportLimit); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%d MB", ImportUnpackedBytes/(1024*1024))) {
		t.Fatalf("导入限制下的解压炸弹仍应被拒绝: %v", err)
	}
}

func TestImportAllowsHyperlinksAndFormulas(t *testing.T) {
	book := excelize.NewFile()
	if err := book.SetCellFormula("Sheet1", "A2", "=1+1"); err != nil {
		t.Fatalf("写公式: %v", err)
	}
	if err := book.SetCellValue("Sheet1", "B2", "官网"); err != nil {
		t.Fatalf("写单元格: %v", err)
	}
	if err := book.SetCellHyperLink("Sheet1", "B2", "https://example.com", "External"); err != nil {
		t.Fatalf("写外链超链接: %v", err)
	}
	if err := book.SetCellValue("Sheet1", "C2", "详情"); err != nil {
		t.Fatalf("写单元格: %v", err)
	}
	if err := book.SetCellHyperLink("Sheet1", "C2", "javascript:openDetail('1')", "External"); err != nil {
		t.Fatalf("写脚本超链接: %v", err)
	}
	buffer, err := book.WriteToBuffer()
	_ = book.Close()
	if err != nil {
		t.Fatalf("保存工作簿: %v", err)
	}
	data := buffer.Bytes()

	// 业务台账常见：公式 + Excel 超链接（惰性属性，不跟随也不执行）。
	if err = inspectArchive(data, ImportParseLimit); err != nil {
		t.Fatalf("导入解析应允许公式与超链接: %v", err)
	}
	if err = inspectArchive(data, ImportLimit); err != nil {
		t.Fatalf("原始数据导入应允许公式与超链接: %v", err)
	}
	if err = inspectArchive(data, DefaultLimit); err == nil || !strings.Contains(err.Error(), "公式") {
		t.Fatalf("默认限制仍应拒绝公式: %v", err)
	}
	if _, err = OpenWorkbookForImport(data, excelize.Options{RawCellValue: true}, ImportParseLimit); err != nil {
		t.Fatalf("打开含超链接/公式的工作簿失败: %v", err)
	}
}

func TestRejectsNonHyperlinkExternalRelationship(t *testing.T) {
	buffer := zipWithTextFiles(t, map[string]string{
		"xl/worksheets/_rels/sheet1.xml.rels": `<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="https://evil.example/a.png" TargetMode="External"/></Relationships>`,
	})
	if err := inspectArchive(buffer, ImportParseLimit); err == nil || !strings.Contains(err.Error(), "外部链接") {
		t.Fatalf("非超链接外部关系应被拒绝: %v", err)
	}
}

func TestRejectsUnsafeWorkbooks(t *testing.T) {
	formulaBook := excelize.NewFile()
	if err := formulaBook.SetSheetName("Sheet1", "Sheet1"); err != nil {
		t.Fatalf("重命名: %v", err)
	}
	if err := formulaBook.SetCellFormula("Sheet1", "A2", "=1+1"); err != nil {
		t.Fatalf("写公式: %v", err)
	}
	formulaBuffer, err := formulaBook.WriteToBuffer()
	_ = formulaBook.Close()
	if err != nil {
		t.Fatalf("保存公式工作簿: %v", err)
	}
	if _, err = MergeExcelWorkbooks(formulaBuffer.Bytes(), nil, "Sheet1", 2); err == nil ||
		!strings.Contains(err.Error(), "公式") {
		t.Fatalf("公式应被拒绝: %v", err)
	}

	for _, name := range []string{"xl/vbaProject.bin", "xl/externalLinks/externalLink1.xml", "xl/embeddings/oleObject1.bin", "xl/activeX/activeX1.xml"} {
		archive := unsafeZip(t, name)
		if _, err = MergeExcelWorkbooks(archive, nil, "Sheet1", 2); err == nil ||
			!strings.Contains(err.Error(), "不允许") {
			t.Fatalf("%s 应被拒绝: %v", name, err)
		}
	}

	tooMany := unsafeZipWithEntries(t, MaxEntries+1, 10)
	if _, err = MergeExcelWorkbooks(tooMany, nil, "Sheet1", 2); err == nil ||
		!strings.Contains(err.Error(), "限制") {
		t.Fatalf("条目过多应被拒绝: %v", err)
	}
	bomb := unsafeZipWithEntries(t, 1, MaxUnpackedBytes+1024)
	if _, err = MergeExcelWorkbooks(bomb, nil, "Sheet1", 2); err == nil ||
		!strings.Contains(err.Error(), "20 MB") {
		t.Fatalf("解压炸弹应被拒绝: %v", err)
	}
}

func TestPreviewExcelMetadataAndErrors(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "excelReport", Kind: reportspec.KindExcel,
		Excel: &reportspec.Excel{TemplateFileId: "file", SheetName: "Sheet1", DataStartRow: 2},
	}
	body := buildWorkbook(t, "Sheet1", [][]any{{"姓名", "数量"}, {"张三", 1}})
	result, err := PreviewReportWorkbook(schema, base64.StdEncoding.EncodeToString(body))
	if err != nil {
		t.Fatalf("预览 Excel: %v", err)
	}
	if result.Excel == nil || result.Excel.SheetName != "Sheet1" || result.Excel.RowCount != 2 {
		t.Fatalf("Excel 元数据不正确: %+v", result.Excel)
	}

	objectSchema := &reportspec.Schema{
		Id: "objectReport", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{{Id: "name", Label: "姓名", Type: reportspec.TypeText}},
	}
	twoRows := buildWorkbook(t, SheetData, [][]any{{"姓名"}, {"张三"}, {"李四"}})
	if _, err = PreviewReportWorkbook(objectSchema, base64.StdEncoding.EncodeToString(twoRows)); err == nil ||
		!strings.Contains(err.Error(), "只允许一行") {
		t.Fatalf("OBJECT 多行应报错: %v", err)
	}
}

func TestPreviewStructuredValidation(t *testing.T) {
	schema := testTableSchema()
	header := make([]any, 0, len(schema.Fields))
	for _, field := range schema.Fields {
		header = append(header, field.Label)
	}
	body := buildWorkbook(t, SheetData, [][]any{
		header, {"", "abc", "", "", "", "", ""},
	})
	result, err := PreviewReportWorkbook(schema, base64.StdEncoding.EncodeToString(body))
	if err != nil {
		t.Fatalf("预览: %v", err)
	}
	if len(result.Issues) == 0 {
		t.Fatalf("应返回校验问题: %+v", result)
	}
	for _, issue := range result.Issues {
		if issue.ExcelRow == nil || *issue.ExcelRow != 2 {
			t.Fatalf("校验问题行号不正确: %+v", issue)
		}
	}
	encoded, _ := json.Marshal(result.Value)
	if !strings.Contains(string(encoded), "abc") {
		t.Fatalf("认不出的数字应保留原文: %s", encoded)
	}
}

func buildWorkbookWithEdits(
	t *testing.T, sheet string, rows [][]any, edit func(*excelize.File) error,
) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if sheet != "Sheet1" {
		if err := book.SetSheetName("Sheet1", sheet); err != nil {
			t.Fatalf("重命名工作表: %v", err)
		}
	}
	for index, row := range rows {
		axis, err := excelize.CoordinatesToCellName(1, index+1)
		if err != nil {
			t.Fatalf("拼单元格: %v", err)
		}
		if err = book.SetSheetRow(sheet, axis, &row); err != nil {
			t.Fatalf("写行: %v", err)
		}
	}
	if edit != nil {
		if err := edit(book); err != nil {
			t.Fatalf("编辑工作簿: %v", err)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatalf("保存工作簿: %v", err)
	}
	return buffer.Bytes()
}

func TestMergeRejectsTemplateWithoutSampleRow(t *testing.T) {
	template := buildWorkbook(t, "数据", [][]any{
		{"填报明细"}, {"姓名", "数量"},
	})
	if _, err := MergeExcelWorkbooks(template, nil, "数据", 3); err == nil ||
		!strings.Contains(err.Error(), "样例") {
		t.Fatalf("缺少样例数据行应报错: %v", err)
	}
}

func TestMergeRejectsTemplateFeaturesInDataRegion(t *testing.T) {
	rows := [][]any{{"填报明细"}, {"姓名", "数量"}, {"张三", 1}}
	cases := []struct {
		name string
		edit func(*excelize.File) error
		want string
	}{
		{
			name: "合并单元格",
			edit: func(book *excelize.File) error {
				return book.MergeCell("数据", "A3", "B3")
			},
			want: "合并",
		},
		{
			name: "数据验证",
			edit: func(book *excelize.File) error {
				validation := excelize.NewDataValidation(true)
				validation.Sqref = "A3"
				if err := validation.SetDropList([]string{"甲", "乙"}); err != nil {
					return err
				}
				return book.AddDataValidation("数据", validation)
			},
			want: "数据验证",
		},
		{
			name: "条件格式",
			edit: func(book *excelize.File) error {
				style, err := book.NewConditionalStyle(&excelize.Style{
					Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFF2CC"}},
				})
				if err != nil {
					return err
				}
				return book.SetConditionalFormat("数据", "A3", []excelize.ConditionalFormatOptions{{
					Type: "cell", Criteria: ">", Value: "0", Format: &style,
				}})
			},
			want: "条件格式",
		},
	}
	for _, item := range cases {
		template := buildWorkbookWithEdits(t, "数据", rows, item.edit)
		if _, err := MergeExcelWorkbooks(template, nil, "数据", 3); err == nil ||
			!strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s 应被拒绝: %v", item.name, err)
		}
	}
}

func TestMergeKeepsSampleStyleForEmptyCells(t *testing.T) {
	sampleStyle := 0
	template := buildWorkbookWithEdits(t, "数据", [][]any{
		{"填报明细"}, {"姓名", "数量"}, {"张三"},
	}, func(book *excelize.File) error {
		style, err := book.NewStyle(&excelize.Style{
			Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFF2CC"}},
		})
		if err != nil {
			return err
		}
		sampleStyle = style
		return book.SetCellStyle("数据", "B3", "B3", style)
	})
	child := buildWorkbook(t, "数据", [][]any{
		{"填报明细"}, {"姓名", "数量"}, {"李四"},
	})
	merged, err := MergeExcelWorkbooks(template, [][]byte{child}, "数据", 3)
	if err != nil {
		t.Fatalf("合并工作簿: %v", err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(merged))
	if err != nil {
		t.Fatalf("打开合并结果: %v", err)
	}
	defer book.Close()
	style, err := book.GetCellStyle("数据", "B3")
	if err != nil {
		t.Fatalf("读取空单元格样式: %v", err)
	}
	if style != sampleStyle {
		t.Fatalf("样例行空单元格样式应保留: got=%d want=%d", style, sampleStyle)
	}
}

func unsafeZip(t *testing.T, name string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	if _, err := writer.Create(name); err != nil {
		t.Fatalf("创建条目: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭 zip: %v", err)
	}
	return buffer.Bytes()
}

// unsafeZipWithNoise 写不可压缩的伪随机条目,用于构造"压缩后本身就很大"的样本。
// 全 'a' 的条目会被 zip 压到几十 KB,验证不出文件大小上限。
func unsafeZipWithNoise(t *testing.T, count, size int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	seed := uint32(2463534242)
	for index := 0; index < count; index++ {
		entry, err := writer.Create("n" + strings.Repeat("0", index%10) + ".xml")
		if err != nil {
			t.Fatalf("创建条目: %v", err)
		}
		chunk := make([]byte, size)
		for i := range chunk {
			seed ^= seed << 13
			seed ^= seed >> 17
			seed ^= seed << 5
			chunk[i] = byte(seed)
		}
		if _, err = entry.Write(chunk); err != nil {
			t.Fatalf("写条目: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭 zip: %v", err)
	}
	return buffer.Bytes()
}

func unsafeZipWithEntries(t *testing.T, count, size int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for index := 0; index < count; index++ {
		entry, err := writer.Create("f" + strings.Repeat("0", index%10) + ".xml")
		if err != nil {
			t.Fatalf("创建条目: %v", err)
		}
		if _, err = entry.Write(bytes.Repeat([]byte("a"), size)); err != nil {
			t.Fatalf("写条目: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭 zip: %v", err)
	}
	return buffer.Bytes()
}

func zipWithTextFiles(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("创建条目: %v", err)
		}
		if _, err = entry.Write([]byte(content)); err != nil {
			t.Fatalf("写条目: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("关闭 zip: %v", err)
	}
	return buffer.Bytes()
}
