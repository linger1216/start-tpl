package xlsx

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/library/reportspec"
)

// PreviewIssue 是解析后的一条可定位校验错误。
type PreviewIssue struct {
	Row      *int   `json:"row"`
	Field    string `json:"field,omitempty"`
	Message  string `json:"message"`
	ExcelRow *int   `json:"excelRow"`
}

// ExcelMeta 是 Excel 类型预览返回的工作表元数据。
type ExcelMeta struct {
	SheetName  string   `json:"sheetName"`
	RowCount   int      `json:"rowCount"`
	SheetNames []string `json:"sheetNames"`
}

// PreviewResult 是工作簿解析结果;Excel 类型只返回元数据。
type PreviewResult struct {
	Value  any            `json:"value"`
	Issues []PreviewIssue `json:"issues"`
	Excel  *ExcelMeta     `json:"excel,omitempty"`
}

var (
	dateTextPattern     = regexp.MustCompile(`^\s*(\d{4})[-/](\d{1,2})[-/](\d{1,2})\s*$`)
	datetimeTextPattern = regexp.MustCompile(`^\s*(\d{4})[-/](\d{1,2})[-/](\d{1,2})[T ](\d{1,2}):(\d{2})(?::(\d{2}))?\s*$`)
	splitValues         = regexp.MustCompile(`[;；]`)
)

// PreviewWorkbookSource 是报表预览所需的最小工作簿数据源。
// 任务填报 Excel 上传现在通过导入解析引擎解析后提供该数据源，预览逻辑保持不变。
type PreviewWorkbookSource struct {
	SheetNames []string
	Rows       func(sheet string) ([][]string, error)
}

// PreviewReportWorkbook 解析上传的工作簿（安全预检后读取行数据再走统一预览校验）。
func PreviewReportWorkbook(schema *reportspec.Schema, fileBase64 string) (*PreviewResult, error) {
	if schema == nil {
		return nil, errors.New("填报结构不能为空")
	}
	if len(fileBase64) > (MaxFileBytes/3+1)*4+8 {
		return nil, errors.New("文件编码或大小无效")
	}
	buffer, err := base64.StdEncoding.DecodeString(fileBase64)
	if err != nil || len(buffer) == 0 {
		return nil, errors.New("文件编码或大小无效")
	}
	if len(buffer) > MaxFileBytes {
		return nil, errors.New("文件大小无效，最大 5 MB")
	}
	book, err := openWorkbook(buffer)
	if err != nil {
		return nil, err
	}
	defer book.Close()
	names := book.GetSheetList()
	return PreviewReportWorkbookFromSource(schema, PreviewWorkbookSource{
		SheetNames: names,
		Rows: func(sheet string) ([][]string, error) {
			rows, readErr := book.GetRows(sheet, excelize.Options{RawCellValue: true})
			if readErr != nil {
				return nil, errors.New("工作表数据无效")
			}
			return rows, nil
		},
	})
}

// PreviewReportWorkbookFromSource 基于已解析的工作簿数据执行填报预览与校验。
func PreviewReportWorkbookFromSource(schema *reportspec.Schema, source PreviewWorkbookSource) (*PreviewResult, error) {
	if schema == nil {
		return nil, errors.New("填报结构不能为空")
	}
	if schema.Kind == reportspec.KindExcel {
		return previewExcelWorkbook(schema, source)
	}
	return previewStructuredWorkbook(schema, source)
}

