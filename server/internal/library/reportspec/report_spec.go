// Package reportspec 定义任务填报的结构、默认值与运行时校验。
//
// 结构与旧版 report-spec.ts 保持一致:模板 payload 是唯一真源,
// 服务端保存前校验结构,保存草稿/提交时校验填报值。
package reportspec

import (
	"encoding/json"
	"fmt"
	"math"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// 填报规模与字段上限。
const (
	MAX_TEXT_LENGTH      = 5000
	MAX_ATTACHMENTS      = 20
	MAX_ARRAY_ITEMS      = 200
	MAX_REPORT_ROWS      = 10000
	MAX_REPORT_BYTES     = 2_000_000
	MaxFields            = 100
	MaxItemFields        = 50
	MaxOptions           = 100
	MaxOptionLength      = 200
	MaxRules             = 50
	MaxLabelLength       = 100
	MaxRuleMessageLength = 200
	MaxFileIDLength      = 36
)

// Kind 是模板类型。
type Kind string

const (
	KindObject Kind = "OBJECT"
	KindTable  Kind = "TABLE"
	KindExcel  Kind = "EXCEL"
)

// 字段类型。
const (
	TypeText        = "text"
	TypePhone       = "phone"
	TypeEmail       = "email"
	TypeInteger     = "integer"
	TypeDecimal     = "decimal"
	TypeDate        = "date"
	TypeDatetime    = "datetime"
	TypeSelect      = "select"
	TypeMultiselect = "multiselect"
	TypeAttachment  = "attachment"
	TypeArray       = "array"
)

var fieldIDPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{0,63}$`)

var phonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

var datetimePattern = regexp.MustCompile(
	`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?::\d{2}(?:\.\d{1,3})?)?(?:Z|[+-]\d{2}:\d{2})$`,
)

// Condition 是条件必填里的字段等式。
type Condition struct {
	Field  string `json:"field"`
	Equals any    `json:"equals"`
}

// Field 是顶层字段或数组元素字段。
//
// 元素字段不允许再套 array,但结构与校验规则完全共用。
type Field struct {
	Id           string          `json:"id"`
	Label        string          `json:"label"`
	Type         string          `json:"type"`
	Required     bool            `json:"required,omitempty"`
	ReadOnly     bool            `json:"readOnly,omitempty"`
	Options      []string        `json:"options,omitempty"`
	RequiredWhen *Condition      `json:"requiredWhen,omitempty"`
	AllowEmpty   bool            `json:"allowEmpty,omitempty"`
	DefaultValue json.RawMessage `json:"defaultValue,omitempty"`
	ItemFields   []Field         `json:"itemFields,omitempty"`
}

// Rule 是跨字段比较规则。
type Rule struct {
	Left    string `json:"left"`
	Op      string `json:"op"`
	Right   string `json:"right"`
	Message string `json:"message"`
}

// Excel 是 Excel 模板配置;本次只保存配置,不读取工作簿字节。
type Excel struct {
	TemplateFileId string `json:"templateFileId"`
	SheetName      string `json:"sheetName"`
	DataStartRow   int    `json:"dataStartRow"`
}

// Schema 是填报模板结构快照。
type Schema struct {
	Id     string  `json:"id"`
	Kind   Kind    `json:"kind"`
	Fields []Field `json:"fields"`
	Excel  *Excel  `json:"excel,omitempty"`
	Rules  []Rule  `json:"rules,omitempty"`
}

// Filter 是数据范围的一条 field=value 条件;多条为 AND。
type Filter struct {
	Field string `json:"field"`
	Value any    `json:"value"`
}

// Issue 是填报值的一条可定位错误;Row 为 -1 表示不针对具体行。
type Issue struct {
	Row     int
	Field   string
	Message string
}

// Parse 解析并校验模板结构。
// 成功后保证:Kind == KindExcel 时 Excel 非空,其余 Kind 时 Excel 为空。
func Parse(raw []byte) (*Schema, error) {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil, fmt.Errorf("填报结构不能为空")
	}
	var schema Schema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, fmt.Errorf("填报结构格式无效")
	}
	if err := ValidateSchema(&schema); err != nil {
		return nil, err
	}
	return &schema, nil
}

// ValidateSchema 校验字段 ID、选项、条件引用、规则与 Excel 配置。
func ValidateSchema(schema *Schema) error {
	if schema == nil {
		return fmt.Errorf("填报结构不能为空")
	}
	if !fieldIDPattern.MatchString(schema.Id) {
		return fmt.Errorf("填报结构标识无效")
	}
	switch schema.Kind {
	case KindObject, KindTable, KindExcel:
	default:
		return fmt.Errorf("填报类型无效")
	}
	if schema.Kind == KindExcel {
		if schema.Excel == nil {
			return fmt.Errorf("Excel 类型必须配置工作簿模板")
		}
		if len(schema.Fields) > 0 || len(schema.Rules) > 0 {
			return fmt.Errorf("Excel 类型不配置结构化字段")
		}
		return validateExcelConfig(schema.Excel)
	}
	if schema.Excel != nil {
		return fmt.Errorf("只有 Excel 类型可以配置工作簿模板")
	}
	if len(schema.Fields) == 0 {
		return fmt.Errorf("表单或表格至少配置一个字段")
	}
	if len(schema.Fields) > MaxFields {
		return fmt.Errorf("字段数量不能超过 %d 个", MaxFields)
	}
	if len(schema.Rules) > MaxRules {
		return fmt.Errorf("规则数量不能超过 %d 条", MaxRules)
	}

	ids := make(map[string]bool, len(schema.Fields))
	labels := make(map[string]bool, len(schema.Fields))
	for index, field := range schema.Fields {
		if ids[field.Id] {
			return fmt.Errorf("字段标识不能重复")
		}
		ids[field.Id] = true
		if err := validateField(field, index, true); err != nil {
			return err
		}
		label := strings.TrimSpace(field.Label)
		if labels[label] {
			return fmt.Errorf("字段名称不能重复")
		}
		labels[label] = true
		if field.Type == TypeAttachment && len(field.DefaultValue) > 0 && string(field.DefaultValue) != "null" {
			return fmt.Errorf("附件不能设置默认值")
		}
		if field.Type == TypeArray {
			if len(field.ItemFields) == 0 {
				return fmt.Errorf("数组字段至少要有一个元素字段")
			}
			if len(field.ItemFields) > MaxItemFields {
				return fmt.Errorf("数组元素字段不能超过 %d 个", MaxItemFields)
			}
			itemIDs := make(map[string]bool, len(field.ItemFields))
			itemLabels := make(map[string]bool, len(field.ItemFields))
			for itemIndex, item := range field.ItemFields {
				if itemIDs[item.Id] {
					return fmt.Errorf("元素字段标识不能重复")
				}
				itemIDs[item.Id] = true
				if err := validateField(item, index, false); err != nil {
					return fmt.Errorf("第 %d 个字段第 %d 个元素字段:%s", index+1, itemIndex+1, err.Error())
				}
				itemLabel := strings.TrimSpace(item.Label)
				if itemLabels[itemLabel] {
					return fmt.Errorf("元素字段名称不能重复")
				}
				itemLabels[itemLabel] = true
				if item.Type == TypeArray {
					return fmt.Errorf("数组元素字段不能是数组")
				}
				if item.Type == TypeAttachment && len(item.DefaultValue) > 0 && string(item.DefaultValue) != "null" {
					return fmt.Errorf("附件不能设置默认值")
				}
			}
			for _, item := range field.ItemFields {
				if item.RequiredWhen == nil {
					continue
				}
				target := item.RequiredWhen.Field
				if target == item.Id || !itemIDs[target] {
					return fmt.Errorf("元素字段的条件引用不存在")
				}
				if !isScalar(item.RequiredWhen.Equals) {
					return fmt.Errorf("元素字段的条件值必须是字符串、数字、布尔或空")
				}
			}
		} else if len(field.ItemFields) > 0 {
			return fmt.Errorf("只有数组字段可以带元素字段")
		}
		if field.RequiredWhen == nil {
			continue
		}
		target := field.RequiredWhen.Field
		if target == field.Id || !ids[target] {
			return fmt.Errorf("条件字段不存在或引用自身")
		}
		if !isScalar(field.RequiredWhen.Equals) {
			return fmt.Errorf("条件值必须是字符串、数字、布尔或空")
		}
	}
	for _, rule := range schema.Rules {
		if !ids[rule.Left] || !ids[rule.Right] {
			return fmt.Errorf("规则字段不存在")
		}
		switch rule.Op {
		case "lte", "gte", "eq":
		default:
			return fmt.Errorf("规则比较方式无效")
		}
		message := strings.TrimSpace(rule.Message)
		if message == "" || utf8.RuneCountInString(message) > MaxRuleMessageLength {
			return fmt.Errorf("规则提示长度必须在 1 到 %d 之间", MaxRuleMessageLength)
		}
	}
	return nil
}

func validateField(field Field, index int, top bool) error {
	if !fieldIDPattern.MatchString(field.Id) {
		return fmt.Errorf("字段标识无效")
	}
	label := strings.TrimSpace(field.Label)
	if label == "" || utf8.RuneCountInString(label) > MaxLabelLength {
		return fmt.Errorf("字段名称长度必须在 1 到 %d 之间", MaxLabelLength)
	}
	if !validFieldType(field.Type, top) {
		return fmt.Errorf("字段类型无效")
	}
	if len(field.Options) > MaxOptions {
		return fmt.Errorf("选项不能超过 %d 个", MaxOptions)
	}
	seenOptions := make(map[string]bool, len(field.Options))
	for _, option := range field.Options {
		trimmed := strings.TrimSpace(option)
		if trimmed == "" || utf8.RuneCountInString(trimmed) > MaxOptionLength {
			return fmt.Errorf("选项长度必须在 1 到 %d 之间", MaxOptionLength)
		}
		if seenOptions[trimmed] {
			return fmt.Errorf("选项不能重复")
		}
		seenOptions[trimmed] = true
	}
	if (field.Type == TypeSelect || field.Type == TypeMultiselect) && len(field.Options) == 0 {
		return fmt.Errorf("选择字段必须配置选项")
	}
	if len(field.DefaultValue) > 0 && string(field.DefaultValue) != "null" {
		var value any
		if err := json.Unmarshal(field.DefaultValue, &value); err != nil || !validDefaultValue(value) {
			return fmt.Errorf("默认值格式无效")
		}
		if field.Type != TypeArray {
			if reason := invalidValueReason(field, value); reason != "" {
				return fmt.Errorf("默认值无效: %s", reason)
			}
		}
	}
	_ = index
	return nil
}

func validFieldType(value string, top bool) bool {
	switch value {
	case TypeText, TypePhone, TypeEmail, TypeInteger, TypeDecimal,
		TypeDate, TypeDatetime, TypeSelect, TypeMultiselect, TypeAttachment:
		return true
	case TypeArray:
		return top
	default:
		return false
	}
}

func validateExcelConfig(config *Excel) error {
	if strings.TrimSpace(config.TemplateFileId) == "" ||
		len(config.TemplateFileId) > MaxFileIDLength {
		return fmt.Errorf("Excel 模板文件不能为空")
	}
	sheetName := strings.TrimSpace(config.SheetName)
	if sheetName == "" || utf8.RuneCountInString(sheetName) > 31 {
		return fmt.Errorf("工作表名称长度必须在 1 到 31 之间")
	}
	if config.DataStartRow < 1 || config.DataStartRow > 10000 {
		return fmt.Errorf("数据起始行必须在 1 到 10000 之间")
	}
	return nil
}

func validDefaultValue(value any) bool {
	switch value.(type) {
	case nil, string, bool:
		return true
	case []any:
		values, ok := value.([]any)
		if !ok || len(values) > MaxOptions {
			return false
		}
		for _, item := range values {
			if _, ok = item.(string); !ok {
				return false
			}
		}
		return true
	default:
		_, ok := NumberValue(value)
		return ok
	}
}

func isScalar(value any) bool {
	switch value.(type) {
	case nil, string, bool:
		return true
	default:
		_, ok := NumberValue(value)
		return ok
	}
}

// NumberValue 把常见数值类型归一成 float64；非数值返回 false。
func NumberValue(value any) (float64, bool) {
	switch number := value.(type) {
	case float64:
		return number, true
	case float32:
		return float64(number), true
	case int:
		return float64(number), true
	case int8:
		return float64(number), true
	case int16:
		return float64(number), true
	case int32:
		return float64(number), true
	case int64:
		return float64(number), true
	case uint:
		return float64(number), true
	case uint8:
		return float64(number), true
	case uint16:
		return float64(number), true
	case uint32:
		return float64(number), true
	case uint64:
		return float64(number), true
	case json.Number:
		parsed, err := number.Float64()
		return parsed, err == nil
	default:
		return 0, false
	}
}

// RowsOf 把任意填报值归一成行数组:表格取数组,表单包成单行。
// 组合值带 __records 时按组合行读取(子任务提交给父任务的快照)。
func RowsOf(schema *Schema, value any) []map[string]any {
	if schema == nil || schema.Kind == KindExcel {
		return nil
	}
	if schema.Kind == KindTable {
		if rows, ok := value.([]map[string]any); ok {
			return rows
		}
		if rows, ok := value.([]any); ok {
			return mapsOf(rows)
		}
	}
	if record, ok := value.(map[string]any); ok {
		if rows, ok := record["__records"].([]any); ok {
			return mapsOf(rows)
		}
		if schema.Kind == KindObject {
			return []map[string]any{record}
		}
	}
	return nil
}

func mapsOf(values []any) []map[string]any {
	rows := make([]map[string]any, 0, len(values))
	for _, value := range values {
		if record, ok := value.(map[string]any); ok {
			rows = append(rows, record)
		}
	}
	return rows
}

// DefaultDraftOf 新建任务时的草稿初值。
func DefaultDraftOf(schema *Schema) any {
	if schema == nil {
		return nil
	}
	switch schema.Kind {
	case KindExcel:
		return map[string]any{"fileId": nil}
	case KindTable:
		return []map[string]any{}
	}
	draft := map[string]any{}
	for _, field := range schema.Fields {
		if len(field.DefaultValue) == 0 {
			continue
		}
		var value any
		if json.Unmarshal(field.DefaultValue, &value) == nil {
			draft[field.Id] = value
		}
	}
	return draft
}

// AttachmentIDs 只从模板声明的附件字段提取文件 ID。
func AttachmentIDs(schema *Schema, rows []map[string]any) []string {
	if schema == nil {
		return nil
	}
	fields := make([]Field, 0)
	for _, field := range schema.Fields {
		if field.Type == TypeAttachment || field.Type == TypeArray {
			fields = append(fields, field)
		}
	}
	seen := make(map[string]bool)
	ids := make([]string, 0)
	add := func(value any) {
		values, ok := ArrayEntries(value)
		if !ok {
			return
		}
		for _, item := range values {
			id, ok := item.(string)
			if !ok || id == "" || seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, row := range rows {
		for _, field := range fields {
			if field.Type == TypeAttachment {
				add(row[field.Id])
				continue
			}
			items, ok := ArrayEntries(row[field.Id])
			if !ok {
				continue
			}
			for _, item := range items {
				record, ok := item.(map[string]any)
				if !ok {
					continue
				}
				for _, sub := range field.ItemFields {
					if sub.Type == TypeAttachment {
						add(record[sub.Id])
					}
				}
			}
		}
	}
	return ids
}

// ValidateValue 校验整份填报值;Excel 不校验结构化行。
func ValidateValue(schema *Schema, value any) []Issue {
	if schema == nil || schema.Kind == KindExcel {
		return nil
	}
	var rows []any
	if schema.Kind == KindTable {
		array, ok := ArrayEntries(value)
		if !ok || len(array) == 0 || len(array) > MAX_REPORT_ROWS {
			return []Issue{{Row: -1, Message: "填报行数无效"}}
		}
		rows = array
	} else {
		rows = []any{value}
		if len(rows) > MAX_REPORT_ROWS {
			return []Issue{{Row: -1, Message: "填报行数无效"}}
		}
	}

	issues := make([]Issue, 0)
	allowed := make(map[string]bool, len(schema.Fields))
	for _, field := range schema.Fields {
		allowed[field.Id] = true
	}
	for index, input := range rows {
		row, ok := input.(map[string]any)
		if !ok {
			rowNumber := -1
			if schema.Kind == KindTable {
				rowNumber = index
			}
			issues = append(issues, Issue{Row: rowNumber, Message: "记录格式无效"})
			continue
		}
		rowNumber := -1
		if schema.Kind == KindTable {
			rowNumber = index
		}
		for _, field := range schema.Fields {
			message := fieldIssueMessage(field, row[field.Id], row)
			if message == "" {
				continue
			}
			issues = append(issues, Issue{Row: rowNumber, Field: field.Id, Message: message})
		}
		for _, rule := range schema.Rules {
			if message := ruleIssueMessage(rule, row); message != "" {
				issues = append(issues, Issue{Row: rowNumber, Field: rule.Left, Message: message})
			}
		}
		for key := range row {
			if !allowed[key] {
				issues = append(issues, Issue{Row: rowNumber, Field: key, Message: "未知字段"})
			}
		}
	}
	return issues
}

func fieldIssueMessage(field Field, value any, row map[string]any) string {
	empty := isEmptyValue(value)
	if empty {
		if reportFieldRequired(field, row) {
			return "此项必填"
		}
		return ""
	}
	return invalidValueReason(field, value)
}

func reportFieldRequired(field Field, row map[string]any) bool {
	if field.Required {
		return true
	}
	if field.RequiredWhen == nil {
		return false
	}
	return valueEqual(row[field.RequiredWhen.Field], field.RequiredWhen.Equals)
}

func isEmptyValue(value any) bool {
	if value == nil {
		return true
	}
	if text, ok := value.(string); ok {
		return text == ""
	}
	switch values := value.(type) {
	case []any:
		return len(values) == 0
	case []map[string]any:
		return len(values) == 0
	case []string:
		return len(values) == 0
	}
	return false
}

func invalidValueReason(field Field, value any) string {
	switch field.Type {
	case TypeText:
		text, ok := value.(string)
		if !ok || utf8.RuneCountInString(text) > MAX_TEXT_LENGTH {
			return "值的类型或选项无效"
		}
		return ""
	case TypePhone:
		text, ok := value.(string)
		if !ok || !phonePattern.MatchString(text) {
			return "手机号码格式不正确"
		}
		return ""
	case TypeEmail:
		text, ok := value.(string)
		if !ok || len(text) > 254 {
			return "邮箱格式不正确"
		}
		parsed, err := mail.ParseAddress(text)
		if err != nil || parsed.Address != text {
			return "邮箱格式不正确"
		}
		return ""
	case TypeAttachment:
		if !validAttachmentIDs(value) {
			return "附件格式无效"
		}
		return ""
	case TypeInteger:
		number, ok := NumberValue(value)
		if !ok || math.IsNaN(number) || math.IsInf(number, 0) ||
			math.Trunc(number) != number || math.Abs(number) > 1<<53 {
			return "值的类型或选项无效"
		}
		return ""
	case TypeDecimal:
		number, ok := NumberValue(value)
		if !ok || math.IsNaN(number) || math.IsInf(number, 0) {
			return "值的类型或选项无效"
		}
		return ""
	case TypeSelect:
		text, ok := value.(string)
		if !ok || !containsOption(field.Options, text) {
			return "值的类型或选项无效"
		}
		return ""
	case TypeMultiselect:
		values, ok := stringValues(value)
		if !ok || len(values) > MaxOptions || hasDuplicate(values) {
			return "值的类型或选项无效"
		}
		for _, item := range values {
			if !containsOption(field.Options, item) {
				return "值的类型或选项无效"
			}
		}
		return ""
	case TypeDate:
		text, ok := value.(string)
		if !ok || !validDate(text) {
			return "日期格式不正确"
		}
		return ""
	case TypeDatetime:
		text, ok := value.(string)
		if !ok || !validDatetime(text) {
			return "日期时间格式不正确"
		}
		return ""
	case TypeArray:
		return arrayInvalidReason(field, value)
	}
	return "值的类型或选项无效"
}

func arrayInvalidReason(field Field, value any) string {
	switch value.(type) {
	case []any, []map[string]any:
	default:
		return "数组格式无效"
	}
	values, _ := ArrayEntries(value)
	if len(values) > MAX_ARRAY_ITEMS {
		return "数组格式无效"
	}
	allowed := make(map[string]bool, len(field.ItemFields))
	for _, item := range field.ItemFields {
		allowed[item.Id] = true
	}
	for index, entry := range values {
		record, ok := entry.(map[string]any)
		if !ok {
			return fmt.Sprintf("第 %d 项格式无效", index+1)
		}
		for key := range record {
			if !allowed[key] {
				return fmt.Sprintf("第 %d 项包含未知字段", index+1)
			}
		}
		for _, sub := range field.ItemFields {
			message := fieldIssueMessage(sub, record[sub.Id], record)
			if message == "" {
				continue
			}
			if message == "此项必填" {
				return fmt.Sprintf("第 %d 项「%s」必填", index+1, sub.Label)
			}
			return fmt.Sprintf("第 %d 项「%s」%s", index+1, sub.Label, message)
		}
	}
	return ""
}

// ArrayEntries 把数组值统一转成 []any；支持 []any、[]string、[]map[string]any。
func ArrayEntries(value any) ([]any, bool) {
	switch values := value.(type) {
	case []any:
		return values, true
	case []string:
		entries := make([]any, 0, len(values))
		for _, item := range values {
			entries = append(entries, item)
		}
		return entries, true
	case []map[string]any:
		entries := make([]any, 0, len(values))
		for _, item := range values {
			entries = append(entries, item)
		}
		return entries, true
	default:
		return nil, false
	}
}

// StringValues 提取数组中的字符串；非数组字符串作为单元素数组处理。
func StringValues(value any) []string {
	values, ok := ArrayEntries(value)
	if !ok {
		if text, isString := value.(string); isString && text != "" {
			return []string{text}
		}
		return nil
	}
	out := make([]string, 0, len(values))
	for _, item := range values {
		if text, isString := item.(string); isString {
			out = append(out, text)
		}
	}
	return out
}

func ruleIssueMessage(rule Rule, row map[string]any) string {
	left := row[rule.Left]
	right := row[rule.Right]
	if isEmptyValue(left) || isEmptyValue(right) {
		return ""
	}
	valid := false
	if leftNumber, ok := NumberValue(left); ok {
		if rightNumber, ok := NumberValue(right); ok {
			switch rule.Op {
			case "eq":
				valid = leftNumber == rightNumber
			case "lte":
				valid = leftNumber <= rightNumber
			case "gte":
				valid = leftNumber >= rightNumber
			}
		}
	} else if leftText, ok := left.(string); ok {
		if rightText, ok := right.(string); ok {
			switch rule.Op {
			case "eq":
				valid = leftText == rightText
			case "lte":
				valid = leftText <= rightText
			case "gte":
				valid = leftText >= rightText
			}
		}
	}
	if valid {
		return ""
	}
	return rule.Message
}

func validAttachmentIDs(value any) bool {
	values, ok := stringValues(value)
	if !ok || len(values) > MAX_ATTACHMENTS {
		return false
	}
	seen := make(map[string]bool, len(values))
	for _, id := range values {
		if id == "" || len(id) > MaxFileIDLength || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func stringValues(value any) ([]string, bool) {
	switch values := value.(type) {
	case []any:
		out := make([]string, 0, len(values))
		for _, item := range values {
			text, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, text)
		}
		return out, true
	case []string:
		return values, true
	default:
		return nil, false
	}
}

func containsOption(options []string, target string) bool {
	for _, option := range options {
		if option == target {
			return true
		}
	}
	return false
}

func hasDuplicate(values []string) bool {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if seen[value] {
			return true
		}
		seen[value] = true
	}
	return false
}

func validDate(value string) bool {
	if !datePattern.MatchString(value) {
		return false
	}
	parsed, err := time.Parse("2006-01-02", value)
	return err == nil && parsed.Format("2006-01-02") == value
}

func validDatetime(value string) bool {
	if !datetimePattern.MatchString(value) {
		return false
	}
	for _, layout := range []string{
		time.RFC3339, time.RFC3339Nano,
		"2006-01-02T15:04Z07:00",
	} {
		if _, err := time.Parse(layout, value); err == nil {
			return true
		}
	}
	return false
}

// ValidateFilters 校验数据范围:字段必须存在,且不能是 array / multiselect / attachment;
// 同一范围里字段不能重复;范围只支持表格模板。
func ValidateFilters(schema *Schema, filters [][]Filter) error {
	for _, filter := range filters {
		if len(filter) == 0 {
			continue
		}
		if schema == nil || schema.Kind != KindTable {
			return fmt.Errorf("数据范围只支持表格填报")
		}
		if len(filter) > 20 {
			return fmt.Errorf("数据范围条件不能超过 20 条")
		}
		seen := make(map[string]bool, len(filter))
		for _, condition := range filter {
			fieldID := strings.TrimSpace(condition.Field)
			if fieldID == "" || seen[fieldID] {
				return fmt.Errorf("数据范围字段无效或重复")
			}
			seen[fieldID] = true
			field, ok := schemaField(schema, fieldID)
			if !ok {
				return fmt.Errorf("数据范围字段无效或重复")
			}
			if field.Type == TypeArray || field.Type == TypeMultiselect || field.Type == TypeAttachment {
				return fmt.Errorf("数据范围不支持数组、多选或附件字段")
			}
			if !isScalar(condition.Value) {
				return fmt.Errorf("数据范围的值无效")
			}
		}
	}
	return nil
}

func schemaField(schema *Schema, id string) (Field, bool) {
	for _, field := range schema.Fields {
		if field.Id == id {
			return field, true
		}
	}
	return Field{}, false
}

// FilterRows 返回满足全部条件的行;空范围返回全部行。
func FilterRows(rows []map[string]any, filter []Filter) []map[string]any {
	result := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if rowMatchesFilter(row, filter) {
			result = append(result, row)
		}
	}
	return result
}

// RowMatchesFilter 判断单行是否满足数据范围。
func RowMatchesFilter(row map[string]any, filter []Filter) bool {
	return rowMatchesFilter(row, filter)
}

func rowMatchesFilter(row map[string]any, filter []Filter) bool {
	if len(filter) == 0 {
		return true
	}
	if row == nil {
		return false
	}
	for _, condition := range filter {
		if !valueEqual(row[strings.TrimSpace(condition.Field)], condition.Value) {
			return false
		}
	}
	return true
}

func valueEqual(left, right any) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	if leftNumber, ok := NumberValue(left); ok {
		rightNumber, ok := NumberValue(right)
		return ok && leftNumber == rightNumber
	}
	switch leftValue := left.(type) {
	case string:
		rightValue, ok := right.(string)
		return ok && leftValue == rightValue
	case bool:
		rightValue, ok := right.(bool)
		return ok && leftValue == rightValue
	case []string:
		rightValue, ok := right.([]string)
		return ok && slices.Equal(leftValue, rightValue)
	case []any:
		rightValue, ok := right.([]any)
		if !ok || len(leftValue) != len(rightValue) {
			return false
		}
		for index := range leftValue {
			if !valueEqual(leftValue[index], rightValue[index]) {
				return false
			}
		}
		return true
	}
	return false
}
