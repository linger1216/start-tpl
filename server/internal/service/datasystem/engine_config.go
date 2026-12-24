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
	// 配置块要跟对接方式对上:多余配置块只会在同步时才暴露。
	if config.Excel != nil && sourceType != SourceTypeExcel {
		return fmt.Errorf("只有 Excel 数据源可以配置工作表读取参数")
	}
	if config.HTTP != nil && sourceType != SourceTypeHTTP {
		return fmt.Errorf("只有接口数据源可以配置接口读取参数")
	}
	if config.Database != nil && sourceType != SourceTypeDatabase {
		return fmt.Errorf("只有数据库数据源可以配置数据库连接参数")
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

// 数据库筛选条件白名单:只接受列名 + 固定运算符 + 参数值,不接收 SQL 片段。
var databaseConditionOperators = map[string]bool{
	"=": true, "!=": true, ">": true, ">=": true, "<": true, "<=": true,
	"in": true, "not_in": true, "like": true, "not_like": true,
	"is_null": true, "is_not_null": true,
}

func normalizeDatabaseConditionOperator(operator string) string {
	return strings.ToLower(strings.TrimSpace(operator))
}

func splitDatabaseConditionValues(value string) []string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '，'
	})
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}

func isDatabaseConditionValueOptional(operator string) bool {
	return operator == "is_null" || operator == "is_not_null"
}

