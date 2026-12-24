package datasystem

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"stacktpl/server/internal/library/xlsx"
	importparse "stacktpl/server/internal/service/importparse"
)

type GovernedValue struct {
	Type         string
	Value        json.RawMessage
	InputHeaders []string
}

type GovernedRow struct {
	Row    int
	Values map[string]GovernedValue
	// RawRecordID 是这一行在 data_raw 里的主键;仅关联映射靠它把原始记录挂到档案上。
	RawRecordID string
}

type sourceCell struct {
	text   string
	raw    string
	header string
	// array 为真时,text/raw 是整个 JSON 数组,items 是逐元素文本。
	// 数组进入算子后按元素执行,输出仍回到数组。
	array bool
	items []string
}

// newSourceCell 读取单元格时顺手识别 JSON 数组。
// 只认严格 JSON 数组,普通文本里的方括号不会被当成数组。
func newSourceCell(text, raw, header string) sourceCell {
	cell := sourceCell{text: text, raw: raw, header: header}
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "[") {
		return cell
	}
	var items []json.RawMessage
	if json.Unmarshal([]byte(trimmed), &items) != nil {
		return cell
	}
	cell.array = true
	cell.items = make([]string, 0, len(items))
	for _, item := range items {
		cell.items = append(cell.items, itemText(item))
	}
	return cell
}

func itemText(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	return strings.TrimSpace(string(raw))
}

// arraySourceCell 把逐元素结果收回一个数组单元格。
func arraySourceCell(items []string, header string) sourceCell {
	if items == nil {
		items = []string{}
	}
	encoded, _ := json.Marshal(items)
	return sourceCell{text: string(encoded), raw: string(encoded), header: header, array: true, items: items}
}

type sourceColumn struct {
	index  int
	key    string
	header string
}

var contactPattern = regexp.MustCompile(`^([^()（）]+?)\s*[(（]\s*(\+?[0-9][0-9 -]*)\s*[)）]$`)
var jsonNumberPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

func GovernWorkbook(file []byte, config SourceConfig, steps []Step, output OutputSchema) ([]GovernedRow, []Issue, error) {
	if err := ValidateSource(SourceTypeExcel, config); err != nil {
		return nil, nil, err
	}
	if err := ValidatePipeline(config, steps, output); err != nil {
		return nil, nil, err
	}
	excel := config.ExcelSpec()
	rows := make([]GovernedRow, 0)
	issues := make([]Issue, 0)
	tasks := make([]governanceTask, 0)
	var columns []sourceColumn
	var headersValid bool
	// 业务治理与导入解析共用同一套工作簿解析引擎。
	sheet, err := importparse.ParseBusinessSheet(file, xlsx.DefaultLimit, excel.Sheet)
	if err == nil {
		for _, row := range sheet.Rows {
			cells := xlsx.SheetRow{Text: row.Text, Raw: row.Raw}
			switch {
			case row.Index == excel.HeaderRow:
				columns, issues = readSourceHeaders(config, excel.HeaderRow, cells.Text)
				headersValid = len(issues) == 0
			case row.Index >= excel.DataStartRow && headersValid:
				raw := readSourceCells(columns, cells)
				if len(raw) != 0 {
					tasks = append(tasks, governanceTask{row: row.Index, raw: raw})
				}
			}
		}
	}
	if err != nil {
		issues = append(issues, Issue{Code: "invalid_workbook", Message: err.Error(), Blocking: true})
	} else if columns == nil {
		issues = append(issues, Issue{Code: "missing_header", Message: "工作表没有配置的表头行", Row: excel.HeaderRow, Blocking: true})
	} else if len(tasks) > 0 {
		governed, rowIssues := governSourceRows(tasks, config.Fields, steps, output.Fields)
		rows = append(rows, governed...)
		issues = append(issues, rowIssues...)
	}
	return rows, issues, nil
}

// GovernRows 治理一批已经落库的原始行。与 GovernWorkbook 的差别只有数据来源:
// Excel 从工作簿逐行读,接口/数据库数据源从取到的行直接进同一套算子。
func GovernRows(config SourceConfig, steps []Step, output OutputSchema, rows []map[string]string) ([]GovernedRow, []Issue, error) {
	return GovernRowsFrom(config, steps, output, rows, 0)
}

