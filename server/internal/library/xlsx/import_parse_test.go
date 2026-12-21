package xlsx

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"

	"github.com/xuri/excelize/v2"
)

func buildImportTestWorkbook(t *testing.T) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "明细"); err != nil {
		t.Fatal(err)
	}
	// 标题行 + 两层合并表头 + 数据区纵向合并。
	values := map[string]any{
		"A1": "汇总表",
		"A2": "序号", "B2": "上半年", "D2": "备注",
		"B3": "数量", "C3": "金额",
		"A4": 1, "B4": 10, "C4": 100, "D4": "合并备注",
		"A5": 2, "B5": 20, "C5": 200,
	}
	for cell, value := range values {
		if err := book.SetCellValue("明细", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	for _, area := range []struct{ from, to string }{
		{"A1", "D1"}, {"A2", "A3"}, {"B2", "C2"}, {"D2", "D3"}, {"D4", "D5"},
	} {
		if err := book.MergeCell("明细", area.from, area.to); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := book.NewSheet("无表头"); err != nil {
		t.Fatal(err)
	}
	for cell, value := range map[string]any{"A1": 1, "B1": "甲", "A2": 2, "B2": "乙"} {
		if err := book.SetCellValue("无表头", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := book.NewSheet("空表"); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewSheet("隐藏表"); err != nil {
		t.Fatal(err)
	}
	for cell, value := range map[string]any{"A1": 1, "B1": "x"} {
		if err := book.SetCellValue("隐藏表", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := book.SetSheetVisible("隐藏表", false); err != nil {
		t.Fatal(err)
	}
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func sheetByName(t *testing.T, workbook *ImportWorkbook, name string) *ImportSheet {
	t.Helper()
	for _, sheet := range workbook.Sheets {
		if sheet.Name == name {
			return sheet
		}
	}
	t.Fatalf("找不到工作表 %q", name)
	return nil
}

func TestImportWorkbookDetectAndExtract(t *testing.T) {
	workbook, err := LoadImportWorkbook(buildImportTestWorkbook(t))
	if err != nil {
		t.Fatal(err)
	}
	detail := sheetByName(t, workbook, "明细")
	detection := detail.DetectLayout()
	if detection.HeaderStartRow != 2 || detection.HeaderEndRow != 3 || detection.DataStartRow != 4 {
		t.Fatalf("明细表头探测不正确: %+v", detection)
	}
	if detection.Confidence != "high" {
		t.Fatalf("明细置信度应为 high: %+v", detection)
	}
	result, err := detail.Extract(detail.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Columns) != 4 {
		t.Fatalf("列数应为 4，实际 %+v", result.Columns)
	}
	labels := []string{"序号", "上半年 / 数量", "上半年 / 金额", "备注"}
	for index, label := range labels {
		if result.Columns[index].Label != label || result.Columns[index].Key != "col_"+string(rune('1'+index)) {
			t.Fatalf("第 %d 列不正确: %+v", index+1, result.Columns[index])
		}
	}
	if len(result.Rows) != 2 {
		t.Fatalf("数据行数应为 2，实际 %d", len(result.Rows))
	}
	if result.Rows[1].Cells["col_4"] != "合并备注" {
		t.Fatalf("纵向合并应向下填充: %+v", result.Rows[1])
	}
	if result.Rows[0].ExcelRow != 4 || result.Rows[1].ExcelRow != 5 {
		t.Fatalf("原始行号应保留: %+v", result.Rows)
	}
	noFill, err := detail.Extract(ImportSettings{HeaderStartRow: 2, HeaderEndRow: 3, DataStartRow: 4, FillMerged: false})
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := noFill.Rows[1].Cells["col_4"]; exists {
		t.Fatalf("关闭合并填充后最后一列不应有值: %+v", noFill.Rows[1])
	}

	headerless := sheetByName(t, workbook, "无表头")
	detection = headerless.DetectLayout()
	if detection.HeaderStartRow != 0 || detection.HeaderEndRow != 0 || detection.DataStartRow != 1 {
		t.Fatalf("无表头探测不正确: %+v", detection)
	}
	result, err = headerless.Extract(headerless.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if result.Columns[0].Label != "A" || result.Columns[1].Label != "B" || len(result.Rows) != 2 {
		t.Fatalf("无表头应按列字母解析: %+v rows=%d", result.Columns, len(result.Rows))
	}

	empty := sheetByName(t, workbook, "空表")
	if empty.DetectLayout().DataStartRow != 1 {
		t.Fatal("空表也应给出默认数据起始行")
	}
	if _, err := empty.Extract(empty.DefaultSettings()); err == nil {
		t.Fatal("空表提取应报错")
	}
	hidden := sheetByName(t, workbook, "隐藏表")
	if !hidden.Hidden {
		t.Fatal("隐藏表应标记 hidden")
	}
}

func TestImportSettingsValidation(t *testing.T) {
	workbook, err := LoadImportWorkbook(buildImportTestWorkbook(t))
	if err != nil {
		t.Fatal(err)
	}
	detail := sheetByName(t, workbook, "明细")
	bad := []ImportSettings{
		{HeaderStartRow: 2, HeaderEndRow: 1, DataStartRow: 4},
		{HeaderStartRow: 2, HeaderEndRow: 3, DataStartRow: 3},
		{HeaderStartRow: 0, HeaderEndRow: 3, DataStartRow: 4},
		{HeaderStartRow: 2, HeaderEndRow: 3, DataStartRow: 99},
	}
	for _, settings := range bad {
		if _, err := detail.Extract(settings); err == nil {
			t.Fatalf("错误设置应被拒绝: %+v", settings)
		}
	}
	if _, err := detail.Extract(ImportSettings{DataStartRow: 4}); err != nil {
		t.Fatalf("无表头设置应合法: %v", err)
	}
}

func TestImportWorkbookExtractImages(t *testing.T) {
	canvas := image.NewRGBA(image.Rect(0, 0, 1, 1))
	canvas.Set(0, 0, color.RGBA{R: 255, A: 255})
	var pngBuffer bytes.Buffer
	if err := png.Encode(&pngBuffer, canvas); err != nil {
		t.Fatal(err)
	}
	pngData := pngBuffer.Bytes()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "带图"); err != nil {
		t.Fatal(err)
	}
	for cell, value := range map[string]any{
		"A1": "序号", "B1": "照片", "C1": "备注",
		"A2": 1, "C2": "一组", "A3": 2, "C3": "二组",
	} {
		if err := book.SetCellValue("带图", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	for _, cell := range []string{"B2", "B3"} {
		if err := book.AddPictureFromBytes("带图", cell, &excelize.Picture{
			Extension: ".png",
			File:      pngData,
			Format:    &excelize.GraphicOptions{Name: "现场照片"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	workbook, err := LoadImportWorkbook(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheetByName(t, workbook, "带图")
	result, err := sheet.Extract(sheet.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 2 {
		t.Fatalf("数据行数应为 2，实际 %d", len(result.Rows))
	}
	images := result.Rows[0].Images["col_2"]
	if len(images) != 1 || images[0].Extension != "png" || len(images[0].Data) != len(pngData) {
		t.Fatalf("B2 单元格图片未读取: %+v", result.Rows[0].Images)
	}
	if result.Rows[0].Cells["col_1"] != "1" || result.Rows[0].Cells["col_3"] != "一组" {
		t.Fatalf("图片行文本不正确: %+v", result.Rows[0].Cells)
	}
	if len(result.Rows[1].Images["col_2"]) != 1 {
		t.Fatalf("B3 单元格图片未读取: %+v", result.Rows[1].Images)
	}
}

func TestImportWorkbookGroupConsecutiveImageColumns(t *testing.T) {
	canvas := image.NewRGBA(image.Rect(0, 0, 1, 1))
	var pngBuffer bytes.Buffer
	if err := png.Encode(&pngBuffer, canvas); err != nil {
		t.Fatal(err)
	}
	pngData := pngBuffer.Bytes()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "多图"); err != nil {
		t.Fatal(err)
	}
	for cell, value := range map[string]any{
		"A1": "序号", "B1": "姓名", "C1": "照片",
		"A2": 1, "B2": "张三",
	} {
		if err := book.SetCellValue("多图", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := book.MergeCell("多图", "C1", "E1"); err != nil {
		t.Fatal(err)
	}
	for _, cell := range []string{"C2", "D2", "E2"} {
		if err := book.AddPictureFromBytes("多图", cell, &excelize.Picture{
			Extension: ".png",
			File:      pngData,
			Format:    &excelize.GraphicOptions{Name: "照片"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	workbook, err := LoadImportWorkbook(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheetByName(t, workbook, "多图")
	result, err := sheet.Extract(sheet.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Columns) != 3 {
		t.Fatalf("连续图片列应合并为一个字段，实际列: %+v", result.Columns)
	}
	if result.Columns[2].Label != "照片" || result.Columns[2].Key != "col_3" {
		t.Fatalf("图片字段不正确: %+v", result.Columns[2])
	}
	if len(result.Rows) != 1 || len(result.Rows[0].Images["col_3"]) != 3 {
		t.Fatalf("同一字段应包含 3 张图片数组: %+v", result.Rows[0].Images)
	}
}

func TestImportWorkbookExcludeSummaryRows(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "明细"); err != nil {
		t.Fatal(err)
	}
	for cell, value := range map[string]any{
		"A1": "序号", "B1": "姓名", "C1": "数量",
		"A2": 1, "B2": "张三", "C2": 10,
		"A3": 2, "B3": "李四", "C3": 20,
		"A4": "合 计", "C4": 30,
	} {
		if err := book.SetCellValue("明细", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	workbook, err := LoadImportWorkbook(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheetByName(t, workbook, "明细")
	excluded, err := sheet.Extract(ImportSettings{
		HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true, ExcludeSummaryRows: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(excluded.Rows) != 2 || excluded.SummaryRows != 1 {
		t.Fatalf("合计行应被排除: rows=%d summary=%d", len(excluded.Rows), excluded.SummaryRows)
	}
	kept, err := sheet.Extract(ImportSettings{
		HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true, ExcludeSummaryRows: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(kept.Rows) != 3 || kept.SummaryRows != 1 || len(kept.Rows[2].Flags) == 0 {
		t.Fatalf("不排除时应保留并标记合计行: %+v", kept.Rows)
	}
}

func TestImportWorkbookSummaryRowVariants(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "明细"); err != nil {
		t.Fatal(err)
	}
	rows := [][]any{
		{"序号", "姓名", "数量", "备注"},
		{1, "张三", 10, "正常"},
		{2, "李四", 20, "正常"},
		{"合 计", "", 30, ""},
		{"总计：30", "", "", ""},
		{3, "王五", 40, "合计"},
	}
	for r, row := range rows {
		for c, value := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			if err := book.SetCellValue("明细", cell, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	workbook, err := LoadImportWorkbook(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheetByName(t, workbook, "明细")
	excluded, err := sheet.Extract(ImportSettings{
		HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true, ExcludeSummaryRows: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if excluded.SummaryRows != 2 || len(excluded.Rows) != 3 {
		t.Fatalf("应排除 2 行合计并保留 3 行数据（备注里的「合计」不应误判）: summary=%d rows=%+v", excluded.SummaryRows, excluded.Rows)
	}
	if excluded.Rows[2].Cells["col_4"] != "合计" {
		t.Fatalf("备注为合计的正常行应保留: %+v", excluded.Rows[2])
	}
	kept, err := sheet.Extract(ImportSettings{
		HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	summaryFlagged := 0
	for _, row := range kept.Rows {
		for _, flag := range row.Flags {
			if flag == "summary" {
				summaryFlagged++
			}
		}
	}
	if len(kept.Rows) != 5 || summaryFlagged != 2 {
		t.Fatalf("不排除合计行时应保留并标记 2 行: rows=%d flagged=%d", len(kept.Rows), summaryFlagged)
	}
}

func TestImportWorkbookMultipleImagesInSingleCell(t *testing.T) {
	canvas := image.NewRGBA(image.Rect(0, 0, 1, 1))
	canvas.Set(0, 0, color.RGBA{R: 200, A: 255})
	var pngBuffer bytes.Buffer
	if err := png.Encode(&pngBuffer, canvas); err != nil {
		t.Fatal(err)
	}
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "同格多图"); err != nil {
		t.Fatal(err)
	}
	_ = book.SetCellValue("同格多图", "A1", "序号")
	_ = book.SetCellValue("同格多图", "B1", "照片")
	_ = book.SetCellValue("同格多图", "A2", 1)
	for i := 0; i < 2; i++ {
		if err := book.AddPictureFromBytes("同格多图", "B2", &excelize.Picture{
			Extension: ".png", File: pngBuffer.Bytes(),
			Format: &excelize.GraphicOptions{Name: "照片", OffsetX: i * 20},
		}); err != nil {
			t.Fatal(err)
		}
	}
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	workbook, err := LoadImportWorkbook(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	result, err := sheetByName(t, workbook, "同格多图").Extract(ImportSettings{
		HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 1 || len(result.Rows[0].Images["col_2"]) != 2 {
		t.Fatalf("同一单元格的两张图片应进入同一数组字段: %+v", result.Rows[0].Images)
	}
}

func TestImportWorkbookWPSDispImg(t *testing.T) {
	canvas := image.NewRGBA(image.Rect(0, 0, 1, 1))
	canvas.Set(0, 0, color.RGBA{G: 180, A: 255})
	var pngBuffer bytes.Buffer
	if err := png.Encode(&pngBuffer, canvas); err != nil {
		t.Fatal(err)
	}
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "现场表"); err != nil {
		t.Fatal(err)
	}
	_ = book.SetCellValue("现场表", "A1", "序号")
	_ = book.SetCellValue("现场表", "B1", "照片")
	_ = book.SetCellValue("现场表", "A2", 1)
	if err := book.SetCellFormula("现场表", "B2", `_xlfn.DISPIMG("ID_ONE",1)`); err != nil {
		t.Fatal(err)
	}
	var base bytes.Buffer
	if err := book.Write(&base); err != nil {
		t.Fatal(err)
	}
	// 模拟 WPS 的 xl/cellimages.xml + rels + media 结构
	reader, err := zip.NewReader(bytes.NewReader(base.Bytes()), int64(base.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var rebuilt bytes.Buffer
	writer := zip.NewWriter(&rebuilt)
	for _, entry := range reader.File {
		target, err := writer.Create(entry.Name)
		if err != nil {
			t.Fatal(err)
		}
		source, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.Copy(target, source); err != nil {
			t.Fatal(err)
		}
		_ = source.Close()
	}
	addZipFile := func(name string, content []byte) {
		w, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	addZipFile("xl/media/image1.png", pngBuffer.Bytes())
	addZipFile("xl/_rels/cellimages.xml.rels", []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image1.png"/>
</Relationships>`))
	addZipFile("xl/cellimages.xml", []byte(`<?xml version="1.0" encoding="UTF-8"?>
<etc:cellImages xmlns:etc="http://www.wps.cn/officeDocument/2017/etCustomData" xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<etc:cellImage><xdr:pic><xdr:nvPicPr><xdr:cNvPr id="1" name="ID_ONE" descr="现场照片"/></xdr:nvPicPr><xdr:blipFill><a:blip r:embed="rId1"/></xdr:blipFill></xdr:pic></etc:cellImage>
</etc:cellImages>`))
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	workbook, err := LoadImportWorkbook(rebuilt.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	result, err := sheetByName(t, workbook, "现场表").Extract(ImportSettings{
		HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 1 || len(result.Rows[0].Images["col_2"]) != 1 {
		t.Fatalf("WPS DISPIMG 图片未读取: %+v", result.Rows)
	}
	if _, hasText := result.Rows[0].Cells["col_2"]; hasText {
		t.Fatalf("DISPIMG 单元格不应残留内部 ID 文本: %+v", result.Rows[0].Cells)
	}
}

func TestImportWorkbookIgnoresSideNoteMergeBlock(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "来访登记"); err != nil {
		t.Fatal(err)
	}
	headers := []string{"编号", "信访时间", "信访人", "人数", "性质", "责任部门", "联系电话", "地址"}
	for index, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(index+1, 1)
		_ = book.SetCellValue("来访登记", cell, header)
	}
	for row := 2; row <= 26; row++ {
		cell, _ := excelize.CoordinatesToCellName(1, row)
		values := []any{row - 1, "2025.7.1", "来访人", 1, "个访", "动迁办", "13800000000", "某路1号"}
		_ = book.SetSheetRow("来访登记", cell, &values)
	}
	// 数据区右侧跨多行的说明合并块，不应把整段数据误判成表头。
	if err := book.SetCellValue("来访登记", "I2", "注意事项：请于每月25日前上报"); err != nil {
		t.Fatal(err)
	}
	if err := book.MergeCell("来访登记", "I2", "K26"); err != nil {
		t.Fatal(err)
	}
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	workbook, err := LoadImportWorkbook(buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheetByName(t, workbook, "来访登记")
	detection := sheet.DetectLayout()
	if detection.HeaderStartRow != 1 || detection.HeaderEndRow != 1 || detection.DataStartRow != 2 {
		t.Fatalf("侧边说明合并块不应拖偏表头/数据行: %+v", detection)
	}
	if detection.Confidence != "high" {
		t.Fatalf("置信度应为 high: %+v", detection)
	}
	result, err := sheet.Extract(ImportSettings{HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 25 {
		t.Fatalf("应提取 25 行数据，实际 %d", len(result.Rows))
	}
	if len(result.Columns) != len(headers) {
		t.Fatalf("表头范围外的说明区不应生成额外列，实际 %d 列", len(result.Columns))
	}
	for _, warning := range result.Warnings {
		if warning.Code == "missing_header" {
			t.Fatalf("不应为说明区生成缺失表头提示: %+v", result.Warnings)
		}
	}
}
