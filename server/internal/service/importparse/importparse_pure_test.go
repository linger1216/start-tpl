package importparse

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/library/xlsx"
)

// TestSummarySheetLabelDetection 验证汇总表标签归一化、关键词识别与汇总表头判断
func TestSummarySheetLabelDetection(t *testing.T) {
	labelCases := map[string]string{
		"1、汇总表":   "汇总表",
		" 2.3 明细": "明细",
		"--":      "",
	}
	for input, want := range labelCases {
		if got := normalizeSheetLabel(input); got != want {
			t.Fatalf("normalizeSheetLabel(%q)=%q, want %q", input, got, want)
		}
	}
	for _, label := range []string{"汇总表", "合计", "统计", "目录", "1、总览"} {
		if !isSummarySheetLabel(label) {
			t.Fatalf("%q 应识别为汇总表标签", label)
		}
	}
	for _, label := range []string{"", "明细", "一组"} {
		if isSummarySheetLabel(label) {
			t.Fatalf("%q 不应识别为汇总表标签", label)
		}
	}
	if !headersLookLikeSummary([]string{"姓 名", "合 计"}) {
		t.Fatal("表头含合计应识别为汇总")
	}
	if !headersLookLikeSummary([]string{"总计"}) {
		t.Fatal("表头总计应识别为汇总")
	}
	if headersLookLikeSummary([]string{"序号", "姓名", "备注合计"}) {
		t.Fatal("普通表头不应识别为汇总")
	}
}

// TestImportImageHelpers 验证预览支持的图片格式与导入图片命名规则
func TestImportImageHelpers(t *testing.T) {
	for _, ext := range []string{"png", "jpg", "jpeg", "gif", "bmp", "webp"} {
		if !isPreviewableImportImage(ext) {
			t.Fatalf("%q 应支持预览", ext)
		}
	}
	for _, ext := range []string{"svg", "tif", "tiff", "emf", ""} {
		if isPreviewableImportImage(ext) {
			t.Fatalf("%q 不应支持预览", ext)
		}
	}
	if got := importImageFileName("明细", 3, "col_2", "png"); got != "导入解析-明细-R3-col_2.png" {
		t.Fatalf("图片文件名不正确: %q", got)
	}
	if got := importImageFileName(" a/b ", 1, "col_1", "jpg"); got != "导入解析-a-b-R1-col_1.jpg" {
		t.Fatalf("含斜杠表名图片文件名不正确: %q", got)
	}
	if got := importImageFileName("  ", 1, "col_1", "jpg"); got != "导入解析-sheet-R1-col_1.jpg" {
		t.Fatalf("空表名图片文件名不正确: %q", got)
	}
}

// TestExportFileHelpers 验证导出工作簿表名清理去重、文件名、显示宽度与内容类型扩展名
func TestExportFileHelpers(t *testing.T) {
	used := map[string]bool{}
	if got := uniqueExportSheetName("a/b:c", 0, used); got != "a_b_c" {
		t.Fatalf("非法字符清理错误: %q", got)
	}
	if got := uniqueExportSheetName("a/b:c", 1, used); got != "a_b_c (2)" {
		t.Fatalf("重名工作表应追加序号: %q", got)
	}
	if got := uniqueExportSheetName("", 2, map[string]bool{}); got != "Sheet3" {
		t.Fatalf("空表名回退错误: %q", got)
	}
	long := strings.Repeat("很", 35)
	if got := uniqueExportSheetName(long, 0, map[string]bool{}); len([]rune(got)) != 31 {
		t.Fatalf("工作表名应截断到 31 字符: %d", len([]rune(got)))
	}
	if digits(0) != "0" || digits(12) != "12" {
		t.Fatalf("digits 转换错误: %q %q", digits(0), digits(12))
	}
	if got := exportDatasetFileName("dir/样例.xlsx"); got != "样例-解析数据.xlsx" {
		t.Fatalf("导出文件名不正确: %q", got)
	}
	if displayWidth("a中") != 3 {
		t.Fatalf("显示宽度错误: %v", displayWidth("a中"))
	}
	if extensionFromContentType("image/png") != ".png" ||
		extensionFromContentType("image/jpeg") != ".jpeg" ||
		extensionFromContentType("image/gif") != ".gif" ||
		extensionFromContentType("application/octet-stream") != ".png" {
		t.Fatal("内容类型转扩展名错误")
	}
}

