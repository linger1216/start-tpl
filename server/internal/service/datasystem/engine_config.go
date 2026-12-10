package datasystem

import (
	"fmt"
	"strings"

	"stacktpl/server/internal/library/xlsx"
)

// ValidateSource 按对接方式校验配置。三种类型都要求有效列可用,
// 差异只在「怎么读」那一段:Excel 看工作表,接口看 URL,数据库看连接与表名。
func ValidateSource(sourceType string, config SourceConfig) error {
	if err := validateSourceFields(config); err != nil {
		return err
	}
	// 配置块要跟对接方式对上:接口源带着 Excel 参数只会在同步时才暴露。
	if config.Excel != nil && sourceType != SourceTypeExcel {
		return fmt.Errorf("只有 Excel 数据源可以配置工作表读取参数")
	}
	switch sourceType {
	case SourceTypeHTTP:
		return validateHTTPSource(config.HTTP)
	case SourceTypeDatabase:
		return validateDatabaseSource(config.Database)
	default:
		return validateExcelSource(config.Excel)
	}
}

// validateSourceFields 校验三种数据源共用的有效列:非空、业务键合法且不重复、字段名不重复。
func validateSourceFields(config SourceConfig) error {
	if len(config.Fields) == 0 || len(config.Fields) > xlsx.MaxColumns {
		return fmt.Errorf("请选择 1 至 %d 列作为有效字段", xlsx.MaxColumns)
	}
	keys := make(map[string]bool, len(config.Fields))
	names := make(map[string]bool, len(config.Fields))
	for _, field := range config.Fields {
		name := strings.TrimSpace(field.Label)
		if !validRuleKey(field.Key) || name == "" {
			return fmt.Errorf("有效列必须填写字段名及业务键，业务键首尾不能有空格")
		}
		if keys[field.Key] || names[name] {
			return fmt.Errorf("业务键「%s」或字段名「%s」重复", field.Key, name)
		}
		keys[field.Key] = true
		names[name] = true
	}
	return nil
}

func validateExcelSource(config *ExcelSource) error {
	if config == nil || strings.TrimSpace(config.Sheet) == "" {
		return fmt.Errorf("请选择工作表")
	}
	if config.HeaderRow < 1 || config.DataStartRow <= config.HeaderRow || config.DataStartRow > xlsx.MaxRows {
		return fmt.Errorf("数据起始行应在表头之后，且不超过 %d 行", xlsx.MaxRows)
	}
	return nil
}

func validateHTTPSource(config *HTTPSource) error {
	if config == nil {
		return fmt.Errorf("请填写接口地址")
	}
	if err := validateFetchURL(config.URL); err != nil {
		return err
	}
	if config.Method != "" && config.Method != "GET" && config.Method != "POST" {
		return fmt.Errorf("接口方法只支持 GET 或 POST")
	}
	if config.TimeoutSeconds < 0 || config.TimeoutSeconds > 300 {
		return fmt.Errorf("接口超时应在 1 至 300 秒")
	}
	if err := validateHeaderMap(config.Headers); err != nil {
		return err
	}
	if config.PageSize < 0 || config.PageSize > 1000 {
		return fmt.Errorf("每页条数应在 1 至 1000")
	}
	if config.MaxPages < 0 || config.MaxPages > 500 {
		return fmt.Errorf("最多页数应在 1 至 500")
	}
	if config.TimeFormat != "" && config.TimeFormat != "datetime" && config.TimeFormat != "unix" && config.TimeFormat != "unix_ms" {
		return fmt.Errorf("时间格式只能是日期时间、秒级或毫秒级时间戳")
	}
	if err := validateWindowMinutes(config.WindowMinutes); err != nil {
		return err
	}
	if start := strings.TrimSpace(config.FullStart); start != "" {
		if strings.TrimSpace(config.StartTimeParam) == "" {
			return fmt.Errorf("设置了首次同步时间就要填开始时间参数")
		}
		if _, ok := parseWindowTime(start, config.TimeFormat); !ok {
			return fmt.Errorf("首次同步时间与时间格式不符")
		}
	}
	if config.WindowMinutes > 0 && (strings.TrimSpace(config.WindowColumn) == "" || strings.TrimSpace(config.StartTimeParam) == "" || strings.TrimSpace(config.KeyColumn) == "") {
		return fmt.Errorf("启用同步窗口需要填写时间列、开始时间参数和唯一列")
	}
	return nil
}

