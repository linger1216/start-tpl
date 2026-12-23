package bi

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"stacktpl/server/internal/model/bi"
)

var (
	singleIdentifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	dottedIdentifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)
	// joinOnPattern 只允许标识符、点、空白与比较运算符,拒绝引号/分号/注释/括号。
	joinOnPattern = regexp.MustCompile(`^[A-Za-z0-9_.\s<>=!]+$`)
)

var supportedSingleOperators = map[string]bool{
	"=": true, "!=": true, ">": true, "<": true, ">=": true, "<=": true, "LIKE": true,
}

var supportedConditionOperators = map[string]bool{
	"=": true, "!=": true, ">": true, "<": true, ">=": true, "<=": true, "LIKE": true,
	"IN": true, "NOT IN": true, "BETWEEN": true, "IS NULL": true, "IS NOT NULL": true,
}

// validateIdentifier 校验单段标识符(表名、别名等)。
func validateIdentifier(name, label string) error {
	if !singleIdentifierPattern.MatchString(strings.TrimSpace(name)) {
		return badRequestError(label + "不合法: " + name)
	}
	return nil
}

// validateFieldIdentifier 校验字段标识符,支持 alias.field 或裸字段。
func validateFieldIdentifier(name, label string) error {
	if !dottedIdentifierPattern.MatchString(strings.TrimSpace(name)) {
		return badRequestError(label + "不合法: " + name)
	}
	return nil
}

// quoteIdentifier 按方言给标识符加引号。
func quoteIdentifier(dialect, name string) (string, error) {
	name = strings.TrimSpace(name)
	if !singleIdentifierPattern.MatchString(name) {
		return "", badRequestError("标识符不合法: " + name)
	}
	if dialect == bi.SourceTypePostgreSQL {
		return `"` + name + `"`, nil
	}
	return "`" + name + "`", nil
}

// prefixMetricField 给裸字段补 main. 前缀,已有别名前缀则保留。
func prefixMetricField(field string) string {
	field = strings.TrimSpace(field)
	if field == "" {
		return ""
	}
	if strings.Contains(field, ".") {
		return field
	}
	return "main." + field
}

// quoteMetricField 校验并引用一个支持 alias.field 的字段表达式。
func quoteMetricField(dialect, field string) (string, error) {
	raw := prefixMetricField(field)
	if raw == "" {
		return "", badRequestError("字段不能为空")
	}
	if !dottedIdentifierPattern.MatchString(raw) {
		return "", badRequestError("字段不合法: " + field)
	}
	parts := strings.Split(raw, ".")
	quoted := make([]string, 0, len(parts))
	for _, part := range parts {
		value, err := quoteIdentifier(dialect, part)
		if err != nil {
			return "", err
		}
		quoted = append(quoted, value)
	}
	return strings.Join(quoted, "."), nil
}

func normalizeJoinType(value string) (string, error) {
	normalized := strings.Join(strings.Fields(strings.ToUpper(strings.TrimSpace(value))), " ")
	switch normalized {
	case "INNER JOIN", "LEFT JOIN", "RIGHT JOIN":
		return normalized, nil
	default:
		return "", badRequestError("不支持的关联类型: " + value)
	}
}

func validateFilterJoinOn(on string) error {
	on = strings.TrimSpace(on)
	if on == "" || !joinOnPattern.MatchString(on) {
		return badRequestError("join.on 不合法: " + on)
	}
	return nil
}

// validateFilterJoins 校验所有关联表配置。
func validateFilterJoins(joins []bi.FilterJoin) error {
	for index, join := range joins {
		if _, err := normalizeJoinType(join.Type); err != nil {
			return err
		}
		if err := validateIdentifier(join.Table, "第 "+strconv.Itoa(index+1)+" 个关联的表名"); err != nil {
			return err
		}
		if err := validateIdentifier(join.Alias, "第 "+strconv.Itoa(index+1)+" 个关联的别名"); err != nil {
			return err
		}
		if err := validateFilterJoinOn(join.On); err != nil {
			return err
		}
	}
	return nil
}

func normalizeLogic(value string) string {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == bi.LogicOr {
		return bi.LogicOr
	}
	return bi.LogicAnd
}

func normalizeOperator(value string) string {
	return strings.Join(strings.Fields(strings.ToUpper(strings.TrimSpace(value))), " ")
}