// GovernRowsFrom 与 GovernRows 相同，但把行号从 rowOffset 之后开始计，
// 分块同步时历史来源与问题提示仍能对应源数据里的真实行号。
func GovernRowsFrom(config SourceConfig, steps []Step, output OutputSchema, rows []map[string]string, rowOffset int) ([]GovernedRow, []Issue, error) {
	if err := validateSourceFields(config); err != nil {
		return nil, nil, err
	}
	if err := ValidatePipeline(config, steps, output); err != nil {
		return nil, nil, err
	}
	headers := make(map[string]string, len(config.Fields))
	for _, field := range config.Fields {
		label := strings.TrimSpace(field.Label)
		if label == "" {
			label = field.Key
		}
		headers[field.Key] = label
	}
	governed := make([]GovernedRow, 0, len(rows))
	issues := make([]Issue, 0)
	tasks := make([]governanceTask, 0, len(rows))
	for index, row := range rows {
		raw := make(map[string]sourceCell, len(row))
		for key, text := range row {
			if strings.TrimSpace(text) == "" {
				continue
			}
			raw[key] = newSourceCell(text, text, headers[key])
		}
		if len(raw) == 0 {
			continue
		}
		tasks = append(tasks, governanceTask{row: rowOffset + index + 1, raw: raw})
	}
	if len(tasks) > 0 {
		governed, issues = governSourceRows(tasks, config.Fields, steps, output.Fields)
	}
	return governed, issues, nil
}

// governanceRowWorkers 是治理行的并发数:地理编码等外部算子按行独立执行,
// 并发能明显缩短几千行地址台账的同步耗时;结果仍按源行顺序汇总。
const governanceRowWorkers = 16

type governanceTask struct {
	row int
	raw map[string]sourceCell
}

func governSourceRows(tasks []governanceTask, inputs []SourceField, steps []Step, fields []OutputField) ([]GovernedRow, []Issue) {
	governed := make([]GovernedRow, len(tasks))
	issuesByTask := make([][]Issue, len(tasks))
	workers := min(governanceRowWorkers, len(tasks))
	if workers <= 1 {
		for index, task := range tasks {
			governed[index], issuesByTask[index] = governSourceRow(task.row, task.raw, inputs, steps, fields)
		}
	} else {
		jobs := make(chan int)
		var wait sync.WaitGroup
		wait.Add(workers)
		for range workers {
			go func() {
				defer wait.Done()
				for index := range jobs {
					task := tasks[index]
					governed[index], issuesByTask[index] = governSourceRow(task.row, task.raw, inputs, steps, fields)
				}
			}()
		}
		for index := range tasks {
			jobs <- index
		}
		close(jobs)
		wait.Wait()
	}
	issues := make([]Issue, 0)
	for index := range tasks {
		issues = append(issues, issuesByTask[index]...)
	}
	return governed, issues
}

func readSourceHeaders(config SourceConfig, headerRow int, cells []string) ([]sourceColumn, []Issue) {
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
		// Excel 的业务键就是表头;旧配置把表头放在 label,找不到时再回退一次。
		found := positions[strings.TrimSpace(field.Key)]
		if len(found) == 0 {
			found = positions[strings.TrimSpace(field.Label)]
		}
		header := strings.TrimSpace(field.Key)
		if header == "" {
			header = strings.TrimSpace(field.Label)
		}
		switch len(found) {
		case 0:
			issues = append(issues, sourceIssue("missing_header", fmt.Sprintf("找不到 Excel 表头「%s」", header), field.Key, headerRow))
		case 1:
			columns = append(columns, sourceColumn{index: found[0], key: field.Key, header: cells[found[0]]})
		default:
			issues = append(issues, sourceIssue("duplicate_header", fmt.Sprintf("Excel 表头「%s」出现多次", header), field.Key, headerRow))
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
			raw[column.key] = newSourceCell(cell.text, cell.raw, cell.header)
		}
	}
	return raw
}