func previewExcelWorkbook(schema *reportspec.Schema, source PreviewWorkbookSource) (*PreviewResult, error) {
	if schema.Excel == nil {
		return nil, errors.New("Excel 填报配置无效")
	}
	sheetName := schema.Excel.SheetName
	found := false
	for _, name := range source.SheetNames {
		if name == sheetName {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("工作簿里找不到「%s」工作表", sheetName)
	}
	rows, err := source.Rows(sheetName)
	if err != nil {
		return nil, err
	}
	if len(rows) > MaxRows {
		return nil, errors.New("工作表行列超过限制")
	}
	return &PreviewResult{
		Issues: []PreviewIssue{},
		Excel: &ExcelMeta{
			SheetName: sheetName, RowCount: len(rows), SheetNames: source.SheetNames,
		},
	}, nil
}

func previewStructuredWorkbook(schema *reportspec.Schema, source PreviewWorkbookSource) (*PreviewResult, error) {
	sheetName, err := structuredSheetName(source.SheetNames)
	if err != nil {
		return nil, err
	}
	rows, err := source.Rows(sheetName)
	if err != nil {
		return nil, err
	}
	if len(rows) > MaxRows {
		return nil, errors.New("工作表行列超过限制")
	}
	columns := 0
	for _, row := range rows {
		if len(row) > columns {
			columns = len(row)
		}
	}
	if columns > MaxColumns {
		return nil, errors.New("工作表行列超过限制")
	}
	header := make([]string, 0)
	if len(rows) > 0 {
		header = rows[0]
	}
	positions := make([]int, len(schema.Fields))
	used := make(map[int]bool, len(schema.Fields))
	for index, field := range schema.Fields {
		position := -1
		for columnIndex, cell := range header {
			if strings.TrimSpace(cell) == strings.TrimSpace(field.Label) {
				position = columnIndex
				break
			}
		}
		if position < 0 || position >= len(header) || used[position] {
			return nil, errors.New("文件表头对不上模板字段 —— 请用「下载模版」填写后再导入")
		}
		used[position] = true
		positions[index] = position
	}
	type dataRow struct {
		row      []string
		excelRow int
	}
	dataRows := make([]dataRow, 0)
	for rowIndex := 1; rowIndex < len(rows); rowIndex++ {
		if rowIsEmptyStrings(rows[rowIndex]) {
			continue
		}
		dataRows = append(dataRows, dataRow{row: rows[rowIndex], excelRow: rowIndex + 1})
	}
	if schema.Kind == reportspec.KindObject && len(dataRows) > 1 {
		return nil, errors.New("表单只允许一行数据")
	}
	parsed := make([]map[string]any, 0, len(dataRows))
	for _, entry := range dataRows {
		record := make(map[string]any, len(schema.Fields))
		for fieldIndex, field := range schema.Fields {
			raw := ""
			if positions[fieldIndex] < len(entry.row) {
				raw = entry.row[positions[fieldIndex]]
			}
			record[field.Id] = fieldValueOf(field, raw)
		}
		parsed = append(parsed, record)
	}
	var value any
	if schema.Kind == reportspec.KindTable {
		value = parsed
	} else if len(parsed) > 0 {
		value = parsed[0]
	} else {
		value = map[string]any{}
	}
	issues := reportspec.ValidateValue(schema, value)
	previewIssues := make([]PreviewIssue, 0, len(issues))
	for _, issue := range issues {
		var rowIndex *int
		if issue.Row >= 0 {
			value := issue.Row
			rowIndex = &value
		}
		var excelRow *int
		if issue.Row >= 0 && issue.Row < len(dataRows) {
			rowNumber := dataRows[issue.Row].excelRow
			excelRow = &rowNumber
		}
		previewIssues = append(previewIssues, PreviewIssue{
			Row: rowIndex, Field: issue.Field, Message: issue.Message, ExcelRow: excelRow,
		})
	}
	return &PreviewResult{Value: value, Issues: previewIssues}, nil
}

func structuredSheetName(names []string) (string, error) {
	for _, name := range names {
		if name == SheetData {
			return name, nil
		}
	}
	if len(names) == 1 {
		return names[0], nil
	}
	return "", fmt.Errorf("工作簿里找不到「%s」工作表", SheetData)
}

func rowIsEmptyStrings(row []string) bool {
	for _, value := range row {
		if value != "" {
			return false
		}
	}
	return true
}

func fieldValueOf(field reportspec.Field, raw string) any {
	raw = unescapeFormula(raw)
	var value any
	if raw != "" {
		value = raw
	}
	if field.ReadOnly {
		if len(field.DefaultValue) == 0 || string(field.DefaultValue) == "null" {
			return nil
		}
		var defaultValue any
		if err := json.Unmarshal(field.DefaultValue, &defaultValue); err != nil {
			return nil
		}
		return defaultValue
	}
	if value == nil {
		return nil
	}
	switch field.Type {
	case reportspec.TypeInteger, reportspec.TypeDecimal:
		text := strings.TrimSpace(raw)
		if text == "" {
			return nil
		}
		number, err := strconv.ParseFloat(text, 64)
		if err == nil && !math.IsNaN(number) && !math.IsInf(number, 0) {
			return number
		}
		return raw
	case reportspec.TypeMultiselect, reportspec.TypeAttachment:
		values := make([]any, 0)
		for _, item := range splitValues.Split(raw, -1) {
			item = strings.TrimSpace(item)
			if item != "" {
				values = append(values, item)
			}
		}
		return values
	case reportspec.TypeDate:
		if parsed, ok := parseDateText(raw); ok {
			return parsed
		}
		return raw
	case reportspec.TypeDatetime:
		if parsed, ok := parseDateTimeText(raw); ok {
			return parsed
		}
		return raw
	case reportspec.TypeArray:
		var parsed []any
		if err := json.Unmarshal([]byte(raw), &parsed); err == nil && parsed != nil {
			return parsed
		}
		return raw
	case reportspec.TypeText, reportspec.TypeSelect, reportspec.TypePhone, reportspec.TypeEmail:
		return raw
	default:
		return raw
	}
}

func parseDateText(raw string) (string, bool) {
	text := strings.TrimSpace(raw)
	if matches := dateTextPattern.FindStringSubmatch(text); matches != nil {
		year, _ := strconv.Atoi(matches[1])
		month, _ := strconv.Atoi(matches[2])
		day, _ := strconv.Atoi(matches[3])
		date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		if date.Year() == year && int(date.Month()) == month && date.Day() == day {
			return date.Format("2006-01-02"), true
		}
		return "", false
	}
	serial, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(serial) || math.IsInf(serial, 0) {
		return "", false
	}
	days := int(math.Floor(serial))
	if days <= 0 || days > 2_958_465 {
		return "", false
	}
	return time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, days).Format("2006-01-02"), true
}