func sliceValues(value any) ([]any, bool) {
	if value == nil {
		return nil, false
	}
	reflected := reflect.ValueOf(value)
	if reflected.Kind() != reflect.Slice && reflected.Kind() != reflect.Array {
		return nil, false
	}
	if reflected.Kind() == reflect.Slice && reflected.Type().Elem().Kind() == reflect.Uint8 {
		return nil, false
	}
	values := make([]any, 0, reflected.Len())
	for index := 0; index < reflected.Len(); index++ {
		values = append(values, reflected.Index(index).Interface())
	}
	return values, true
}

// validateConditionNodeWithFieldCheck 递归校验条件树,字段检查由调用方按数据源类型注入。
func validateConditionNodeWithFieldCheck(node *bi.ConditionNode, checkField func(name string) error) error {
	if node == nil {
		return nil
	}
	if node.IsConditionGroup() {
		logic := strings.ToUpper(strings.TrimSpace(node.Logic))
		if logic != "" && logic != bi.LogicAnd && logic != bi.LogicOr {
			return badRequestError("条件组逻辑只能是 AND 或 OR")
		}
		if len(node.Items) == 0 {
			return nil
		}
		if logic == "" && node.Logic != "" {
			return badRequestError("条件组逻辑只能是 AND 或 OR")
		}
		for index := range node.Items {
			if err := validateConditionNodeWithFieldCheck(&node.Items[index], checkField); err != nil {
				return err
			}
		}
		return nil
	}
	if err := checkField(node.Field); err != nil {
		return err
	}
	operator := normalizeOperator(node.Operator)
	if !supportedConditionOperators[operator] {
		return badRequestError("不支持的筛选操作符: " + node.Operator)
	}
	switch operator {
	case "IS NULL", "IS NOT NULL":
		return nil
	case "IN", "NOT IN":
		if _, ok := sliceValues(node.Value); !ok {
			return badRequestError(operator + " 条件需要数组值")
		}
		return nil
	case "BETWEEN":
		values, ok := sliceValues(node.Value)
		if !ok || len(values) != 2 {
			return badRequestError("BETWEEN 条件需要两个值")
		}
		return nil
	default:
		if node.Value == nil {
			return badRequestError("筛选条件缺少值: " + node.Field)
		}
		if _, isSlice := sliceValues(node.Value); isSlice {
			return badRequestError("该操作符只接受单个值: " + node.Field)
		}
		return nil
	}
}

// validateFilterConditionNode 递归校验条件树(外部数据源标识符规则)。
func validateFilterConditionNode(node *bi.ConditionNode) error {
	return validateConditionNodeWithFieldCheck(node, func(name string) error {
		return validateFieldIdentifier(name, "筛选字段")
	})
}

// validateFilterConfig 校验筛选条件配置。
func validateFilterConfig(config bi.FilterConfig) error {
	if strings.TrimSpace(config.DataSourceID) == "" {
		return badRequestError("筛选条件必须选择数据源")
	}
	if err := validateIdentifier(config.MainTableName, "主表名"); err != nil {
		return err
	}
	if err := validateFilterJoins(config.Joins); err != nil {
		return err
	}
	return validateFilterConditionNode(config.Conditions)
}

// sqlArgumentBuilder 生成参数化 SQL 片段并维护参数顺序。
type sqlArgumentBuilder struct {
	dialect        string
	args           []any
	conditionField func(field, operator string) (string, error)
}

func (b *sqlArgumentBuilder) add(value any) string {
	b.args = append(b.args, value)
	return datasetPlaceholder(b.dialect, len(b.args))
}

func (b *sqlArgumentBuilder) resolveConditionField(field, operator string) (string, error) {
	if b.conditionField != nil {
		return b.conditionField(field, operator)
	}
	return quoteMetricField(b.dialect, field)
}

