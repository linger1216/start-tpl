// Package xlsx 负责任务填报工作簿的生成、合并与预览。
//
// 设计边界:
//   - 导出只认严格模板契约:数据区必须有样例行,且不得包含合并、数据验证、
//     条件格式或公式;复杂模板直接拒绝,避免静默产出错误样式。
//   - 合并只追加子任务非空数据行,表头/列数必须完全一致。
//   - 所有上传先经 archive/zip 安全预检(大小、条目、宏/外链/嵌入对象/公式)。
package xlsx

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/library/reportspec"
)

// 工作表名。导出普通任务与父任务都是两张表;「下载模版」只有机器表。
const (
	SheetData     = "填报"
	SheetReadable = "填报(可读)"
	OwnerColumn   = "执行人"
	masterRowName = "母版"
)

// CreateOptions 控制可读表、附件文件名与执行人列。
type CreateOptions struct {
	// Readable 为 true 时额外生成「填报(可读)」。
	Readable bool
	// FileNames 是附件 id → 原始文件名;缺失时退回 id。
	FileNames map[string]string
	// Owners 非 nil 时在首列增加「执行人」;空字符串写「母版」。
	Owners []string
}

// CreateReportWorkbook 生成填报工作簿。
//
// 机器表「填报」保持附件 id 与数组 JSON,是导入的唯一口径;
// 可读表把附件写文件名、多选写顿号、数组写「1) 字段:值;…」。
func CreateReportWorkbook(
	schema *reportspec.Schema, rows []map[string]any, opts CreateOptions,
) ([]byte, error) {
	if schema == nil || schema.Kind == reportspec.KindExcel {
		return nil, errors.New("Excel 类型请下载原始工作簿模板")
	}
	if len(rows) > reportspec.MAX_REPORT_ROWS || len(schema.Fields) > MaxColumns {
		return nil, errors.New("导出数据超过限制")
	}
	book := excelize.NewFile()
	defer book.Close()
	labels := make([]string, 0, len(schema.Fields))
	for _, field := range schema.Fields {
		labels = append(labels, field.Label)
	}
	if opts.Readable {
		if err := writeReportSheet(book, SheetReadable, schema, rows, labels, opts, true); err != nil {
			return nil, err
		}
	}
	if err := writeReportSheet(book, SheetData, schema, rows, labels, opts, false); err != nil {
		return nil, err
	}
	if err := book.DeleteSheet("Sheet1"); err != nil {
		return nil, err
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func writeReportSheet(
	book *excelize.File, sheet string, schema *reportspec.Schema,
	rows []map[string]any, labels []string, opts CreateOptions, human bool,
) error {
	if _, err := book.NewSheet(sheet); err != nil {
		return err
	}
	header := make([]any, 0, len(labels)+1)
	if opts.Owners != nil {
		header = append(header, OwnerColumn)
	}
	for _, label := range labels {
		header = append(header, label)
	}
	if err := book.SetSheetRow(sheet, "A1", &header); err != nil {
		return err
	}
	headerStyle, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F2F2F2"}},
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
		Border:    []excelize.Border{{Type: "bottom", Color: "D0D7DE", Style: 1}},
	})
	if err != nil {
		return err
	}
	lastColumn, err := excelize.ColumnNumberToName(len(header))
	if err != nil {
		return err
	}
	if err = book.SetCellStyle(sheet, "A1", lastColumn+"1", headerStyle); err != nil {
		return err
	}
	width := 22.0
	if opts.Owners != nil {
		width = 16
	}
	if err = book.SetColWidth(sheet, "A", "A", width); err != nil {
		return err
	}
	if len(labels) > 0 {
		firstDataColumn := "A"
		if opts.Owners != nil {
			firstDataColumn = "B"
		}
		endDataColumn, columnErr := excelize.ColumnNumberToName(len(header))
		if columnErr != nil {
			return columnErr
		}
		if err = book.SetColWidth(sheet, firstDataColumn, endDataColumn, 22); err != nil {
			return err
		}
	}
	for rowIndex, row := range rows {
		rowNumber := rowIndex + 2
		columnNumber := 1
		if opts.Owners != nil {
			owner := masterRowName
			if rowIndex < len(opts.Owners) && opts.Owners[rowIndex] != "" {
				owner = opts.Owners[rowIndex]
			}
			if err = book.SetCellStr(sheet, "A"+strconv.Itoa(rowNumber), escapeFormula(owner)); err != nil {
				return err
			}
			columnNumber++
		}
		for _, field := range schema.Fields {
			value := renderCell(field, row[field.Id], human, opts.FileNames)
			if isEmptyCell(value) {
				columnNumber++
				continue
			}
			axis, axisErr := excelize.CoordinatesToCellName(columnNumber, rowNumber)
			if axisErr != nil {
				return axisErr
			}
			if err = setCellValue(book, sheet, axis, value); err != nil {
				return err
			}
			columnNumber++
		}
	}
	return nil
}