func parseDateTimeText(raw string) (string, bool) {
	text := strings.TrimSpace(raw)
	if matches := datetimeTextPattern.FindStringSubmatch(text); matches != nil {
		year, _ := strconv.Atoi(matches[1])
		month, _ := strconv.Atoi(matches[2])
		day, _ := strconv.Atoi(matches[3])
		hour, _ := strconv.Atoi(matches[4])
		minute, _ := strconv.Atoi(matches[5])
		second := 0
		if matches[6] != "" {
			second, _ = strconv.Atoi(matches[6])
		}
		value := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.Local)
		if value.Year() != year || int(value.Month()) != month || value.Day() != day ||
			value.Hour() != hour || value.Minute() != minute || value.Second() != second {
			return "", false
		}
		return value.UTC().Format(time.RFC3339), true
	}
	for _, layout := range []string{time.RFC3339, time.RFC3339Nano} {
		if _, err := time.Parse(layout, text); err == nil {
			return text, true
		}
	}
	serial, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(serial) || math.IsInf(serial, 0) {
		return "", false
	}
	days := int(math.Floor(serial))
	if days <= 0 || days > 2_958_465 {
		return "", false
	}
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, days)
	milliseconds := math.Round((serial - float64(days)) * 86_400_000)
	value := time.Date(base.Year(), base.Month(), base.Day(), 0, 0, 0, 0, time.Local).
		Add(time.Duration(milliseconds) * time.Millisecond)
	return value.UTC().Format(time.RFC3339), true
}
