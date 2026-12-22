package bi

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/model/bi"
)

const (
	defaultFieldValuesLimit = 100
	maxFieldValuesLimit     = 200
	fieldValuesValueAlias   = "value_text"
	fieldValuesCountAlias   = "cnt"
)

// normalizeFieldValuesLimit 规范化 limit:0 表示缺省 100,其余必须在 1..200。
func normalizeFieldValuesLimit(limit int) (int, error) {
	if limit == 0 {
		return defaultFieldValuesLimit, nil
	}
	if limit < 1 || limit > maxFieldValuesLimit {
		return 0, badRequestError("limit 必须在 1-200 之间")
	}
	return limit, nil
}

// normalizeFieldValuesField 去掉 main. 前缀并返回裸字段名。
func normalizeFieldValuesField(rawField string) (string, error) {
	field := strings.TrimSpace(rawField)
	if field == "" {
		return "", badRequestError("字段不能为空")
	}
	if len(field) > len("main.") && strings.EqualFold(field[:len("main.")], "main.") {
		field = strings.TrimSpace(field[len("main."):])
	}
	if field == "" {
		return "", badRequestError("字段不能为空")
	}
	return field, nil
}

// ListDataSourceFieldValues 提取数据源某字段的去重值及出现次数,按次数降序返回。
func ListDataSourceFieldValues(ctx context.Context, actor Actor, sourceID, tableName, field string, limit int) (bi.FieldValuesResult, error) {
	normalizedLimit, err := normalizeFieldValuesLimit(limit)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	resolved, err := loadVisibleResolvedDataSource(ctx, actor, strings.TrimSpace(sourceID))
	if err != nil {
		// 字段值提取把「不存在 / 不可见」统一按请求错误返回,避免只读值接口暴露 404 资源语义。
		if gerror.Code(err).Code() == consts.CodeNotFound.Code() {
			return bi.FieldValuesResult{}, badRequestError("数据源不存在或不可访问")
		}
		return bi.FieldValuesResult{}, err
	}
	if isInternalSourceType(resolved.SourceType) {
		return listInternalFieldValues(ctx, resolved, tableName, field, normalizedLimit)
	}
	return listExternalFieldValues(ctx, resolved, tableName, field, normalizedLimit)
}

// listExternalFieldValues 在 mysql/postgresql(含引用型)数据源上聚合提取字段文本值。
func listExternalFieldValues(ctx context.Context, resolved resolvedSource, tableName, field string, limit int) (bi.FieldValuesResult, error) {
	dialect := normalizeSourceType(resolved.SourceType)
	if dialect != SourceTypeMySQL && dialect != SourceTypePostgreSQL {
		return bi.FieldValuesResult{}, badRequestError("暂不支持的数据源类型: " + resolved.SourceType)
	}
	table := strings.TrimSpace(tableName)
	if table == "" {
		return bi.FieldValuesResult{}, badRequestError("表名不能为空")
	}
	if err := validateIdentifier(table, "表名"); err != nil {
		return bi.FieldValuesResult{}, err
	}
	fieldName, err := normalizeFieldValuesField(field)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	if err = validateIdentifier(fieldName, "字段"); err != nil {
		return bi.FieldValuesResult{}, err
	}
	quotedTable, err := quoteIdentifier(dialect, table)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	quotedColumn, err := quoteIdentifier(dialect, fieldName)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	castType := "CHAR"
	if dialect == SourceTypePostgreSQL {
		castType = "TEXT"
	}
	textExpression := "CAST(" + quotedColumn + " AS " + castType + ")"
	sqlText := fmt.Sprintf(
		"SELECT %s AS %s, COUNT(*) AS %s\nFROM %s\nWHERE %s IS NOT NULL AND %s <> ''\nGROUP BY %s\nORDER BY COUNT(*) DESC\nLIMIT %d",
		textExpression, fieldValuesValueAlias, fieldValuesCountAlias,
		quotedTable, textExpression, textExpression, textExpression, limit+1,
	)
	executor, err := openSourceExecutor(dialect, resolved.Connection)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	defer func() { _ = executor.Close() }()
	columns, rows, err := executor.queryRows(ctx, sqlText, nil)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	return fieldValuesFromQueryRows(columns, rows, limit), nil
}

// listInternalFieldValues 在应用主库上按内置数据集虚拟表聚合提取字段文本值。
func listInternalFieldValues(ctx context.Context, resolved resolvedSource, tableName, field string, limit int) (bi.FieldValuesResult, error) {
	schema, err := newInternalDatasetSchema(resolved)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	dialect, dialectName, err := internalDatasetDialect()
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	schema.dialect = dialect
	requestedTable := strings.TrimSpace(tableName)
	if requestedTable != "" && requestedTable != schema.tableName {
		return bi.FieldValuesResult{}, badRequestError("内置数据集主表名应为 " + schema.tableName + ": " + tableName)
	}
	fieldName, err := normalizeFieldValuesField(field)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	fieldSpec, err := schema.lookupField(fieldName)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	textExpression, err := schema.textExpression(fieldSpec)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	builder := &sqlArgumentBuilder{dialect: dialectName}
	conditions := schema.baseConditions(builder)
	conditions = append(conditions, textExpression+" IS NOT NULL", textExpression+" <> ''")
	sqlText := fmt.Sprintf(
		"SELECT %s AS %s, COUNT(*) AS %s\nFROM %s AS main\nWHERE %s\nGROUP BY %s\nORDER BY COUNT(*) DESC\nLIMIT %d",
		textExpression, fieldValuesValueAlias, fieldValuesCountAlias,
		dialect.QuoteIdentifier(schema.tableName), strings.Join(conditions, " AND "),
		textExpression, limit+1,
	)
	executor := &internalDatasetExecutor{engine: dialectName, dialect: dialect}
	columns, rows, err := executor.queryRows(ctx, sqlText, builder.args)
	if err != nil {
		return bi.FieldValuesResult{}, err
	}
	return fieldValuesFromQueryRows(columns, rows, limit), nil
}

// internalDatasetDialect 按应用主库配置解析内置数据集方言与引擎名。
func internalDatasetDialect() (datasetDialect, string, error) {
	engine := ""
	if config := g.DB().GetConfig(); config != nil {
		engine = config.Type
	}
	dialect, err := datasetDialectFor(engine)
	if err != nil {
		return nil, "", err
	}
	dialectName := SourceTypeMySQL
	if _, isPostgres := dialect.(postgresDatasetDialect); isPostgres {
		dialectName = SourceTypePostgreSQL
	}
	return dialect, dialectName, nil
}

// fieldValuesFromQueryRows 把查询行转成结果并按 limit 截断,空结果返回空数组。
func fieldValuesFromQueryRows(columns []string, rows [][]any, limit int) bi.FieldValuesResult {
	result := bi.FieldValuesResult{Values: make([]bi.FieldValueItem, 0, min(len(rows), limit))}
	valueIndex, countIndex := 0, 1
	for index, column := range columns {
		switch strings.ToLower(strings.TrimSpace(column)) {
		case fieldValuesValueAlias:
			valueIndex = index
		case fieldValuesCountAlias:
			countIndex = index
		}
	}
	for _, row := range rows {
		if valueIndex >= len(row) || countIndex >= len(row) {
			continue
		}
		value := cellText(row[valueIndex])
		if value == "" {
			continue
		}
		result.Values = append(result.Values, bi.FieldValueItem{
			Value: value,
			Count: int(toFloat64(row[countIndex])),
		})
	}
	if len(result.Values) > limit {
		result.Truncated = true
		result.Values = result.Values[:limit]
	}
	return result
}
