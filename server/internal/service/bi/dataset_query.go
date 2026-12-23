package bi

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
)

// internalDatasetField 是一次字段白名单解析的结果。
type internalDatasetField struct {
	system   bool
	column   string
	jsonKey  string
	typeName string
}

// internalDatasetSchema 把 resolvedSource 解析为可安全生成 SQL 的内置数据集结构。
// 业务字段只能来自 resolvedSource.Fields,系统列优先于同名业务字段。
type internalDatasetSchema struct {
	sourceType string
	tableName  string
	refColumn  string
	refID      string
	dialect    datasetDialect
	fields     map[string]resolvedField
	system     map[string]string // 系统列名(小写) -> 类型名
}

func newInternalDatasetSchema(resolved resolvedSource) (*internalDatasetSchema, error) {
	sourceType := normalizeSourceType(resolved.SourceType)
	schema := &internalDatasetSchema{
		sourceType: sourceType,
		refID:      strings.TrimSpace(resolved.RefID),
		fields:     map[string]resolvedField{},
		system:     map[string]string{},
	}
	switch sourceType {
	case SourceTypeInternalRaw:
		schema.tableName = strings.TrimSpace(resolved.TableName)
		if schema.tableName == "" {
			schema.tableName = virtualRawTableName
		}
		if schema.tableName != virtualRawTableName {
			return nil, badRequestError("内置原始数据集主表应为 " + virtualRawTableName + ": " + resolved.TableName)
		}
		schema.refColumn = "source_id"
		schema.system["source_time"] = "date"
		schema.system["source_key"] = "text"
		schema.system["created_at"] = "date"
		schema.system["updated_at"] = "date"
		schema.system["id"] = "text"
	case SourceTypeInternalSubject:
		schema.tableName = strings.TrimSpace(resolved.TableName)
		if schema.tableName == "" {
			schema.tableName = virtualSubjectTable
		}
		if schema.tableName != virtualSubjectTable {
			return nil, badRequestError("内置主体数据集主表应为 " + virtualSubjectTable + ": " + resolved.TableName)
		}
		schema.refColumn = "subject_type"
		schema.system["updated_at"] = "date"
		schema.system["created_at"] = "date"
		schema.system["id"] = "text"
	default:
		return nil, badRequestError("不是内置数据集数据源: " + resolved.SourceType)
	}
	if schema.refID == "" {
		return nil, badRequestError("内置数据集缺少引用来源")
	}
	for _, field := range resolved.Fields {
		key := strings.TrimSpace(field.Key)
		if key == "" {
			continue
		}
		schema.fields[key] = field
	}
	return schema, nil
}

func normalizeInternalFieldType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "number", "numeric", "decimal", "integer", "int", "bigint", "smallint", "float", "double", "currency", "amount", "money":
		return "number"
	case "date", "datetime", "timestamp", "time":
		return "date"
	default:
		return "text"
	}
}

// lookupField 只接受系统列白名单或 resolvedSource.Fields 里的业务字段。
func (s *internalDatasetSchema) lookupField(rawField string) (internalDatasetField, error) {
	field := strings.TrimSpace(rawField)
	if field == "" {
		return internalDatasetField{}, badRequestError("字段不能为空")
	}
	if strings.Contains(field, ".") {
		return internalDatasetField{}, badRequestError("内置数据集字段不能包含别名或路径: " + rawField)
	}
	lowerField := strings.ToLower(field)
	if typeName, found := s.system[lowerField]; found {
		return internalDatasetField{system: true, column: lowerField, typeName: typeName}, nil
	}
	if businessField, found := s.fields[field]; found {
		return internalDatasetField{
			jsonKey:  businessField.Key,
			typeName: normalizeInternalFieldType(businessField.Type),
		}, nil
	}
	return internalDatasetField{}, badRequestError("字段不存在或不允许查询: " + rawField)
}

func (s *internalDatasetSchema) validateQueryField(field string) error {
	_, err := s.lookupField(field)
	return err
}

func (s *internalDatasetSchema) columnExpression(column string) string {
	return "main." + s.dialect.QuoteIdentifier(column)
}

func (s *internalDatasetSchema) textExpression(field internalDatasetField) (string, error) {
	if field.system {
		return s.columnExpression(field.column), nil
	}
	if s.sourceType == SourceTypeInternalRaw {
		return s.dialect.RawTextExpression(field.jsonKey)
	}
	return s.dialect.SubjectTextExpression(field.jsonKey)
}

func (s *internalDatasetSchema) typedJSONExpression(field internalDatasetField, operator string) (string, error) {
	textExpression, err := s.textExpression(field)
	if err != nil {
		return "", err
	}
	if field.system {
		return textExpression, nil
	}
	if normalizeOperator(operator) == "LIKE" {
		return textExpression, nil
	}
	switch field.typeName {
	case "number":
		return s.dialect.NumericExpression(textExpression), nil
	case "date":
		return s.dialect.DateTimeExpression(textExpression), nil
	default:
		return textExpression, nil
	}
}