// TestExportImageScaleBounds 验证导出图片缩放因子的默认值、上限与下限
func TestExportImageScaleBounds(t *testing.T) {
	if got := exportImageScale([]byte("not-image")); got != 0.25 {
		t.Fatalf("非法图片应使用默认缩放: %v", got)
	}
	small := image.NewRGBA(image.Rect(0, 0, 1, 1))
	small.Set(0, 0, color.RGBA{A: 255})
	var smallBuf bytes.Buffer
	if err := png.Encode(&smallBuf, small); err != nil {
		t.Fatal(err)
	}
	if got := exportImageScale(smallBuf.Bytes()); got != 1 {
		t.Fatalf("小图缩放应保持 1: %v", got)
	}
	big := image.NewRGBA(image.Rect(0, 0, 100, 1600))
	var bigBuf bytes.Buffer
	if err := png.Encode(&bigBuf, big); err != nil {
		t.Fatal(err)
	}
	if got := exportImageScale(bigBuf.Bytes()); got != 0.05 {
		t.Fatalf("超大图缩放应封顶 0.05: %v", got)
	}
	mid := image.NewRGBA(image.Rect(0, 0, 100, 1000))
	var midBuf bytes.Buffer
	if err := png.Encode(&midBuf, mid); err != nil {
		t.Fatal(err)
	}
	if got := exportImageScale(midBuf.Bytes()); math.Abs(got-0.072) > 1e-9 {
		t.Fatalf("中等图缩放应按高度限制: %v", got)
	}
}

// TestBuildDatasetViewPagination 验证数据集视图的分页默认值、页大小上限与未知工作表回退
func TestBuildDatasetViewPagination(t *testing.T) {
	rows := []DatasetRow{
		{ExcelRow: 2, Cells: []DatasetCell{{Text: "1"}}},
		{ExcelRow: 3, Cells: []DatasetCell{{Text: "2"}}},
		{ExcelRow: 4, Cells: []DatasetCell{{Text: "3"}}},
	}
	dataset := &Dataset{
		ID: "ds-1", FileName: "a.xlsx", CreatedAt: time.Unix(0, 0),
		Sheets: []DatasetSheet{
			{Index: 5, Name: "明细", Columns: []xlsx.ImportColumn{{Key: "col_1", Label: "序号"}}, Rows: rows},
			{Index: 7, Name: "附表", Columns: []xlsx.ImportColumn{{Key: "col_1", Label: "序号"}}, Rows: rows[:1]},
		},
	}
	view := buildDatasetView(dataset, 5, 2, 1)
	if view.ActiveSheetIndex != 5 || view.Page != 2 || view.PageSize != 1 || view.TotalRows != 3 ||
		len(view.Rows) != 1 || view.Rows[0].ExcelRow != 3 {
		t.Fatalf("指定工作表分页不正确: %+v", view)
	}
	defaulted := buildDatasetView(dataset, 7, 0, 0)
	if defaulted.ActiveSheetIndex != 7 || defaulted.Page != 1 || defaulted.PageSize != 50 || defaulted.TotalRows != 1 {
		t.Fatalf("默认分页不正确: %+v", defaulted)
	}
	clamped := buildDatasetView(dataset, 999, 1, 9999)
	if clamped.ActiveSheetIndex != 5 || clamped.PageSize != 500 || clamped.TotalRows != 3 {
		t.Fatalf("未知工作表回退/页大小上限不正确: %+v", clamped)
	}
	outOfRange := buildDatasetView(dataset, 5, 10, 50)
	if len(outOfRange.Rows) != 0 || outOfRange.TotalRows != 3 {
		t.Fatalf("越界页码行为不正确: %+v", outOfRange)
	}
}