func setCellValue(book *excelize.File, sheet, axis string, value any) error {
	switch typed := value.(type) {
	case string:
		if typed == "" {
			return nil
		}
		return book.SetCellStr(sheet, axis, typed)
	case bool:
		return book.SetCellBool(sheet, axis, typed)
	default:
		if number, ok := reportspec.NumberValue(value); ok {
			return book.SetCellFloat(sheet, axis, number, -1, 64)
		}
		return book.SetCellStr(sheet, axis, fmt.Sprint(value))
	}
}

// renderCell 是一个值写进单元格的唯一口径。
func renderCell(field reportspec.Field, value any, human bool, fileNames map[string]string) any {
	if number, ok := reportspec.NumberValue(value); ok && !math.IsNaN(number) && !math.IsInf(number, 0) {
		return number
	}
	if !human {
		if _, ok := value.(bool); ok {
			return value
		}
		if values, ok := reportspec.ArrayEntries(value); ok {
			allStrings := true
			texts := make([]string, 0, len(values))
			for _, item := range values {
				text, isString := item.(string)
				if !isString {
					allStrings = false
					break
				}
				texts = append(texts, text)
			}
			if allStrings {
				return escapeFormula(strings.Join(texts, ";"))
			}
			body, err := json.Marshal(value)
			if err != nil {
				return ""
			}
			return escapeFormula(string(body))
		}
		return escapeFormula(stringValue(value))
	}
	if isEmptyCell(value) {
		return ""
	}
	switch field.Type {
	case reportspec.TypeAttachment:
		ids := reportspec.StringValues(value)
		names := make([]string, 0, len(ids))
		for _, id := range ids {
			if name := fileNames[id]; name != "" {
				names = append(names, name)
				continue
			}
			names = append(names, id)
		}
		return escapeFormula(strings.Join(names, "、"))
	case reportspec.TypeMultiselect:
		return escapeFormula(strings.Join(reportspec.StringValues(value), "、"))
	case reportspec.TypeArray:
		items, _ := reportspec.ArrayEntries(value)
		lines := make([]string, 0, len(items))
		for index, item := range items {
			record, ok := item.(map[string]any)
			if !ok {
				continue
			}
			pairs := make([]string, 0, len(field.ItemFields))
			for _, sub := range field.ItemFields {
				pairs = append(pairs, sub.Label+":"+stringValue(renderCell(sub, record[sub.Id], true, fileNames)))
			}
			lines = append(lines, fmt.Sprintf("%d) %s", index+1, strings.Join(pairs, "，")))
		}
		return escapeFormula(strings.Join(lines, "；"))
	case reportspec.TypeDatetime:
		return formatLocalDateTime(value)
	}
	if boolean, ok := value.(bool); ok {
		if boolean {
			return "是"
		}
		return "否"
	}
	return escapeFormula(stringValue(value))
}

func stringValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case bool:
		if typed {
			return "是"
		}
		return "否"
	}
	if number, ok := reportspec.NumberValue(value); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return fmt.Sprint(value)
}

func isEmptyCell(value any) bool {
	if value == nil {
		return true
	}
	if text, ok := value.(string); ok {
		return text == ""
	}
	return false
}

// escapeFormula 防止 Excel 把文本当公式:首字符是 = + - @ 时前置单引号。
func escapeFormula(text string) string {
	start := 0
	for start < len(text) && (text[start] == ' ' || text[start] == '\t' || text[start] == '\n' || text[start] == '\r') {
		start++
	}
	if start >= len(text) {
		return text
	}
	if strings.ContainsRune("=+-@", rune(text[start])) {
		return "'" + text
	}
	return text
}

// unescapeFormula 是 escapeFormula 的逆操作:转义后的文本以单引号开头,
// 跳过前导空白后首字符是 = + - @ 时去掉这个单引号。
func unescapeFormula(text string) string {
	if !strings.HasPrefix(text, "'") {
		return text
	}
	start := 1
	for start < len(text) && (text[start] == ' ' || text[start] == '\t' || text[start] == '\n' || text[start] == '\r') {
		start++
	}
	if start < len(text) && strings.ContainsRune("=+-@", rune(text[start])) {
		return text[1:]
	}
	return text
}

// formatLocalDateTime 把 RFC3339 时间折成本地「2006-01-02 15:04:05」。
func formatLocalDateTime(value any) string {
	text, ok := value.(string)
	if !ok {
		return stringValue(value)
	}
	for _, layout := range []string{time.RFC3339, time.RFC3339Nano} {
		if parsed, err := time.Parse(layout, text); err == nil {
			return parsed.Local().Format("2006-01-02 15:04:05")
		}
	}
	return text
}