// baseConditions 注入来源与软删/启用状态的固定过滤,参数化传入。
func (s *internalDatasetSchema) baseConditions(builder *sqlArgumentBuilder) []string {
	return []string{
		s.columnExpression(s.refColumn) + " = " + builder.add(s.refID),
		s.columnExpression("deleted_at") + " IS NULL",
		s.columnExpression("status") + " = " + builder.add(1),
	}
}

// built-in 数据源由 internalDatasetSchema 自身实现 metricFieldAccessor 的字段表达式解析。
func (s *internalDatasetSchema) aggregationExpression(aggregation bi.Aggregation) (string, error) {
	return buildAggregationSQL(aggregation, func(fieldName string, numeric bool) (string, error) {
		field, err := s.lookupField(fieldName)
		if err != nil {
			return "", err
		}
		if field.system {
			return s.columnExpression(field.column), nil
		}
		expression, err := s.textExpression(field)
		if err != nil {
			return "", err
		}
		if !numeric {
			return expression, nil
		}
		return s.dialect.NumericExpression(expression), nil
	})
}

func (s *internalDatasetSchema) groupExpression(fieldName string) (string, error) {
	field, err := s.lookupField(fieldName)
	if err != nil {
		return "", err
	}
	return s.textExpression(field)
}

func (s *internalDatasetSchema) timeExpression(fieldName string) (string, error) {
	field, err := s.lookupField(fieldName)
	if err != nil {
		return "", err
	}
	if field.system {
		return s.columnExpression(field.column), nil
	}
	textExpression, err := s.textExpression(field)
	if err != nil {
		return "", err
	}
	return s.dialect.DateTimeExpression(textExpression), nil
}

func (s *internalDatasetSchema) conditionExpression(fieldName, operator string) (string, error) {
	field, err := s.lookupField(fieldName)
	if err != nil {
		return "", err
	}
	return s.typedJSONExpression(field, operator)
}

// validateInternalMetricConfig 按内置数据集白名单校验指标配置。
func validateInternalMetricConfig(config bi.MetricConfig, schema *internalDatasetSchema) error {
	if strings.TrimSpace(config.DataSourceID) == "" {
		return badRequestError("指标必须选择数据源")
	}
	mainTable := strings.TrimSpace(config.MainTableName)
	if mainTable != "" && mainTable != schema.tableName {
		return badRequestError("内置数据集主表名应为 " + schema.tableName + ": " + config.MainTableName)
	}
	if strings.TrimSpace(config.SearchTimeField) == "" {
		return badRequestError("指标必须配置时间字段")
	}
	if _, err := schema.lookupField(config.SearchTimeField); err != nil {
		return err
	}
	for index, group := range config.Groups {
		if strings.TrimSpace(group.Field) == "" {
			return badRequestError("第 " + strconv.Itoa(index+1) + " 个分组字段不能为空")
		}
		if _, err := schema.lookupField(group.Field); err != nil {
			return err
		}
		if len(strings.TrimSpace(group.GroupMappingID)) > 36 {
			return badRequestError("分组映射 ID 长度不能超过 36")
		}
	}
	if len(config.Aggregation) != 1 {
		return badRequestError("指标只支持一个主聚合")
	}
	if err := validateMetricAggregation(config.Aggregation[0], func(field, _ string) error {
		_, lookupErr := schema.lookupField(field)
		return lookupErr
	}); err != nil {
		return err
	}
	if len(config.Filter.Joins) > 0 {
		return badRequestError("内置数据集不支持跨表关联")
	}
	if err := validateConditionNodeWithFieldCheck(config.Filter.Conditions, schema.validateQueryField); err != nil {
		return err
	}
	if err := validateMetricTotalConfigs(config.Total); err != nil {
		return err
	}
	return validateMetricDefaultTimeRange(config.DefaultTimeRange)
}

func validateMetricTotalConfigs(totals []bi.TotalConfig) error {
	for _, total := range totals {
		variant := strings.ToLower(strings.TrimSpace(total.Variant))
		if !supportedVariants[variant] {
			return badRequestError("不支持的合计变体: " + total.Variant)
		}
		strategy := strings.ToUpper(strings.TrimSpace(total.Strategy))
		if !supportedTotalStrategies[strategy] {
			return badRequestError("不支持的合计策略: " + total.Strategy)
		}
	}
	return nil
}