func validateDatabaseSource(config *DatabaseSource) error {
	if config == nil {
		return fmt.Errorf("请填写数据库连接")
	}
	if config.Type != "" && config.Type != "mysql" {
		return fmt.Errorf("数据库只支持 mysql")
	}
	if strings.TrimSpace(config.Host) == "" {
		return fmt.Errorf("请填写数据库主机")
	}
	if config.Port < 0 || config.Port > 65535 {
		return fmt.Errorf("数据库端口无效")
	}
	if strings.TrimSpace(config.Name) == "" || strings.TrimSpace(config.User) == "" {
		return fmt.Errorf("请填写数据库名和用户名")
	}
	if !identifierPattern.MatchString(strings.TrimSpace(config.Table)) {
		return fmt.Errorf("表名只能包含字母、数字、下划线")
	}
	if config.Match != "" && config.Match != "and" && config.Match != "or" {
		return fmt.Errorf("筛选条件的连接方式只能是 and 或 or")
	}
	if len(config.Conditions) > maxDBConditions {
		return fmt.Errorf("筛选条件最多 %d 个", maxDBConditions)
	}
	for _, condition := range config.Conditions {
		if !identifierPattern.MatchString(strings.TrimSpace(condition.Column)) {
			return fmt.Errorf("筛选列名只能包含字母、数字、下划线")
		}
		if _, ok := databaseOperators[condition.Operator]; !ok {
			return fmt.Errorf("筛选运算符「%s」不受支持", condition.Operator)
		}
		if !operandFreeOperator(condition.Operator) && strings.TrimSpace(condition.Value) == "" {
			return fmt.Errorf("筛选运算符「%s」需要一个值", condition.Operator)
		}
	}
	// 排序同样是白名单:只允许「列 [asc|desc]」,不接收任意 SQL 片段。
	if order := strings.TrimSpace(config.OrderBy); order != "" && !orderByPattern.MatchString(order) {
		return fmt.Errorf("排序规则只能填写列名,可带 asc 或 desc")
	}
	if err := validateWindowMinutes(config.WindowMinutes); err != nil {
		return err
	}
	if config.WindowMinutes > 0 {
		if !identifierPattern.MatchString(strings.TrimSpace(config.WindowColumn)) {
			return fmt.Errorf("时间列只能包含字母、数字、下划线")
		}
		if !identifierPattern.MatchString(strings.TrimSpace(config.KeyColumn)) {
			return fmt.Errorf("唯一列只能包含字母、数字、下划线")
		}
	}
	return nil
}

func ValidatePipeline(config SourceConfig, steps []Step, output OutputSchema) error {
	raw := make(map[string]bool, len(config.Fields))
	available := make(map[string]bool, len(config.Fields))
	for _, field := range config.Fields {
		raw[field.Key] = true
		available[field.Key] = true
	}
	produced := make(map[string]bool)
	for index, step := range steps {
		if step.OperatorID == "" {
			return fmt.Errorf("第 %d 个治理步骤没有选择算子", index+1)
		}
		operator, exists := FindOperator(step.OperatorID)
		if !exists {
			return fmt.Errorf("第 %d 个治理步骤引用了未知的治理算子「%s」", index+1, step.OperatorID)
		}
		if err := validateGovernanceStep(step, operator); err != nil {
			return fmt.Errorf("第 %d 个治理步骤：%w", index+1, err)
		}
		if err := ValidateOperatorParams(operator, step.Params); err != nil {
			return fmt.Errorf("第 %d 个治理步骤：%w", index+1, err)
		}
		for _, slot := range operator.Inputs {
			key, bound := step.Inputs[slot.Key]
			if !bound || !validRuleKey(key) {
				return fmt.Errorf("第 %d 个治理步骤缺少输入「%s」", index+1, slot.Label)
			}
			if !available[key] {
				return fmt.Errorf("第 %d 个治理步骤的输入「%s」不可用", index+1, key)
			}
		}
		for _, slot := range operator.Outputs {
			key, bound := step.Outputs[slot.Key]
			if !bound || !validRuleKey(key) {
				return fmt.Errorf("第 %d 个治理步骤缺少输出「%s」", index+1, slot.Label)
			}
			// 允许「原地修改」:输出键就是本步的某个输入键;否则不能与已有字段重名。
			if available[key] && !stepUsesInput(step, key) {
				return fmt.Errorf("第 %d 个治理步骤的输出「%s」与已有字段重名", index+1, key)
			}
			available[key] = true
			produced[key] = true
		}
	}
	if len(output.Fields) == 0 {
		return fmt.Errorf("请声明至少一个治理输出字段")
	}
	declared := make(map[string]bool, len(output.Fields))
	for _, field := range output.Fields {
		if !validRuleKey(field.Key) || declared[field.Key] {
			return fmt.Errorf("输出业务键「%s」为空、重复或含首尾空格", field.Key)
		}
		declared[field.Key] = true
		if !validValueType(field.Type) {
			return fmt.Errorf("输出「%s」的类型无效", field.Key)
		}
		if field.FromRaw != "" {
			if !raw[field.FromRaw] {
				return fmt.Errorf("输出「%s」引用了不存在的原始字段「%s」", field.Key, field.FromRaw)
			}
			continue
		}
		if !produced[field.Key] {
			return fmt.Errorf("输出「%s」需要关联治理步骤或选择原始字段", field.Key)
		}
	}
	return nil
}

