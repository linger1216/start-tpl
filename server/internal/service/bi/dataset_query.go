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

// internalSystemColumn 描述内置数据集虚拟表里的真实系统列。
type internalSystemColumn struct {
	name     string
	typeName string
}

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
	system     map[string]internalSystemColumn
}

func newInternalDatasetSchema(resolved resolvedSource) (*internalDatasetSchema, error) {
	sourceType := normalizeSourceType(resolved.SourceType)
	schema := &internalDatasetSchema{
		sourceType: sourceType,
		refID:      strings.TrimSpace(resolved.RefID),
		fields:     map[string]resolvedField{},
		system:     map[string]internalSystemColumn{},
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
		schema.system["source_time"] = internalSystemColumn{name: "source_time", typeName: "date"}
		schema.system["source_key"] = internalSystemColumn{name: "source_key", typeName: "text"}
		schema.system["created_at"] = internalSystemColumn{name: "created_at", typeName: "date"}
		schema.system["updated_at"] = internalSystemColumn{name: "updated_at", typeName: "date"}
		schema.system["id"] = internalSystemColumn{name: "id", typeName: "text"}
	case SourceTypeInternalSubject:
		schema.tableName = strings.TrimSpace(resolved.TableName)
		if schema.tableName == "" {
			schema.tableName = virtualSubjectTable
		}
		if schema.tableName != virtualSubjectTable {
			return nil, badRequestError("内置主体数据集主表应为 " + virtualSubjectTable + ": " + resolved.TableName)
		}
		schema.refColumn = "subject_type"
		schema.system["updated_at"] = internalSystemColumn{name: "updated_at", typeName: "date"}
		schema.system["created_at"] = internalSystemColumn{name: "created_at", typeName: "date"}
		schema.system["id"] = internalSystemColumn{name: "id", typeName: "text"}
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
	if column, found := s.system[strings.ToLower(field)]; found {
		return internalDatasetField{system: true, column: column.name, typeName: column.typeName}, nil
	}
	if businessField, found := s.fields[field]; found {
		typeName := normalizeInternalFieldType(businessField.Type)
		if s.sourceType == SourceTypeInternalRaw {
			typeName = normalizeInternalFieldType(businessField.Type)
		}
		return internalDatasetField{
			jsonKey:  businessField.Key,
			typeName: typeName,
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

// internalDatasetFieldAccessor 为 built-in 数据源提供字段表达式解析。
type internalDatasetFieldAccessor struct {
	schema *internalDatasetSchema
}

func (a internalDatasetFieldAccessor) aggregationExpression(aggregation bi.Aggregation) (string, error) {
	kind := strings.ToUpper(strings.TrimSpace(aggregation.Type))
	switch kind {
	case bi.AggregationCount:
		if strings.TrimSpace(aggregation.Field) == "" {
			return "COUNT(*)", nil
		}
		field, err := a.schema.lookupField(aggregation.Field)
		if err != nil {
			return "", err
		}
		expression, err := a.schema.textExpression(field)
		if err != nil {
			return "", err
		}
		return "COUNT(" + expression + ")", nil
	case bi.AggregationSum, bi.AggregationAvg, bi.AggregationMax, bi.AggregationMin:
		if strings.TrimSpace(aggregation.Field) == "" {
			return "", badRequestError(kind + " 聚合必须配置字段")
		}
		field, err := a.schema.lookupField(aggregation.Field)
		if err != nil {
			return "", err
		}
		if field.system {
			return kind + "(" + a.schema.columnExpression(field.column) + ")", nil
		}
		textExpression, err := a.schema.textExpression(field)
		if err != nil {
			return "", err
		}
		return kind + "(" + a.schema.dialect.NumericExpression(textExpression) + ")", nil
	default:
		return "", badRequestError("不支持的聚合类型: " + aggregation.Type)
	}
}

func (a internalDatasetFieldAccessor) groupExpression(fieldName string) (string, error) {
	field, err := a.schema.lookupField(fieldName)
	if err != nil {
		return "", err
	}
	return a.schema.textExpression(field)
}

func (a internalDatasetFieldAccessor) timeExpression(fieldName string) (string, error) {
	field, err := a.schema.lookupField(fieldName)
	if err != nil {
		return "", err
	}
	if field.system {
		return a.schema.columnExpression(field.column), nil
	}
	textExpression, err := a.schema.textExpression(field)
	if err != nil {
		return "", err
	}
	return a.schema.dialect.DateTimeExpression(textExpression), nil
}

func (a internalDatasetFieldAccessor) conditionExpression(fieldName, operator string) (string, error) {
	field, err := a.schema.lookupField(fieldName)
	if err != nil {
		return "", err
	}
	return a.schema.typedJSONExpression(field, operator)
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
	if len(config.Aggregation) == 0 {
		return badRequestError("至少需要一个聚合配置")
	}
	for index, aggregation := range config.Aggregation {
		kind := strings.ToUpper(strings.TrimSpace(aggregation.Type))
		switch kind {
		case bi.AggregationCount:
			if strings.TrimSpace(aggregation.Field) != "" {
				if _, err := schema.lookupField(aggregation.Field); err != nil {
					return err
				}
			}
		case bi.AggregationSum, bi.AggregationAvg, bi.AggregationMax, bi.AggregationMin:
			if strings.TrimSpace(aggregation.Field) == "" {
				return badRequestError("第 " + strconv.Itoa(index+1) + " 个聚合必须配置字段")
			}
			if _, err := schema.lookupField(aggregation.Field); err != nil {
				return err
			}
		default:
			return badRequestError("不支持的聚合类型: " + aggregation.Type)
		}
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

// internalDatasetExecutor 在应用主库执行内置数据集查询。
type internalDatasetExecutor struct {
	engine  string
	dialect datasetDialect
}

func (e *internalDatasetExecutor) queryRows(ctx context.Context, sqlText string, args []any) ([]string, [][]any, error) {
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
	engine := ""
	if config := g.DB().GetConfig(); config != nil {
		engine = config.Type
	}
	dialect, err := datasetDialectFor(engine)
	if err != nil {
		return nil, err
	}
	dialectName := SourceTypeMySQL
	if _, isPostgres := dialect.(postgresDatasetDialect); isPostgres {
		dialectName = SourceTypePostgreSQL
	}
	schema, err := newInternalDatasetSchema(resolved)
	if err != nil {
		return nil, err
	}
	schema.dialect = dialect
	executor := &internalDatasetExecutor{engine: dialectName, dialect: dialect}
	return &metricQueryPlan{
		dialect:   dialectName,
		tableName: schema.tableName,
		queryRows: executor.queryRows,
		accessor:  internalDatasetFieldAccessor{schema: schema},
		baseConditions: func(builder *sqlArgumentBuilder) []string {
			return schema.baseConditions(builder)
		},
		limitClause: dialect.LimitClause,
		validate: func(config bi.MetricConfig) error {
			return validateInternalMetricConfig(config, schema)
		},
	}, nil
}
