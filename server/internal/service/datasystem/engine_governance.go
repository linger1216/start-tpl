package datasystem

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"stacktpl/server/internal/library/xlsx"
)

type GovernedValue struct {
	Type         string
	Value        json.RawMessage
	InputHeaders []string
}

type GovernedRow struct {
	Row    int
	Values map[string]GovernedValue
}

type sourceCell struct {
	text   string
	raw    string
	header string
}

type sourceColumn struct {
	index  int
	key    string
	header string
}

var dateLayouts = map[string]string{
	"YYYY-MM-DD": time.DateOnly,
	"YYYY/MM/DD": "2006/01/02",
	"YYYY-M-D":   "2006-1-2",
	"YYYY/M/D":   "2006/1/2",
	"DD/MM/YYYY": "02/01/2006",
	"D/M/YYYY":   "2/1/2006",
	"MM/DD/YYYY": "01/02/2006",
	"M/D/YYYY":   "1/2/2006",
	"DD-MM-YYYY": "02-01-2006",
	"MM-DD-YYYY": "01-02-2006",
	"M/D/YY":     "1/2/06",
	"M-D-YY":     "1-2-06",
	"YYYY年M月D日":  "2006年1月2日",
}

var contactPattern = regexp.MustCompile(`^([^()（）]+?)\s*[(（]\s*(\+?[0-9][0-9 -]*)\s*[)）]$`)
var jsonNumberPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

func GovernWorkbook(file []byte, config SourceConfig, steps []Step, output OutputSchema) ([]GovernedRow, []Issue, error) {
	if err := ValidateSource(config); err != nil {
		return nil, nil, err
	}
	if err := ValidatePipeline(config, steps, output); err != nil {
		return nil, nil, err
	}
	rows := make([]GovernedRow, 0)
	issues := make([]Issue, 0)
	var columns []sourceColumn
	var headersValid bool
	err := xlsx.ReadSheet(file, config.Sheet, func(row int, cells xlsx.SheetRow) {
		switch {
		case row == config.HeaderRow:
			columns, issues = readSourceHeaders(config, cells.Text)
			headersValid = len(issues) == 0
		case row >= config.DataStartRow && headersValid:
			raw := readSourceCells(columns, cells)
			if len(raw) != 0 {
				governed, rowIssues := governSourceRow(row, raw, config.Fields, steps, output.Fields)
				rows = append(rows, governed)
				issues = append(issues, rowIssues...)
			}
		}
	})
	if err != nil {
		issues = append(issues, Issue{Code: "invalid_workbook", Message: err.Error(), Blocking: true})
	} else if columns == nil {
		issues = append(issues, Issue{Code: "missing_header", Message: "工作表没有配置的表头行", Row: config.HeaderRow, Blocking: true})
	}
	return rows, issues, nil
}

func readSourceHeaders(config SourceConfig, cells []string) ([]sourceColumn, []Issue) {
	columns := make([]sourceColumn, 0, len(config.Fields))
	var issues []Issue
	positions := make(map[string][]int, len(cells))
	for index, cell := range cells {
		header := strings.TrimSpace(cell)
		if header != "" {
			positions[header] = append(positions[header], index)
		}
	}
	for _, field := range config.Fields {
		found := positions[strings.TrimSpace(field.Header)]
		switch len(found) {
		case 0:
			issues = append(issues, sourceIssue("missing_header", fmt.Sprintf("找不到 Excel 表头「%s」", field.Header), field.Key, config.HeaderRow))
		case 1:
			columns = append(columns, sourceColumn{index: found[0], key: field.Key, header: cells[found[0]]})
		default:
			issues = append(issues, sourceIssue("duplicate_header", fmt.Sprintf("Excel 表头「%s」出现多次", field.Header), field.Key, config.HeaderRow))
		}
	}
	return columns, issues
}