func validateGovernanceStep(step Step, operator OperatorDef) error {
	seen := make(map[string]bool, len(operator.Outputs))
	for _, slot := range operator.Outputs {
		key := step.Outputs[slot.Key]
		if seen[key] {
			return fmt.Errorf("输出「%s」重复", key)
		}
		seen[key] = true
	}
	return nil
}

func stepUsesInput(step Step, key string) bool {
	for _, bound := range step.Inputs {
		if bound == key {
			return true
		}
	}
	return false
}

func ValidateMapping(output OutputSchema, mapping MappingConfig) error {
	fields := make(map[string]bool, len(output.Fields))
	for _, field := range output.Fields {
		fields[field.Key] = true
	}
	if len(mapping.MatchStrategies) == 0 || len(mapping.FieldMap) == 0 {
		return fmt.Errorf("至少配置一个查找策略及一个写入属性")
	}
	if mapping.OnMissing != "" && mapping.OnMissing != "skip" && mapping.OnMissing != "create" {
		return fmt.Errorf("未匹配时的处理方式无效")
	}
	strategyKeys := make(map[string]bool, len(mapping.MatchStrategies))
	for _, strategy := range mapping.MatchStrategies {
		if !validRuleKey(strategy.Key) || strategyKeys[strategy.Key] || len(strategy.Match) == 0 {
			return fmt.Errorf("查找策略名称不能重复，每个策略至少需要一个条件")
		}
		strategyKeys[strategy.Key] = true
		for _, fieldKey := range sortedRuleKeys(strategy.Match) {
			if !validAttributeRuleKey(fieldKey) || !fields[strategy.Match[fieldKey]] {
				return fmt.Errorf("策略「%s」中属性「%s」引用的治理字段无效", strategy.Key, fieldKey)
			}
		}
	}
	for _, key := range sortedRuleKeys(mapping.FieldMap) {
		field := mapping.FieldMap[key]
		normalizePresence(&field)
		if !validAttributeRuleKey(key) || !fields[field.From] {
			return fmt.Errorf("写入属性「%s」引用的治理字段无效", key)
		}
		if field.WriteMode != "" && !writeModes[field.WriteMode] {
			return fmt.Errorf("写入属性「%s」的写入方式无效", key)
		}
		if field.Presence != "" && !presences[field.Presence] {
			return fmt.Errorf("写入属性「%s」的存在方式无效", key)
		}
	}
	return nil
}

const (
	writeModeUpdate    = "update"
	writeModeFillEmpty = "fill_empty"
	writeModeOverwrite = "overwrite"
	// writeModeCreateMissing 是旧版的「没有则创建」,读到就折算成存在方式 missing。
	writeModeCreateMissing = "create_missing"

	presenceAny      = "any"
	presenceExisting = "existing"
	presenceMissing  = "missing"
)

// writeModes 决定值怎么写:值不同才写、只填空值、无条件覆盖。
var writeModes = map[string]bool{
	writeModeUpdate:    true,
	writeModeFillEmpty: true,
	writeModeOverwrite: true,
}

// presences 决定字段不存在时怎么办:更新或新建(空/any)、只更新已有、只新建缺失。
var presences = map[string]bool{
	"":               true,
	presenceAny:      true,
	presenceExisting: true,
	presenceMissing:  true,
}

// normalizePresence 兼容旧配置:create_missing 并入存在方式 missing。
func normalizePresence(field *FieldMap) {
	if field.WriteMode == writeModeCreateMissing {
		field.WriteMode = writeModeUpdate
		field.Presence = presenceMissing
	}
}

func validAttributeRuleKey(key string) bool {
	return key != subjectNameHistoryKey && validSubjectFieldKey(key)
}

func validRuleKey(key string) bool {
	return key != "" && strings.TrimSpace(key) == key
}

// validateWindowMinutes 校验同步窗口长度;0 表示不启用窗口,退回全量。
func validateWindowMinutes(minutes int) error {
	if minutes < 0 || (minutes > 0 && (minutes < minWindowMinutes || minutes > maxWindowMinutes)) {
		return fmt.Errorf("同步窗口应在 %d 至 %d 分钟", minWindowMinutes, maxWindowMinutes)
	}
	return nil
}