// TestStoreImportImageSkippedAndCached 验证不支持格式跳过、空数据忽略与缓存命中复用文件
func TestStoreImportImageSkippedAndCached(t *testing.T) {
	entry := &sessionEntry{imageFiles: map[string]string{}}
	ref, warning, err := storeImportImage(context.Background(), "actor", entry, "明细", 2, "col_2", xlsx.ImportImage{
		Extension: ".svg", Name: "x", ContentType: "image/svg+xml", Data: []byte("svg"),
	})
	if err != nil || ref != nil || warning == nil || warning.Code != "image_skipped" {
		t.Fatalf("不支持的图片格式应跳过并提示: ref=%+v warning=%+v err=%v", ref, warning, err)
	}
	ref, warning, err = storeImportImage(context.Background(), "actor", entry, "明细", 2, "col_2", xlsx.ImportImage{
		Extension: "png", Name: "x", ContentType: "image/png",
	})
	if err != nil || ref != nil || warning != nil {
		t.Fatalf("空图片数据应静默跳过: ref=%+v warning=%+v err=%v", ref, warning, err)
	}
	data := []byte("cached-image")
	sum := sha256.Sum256(data)
	entry.imageFiles["png:"+hex.EncodeToString(sum[:])] = "file-1"
	ref, warning, err = storeImportImage(context.Background(), "actor", entry, "明细", 2, "col_2", xlsx.ImportImage{
		Extension: "PNG", Name: "x.png", ContentType: "image/png", Data: data,
	})
	if err != nil || warning != nil || ref == nil || ref.FileID != "file-1" || ref.Name != "x.png" {
		t.Fatalf("缓存命中应复用文件: ref=%+v warning=%+v err=%v", ref, warning, err)
	}
}

// TestDatasetLifecycleExpiry 验证过期数据集/会话被拒绝并清理，未确认数据集不可读取
func TestDatasetLifecycleExpiry(t *testing.T) {
	store.mu.Lock()
	store.datasets["pure-missing"] = &datasetEntry{
		dataset: &Dataset{ID: "pure-missing"}, expiresAt: time.Now().Add(-time.Minute),
	}
	store.datasets["pure-unconfirmed"] = &datasetEntry{
		dataset: &Dataset{ID: "pure-unconfirmed"}, expiresAt: time.Now().Add(time.Hour),
	}
	store.sessions["pure-expired-session"] = &sessionEntry{
		session: &ParseResult{SessionID: "pure-expired-session"}, expiresAt: time.Now().Add(-time.Minute),
	}
	store.mu.Unlock()
	t.Cleanup(func() {
		store.mu.Lock()
		delete(store.datasets, "pure-missing")
		delete(store.datasets, "pure-unconfirmed")
		delete(store.sessions, "pure-expired-session")
		store.mu.Unlock()
	})
	if _, err := GetDatasetView("pure-missing", 0, 1, 50); err == nil {
		t.Fatal("过期数据集应报错")
	}
	store.mu.Lock()
	_, stillExists := store.datasets["pure-missing"]
	store.mu.Unlock()
	if stillExists {
		t.Fatal("过期数据集应被清理")
	}
	if _, ok := ReadDataset("pure-unconfirmed"); ok {
		t.Fatal("未确认数据集不应可读取")
	}
	if _, err := PreviewSession(context.Background(), "actor", "pure-expired-session",
		[]SheetSetting{{Index: 0}}, false, false, nil); err == nil {
		t.Fatal("过期会话应报错")
	}
}