// buildConditionSQL 生成条件树 SQL。
func (b *sqlArgumentBuilder) buildConditionSQL(node *bi.ConditionNode) (string, error) {
	if node == nil {
		return "", nil
	}
	if node.IsConditionGroup() {
		logic := normalizeLogic(node.Logic)
		parts := make([]string, 0, len(node.Items))
		for index := range node.Items {
			part, err := b.buildConditionSQL(&node.Items[index])
			if err != nil {
				return "", err
			}
			if part != "" {
				parts = append(parts, part)
			}
		}
		if len(parts) == 0 {
			return "", nil
		}
		if len(parts) == 1 {
			return parts[0], nil
		}
		return "(" + strings.Join(parts, " "+logic+" ") + ")", nil
	}
	operator := normalizeOperator(node.Operator)
	field, err := b.resolveConditionField(node.Field, operator)
	if err != nil {
		return "", err
	}
	switch operator {
	case "IS NULL":
		return field + " IS NULL", nil
	case "IS NOT NULL":
		return field + " IS NOT NULL", nil
	case "IN", "NOT IN":
		values, ok := sliceValues(node.Value)
		if !ok {
			return "", badRequestError(operator + " 条件需要数组值")
		}
		if len(values) == 0 {
			return "", nil
		}
		placeholders := make([]string, 0, len(values))
		for _, value := range values {
			placeholders = append(placeholders, b.add(value))
		}
		return field + " " + operator + " (" + strings.Join(placeholders, ", ") + ")", nil
	case "BETWEEN":
		values, ok := sliceValues(node.Value)
		if !ok || len(values) != 2 {
			return "", badRequestError("BETWEEN 条件需要两个值")
		}
		lower := b.add(values[0])
		upper := b.add(values[1])
		return field + " BETWEEN " + lower + " AND " + upper, nil
	default:
		if !supportedSingleOperators[operator] {
			return "", badRequestError("不支持的筛选操作符: " + node.Operator)
		}
		return field + " " + operator + " " + b.add(node.Value), nil
	}
}

// aggregationFieldResolver 把字段名解析为聚合可用的 SQL 表达式;numeric 表示 SUM/AVG/MAX/MIN 需要数值语义。
type aggregationFieldResolver func(field string, numeric bool) (string, error)

// buildAggregationSQL 统一聚合类型/字段校验与表达式生成。
func buildAggregationSQL(aggregation bi.Aggregation, resolve aggregationFieldResolver) (string, error) {
	kind := strings.ToUpper(strings.TrimSpace(aggregation.Type))
	switch kind {
	case bi.AggregationCount:
		if strings.TrimSpace(aggregation.Field) == "" {
			return "COUNT(*)", nil
		}
		field, err := resolve(aggregation.Field, false)
		if err != nil {
			return "", err
		}
		return "COUNT(" + field + ")", nil
	case bi.AggregationSum, bi.AggregationAvg, bi.AggregationMax, bi.AggregationMin:
		if strings.TrimSpace(aggregation.Field) == "" {
			return "", badRequestError(kind + " 聚合必须配置字段")
		}
		field, err := resolve(aggregation.Field, true)
		if err != nil {
			return "", err
		}
		return kind + "(" + field + ")", nil
	default:
		return "", badRequestError("不支持的聚合类型: " + aggregation.Type)
	}
}

// buildAggregationExpression 生成外部数据源聚合表达式(含引用后的字段)。
func buildAggregationExpression(dialect string, aggregation bi.Aggregation) (string, error) {
	return buildAggregationSQL(aggregation, func(field string, _ bool) (string, error) {
		return quoteMetricField(dialect, field)
	})
}

// metricFieldAccessor 按数据源类型解析分组/时间/筛选/聚合字段表达式。
type metricFieldAccessor interface {
	aggregationExpression(aggregation bi.Aggregation) (string, error)
	groupExpression(field string) (string, error)
	timeExpression(field string) (string, error)
	conditionExpression(field, operator string) (string, error)
}

// externalMetricFieldAccessor 使用外部数据源的标识符规则解析字段。
type externalMetricFieldAccessor struct {
	dialect string
}

func (a externalMetricFieldAccessor) aggregationExpression(aggregation bi.Aggregation) (string, error) {
	return buildAggregationExpression(a.dialect, aggregation)
}

func (a externalMetricFieldAccessor) groupExpression(field string) (string, error) {
	return quoteMetricField(a.dialect, field)
}

func (a externalMetricFieldAccessor) timeExpression(field string) (string, error) {
	return quoteMetricField(a.dialect, field)
}

func (a externalMetricFieldAccessor) conditionExpression(field, operator string) (string, error) {
	return quoteMetricField(a.dialect, field)
}

// metricQuerySpec 是单次分组聚合查询的生成参数。
type metricQuerySpec struct {
	dialect     string
	tableName   string
	groupFields []string
	aggregation string
	accessor    metricFieldAccessor
	joins       []bi.FilterJoin
	conditions  *bi.ConditionNode
	timeField   string
	startTime   string
	endTime     string
	limit       int
	// baseConditions 注入数据源级固定过滤条件(如内置数据集的来源与软删过滤)。
	baseConditions func(*sqlArgumentBuilder) []string
	// limitClause 允许方言自定义分页语法;为空时默认使用 LIMIT n。
	limitClause func(int) string
}