func validateDatabaseCondition(condition DatabaseCondition, index int) error {
	position := index + 1
	column := strings.TrimSpace(condition.Column)
	if !identifierPattern.MatchString(column) {
		return fmt.Errorf("第 %d 个筛选条件的字段只能包含字母、数字、下划线", position)
	}
	operator := normalizeDatabaseConditionOperator(condition.Operator)
	if operator == "" {
		return fmt.Errorf("第 %d 个筛选条件缺少操作符", position)
	}
	if !databaseConditionOperators[operator] {
		return fmt.Errorf("第 %d 个筛选条件的操作符无效", position)
	}
	if isDatabaseConditionValueOptional(operator) {
		return nil
	}
	value := strings.TrimSpace(condition.Value)
	if value == "" {
		return fmt.Errorf("第 %d 个筛选条件的值不能为空", position)
	}
	if (operator == "in" || operator == "not_in") && len(splitDatabaseConditionValues(value)) == 0 {
		return fmt.Errorf("第 %d 个筛选条件的值不能为空", position)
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
	for index, condition := range config.Conditions {
		if err := validateDatabaseCondition(condition, index); err != nil {
			return err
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
	// 原地修改的链:首步输入就是源字段,末步可能隔着中间临时键写回同一个源字段键。
	// 记录每个 group 的源字段,重名校验才不会把这种合法写回当成冲突。
	groupSources := make(map[string]map[string]bool)
	for _, step := range steps {
		if step.Group == "" {
			continue
		}
		if _, exists := groupSources[step.Group]; exists {
			continue
		}
		sources := make(map[string]bool, len(step.Inputs))
		for _, key := range step.Inputs {
			sources[key] = true
		}
		groupSources[step.Group] = sources
	}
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
		boundOutputs := 0
		for _, slot := range operator.Outputs {
			key, bound := step.Outputs[slot.Key]
			if !bound {
				// 多输出算子允许只保留需要的输出槽;单输出算子的唯一槽仍必须绑定。
				continue
			}
			if !validRuleKey(key) {
				return fmt.Errorf("第 %d 个治理步骤的输出「%s」不能为空", index+1, slot.Label)
			}
			// 允许「原地修改」:输出键就是本步的某个输入键;否则不能与已有字段重名。
			if available[key] && !stepUsesInput(step, key) && !groupSources[step.Group][key] {
				return fmt.Errorf("第 %d 个治理步骤的输出「%s」与已有字段重名", index+1, key)
			}
			available[key] = true
			produced[key] = true
			boundOutputs++
		}
		if boundOutputs == 0 {
			return fmt.Errorf("第 %d 个治理步骤至少要选择 1 个输出字段", index+1)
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

// expandPipelineOutputFields 把链尾产出自动补进治理输出。
// 步骤算了什么字段,映射编辑器就应该能选到什么字段;用户不需要再手工维护一份输出清单。
func expandPipelineOutputFields(source SourceConfig, steps []Step, output *OutputSchema) {
	declared := make(map[string]bool, len(output.Fields))
	for _, field := range output.Fields {
		declared[field.Key] = true
	}
	labels := make(map[string]string, len(source.Fields))
	for _, field := range source.Fields {
		labels[field.Key] = field.Label
	}
	for _, key := range terminalOutputKeys(steps) {
		if declared[key] {
			continue
		}
		label := labels[key]
		if label == "" {
			label = key
		}
		output.Fields = append(output.Fields, OutputField{Key: key, Label: label, Type: "text"})
	}
}

// terminalOutputKeys 收集链尾产出:后面没有任何步骤再把它当输入的键。
func terminalOutputKeys(steps []Step) []string {
	keys := make([]string, 0)
	seen := make(map[string]bool)
	for index, step := range steps {
		operator, exists := FindOperator(step.OperatorID)
		if !exists {
			continue
		}
		for _, slot := range operator.Outputs {
			key, bound := step.Outputs[slot.Key]
			if !bound || seen[key] {
				continue
			}
			consumedLater := false
			for next := index + 1; next < len(steps) && !consumedLater; next++ {
				for _, input := range steps[next].Inputs {
					if input == key {
						consumedLater = true
						break
					}
				}
			}
			if !consumedLater {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}
	return keys
}

func validateGovernanceStep(step Step, operator OperatorDef) error {
	seen := make(map[string]bool, len(operator.Outputs))
	for _, slot := range operator.Outputs {
		key, bound := step.Outputs[slot.Key]
		if !bound {
			continue
		}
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
	mode := mappingMode(mapping)
	if mode != mappingModeCopy && mode != mappingModeLink {
		return fmt.Errorf("映射方式无效")
	}
	if mode == mappingModeLink {
		if len(mapping.MatchStrategies) == 0 {
			return fmt.Errorf("仅关联记录至少要配置一个查找策略")
		}
		if len(mapping.FieldMap) > 0 {
			return fmt.Errorf("仅关联记录不写入字段，请清空写入属性")
		}
		if mapping.OnMissing != "" && mapping.OnMissing != "skip" {
			return fmt.Errorf("仅关联记录只能跳过未匹配的行，不能新建档案")
		}
	} else if len(mapping.MatchStrategies) == 0 || len(mapping.FieldMap) == 0 {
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
		if err := validateMatchStrategyModes(strategy, fields); err != nil {
			return err
		}
	}
	for _, key := range sortedRuleKeys(mapping.FieldMap) {
		field := mapping.FieldMap[key]
		normalizePresence(&field)
		if !validAttributeRuleKey(key) || len(field.From) == 0 {
			return fmt.Errorf("写入属性「%s」引用的治理字段无效", key)
		}
		seen := make(map[string]bool, len(field.From))
		for _, from := range field.From {
			if !fields[from] {
				return fmt.Errorf("写入属性「%s」引用的治理字段无效", key)
			}
			if seen[from] {
				return fmt.Errorf("写入属性「%s」重复选择治理字段「%s」", key, from)
			}
			seen[from] = true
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

func validateMatchStrategyModes(strategy MatchStrategy, fields map[string]bool) error {
	for _, target := range sortedRuleKeys(strategy.Modes) {
		if _, exists := strategy.Match[target]; !exists {
			return fmt.Errorf("策略「%s」中匹配方式引用了不存在的条件「%s」", strategy.Key, target)
		}
		mode := strings.TrimSpace(strategy.Modes[target])
		if mode != "" && mode != matchModeValue && !isSpatialMatchMode(mode) {
			return fmt.Errorf("策略「%s」中字段「%s」的匹配方式无效", strategy.Key, target)
		}
	}
	for _, target := range sortedRuleKeys(strategy.SourceY) {
		from, exists := strategy.Match[target]
		if !exists {
			return fmt.Errorf("策略「%s」中 Y 字段引用了不存在的条件「%s」", strategy.Key, target)
		}
		sourceY := strings.TrimSpace(strategy.SourceY[target])
		if sourceY == "" {
			continue
		}
		if !isSpatialMatchMode(matchModeOf(strategy, target)) {
			return fmt.Errorf("策略「%s」中字段「%s」只有空间匹配才能配置 Y 字段", strategy.Key, target)
		}
		if !fields[sourceY] {
			return fmt.Errorf("策略「%s」中字段「%s」的 Y 字段无效", strategy.Key, target)
		}
		if sourceY == from {
			return fmt.Errorf("策略「%s」中字段「%s」的 X、Y 字段不能相同", strategy.Key, target)
		}
	}
	return nil
}

func validateSpatialMappingTargets(targetType string, mapping MappingConfig, types []SubjectTypeSchema) error {
	targets := make([]string, 0)
	for _, strategy := range mapping.MatchStrategies {
		for _, target := range sortedRuleKeys(strategy.Match) {
			if isSpatialMatchMode(matchModeOf(strategy, target)) {
				targets = append(targets, target)
			}
		}
	}
	if len(targets) == 0 {
		return nil
	}
	var subjectType *SubjectTypeSchema
	for index := range types {
		if types[index].Type == targetType {
			subjectType = &types[index]
			break
		}
	}
	if subjectType == nil {
		return configError(fmt.Errorf("目标主体类型「%s」不存在", targetType))
	}
	fields := make(map[string]SubjectFieldSchema, len(subjectType.Fields))
	for _, field := range subjectType.Fields {
		fields[field.Key] = field
	}
	for _, target := range targets {
		field, exists := fields[target]
		if !exists {
			return configError(fmt.Errorf("空间匹配的主体字段「%s」不存在，请先在主体类型中创建文本字段用于存放 GeoJSON / WKT", target))
		}
		if field.Type != "text" {
			label := field.Label
			if label == "" {
				label = field.Key
			}
			return configError(fmt.Errorf("主体字段「%s」为%s类型，空间匹配需要文本类型的 GeoJSON / WKT 字段", label, subjectValueTypeLabel(field.Type)))
		}
	}
	return nil
}

const (
	mappingModeCopy = "copy"
	mappingModeLink = "link"
)

// mappingMode 兼容旧配置:没有 mode 的映射一直是复制字段。
func mappingMode(mapping MappingConfig) string {
	mode := strings.TrimSpace(mapping.Mode)
	if mode == "" {
		return mappingModeCopy
	}
	return mode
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
