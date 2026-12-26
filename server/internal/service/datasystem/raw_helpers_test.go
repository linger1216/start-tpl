package datasystem

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/library/xlsx"
	"stacktpl/server/internal/model/entity"
)

// 校验原始数据解码保留单元格并仅在入档信息有内容时返回 Archive。
func TestDecodeRawRecordRestoresCellsAndArchive(t *testing.T) {
	row := entity.DataRaw{
		Id: "raw-1", SourceId: "source-1", Status: 1, CreatedBy: "u1", UpdatedBy: "u2",
		AttrsJson:   `{"姓名":"张三","手机":"13800138000"}`,
		ArchiveJson: `{"status":"done","reason":"ok","message":"已入档","at":"2026-12-01 10:00:00"}`,
	}
	record, err := decodeRawRecord(row)
	if err != nil {
		t.Fatalf("解码失败: %v", err)
	}
	if record.ID != "raw-1" || record.SourceID != "source-1" || record.Cells["姓名"] != "张三" || record.Cells["手机"] != "13800138000" {
		t.Fatalf("基础信息或单元格不对: %+v", record)
	}
	if record.Metadata.CreatedBy != "u1" || record.Metadata.UpdatedBy != "u2" {
		t.Fatalf("审计字段不对: %+v", record.Metadata)
	}
	if record.Archive == nil || record.Archive.Status != "done" || record.Archive.Reason != "ok" || record.Archive.Message != "已入档" {
		t.Fatalf("入档结果不对: %+v", record.Archive)
	}

	emptyArchive := row
	emptyArchive.ArchiveJson = `{}`
	record, err = decodeRawRecord(emptyArchive)
	if err != nil {
		t.Fatalf("空入档信息不应报错: %v", err)
	}
	if record.Archive != nil {
		t.Fatalf("空入档信息不应返回 Archive: %+v", record.Archive)
	}

	badAttrs := row
	badAttrs.AttrsJson = `not-json`
	if _, err = decodeRawRecord(badAttrs); err == nil {
		t.Fatal("损坏的单元格 JSON 应报错")
	}
	badArchive := row
	badArchive.ArchiveJson = `not-json`
	if _, err = decodeRawRecord(badArchive); err == nil {
		t.Fatal("损坏的入档 JSON 应报错")
	}
}

// 校验原始单元格清洗只保留配置列并去除首尾空白。
func TestNormalizeCellsKeepsConfiguredFieldsAndTrims(t *testing.T) {
	config := SourceConfig{Fields: []SourceField{{Key: "name", Label: "姓名"}, {Key: "phone", Label: "手机"}}}
	cells := normalizeCells(config, map[string]string{"name": " 张三 ", "phone": "", "extra": "忽略"})
	if len(cells) != 2 {
		t.Fatalf("应只保留配置列: %#v", cells)
	}
	if cells["name"] != "张三" {
		t.Fatalf("值应去除首尾空白: %q", cells["name"])
	}
	if value, ok := cells["phone"]; !ok || value != "" {
		t.Fatalf("配置列为空也应保留键: %#v", cells)
	}
	if _, ok := cells["extra"]; ok {
		t.Fatalf("未配置列不应写入: %#v", cells)
	}
}

// 校验工作簿上传校验文件名、编码内容与大小上限。
func TestDecodeWorkbookLimitValidatesNameContentAndSize(t *testing.T) {
	content := []byte("fake-xlsx-content")
	upload, err := decodeWorkbookLimit(" 房屋台账.xlsx ", base64.StdEncoding.EncodeToString(content), xlsx.ImportLimit)
	if err != nil {
		t.Fatalf("合法上传应通过: %v", err)
	}
	if upload.name != "房屋台账.xlsx" {
		t.Fatalf("文件名应去除空白: %q", upload.name)
	}
	sum := sha256.Sum256(content)
	if upload.hash != hex.EncodeToString(sum[:]) {
		t.Fatalf("哈希不一致: %q", upload.hash)
	}
	if string(upload.data) != string(content) {
		t.Fatalf("解码内容不一致: %q", upload.data)
	}

	for _, name := range []string{"", "a.xls", "dir/a.xlsx", `dir\a.xlsx`, "a\t.xlsx"} {
		if _, err = decodeWorkbookLimit(name, base64.StdEncoding.EncodeToString(content), xlsx.ImportLimit); err == nil || !strings.Contains(err.Error(), ".xlsx") {
			t.Fatalf("非法文件名 %q 应报错，得到 %v", name, err)
		}
	}
	if _, err = decodeWorkbookLimit("a.xlsx", "!!!", xlsx.ImportLimit); err == nil || !strings.Contains(err.Error(), "内容无效") {
		t.Fatalf("非法 Base64 应报错，得到 %v", err)
	}
	if _, err = decodeWorkbookLimit("a.xlsx", "", xlsx.ImportLimit); err == nil || !strings.Contains(err.Error(), "内容无效") {
		t.Fatalf("空内容应报错，得到 %v", err)
	}
	small := xlsx.Limit{FileBytes: 4}
	if _, err = decodeWorkbookLimit("a.xlsx", base64.StdEncoding.EncodeToString([]byte("12345")), small); err == nil || !strings.Contains(err.Error(), "不能超过") {
		t.Fatalf("超限文件应报错，得到 %v", err)
	}
}

// 校验原始数据读取按配置表头取每行原始文本，并在缺表头或文件损坏时报告阻断问题。
func TestReadRawWorkbookReadsRowsAndReportsIssues(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "房屋"); err != nil {
		t.Fatal(err)
	}
	for cell, value := range map[string]string{
		"A1": "名称", "B1": "电话",
		"A2": " 张三 ", "B2": "13800138000",
		"A3": "", "B3": "",
		"A4": "李四", "B4": "13900139000",
	} {
		if err := book.SetCellStr("房屋", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	config := SourceConfig{
		Excel:  &ExcelSource{Sheet: "房屋", HeaderRow: 1, DataStartRow: 2},
		Fields: []SourceField{{Key: "名称", Label: "姓名列"}, {Key: "电话", Label: "电话列"}},
	}
	rows, issues, err := ReadRawWorkbook(buffer.Bytes(), config)
	if err != nil || len(issues) != 0 {
		t.Fatalf("读取失败: issues=%+v err=%v", issues, err)
	}
	if len(rows) != 2 {
		t.Fatalf("应读取 2 条非空行，实际 %+v", rows)
	}
	if rows[0].cells["名称"] != " 张三 " || rows[0].cells["电话"] != "13800138000" || rows[1].cells["名称"] != "李四" {
		t.Fatalf("行内容不对: %+v", rows)
	}

	missingHeader := config
	missingHeader.Fields = []SourceField{{Key: "不存在", Label: "缺失"}}
	_, issues, err = ReadRawWorkbook(buffer.Bytes(), missingHeader)
	if err != nil || len(issues) != 1 || !issues[0].Blocking || issues[0].Code != "missing_header" {
		t.Fatalf("缺表头应报阻断问题: issues=%+v err=%v", issues, err)
	}

	_, issues, err = ReadRawWorkbook([]byte("not a workbook"), config)
	if err != nil || len(issues) != 1 || !issues[0].Blocking || issues[0].Code != "invalid_workbook" {
		t.Fatalf("损坏工作簿应报阻断问题: issues=%+v err=%v", issues, err)
	}
}