// TestPreviewSessionRejectsInvalidSettings 验证预览会话对空设置、未知/重复表序号与会话缺失的拒绝
func TestPreviewSessionRejectsInvalidSettings(t *testing.T) {
	parsed, err := ParseUpload("校验.xlsx", buildServiceTestWorkbook(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PreviewSession(context.Background(), "actor", parsed.SessionID, nil, false, false, nil); err == nil {
		t.Fatal("空工作表设置应报错")
	}
	if _, err := PreviewSession(context.Background(), "actor", parsed.SessionID,
		[]SheetSetting{{Index: 99, Included: true}}, false, false, nil); err == nil {
		t.Fatal("不存在的工作表序号应报错")
	}
	if _, err := PreviewSession(context.Background(), "actor", parsed.SessionID,
		[]SheetSetting{{Index: 0, Included: true}, {Index: 0, Included: true}}, false, false, nil); err == nil {
		t.Fatal("重复工作表序号应报错")
	}
	if _, err := PreviewSession(context.Background(), "actor", "missing-session",
		[]SheetSetting{{Index: 0}}, false, false, nil); err == nil {
		t.Fatal("不存在的会话应报错")
	}
}

// TestParseUploadValidation 验证上传解析对非法文件名、非 xlsx 与空内容的拒绝
func TestParseUploadValidation(t *testing.T) {
	workbook := buildServiceTestWorkbook(t)
	for _, name := range []string{"", "  ", "a/b.xlsx", `a\b.xlsx`} {
		if _, err := ParseUpload(name, workbook); err == nil {
			t.Fatalf("非法文件名 %q 应报错", name)
		}
	}
	if _, err := ParseUpload("样例.csv", workbook); err == nil {
		t.Fatal("非 xlsx 应报错")
	}
	if _, err := ParseUpload("样例.xlsx", nil); err == nil {
		t.Fatal("空内容应报错")
	}
}

// TestParseBusinessWorkbookBase64Validation 验证业务 base64 导入对空串、非法编码与超长编码的拒绝
func TestParseBusinessWorkbookBase64Validation(t *testing.T) {
	if _, err := ParseBusinessWorkbookBase64("", xlsx.DefaultLimit); err == nil {
		t.Fatal("空 base64 应报错")
	}
	if _, err := ParseBusinessWorkbookBase64("not-base64", xlsx.DefaultLimit); err == nil {
		t.Fatal("非法 base64 应报错")
	}
	oversized := strings.Repeat("A", int((xlsx.DefaultLimit.FileBytes/3+1)*4+9))
	if _, err := ParseBusinessWorkbookBase64(oversized, xlsx.DefaultLimit); err == nil || !strings.Contains(err.Error(), "无效") {
		t.Fatalf("超长 base64 应报错: %v", err)
	}
}

func buildValidateTestWorkbook(t *testing.T, sheet string, rows [][]any) []byte {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", sheet); err != nil {
		t.Fatal(err)
	}
	for rowIndex, row := range rows {
		axis, err := excelize.CoordinatesToCellName(1, rowIndex+1)
		if err != nil {
			t.Fatal(err)
		}
		if err := book.SetSheetRow(sheet, axis, &row); err != nil {
			t.Fatal(err)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

// TestValidateReportWorkbookUploadStructure 验证填报上传校验对结构一致、列数/表头不一致与参数越界的处理
func TestValidateReportWorkbookUploadStructure(t *testing.T) {
	template := buildValidateTestWorkbook(t, "明细", [][]any{
		{"姓名", "数量"},
		{"样例", 0},
	})
	if err := ValidateReportWorkbookUpload(template, nil, "明细", 2); err != nil {
		t.Fatalf("合法模板校验失败: %v", err)
	}
	same := buildValidateTestWorkbook(t, "明细", [][]any{
		{"姓名", "数量"},
		{"张三", 1},
		{"李四", 2},
	})
	if err := ValidateReportWorkbookUpload(template, same, "明细", 2); err != nil {
		t.Fatalf("结构一致的上传文件应通过: %v", err)
	}
	badHeader := buildValidateTestWorkbook(t, "明细", [][]any{
		{"名字", "数量"},
		{"张三", 1},
	})
	if err := ValidateReportWorkbookUpload(template, badHeader, "明细", 2); err == nil || !strings.Contains(err.Error(), "结构与模板不一致") {
		t.Fatalf("表头不一致应报错: %v", err)
	}
	extraColumn := buildValidateTestWorkbook(t, "明细", [][]any{
		{"姓名", "数量", "备注"},
		{"张三", 1, "x"},
	})
	if err := ValidateReportWorkbookUpload(template, extraColumn, "明细", 2); err == nil || !strings.Contains(err.Error(), "结构与模板不一致") {
		t.Fatalf("列数不一致应报错: %v", err)
	}
	if err := ValidateReportWorkbookUpload(template, nil, "明细", 0); err == nil || !strings.Contains(err.Error(), "数据起始行") {
		t.Fatalf("非法数据起始行应报错: %v", err)
	}
	if err := ValidateReportWorkbookUpload(template, nil, "明细", xlsx.MaxRows+1); err == nil || !strings.Contains(err.Error(), "数据起始行") {
		t.Fatalf("超界数据起始行应报错: %v", err)
	}
	if err := ValidateReportWorkbookUpload(template, nil, "明细", 5); err == nil || !strings.Contains(err.Error(), "样例") {
		t.Fatalf("缺少样例行应报错: %v", err)
	}
	if err := ValidateReportWorkbookUpload(template, same, "不存在", 2); err == nil || !strings.Contains(err.Error(), "找不到") {
		t.Fatalf("缺少工作表应报错: %v", err)
	}
}

// TestMemoryStoreEvictsOldest 验证会话与数据集超过上限时淘汰最早过期项并保留新项
func TestMemoryStoreEvictsOldest(t *testing.T) {
	now := time.Now()
	mem := &memoryStore{sessions: map[string]*sessionEntry{}, datasets: map[string]*datasetEntry{}}
	for index := 0; index < maxSessions; index++ {
		id := "s-" + digits(index+1)
		mem.putSessionLocked(&sessionEntry{
			session:   &ParseResult{SessionID: id},
			expiresAt: now.Add(time.Duration(index+1) * time.Minute),
		})
	}
	mem.putSessionLocked(&sessionEntry{
		session:   &ParseResult{SessionID: "s-new"},
		expiresAt: now.Add(time.Hour),
	})
	if len(mem.sessions) != maxSessions {
		t.Fatalf("新增会话后应保持上限: %d", len(mem.sessions))
	}
	if _, ok := mem.sessions["s-1"]; ok {
		t.Fatal("最早过期的会话应被淘汰")
	}
	if _, ok := mem.sessions["s-new"]; !ok {
		t.Fatal("新会话应被保留")
	}
	for index := 0; index < maxDatasets; index++ {
		id := "d-" + digits(index+1)
		mem.putDatasetLocked(&datasetEntry{
			dataset:   &Dataset{ID: id},
			expiresAt: now.Add(time.Duration(index+1) * time.Minute),
		})
	}
	mem.putDatasetLocked(&datasetEntry{
		dataset:   &Dataset{ID: "d-new"},
		expiresAt: now.Add(time.Hour),
	})
	if len(mem.datasets) != maxDatasets {
		t.Fatalf("新增数据集后应保持上限: %d", len(mem.datasets))
	}
	if _, ok := mem.datasets["d-1"]; ok {
		t.Fatal("最早过期的数据集应被淘汰")
	}
	if _, ok := mem.datasets["d-new"]; !ok {
		t.Fatal("新数据集应被保留")
	}
}

// TestMemoryStorePruneExpired 验证过期会话与过期数据集会被清理，未过期项保留
func TestMemoryStorePruneExpired(t *testing.T) {
	now := time.Now()
	mem := &memoryStore{
		sessions: map[string]*sessionEntry{
			"expired": {expiresAt: now.Add(-time.Minute)},
			"fresh":   {expiresAt: now.Add(time.Minute)},
		},
		datasets: map[string]*datasetEntry{
			"expired": {expiresAt: now.Add(-time.Minute)},
			"fresh":   {expiresAt: now.Add(time.Minute)},
		},
	}
	mem.pruneLocked(now)
	if _, ok := mem.sessions["expired"]; ok {
		t.Fatal("过期会话应被清理")
	}
	if _, ok := mem.sessions["fresh"]; !ok {
		t.Fatal("未过期会话应保留")
	}
	if _, ok := mem.datasets["expired"]; ok {
		t.Fatal("过期数据集应被清理")
	}
	if _, ok := mem.datasets["fresh"]; !ok {
		t.Fatal("未过期数据集应保留")
	}
}