// buildMetricSQL 生成参数化的分组聚合 SQL。
func buildMetricSQL(spec metricQuerySpec) (string, []any, error) {
	table, err := quoteIdentifier(spec.dialect, spec.tableName)
	if err != nil {
		return "", nil, err
	}
	groupExpressions := make([]string, 0, len(spec.groupFields))
	for _, field := range spec.groupFields {
		expression, resolveErr := resolveMetricGroupExpression(spec, field)
		if resolveErr != nil {
			return "", nil, resolveErr
		}
		groupExpressions = append(groupExpressions, expression)
	}
	selectParts := make([]string, 0, len(spec.groupFields)+1)
	for index, expression := range groupExpressions {
		selectParts = append(selectParts, expression+" AS g"+strconv.Itoa(index))
	}
	if strings.TrimSpace(spec.aggregation) == "" {
		return "", nil, badRequestError("聚合表达式不能为空")
	}
	selectParts = append(selectParts, spec.aggregation+" AS val")

	var builder strings.Builder
	builder.WriteString("SELECT ")
	builder.WriteString(strings.Join(selectParts, ", "))
	builder.WriteString("\nFROM ")
	builder.WriteString(table)
	builder.WriteString(" AS main")

	for _, join := range spec.joins {
		joinType, joinErr := normalizeJoinType(join.Type)
		if joinErr != nil {
			return "", nil, joinErr
		}
		joinTable, tableErr := quoteIdentifier(spec.dialect, join.Table)
		if tableErr != nil {
			return "", nil, tableErr
		}
		joinAlias, aliasErr := quoteIdentifier(spec.dialect, join.Alias)
		if aliasErr != nil {
			return "", nil, aliasErr
		}
		if onErr := validateFilterJoinOn(join.On); onErr != nil {
			return "", nil, onErr
		}
		builder.WriteString(" ")
		builder.WriteString(joinType)
		builder.WriteString(" ")
		builder.WriteString(joinTable)
		builder.WriteString(" AS ")
		builder.WriteString(joinAlias)
		builder.WriteString(" ON ")
		builder.WriteString(strings.TrimSpace(join.On))
	}

	arguments := &sqlArgumentBuilder{dialect: spec.dialect}
	if spec.accessor != nil {
		arguments.conditionField = spec.accessor.conditionExpression
	}
	wheres := make([]string, 0)
	if spec.baseConditions != nil {
		wheres = append(wheres, spec.baseConditions(arguments)...)
	}
	if strings.TrimSpace(spec.startTime) != "" && strings.TrimSpace(spec.endTime) != "" {
		if strings.TrimSpace(spec.timeField) == "" {
			return "", nil, badRequestError("指标未配置时间字段")
		}
		timeField, fieldErr := resolveMetricTimeExpression(spec, spec.timeField)
		if fieldErr != nil {
			return "", nil, fieldErr
		}
		wheres = append(wheres, timeField+" >= "+arguments.add(spec.startTime))
		wheres = append(wheres, timeField+" <= "+arguments.add(spec.endTime))
	}
	if spec.conditions != nil {
		conditionSQL, conditionErr := arguments.buildConditionSQL(spec.conditions)
		if conditionErr != nil {
			return "", nil, conditionErr
		}
		if conditionSQL != "" {
			wheres = append(wheres, conditionSQL)
		}
	}
	if len(wheres) > 0 {
		builder.WriteString("\nWHERE ")
		builder.WriteString(strings.Join(wheres, " AND "))
	}
	if len(groupExpressions) > 0 {
		builder.WriteString("\nGROUP BY ")
		builder.WriteString(strings.Join(groupExpressions, ", "))
	}
	if spec.limit > 0 {
		if spec.limitClause != nil {
			if clause := strings.TrimSpace(spec.limitClause(spec.limit)); clause != "" {
				builder.WriteString("\n")
				builder.WriteString(clause)
			}
		} else {
			builder.WriteString("\nLIMIT ")
			builder.WriteString(strconv.Itoa(spec.limit))
		}
	}
	return builder.String(), arguments.args, nil
}

func resolveMetricGroupExpression(spec metricQuerySpec, field string) (string, error) {
	if spec.accessor != nil {
		return spec.accessor.groupExpression(field)
	}
	return quoteMetricField(spec.dialect, field)
}

func resolveMetricTimeExpression(spec metricQuerySpec, field string) (string, error) {
	if spec.accessor != nil {
		return spec.accessor.timeExpression(field)
	}
	return quoteMetricField(spec.dialect, field)
}