func readSourceCells(columns []sourceColumn, cells xlsx.SheetRow) map[string]sourceCell {
	raw := make(map[string]sourceCell, len(columns))
	for _, column := range columns {
		cell := sourceCell{header: column.header}
		if column.index < len(cells.Raw) {
			cell.raw = cells.Raw[column.index]
		}
		if column.index < len(cells.Text) {
			cell.text = cells.Text[column.index]
		}
		if cell.text == "" {
			cell.text = cell.raw
		}
		if strings.TrimSpace(cell.text) != "" {
			raw[column.key] = cell
		}
	}
	return raw
}

func governSourceRow(row int, raw map[string]sourceCell, inputs []SourceField, steps []Step, fields []OutputField) (GovernedRow, []Issue) {
	result := GovernedRow{Row: row, Values: make(map[string]GovernedValue, len(fields))}
	var issues []Issue
	for _, field := range inputs {
		if _, present := raw[field.Key]; field.Required && !present {
			issues = append(issues, sourceIssue("missing_input", fmt.Sprintf("「%s」是必填列", field.Header), field.Key, row))
		}
	}
	staged := make(map[string]sourceCell, len(raw)+len(steps))
	for key, value := range raw {
		staged[key] = value
	}
	for _, step := range steps {
		if err := governStep(staged, step); err != nil {
			issues = append(issues, sourceIssue("invalid_input", err.Error(), step.Input, row))
		}
	}
	for _, field := range fields {
		cell := staged[field.Key]
		if field.FromRaw != "" {
			cell = raw[field.FromRaw]
		}
		if strings.TrimSpace(cell.text) == "" {
			if field.Required {
				issues = append(issues, sourceIssue("missing_output", fmt.Sprintf("治理输出「%s」是必填项", field.Key), field.Key, row))
			}
			continue
		}
		text := cell.text
		if field.Type == "number" && cell.raw != "" {
			text = cell.raw
		}
		value, err := ParseValue(field.Type, text)
		if err != nil {
			issues = append(issues, sourceIssue("invalid_output", fmt.Sprintf("治理输出「%s」：%v", field.Key, err), field.Key, row))
			continue
		}
		result.Values[field.Key] = GovernedValue{Type: field.Type, Value: value, InputHeaders: []string{cell.header}}
	}
	return result, issues
}

func governStep(values map[string]sourceCell, step Step) error {
	input := values[step.Input]
	value := strings.TrimSpace(input.text)
	switch step.Op {
	case "trim":
		values[step.Output] = sourceCell{text: value, raw: strings.TrimSpace(input.raw), header: input.header}
	case "normalize_date":
		delete(values, step.Output)
		if value == "" {
			return nil
		}
		normalized, err := normalizeSourceDate(value, step.Params)
		if err != nil {
			return fmt.Errorf("字段「%s」%w", step.Input, err)
		}
		values[step.Output] = sourceCell{text: normalized, header: input.header}
	case "split_contact":
		delete(values, step.Outputs.Name)
		delete(values, step.Outputs.Phone)
		if value == "" {
			return nil
		}
		match := contactPattern.FindStringSubmatch(value)
		if len(match) != 3 || strings.TrimSpace(match[1]) == "" {
			return fmt.Errorf("字段「%s」应使用「姓名（手机号）」格式", step.Input)
		}
		values[step.Outputs.Name] = sourceCell{text: strings.TrimSpace(match[1]), header: input.header}
		phone := strings.NewReplacer(" ", "", "-", "").Replace(match[2])
		values[step.Outputs.Phone] = sourceCell{text: phone, header: input.header}
	}
	return nil
}

func normalizeSourceDate(value string, params *StepParams) (string, error) {
	if date, err := time.Parse(time.DateOnly, value); err == nil && date.Year() > 0 {
		return date.Format(time.DateOnly), nil
	}
	if params != nil {
		for _, format := range params.Formats {
			if date, err := time.Parse(dateLayouts[format], value); err == nil && date.Year() > 0 {
				return date.Format(time.DateOnly), nil
			}
		}
	}
	return "", fmt.Errorf("的日期与配置格式不符")
}

