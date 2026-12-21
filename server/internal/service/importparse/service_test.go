package importparse

import (
	"bytes"
	"context"
	"encoding/base64"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/library/xlsx"
)

func buildServiceTestWorkbook(t *testing.T) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "明细"); err != nil {
		t.Fatal(err)
	}
	for cell, value := range map[string]any{
		"A1": "汇总表", "A2": "序号", "B2": "姓名", "C2": "备注",
		"A3": 1, "B3": "张三", "C3": "同备注",
		"A4": 2, "B4": "李四",
	} {
		if err := book.SetCellValue("明细", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	for _, area := range []struct{ from, to string }{{"A1", "C1"}, {"C3", "C4"}} {
		if err := book.MergeCell("明细", area.from, area.to); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := book.NewSheet("空表"); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewSheet("隐藏表"); err != nil {
		t.Fatal(err)
	}
	if err := book.SetCellValue("隐藏表", "A1", 1); err != nil {
		t.Fatal(err)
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

func TestParseImportSessionAndDataset(t *testing.T) {
	workbook := buildServiceTestWorkbook(t)
	parsed, err := ParseUpload("样例.xlsx", workbook)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.FileName != "样例.xlsx" || len(parsed.Sheets) != 3 {
		t.Fatalf("解析结果不正确: %+v", parsed)
	}
	detail := parsed.Sheets[0]
	if detail.Name != "明细" || !detail.Included || detail.HeaderStartRow != 2 || detail.DataStartRow != 3 {
		t.Fatalf("明细探测不正确: %+v", detail)
	}
	if parsed.Sheets[1].Included {
		t.Fatal("空表默认不应选中")
	}
	if parsed.Sheets[2].Included || !parsed.Sheets[2].Hidden {
		t.Fatal("隐藏表默认不应选中")
	}

	view, err := PreviewSession(context.Background(), "actor-test", parsed.SessionID, []SheetSetting{{
		Index: 0, Included: true, HeaderStartRow: 2, HeaderEndRow: 2, DataStartRow: 3, FillMerged: true,
	}}, false, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if view.Report.SheetIncluded != 1 || view.Report.SheetTotal != 3 {
		t.Fatalf("报告工作表统计不正确: %+v", view.Report)
	}
	if view.Report.RowTotal != 2 || view.TotalRows != 2 || len(view.Rows) != 2 {
		t.Fatalf("数据行统计不正确: report=%+v rows=%d", view.Report, len(view.Rows))
	}
	if view.Rows[1].Cells[2].Text != "同备注" {
		t.Fatalf("合并单元格应向下填充: %+v", view.Rows[1])
	}
	if len(view.Sheets) != 1 || len(view.Sheets[0].Columns) != 3 || view.Sheets[0].Columns[0].Label != "序号" {
		t.Fatalf("列信息不正确: %+v", view.Sheets)
	}
	if view.Report.DurationMs < 0 {
		t.Fatalf("报告耗时不正确: %+v", view.Report)
	}

	pageView, err := GetDatasetView(view.ID, 0, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if pageView.Page != 2 || len(pageView.Rows) != 1 || pageView.Rows[0].ExcelRow != 4 {
		t.Fatalf("分页不正确: %+v", pageView)
	}
	if view.Confirmed {
		t.Fatal("预览数据集默认不应为已确认")
	}
	if _, ok := ReadDataset(view.ID); ok {
		t.Fatal("未确认的预览数据集不应被业务模块读取")
	}
	confirmed, err := ConfirmDataset(view.ID, 0, 1, 50)
	if err != nil || !confirmed.Confirmed {
		t.Fatalf("确认导入失败: %v %+v", err, confirmed)
	}
	dataset, ok := ReadDataset(view.ID)
	if !ok || dataset.ID != view.ID || len(dataset.Sheets) != 1 || !dataset.Confirmed {
		t.Fatalf("业务模块读取数据集失败: %v %+v", ok, dataset)
	}

	if _, err = PreviewSession(context.Background(), "actor-test", parsed.SessionID, []SheetSetting{{Index: 0, Included: false}}, false, false, nil); err == nil {
		t.Fatal("没有任何选中工作表时应报错")
	}
	if _, err = ParseUpload("样例.csv", workbook); err == nil {
		t.Fatal("非 xlsx 应报错")
	}
	if _, err = GetDatasetView("missing", 0, 1, 50); err == nil {
		t.Fatal("不存在的数据集应报错")
	}
}

func buildMergeTestWorkbook(t *testing.T) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "一组"); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewSheet("二组"); err != nil {
		t.Fatal(err)
	}
	write := func(sheet, cell string, value any) {
		if err := book.SetCellValue(sheet, cell, value); err != nil {
			t.Fatal(err)
		}
	}
	write("一组", "A1", "序号")
	write("一组", "B1", "姓名")
	write("一组", "C1", "数量")
	write("一组", "A2", 1)
	write("一组", "B2", "张三")
	write("一组", "C2", 10)
	write("一组", "A3", 2)
	write("一组", "B3", "李四")
	write("一组", "C3", 20)
	write("二组", "A1", "序号")
	write("二组", "B1", "姓名")
	write("二组", "C1", "数量")
	write("二组", "D1", "备注")
	write("二组", "A2", 3)
	write("二组", "B2", "王五")
	write("二组", "C2", 30)
	write("二组", "D2", "新增")
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestPreviewSessionMergeSheets(t *testing.T) {
	workbook := buildMergeTestWorkbook(t)
	parsed, err := ParseUpload("合并样例.xlsx", workbook)
	if err != nil {
		t.Fatal(err)
	}
	settings := []SheetSetting{
		{Index: 0, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
		{Index: 1, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
	}
	view, err := PreviewSession(context.Background(), "actor-test", parsed.SessionID, settings, true, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !view.Merged || len(view.Sheets) != 1 || view.Sheets[0].Name != "合并数据" {
		t.Fatalf("合并视图不正确: %+v", view)
	}
	if len(view.Sheets[0].Columns) != 5 {
		t.Fatalf("合并列数应为 5（子表名称+4 列），实际 %+v", view.Sheets[0].Columns)
	}
	if view.Sheets[0].Columns[0].Label != "子表名称" {
		t.Fatalf("首列应为子表名称: %+v", view.Sheets[0].Columns)
	}
	if view.Report.RowTotal != 3 || view.TotalRows != 3 || len(view.Rows) != 3 {
		t.Fatalf("合并后行数不正确: report=%+v rows=%d", view.Report, len(view.Rows))
	}
	indexOf := func(label string) int {
		for index, column := range view.Sheets[0].Columns {
			if column.Label == label {
				return index
			}
		}
		t.Fatalf("找不到列 %q: %+v", label, view.Sheets[0].Columns)
		return -1
	}
	sheetIndex, nameIndex, remarkIndex := indexOf("子表名称"), indexOf("姓名"), indexOf("备注")
	if view.Rows[0].Cells[sheetIndex].Text != "一组" || view.Rows[1].Cells[sheetIndex].Text != "一组" {
		t.Fatalf("合并行子表名称不正确: %+v", view.Rows)
	}
	if view.Rows[2].Cells[sheetIndex].Text != "二组" ||
		view.Rows[2].Cells[nameIndex].Text != "王五" ||
		view.Rows[2].Cells[remarkIndex].Text != "新增" {
		t.Fatalf("第二张子表未对齐合并: %+v", view.Rows[2])
	}
	for _, row := range view.Rows {
		if len(row.Cells) != len(view.Sheets[0].Columns) {
			t.Fatalf("行单元格应与列数对齐: cells=%d columns=%d", len(row.Cells), len(view.Sheets[0].Columns))
		}
	}
}

func buildSummaryTestWorkbook(t *testing.T) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "汇总"); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewSheet("一组"); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewSheet("二组"); err != nil {
		t.Fatal(err)
	}
	write := func(sheet, cell string, value any) {
		if err := book.SetCellValue(sheet, cell, value); err != nil {
			t.Fatal(err)
		}
	}
	write("汇总", "A1", "单位")
	write("汇总", "B1", "合计")
	write("汇总", "A2", "一组")
	write("汇总", "B2", 2)
	for _, sheet := range []string{"一组", "二组"} {
		write(sheet, "A1", "序号")
		write(sheet, "B1", "姓名")
		write(sheet, "C1", "数量")
		write(sheet, "A2", 1)
		write(sheet, "B2", "张三")
		write(sheet, "C2", 10)
		write(sheet, "A3", 2)
		write(sheet, "B3", "李四")
		write(sheet, "C3", 20)
		write(sheet, "A4", "合计")
		write(sheet, "C4", 30)
	}
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestSummarySheetAndSummaryRows(t *testing.T) {
	workbook := buildSummaryTestWorkbook(t)
	parsed, err := ParseUpload("汇总样例.xlsx", workbook)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Sheets[0].Summary || parsed.Sheets[0].Included {
		t.Fatalf("汇总表应被识别并默认不导入: %+v", parsed.Sheets[0])
	}
	if parsed.Sheets[1].Summary || !parsed.Sheets[1].Included || parsed.Sheets[2].Summary || !parsed.Sheets[2].Included {
		t.Fatalf("明细表不应被识别为汇总表: %+v", parsed.Sheets)
	}
	if strings.Join(parsed.Sheets[1].Headers, "|") != strings.Join(parsed.Sheets[2].Headers, "|") {
		t.Fatalf("明细表头应一致: %+v %+v", parsed.Sheets[1].Headers, parsed.Sheets[2].Headers)
	}
	settings := []SheetSetting{
		{Index: 0, Included: false, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
		{Index: 1, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
		{Index: 2, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
	}
	view, err := PreviewSession(context.Background(), "actor-test", parsed.SessionID, settings, true, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if view.Report.SummaryRows != 2 || view.Report.RowTotal != 4 || len(view.Rows) != 4 {
		t.Fatalf("合计行应被排除并计数: report=%+v rows=%d", view.Report, len(view.Rows))
	}
	if view.Sheets[0].Name != "合并数据" || len(view.Sheets[0].Columns) != 4 {
		t.Fatalf("合并结果不正确: %+v", view.Sheets)
	}
	// 汇总表不能混进合并导入
	if _, err = PreviewSession(context.Background(), "actor-test", parsed.SessionID, []SheetSetting{
		{Index: 0, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
		{Index: 1, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
	}, true, true, nil); err == nil {
		t.Fatal("汇总表随合并导入时应报错")
	}
	// 关闭合并后可以单独导入汇总表
	summaryView, err := PreviewSession(context.Background(), "actor-test", parsed.SessionID, []SheetSetting{
		{Index: 0, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
	}, false, false, nil)
	if err != nil || summaryView.Sheets[0].Name != "汇总" || len(summaryView.Rows) != 1 {
		t.Fatalf("汇总表应支持单独导入: %v %+v", err, summaryView)
	}
}

func TestSummaryClassificationEdgeCases(t *testing.T) {
	// 只有一张表且名字叫「汇总」时不应自动排除
	single := excelize.NewFile()
	defer single.Close()
	_ = single.SetSheetName("Sheet1", "汇总")
	_ = single.SetCellValue("汇总", "A1", "单位")
	_ = single.SetCellValue("汇总", "B1", "合计")
	_ = single.SetCellValue("汇总", "A2", "一组")
	_ = single.SetCellValue("汇总", "B2", 10)
	var buffer bytes.Buffer
	if err := single.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseUpload("单表.xlsx", buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Sheets[0].Summary || !parsed.Sheets[0].Included {
		t.Fatalf("唯一工作表不应被自动排除: %+v", parsed.Sheets[0])
	}

	// 普通工作表名但标题是「汇总表」，且存在两张同表头明细表时应识别为汇总
	book := excelize.NewFile()
	defer book.Close()
	_ = book.SetSheetName("Sheet1", "表1")
	_, _ = book.NewSheet("一组")
	_, _ = book.NewSheet("二组")
	write := func(sheet, cell string, value any) { _ = book.SetCellValue(sheet, cell, value) }
	write("表1", "A1", "汇总表")
	write("表1", "A2", "单位")
	write("表1", "B2", "人数")
	write("表1", "A3", "一组")
	write("表1", "B3", 2)
	for _, sheet := range []string{"一组", "二组"} {
		write(sheet, "A1", "序号")
		write(sheet, "B1", "姓名")
		write(sheet, "A2", 1)
		write(sheet, "B2", "张三")
	}
	buffer.Reset()
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	parsed, err = ParseUpload("标题汇总.xlsx", buffer.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Sheets[0].Summary || parsed.Sheets[0].Included {
		t.Fatalf("标题为汇总表的表应识别为汇总: %+v", parsed.Sheets[0])
	}
	if parsed.Sheets[1].Summary || parsed.Sheets[2].Summary {
		t.Fatalf("明细表不应识别为汇总: %+v", parsed.Sheets)
	}
}

func TestParseBusinessWorkbookUsesImportParserLimits(t *testing.T) {
	data := buildServiceTestWorkbook(t)
	book, err := ParseBusinessWorkbook(data, xlsx.DefaultLimit)
	if err != nil {
		t.Fatal(err)
	}
	names := book.SheetNames()
	if len(names) != 3 || names[0] != "明细" || names[2] != "隐藏表" {
		t.Fatalf("工作表列表不正确: %+v", names)
	}
	sheet, err := ParseBusinessSheet(data, xlsx.DefaultLimit, "明细")
	if err != nil {
		t.Fatal(err)
	}
	if len(sheet.Rows) < 3 || sheet.Rows[1].Raw[0] != "序号" {
		t.Fatalf("明细行读取不正确: %+v", sheet.Rows)
	}
	if _, err = ParseBusinessSheet(data, xlsx.DefaultLimit, "不存在"); err == nil ||
		!strings.Contains(err.Error(), "找不到") {
		t.Fatalf("缺少工作表应报错: %v", err)
	}
	if _, err = ParseBusinessWorkbookBase64("not-base64", xlsx.DefaultLimit); err == nil ||
		!strings.Contains(err.Error(), "编码") {
		t.Fatalf("非法 base64 应报错: %v", err)
	}
	// 超过默认列上限应被同一套行列限制拦下。
	big := excelize.NewFile()
	row := make([]any, xlsx.MaxColumns+1)
	for index := range row {
		row[index] = "x"
	}
	_ = big.SetSheetRow("Sheet1", "A1", &row)
	buffer, err := big.WriteToBuffer()
	_ = big.Close()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ParseBusinessWorkbook(buffer.Bytes(), xlsx.DefaultLimit); err == nil ||
		!strings.Contains(err.Error(), "行列超过限制") {
		t.Fatalf("超列应被拒绝: %v", err)
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	decoded, err := ParseBusinessWorkbookBase64(encoded, xlsx.DefaultLimit)
	if err != nil || len(decoded.Sheets) != 3 {
		t.Fatalf("base64 解析失败: %v %+v", err, decoded)
	}
}

func TestBusinessWorkbookHonorsImportLimits(t *testing.T) {
	book := excelize.NewFile()
	rows := make([][]any, xlsx.MaxRows+1)
	for index := range rows {
		rows[index] = []any{"x", index}
	}
	for index, row := range rows {
		axis, _ := excelize.CoordinatesToCellName(1, index+1)
		_ = book.SetSheetRow("Sheet1", axis, &row)
	}
	buffer, err := book.WriteToBuffer()
	_ = book.Close()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ParseBusinessWorkbook(buffer.Bytes(), xlsx.DefaultLimit); err == nil ||
		!strings.Contains(err.Error(), "行列超过限制") {
		t.Fatalf("默认上限应拦截超行: %v", err)
	}
	sheet, err := ParseBusinessSheet(buffer.Bytes(), xlsx.ImportLimit, "Sheet1")
	if err != nil || len(sheet.Rows) != len(rows) {
		t.Fatalf("原始导入上限应放行超行: %v rows=%d", err, len(sheet.Rows))
	}
}

func TestExportDatasetWorkbook(t *testing.T) {
	parsed, err := ParseUpload("导出测试.xlsx", buildServiceTestWorkbook(t))
	if err != nil {
		t.Fatal(err)
	}
	view, err := PreviewSession(context.Background(), "actor-test", parsed.SessionID, []SheetSetting{{
		Index: 0, Included: true, HeaderStartRow: 2, HeaderEndRow: 2, DataStartRow: 3, FillMerged: true,
	}}, true, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := ExportDataset(context.Background(), view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if exported.FileName != "导出测试-解析数据.xlsx" || exported.FileBase64 == "" {
		t.Fatalf("导出文件信息不正确: %+v", exported)
	}
	raw, err := base64.StdEncoding.DecodeString(exported.FileBase64)
	if err != nil {
		t.Fatal(err)
	}
	book, err := excelize.OpenReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("打开导出工作簿: %v", err)
	}
	defer book.Close()
	if names := book.GetSheetList(); len(names) != 1 || names[0] != "合并数据" {
		t.Fatalf("导出工作表不正确: %+v", names)
	}
	rows, err := book.GetRows("合并数据")
	if err != nil || len(rows) != 3 {
		t.Fatalf("导出行数不正确: %v %+v", err, rows)
	}
	if rows[0][0] != "子表名称" || rows[0][1] != "序号" || rows[1][0] != "明细" || rows[1][1] != "1" {
		t.Fatalf("导出表头或数据不正确: %+v", rows)
	}
}

func TestMergeSheetsCleansHeadersAndDropsEmptyColumns(t *testing.T) {
	first := DatasetSheet{
		Index: 1, Name: "一组",
		Columns: []xlsx.ImportColumn{
			{Key: "col_1", Label: "序号"}, {Key: "col_2", Label: "姓 名"},
			{Key: "col_3", Label: "数\n量"}, {Key: "col_4", Label: "全空列"},
		},
		Rows: []DatasetRow{{
			ExcelRow: 2,
			Cells: []DatasetCell{
				{Text: "1"}, {Text: "张三"}, {Text: "10"}, {},
			},
		}},
	}
	second := DatasetSheet{
		Index: 2, Name: "二组",
		Columns: []xlsx.ImportColumn{
			{Key: "col_1", Label: "序 号"}, {Key: "col_2", Label: "姓名"},
			{Key: "col_3", Label: " 数量 "}, {Key: "col_4", Label: "备 注"},
			{Key: "col_5", Label: "图片列"},
		},
		Rows: []DatasetRow{{
			ExcelRow: 2,
			Cells: []DatasetCell{
				{Text: "2"}, {Text: "李四"}, {Text: "20"}, {Text: "已复核"},
				{Images: []ImageRef{{FileID: "img-1"}}},
			},
		}},
	}
	merged := mergeDatasetSheets([]DatasetSheet{first, second})
	if len(merged.Columns) != 6 {
		t.Fatalf("列头清洗/空列忽略后应剩 6 列（含图片列），实际: %+v", merged.Columns)
	}
	labels := make([]string, 0, len(merged.Columns))
	for _, column := range merged.Columns {
		labels = append(labels, column.Label)
	}
	want := []string{"子表名称", "序号", "姓名", "数量", "备注"}
	if !slices.Equal(labels[:5], want) {
		t.Fatalf("清洗后的合并列不正确: %+v", labels)
	}
	// second 的图片列有值，必须保留；全空列来自 first，应被忽略。
	if !slices.Equal(labels, append(want, "图片列")) {
		t.Fatalf("图片列应保留: %+v", labels)
	}
	rows := merged.Rows
	if len(rows) != 2 || len(rows[0].Cells) != 6 || len(rows[1].Cells) != 6 {
		t.Fatalf("合并行单元格应与列对齐: %+v", rows)
	}
	if rows[0].Cells[1].Text != "1" || rows[1].Cells[1].Text != "2" ||
		rows[0].Cells[2].Text != "张三" || rows[1].Cells[2].Text != "李四" ||
		rows[0].Cells[3].Text != "10" || rows[1].Cells[3].Text != "20" {
		t.Fatalf("列头清洗后数据未对齐: %+v", rows)
	}
	if rows[0].Cells[4].Text != "" || rows[1].Cells[4].Text != "已复核" {
		t.Fatalf("不同列数据应正确留空/填充: %+v", rows)
	}
	if len(rows[1].Cells[5].Images) != 1 || rows[1].Cells[5].Images[0].FileID != "img-1" {
		t.Fatalf("图片列未保留: %+v", rows[1].Cells[5])
	}
}

func TestMergeSheetsCleansHeaderHintsAndParens(t *testing.T) {
	first := DatasetSheet{Index: 1, Name: "一组", Columns: []xlsx.ImportColumn{
		{Key: "col_1", Label: "所属村(居)委"}, {Key: "col_2", Label: "访问规模 （下拉选）"},
		{Key: "col_3", Label: "编号"}, {Key: "col_4", Label: "编号 (2)"},
	}, Rows: []DatasetRow{{ExcelRow: 2, Cells: []DatasetCell{{Text: "甲村"}, {Text: "个访"}, {Text: "1"}, {Text: "A1"}}}}}
	second := DatasetSheet{Index: 2, Name: "二组", Columns: []xlsx.ImportColumn{
		{Key: "col_1", Label: "所属村居委"}, {Key: "col_2", Label: "访问规模"},
		{Key: "col_3", Label: "编号"}, {Key: "col_4", Label: "编号 (2)"},
	}, Rows: []DatasetRow{{ExcelRow: 2, Cells: []DatasetCell{{Text: "乙村"}, {Text: "群访"}, {Text: "2"}, {Text: "B2"}}}}}
	merged := mergeDatasetSheets([]DatasetSheet{first, second})
	labels := make([]string, 0, len(merged.Columns))
	for _, column := range merged.Columns {
		labels = append(labels, column.Label)
	}
	if !slices.Equal(labels, []string{"子表名称", "所属村(居)委", "访问规模", "编号", "编号(2)"}) {
		t.Fatalf("列头提示/括号清洗不正确: %+v", labels)
	}
	if merged.Rows[1].Cells[1].Text != "乙村" || merged.Rows[1].Cells[2].Text != "群访" ||
		merged.Rows[1].Cells[3].Text != "2" || merged.Rows[1].Cells[4].Text != "B2" {
		t.Fatalf("清洗后列数据未对齐: %+v", merged.Rows[1])
	}
}

func buildMergePlanWorkbook(t *testing.T) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "一组"); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewSheet("二组"); err != nil {
		t.Fatal(err)
	}
	write := func(sheet, cell string, value any) { _ = book.SetCellValue(sheet, cell, value) }
	write("一组", "A1", "序号")
	write("一组", "B1", "姓 名")
	write("一组", "C1", "数\n量")
	write("一组", "D1", "全空列")
	write("一组", "A2", 1)
	write("一组", "B2", "张三")
	write("一组", "C2", "10")
	write("一组", "A3", 2)
	write("一组", "B3", "李四")
	write("一组", "C3", "20")
	write("二组", "A1", "序 号")
	write("二组", "B1", "姓名")
	write("二组", "C1", "数量")
	write("二组", "D1", "备注")
	write("二组", "A2", 3)
	write("二组", "B2", "王五")
	write("二组", "C2", "30")
	write("二组", "D2", "已复核")
	var buffer bytes.Buffer
	if err := book.Write(&buffer); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestPreviewSessionMergePlanProfilesAndOverrides(t *testing.T) {
	parsed, err := ParseUpload("计划样例.xlsx", buildMergePlanWorkbook(t))
	if err != nil {
		t.Fatal(err)
	}
	settings := []SheetSetting{
		{Index: 0, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
		{Index: 1, Included: true, HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true},
	}
	view, err := PreviewSession(context.Background(), "actor-test", parsed.SessionID, settings, true, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if view.MergePlan == nil {
		t.Fatal("合并预览应返回合并方案")
	}
	plan := view.MergePlan
	if plan.SheetCount != 2 || plan.TemplateCount != 2 {
		t.Fatalf("合并方案统计不正确: %+v", plan)
	}
	labels := make([]string, 0, len(plan.Columns))
	for _, column := range plan.Columns {
		labels = append(labels, column.Label)
	}
	if !slices.Equal(labels, []string{"子表名称", "序号", "姓名", "数量", "备注"}) {
		t.Fatalf("合并方案列不正确: %+v", labels)
	}
	if len(plan.Sheets) != 2 || len(plan.Sheets[0].Columns) != 4 || len(plan.Sheets[1].Columns) != 4 {
		t.Fatalf("按子表组织的映射方案不正确: %+v", plan.Sheets)
	}
	seq := plan.Columns[1]
	if seq.Label != "序号" || seq.SourceCount != 2 || seq.FilledRows != 3 || seq.TotalRows != 3 {
		t.Fatalf("序号列方案不正确: %+v", seq)
	}
	sourceA := plan.Sheets[0].Columns[0]
	sourceB := plan.Sheets[1].Columns[0]
	if sourceA.TargetKey != "col_1" || sourceA.TargetLabel != "序号" || sourceA.Match != "header" || sourceA.Confidence != 1 {
		t.Fatalf("一组的序号映射不正确: %+v", sourceA)
	}
	if sourceB.TargetLabel != "序号" || sourceB.Match != "header-normalized" || sourceB.Confidence >= 1 {
		t.Fatalf("二组的序号映射不正确: %+v", sourceB)
	}
	if sourceA.Profile.Total == 0 || sourceA.Profile.NonEmpty == 0 || sourceA.Profile.Type == "" {
		t.Fatalf("来源列画像缺失: %+v", sourceA.Profile)
	}
	if len(seq.Samples) == 0 || seq.Type != "number" {
		t.Fatalf("合并列画像不正确: %+v", seq)
	}
	emptySource := plan.Sheets[0].Columns[3]
	if plan.IgnoredCount != 1 || emptySource.TargetKey != "" || emptySource.Match != "ignored-empty" {
		t.Fatalf("空列忽略记录不正确: %+v ignored=%d", emptySource, plan.IgnoredCount)
	}
	if len(view.Sheets[0].Profiles) != len(plan.Columns) {
		t.Fatalf("合并工作表应带列画像: %+v", view.Sheets[0].Profiles)
	}

	// 关闭合并时，工作表摘要仍然带列画像，但不返回合并方案。
	plain, err := PreviewSession(context.Background(), "actor-test", parsed.SessionID, settings, false, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if plain.MergePlan != nil {
		t.Fatal("非合并预览不应返回合并方案")
	}
	if len(plain.Sheets) != 2 || len(plain.Sheets[0].Profiles) != 4 ||
		plain.Sheets[0].Profiles[3].Type != "empty" {
		t.Fatalf("非合并工作表列画像不正确: %+v", plain.Sheets[0].Profiles)
	}

	// 手动覆盖：二组“姓名”独立成列，二组“数量”忽略，二组“备注”手工合并到“姓名”。
	overrides := []MergeOverride{
		{SheetIndex: 1, ColumnIndex: 1, Action: "separate"},
		{SheetIndex: 1, ColumnIndex: 2, Action: "ignore"},
		{SheetIndex: 1, ColumnIndex: 3, Action: "map", TargetLabel: "姓名"},
	}
	overridden, err := PreviewSession(context.Background(), "actor-test", parsed.SessionID, settings, true, true, overrides)
	if err != nil {
		t.Fatal(err)
	}
	if overridden.MergePlan == nil {
		t.Fatal("覆盖后应返回合并方案")
	}
	overrideLabels := make([]string, 0, len(overridden.MergePlan.Columns))
	for _, column := range overridden.MergePlan.Columns {
		overrideLabels = append(overrideLabels, column.Label)
	}
	if !slices.Equal(overrideLabels, []string{"子表名称", "序号", "姓名", "数量", "姓名(2)"}) {
		t.Fatalf("手动覆盖后的列不正确: %+v", overrideLabels)
	}
	manualSources := 0
	ignoredManual := false
	for _, sheet := range overridden.MergePlan.Sheets {
		for _, source := range sheet.Columns {
			if source.Match == "manual" {
				manualSources++
			}
			if source.SourceLabel == "数量" && source.Match == "ignored-manual" {
				ignoredManual = true
			}
		}
	}
	if manualSources != 2 || !ignoredManual {
		t.Fatalf("手动覆盖未体现在方案中: sources=%d plan=%+v", manualSources, overridden.MergePlan.Sheets)
	}
	// 二组行的姓名列来自原“备注”值，独立列保留原姓名。
	var secondRow []string
	for _, row := range overridden.Rows {
		if len(row.Cells) > 4 && row.Cells[0].Text == "二组" {
			secondRow = []string{row.Cells[2].Text, row.Cells[3].Text, row.Cells[4].Text}
			break
		}
	}
	if !slices.Equal(secondRow, []string{"已复核", "", "王五"}) {
		t.Fatalf("手动映射后的行数据不正确: %+v", secondRow)
	}
}