func validateMetricDefaultTimeRange(timeRange *bi.TimeRange) error {
	if timeRange == nil {
		return nil
	}
	if strings.TrimSpace(timeRange.StartTime) == "" || strings.TrimSpace(timeRange.EndTime) == "" {
		return badRequestError("默认时间范围不能为空")
	}
	startDate, err := parseMetricDate(timeRange.StartTime)
	if err != nil {
		return err
	}
	endDate, err := parseMetricDate(timeRange.EndTime)
	if err != nil {
		return err
	}
	if startDate.After(endDate) {
		return badRequestError("默认时间范围的开始时间不能晚于结束时间")
	}
	return nil
}

// validateMetricConfigWithResolvedSource 按解析后的数据源类型分派指标校验规则。
func validateMetricConfigWithResolvedSource(config bi.MetricConfig, resolved resolvedSource) error {
	if strings.TrimSpace(config.DataSourceID) == "" {
		return badRequestError("指标必须选择数据源")
	}
	if isInternalSourceType(resolved.SourceType) {
		schema, err := newInternalDatasetSchema(resolved)
		if err != nil {
			return err
		}
		return validateInternalMetricConfig(config, schema)
	}
	return validateMetricConfig(config)
}

// validateMetricConfigForDataSource 读取数据源后校验指标配置(用于创建/更新指标)。
func validateMetricConfigForDataSource(ctx context.Context, config bi.MetricConfig) error {
	if strings.TrimSpace(config.DataSourceID) == "" {
		return badRequestError("指标必须选择数据源")
	}
	resolved, err := loadResolvedDataSource(ctx, config.DataSourceID)
	if err != nil {
		return err
	}
	return validateMetricConfigWithResolvedSource(config, resolved)
}

// queryInternalDatasetRows 在应用主库执行内置数据集查询。
func queryInternalDatasetRows(ctx context.Context, sqlText string, args []any) ([]string, [][]any, error) {
	if err := assertSelectOnly(sqlText); err != nil {
		return nil, nil, err
	}
	queryCtx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	records, err := g.DB().GetAll(queryCtx, sqlText, args...)
	if err != nil {
		return nil, nil, badRequestError("查询执行失败: " + err.Error())
	}
	if len(records) > maxResultRows {
		return nil, nil, badRequestError(fmt.Sprintf("查询结果超过 %d 行上限", maxResultRows))
	}
	columns, rows := metricRowsFromRecords(records)
	return columns, rows, nil
}

func parseMetricGroupAlias(name string) (int, bool) {
	if !strings.HasPrefix(name, "g") || len(name) < 2 {
		return 0, false
	}
	index, err := strconv.Atoi(name[1:])
	if err != nil || index < 0 {
		return 0, false
	}
	return index, true
}

func metricColumnSortsBefore(left, right string) bool {
	leftIndex, leftGroup := parseMetricGroupAlias(left)
	rightIndex, rightGroup := parseMetricGroupAlias(right)
	switch {
	case leftGroup && rightGroup:
		return leftIndex < rightIndex
	case leftGroup:
		return true
	case rightGroup:
		return false
	case left == "val" && right != "val":
		return true
	case right == "val" && left != "val":
		return false
	default:
		return left < right
	}
}

// metricRowsFromRecords 按别名 g0..gN、val 顺序把 GoFrame 记录转成行数据。
func metricRowsFromRecords(records gdb.Result) ([]string, [][]any) {
	if len(records) == 0 {
		return nil, [][]any{}
	}
	seenColumns := map[string]bool{}
	columns := make([]string, 0)
	for _, record := range records {
		for column := range record {
			if seenColumns[column] {
				continue
			}
			seenColumns[column] = true
			columns = append(columns, column)
		}
	}
	sort.Slice(columns, func(left, right int) bool {
		return metricColumnSortsBefore(columns[left], columns[right])
	})
	rows := make([][]any, 0, len(records))
	for _, record := range records {
		row := make([]any, len(columns))
		for index, column := range columns {
			value, found := record[column]
			if !found || value == nil || value.IsNil() {
				row[index] = nil
				continue
			}
			row[index] = value.Val()
		}
		rows = append(rows, row)
	}
	return columns, rows
}

// buildInternalMetricQueryPlan 构造内置数据集的查询计划并解析应用主库方言。
func buildInternalMetricQueryPlan(resolved resolvedSource) (*metricQueryPlan, error) {
	dialect, err := internalDatasetDialect()
	if err != nil {
		return nil, err
	}
	schema, err := newInternalDatasetSchema(resolved)
	if err != nil {
		return nil, err
	}
	schema.dialect = dialect
	return &metricQueryPlan{
		dialect:        dialect.EngineName(),
		tableName:      schema.tableName,
		queryRows:      queryInternalDatasetRows,
		accessor:       schema,
		baseConditions: schema.baseConditions,
		limitClause:    dialect.LimitClause,
	}, nil
}