func sourceIssue(code, message, field string, row int) Issue {
	return Issue{Code: code, Message: message, FieldKey: field, Row: row, Blocking: true}
}

func validValueType(valueType string) bool {
	return valueType == "text" || valueType == "date" || valueType == "number" || valueType == "boolean"
}

func ParseValue(valueType, value string) (json.RawMessage, error) {
	var result json.RawMessage
	switch valueType {
	case "text", "date":
		result, _ = json.Marshal(value)
	case "number":
		result = json.RawMessage(strings.TrimSpace(value))
	case "boolean":
		result = json.RawMessage(strings.ToLower(strings.TrimSpace(value)))
	default:
		return nil, fmt.Errorf("不支持字段类型「%s」", valueType)
	}
	if err := validateAssignedValue(valueType, result); err != nil {
		return nil, err
	}
	return result, nil
}

func ValidateValue(valueType string, value json.RawMessage) error {
	if !validValueType(valueType) {
		return fmt.Errorf("不支持字段类型「%s」", valueType)
	}
	raw := bytes.TrimSpace(value)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}
	return validateAssignedValue(valueType, raw)
}

func validateAssignedValue(valueType string, raw json.RawMessage) error {
	switch valueType {
	case "text", "date":
		var text string
		if err := json.Unmarshal(raw, &text); err != nil || raw[0] != '"' {
			return fmt.Errorf("值必须为文本")
		}
		if valueType == "date" {
			if date, err := time.Parse(time.DateOnly, text); err != nil || date.Year() < 1 {
				return fmt.Errorf("日期必须为 YYYY-MM-DD")
			}
		}
	case "number":
		if err := validateJSONNumber(raw); err != nil {
			return err
		}
	case "boolean":
		if !bytes.Equal(raw, []byte("true")) && !bytes.Equal(raw, []byte("false")) {
			return fmt.Errorf("值必须为布尔值")
		}
	}
	return nil
}

// EmptyValue treats an omitted value, a clear, and blank text as empty for imports.
func EmptyValue(value json.RawMessage) bool {
	raw := bytes.TrimSpace(value)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return true
	}
	var text string
	return raw[0] == '"' && json.Unmarshal(raw, &text) == nil && strings.TrimSpace(text) == ""
}

// EqualValue compares scalar JSON values and distinguishes a cleared value from an omitted one.
func EqualValue(a, b json.RawMessage) bool {
	left, right := bytes.TrimSpace(a), bytes.TrimSpace(b)
	if bytes.Equal(left, right) {
		return true
	}
	return scalarIdentity(left) == scalarIdentity(right)
}

func scalarIdentity(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) != 0 && raw[0] == '"' {
		var value string
		if json.Unmarshal(raw, &value) == nil {
			return "s:" + value
		}
	}
	if value, ok := numericValue(raw); ok {
		return "n:" + value.RatString()
	}
	return "j:" + string(raw)
}

func validateJSONNumber(raw []byte) error {
	decimal, ok := numericValue(raw)
	if !ok {
		return fmt.Errorf("值必须为有效数字")
	}
	number, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		return fmt.Errorf("数值超出支持的范围")
	}
	const maxSafeInteger = 1<<53 - 1
	roundTrip, _ := numericValue([]byte(strconv.FormatFloat(number, 'g', -1, 64)))
	if decimal.Cmp(roundTrip) != 0 || decimal.IsInt() && (number < -maxSafeInteger || number > maxSafeInteger) {
		return fmt.Errorf("数值超出可保留的精度，需精确保留时请使用文本字段")
	}
	return nil
}

func numericValue(raw []byte) (*big.Rat, bool) {
	if len(raw) > 1_024 || !jsonNumberPattern.Match(raw) {
		return nil, false
	}
	if limit := bytes.IndexAny(raw, "eE"); limit >= 0 {
		exponent, err := strconv.Atoi(string(raw[limit+1:]))
		if err != nil || exponent < -1000 || exponent > 1000 {
			return nil, false
		}
	}
	return new(big.Rat).SetString(string(raw))
}