func governSourceRow(row int, raw map[string]sourceCell, inputs []SourceField, steps []Step, fields []OutputField) (GovernedRow, []Issue) {
	result := GovernedRow{Row: row, Values: make(map[string]GovernedValue, len(fields))}
	var issues []Issue
	staged := make(map[string]sourceCell, len(raw)+len(steps))
	maps.Copy(staged, raw)
	for _, step := range steps {
		operator, found := FindOperator(step.OperatorID)
		if !found {
			continue // 配置校验已拦截,这里只防御执行期注册表变化
		}
		if err := runGovernanceStep(staged, step, operator); err != nil {
			// 单行数据不合格式只跳过这一行,不能让它卡住整批同步。
			issues = append(issues, Issue{
				Code: "invalid_input", Message: err.Error(), FieldKey: firstInputKey(step), Row: row,
			})
		}
	}
	for _, field := range fields {
		cell := staged[field.Key]
		if field.FromRaw != "" {
			cell = raw[field.FromRaw]
		}
		if strings.TrimSpace(cell.text) == "" {
			continue
		}
		text := cell.text
		if field.Type == "number" && cell.raw != "" {
			text = cell.raw
		}
		// 数组单元格已经是合法 JSON;不再按标量类型解析,否则会被包成带引号的字符串。
		if cell.array {
			result.Values[field.Key] = GovernedValue{
				Type: "array", Value: json.RawMessage(cell.text), InputHeaders: []string{cell.header},
			}
			continue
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

// runGovernanceStep 按注册表算子执行一步治理:收集输入槽、调用 Run、把输出写回 staged。
//
// 写回前先删除本次所有输出键,保证重复执行不遗留旧值(幂等)。
func runGovernanceStep(values map[string]sourceCell, step Step, operator OperatorDef) error {
	slotInputs := make(map[string]string, len(operator.Inputs))
	inputCells := make(map[string]sourceCell, len(operator.Inputs))
	headers := make([]string, 0, len(operator.Inputs))
	inputKeys := make([]string, 0, len(operator.Inputs))
	arrayLen := -1
	for _, slot := range operator.Inputs {
		input := values[step.Inputs[slot.Key]]
		inputCells[slot.Key] = input
		slotInputs[slot.Key] = strings.TrimSpace(input.text)
		inputKeys = append(inputKeys, step.Inputs[slot.Key])
		if input.header != "" {
			headers = append(headers, input.header)
		}
		if input.array {
			if arrayLen >= 0 && arrayLen != len(input.items) {
				return fmt.Errorf("字段「%s」的数组长度不一致", inputKeys[0])
			}
			arrayLen = len(input.items)
		}
	}
	header := strings.Join(uniqueStrings(headers), " / ")

	for _, slot := range operator.Outputs {
		if key, bound := step.Outputs[slot.Key]; bound {
			delete(values, key)
		}
	}
	params := OperatorParams(operator, step.Params)
	// 标量输入走原来的单次执行;数组输入按元素逐个执行,输出收回同长度数组。
	if arrayLen < 0 {
		outputs, err := operator.Run(slotInputs, params)
		if err != nil {
			return fmt.Errorf("字段「%s」%w", inputKeys[0], err)
		}
		writeStepOutputs(values, step, operator, outputs, header)
		return nil
	}
	if arrayLen == 0 {
		for _, slot := range operator.Outputs {
			if key, bound := step.Outputs[slot.Key]; bound {
				values[key] = arraySourceCell(nil, header)
			}
		}
		return nil
	}
	collected := make(map[string][]string, len(operator.Outputs))
	for index := 0; index < arrayLen; index++ {
		inputs := make(map[string]string, len(operator.Inputs))
		for _, slot := range operator.Inputs {
			input := inputCells[slot.Key]
			if input.array {
				inputs[slot.Key] = strings.TrimSpace(input.items[index])
				continue
			}
			inputs[slot.Key] = slotInputs[slot.Key]
		}
		outputs, err := operator.Run(inputs, params)
		if err != nil {
			return fmt.Errorf("字段「%s」第 %d 个元素%w", inputKeys[0], index+1, err)
		}
		for _, slot := range operator.Outputs {
			if _, bound := step.Outputs[slot.Key]; !bound {
				continue
			}
			if value, ok := outputs[slot.Key]; ok {
				collected[slot.Key] = append(collected[slot.Key], value)
			} else {
				collected[slot.Key] = append(collected[slot.Key], "")
			}
		}
	}
	for _, slot := range operator.Outputs {
		if key, bound := step.Outputs[slot.Key]; bound {
			values[key] = arraySourceCell(collected[slot.Key], header)
		}
	}
	return nil
}

func writeStepOutputs(values map[string]sourceCell, step Step, operator OperatorDef, outputs map[string]string, header string) {
	for _, slot := range operator.Outputs {
		key, bound := step.Outputs[slot.Key]
		if !bound {
			continue
		}
		value, ok := outputs[slot.Key]
		if !ok {
			continue
		}
		values[key] = sourceCell{text: value, header: header}
	}
}

// firstInputKey 取步骤第一个输入槽绑定的业务键,用于把执行错误归因到字段。
func firstInputKey(step Step) string {
	if operator, found := FindOperator(step.OperatorID); found && len(operator.Inputs) > 0 {
		return step.Inputs[operator.Inputs[0].Key]
	}
	return ""
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	results := make([]string, 0, len(values))
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		results = append(results, value)
	}
	return results
}

func sourceIssue(code, message, field string, row int) Issue {
	return Issue{Code: code, Message: message, FieldKey: field, Row: row, Blocking: true}
}

func validValueType(valueType string) bool {
	return valueType == "text" || valueType == "date" || valueType == "number" || valueType == "boolean" || valueType == "array"
}

func ParseValue(valueType, value string) (json.RawMessage, error) {
	var result json.RawMessage
	switch valueType {
	case "date":
		// 日期统一存成 YYYY-MM-DD HH:MM:SS;只有日期的补 00:00:00。
		normalized, err := normalizeDate(strings.TrimSpace(value))
		if err != nil {
			return nil, err
		}
		result, _ = json.Marshal(normalized)
	case "text":
		result, _ = json.Marshal(value)
	case "number":
		result = json.RawMessage(strings.TrimSpace(value))
	case "boolean":
		result = json.RawMessage(strings.ToLower(strings.TrimSpace(value)))
	case "array":
		raw := json.RawMessage(strings.TrimSpace(value))
		var items []json.RawMessage
		if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &items) != nil {
			return nil, fmt.Errorf("值必须是 JSON 数组")
		}
		result = raw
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
	case "array":
		var items []json.RawMessage
		if raw[0] != '[' || json.Unmarshal(raw, &items) != nil {
			return fmt.Errorf("值必须是 JSON 数组")
		}
		return nil
	case "text", "date":
		var text string
		if err := json.Unmarshal(raw, &text); err != nil || raw[0] != '"' {
			return fmt.Errorf("值必须为文本")
		}
		if valueType == "date" {
			if date, err := time.Parse(dateTimeLayout, text); err != nil || date.Year() < 1 {
				return fmt.Errorf("日期必须为 YYYY-MM-DD HH:MM:SS")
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
	if equalJSONArrays(left, right) {
		return true
	}
	return scalarIdentity(left) == scalarIdentity(right)
}

// equalJSONArrays 忽略 JSON 数组里的空白与数字写法差异，按元素身份比较语义相同的数组。
func equalJSONArrays(left, right json.RawMessage) bool {
	if len(left) == 0 || len(right) == 0 || left[0] != '[' || right[0] != '[' {
		return false
	}
	var leftItems, rightItems []json.RawMessage
	if json.Unmarshal(left, &leftItems) != nil || json.Unmarshal(right, &rightItems) != nil {
		return false
	}
	if len(leftItems) != len(rightItems) {
		return false
	}
	for index := range leftItems {
		if scalarIdentity(leftItems[index]) != scalarIdentity(rightItems[index]) {
			return false
		}
	}
	return true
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
