package bi

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"

	"stacktpl/server/internal/model/bi"
)

func sampleInternalRawResolved() resolvedSource {
	return resolvedSource{
		ID:         "bi-source-raw",
		SourceType: SourceTypeInternalRaw,
		RefID:      "raw-source-1",
		TableName:  virtualRawTableName,
		Fields: []resolvedField{
			{Key: "小区", Label: "小区", Type: "text"},
			{Key: "销售额", Label: "销售额", Type: "text"},
			{Key: "人数", Label: "人数", Type: "text"},
			{Key: "id", Label: "冲突ID", Type: "text"},
			{Key: "source_time", Label: "冲突时间", Type: "text"},
		},
	}
}

func sampleInternalSubjectResolved() resolvedSource {
	return resolvedSource{
		ID:         "bi-source-subject",
		SourceType: SourceTypeInternalSubject,
		RefID:      "people",
		TableName:  virtualSubjectTable,
		Fields: []resolvedField{
			{Key: "小区", Label: "小区", Type: "text"},
			{Key: "面积", Label: "面积", Type: "number"},
			{Key: "出生日期", Label: "出生日期", Type: "date"},
		},
	}
}

func mustInternalSchema(t *testing.T, resolved resolvedSource, dialect datasetDialect) *internalDatasetSchema {
	t.Helper()
	schema, err := newInternalDatasetSchema(resolved)
	if err != nil {
		t.Fatalf("构造内置数据集 schema 失败: %v", err)
	}
	schema.dialect = dialect
	return schema
}

func TestInternalDatasetFieldWhitelist(t *testing.T) {
	dialect, _ := datasetDialectFor("mysql")
	schema := mustInternalSchema(t, sampleInternalRawResolved(), dialect)

	field, err := schema.lookupField("小区")
	if err != nil || field.system || field.jsonKey != "小区" || field.typeName != "text" {
		t.Fatalf("业务字段解析不符: %+v %v", field, err)
	}
	idField, err := schema.lookupField("id")
	if err != nil || !idField.system || idField.column != "id" {
		t.Fatalf("系统列与业务字段重名时应系统列优先: %+v %v", idField, err)
	}
	sourceTimeField, err := schema.lookupField("source_time")
	if err != nil || !sourceTimeField.system || sourceTimeField.column != "source_time" {
		t.Fatalf("系统列 source_time 应优先: %+v %v", sourceTimeField, err)
	}
	if groupExpr, err := (schema).groupExpression("id"); err != nil || groupExpr != "main.`id`" {
		t.Fatalf("系统列分组表达式应直接使用列: %q %v", groupExpr, err)
	}
	for _, invalid := range []string{
		"", "main.小区", "alias.field", "attrs_json", "deleted_at", "status",
		"小区; DROP TABLE data_raw", "unknown_field", "x\" OR 1=1 --",
	} {
		if _, err = schema.lookupField(invalid); err == nil {
			t.Fatalf("不在白名单的字段 %q 应被拒绝", invalid)
		}
	}
	if _, err = schema.lookupField("main.小区"); err == nil || !strings.Contains(err.Error(), "别名或路径") {
		t.Fatalf("带点字段应返回清晰错误: %v", err)
	}
}

func TestInternalAggregationExpressionsCastJSONToNumeric(t *testing.T) {
	mysqlDialect, _ := datasetDialectFor("mysql")
	rawAccessor := mustInternalSchema(t, sampleInternalRawResolved(), mysqlDialect)
	expression, err := rawAccessor.aggregationExpression(bi.Aggregation{Type: "SUM", Field: "销售额"})
	if err != nil {
		t.Fatal(err)
	}
	expected := `SUM(CAST(JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."销售额"')) AS DECIMAL(24,6)))`
	if expression != expected {
		t.Fatalf("raw SUM 表达式不符:\n%s\n---期望---\n%s", expression, expected)
	}
	countStar, err := rawAccessor.aggregationExpression(bi.Aggregation{Type: "COUNT"})
	if err != nil || countStar != "COUNT(*)" {
		t.Fatalf("COUNT(*) 表达式不符: %q %v", countStar, err)
	}
	countField, err := rawAccessor.aggregationExpression(bi.Aggregation{Type: "COUNT", Field: "销售额"})
	if err != nil {
		t.Fatal(err)
	}
	if countField != `COUNT(JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."销售额"')))` {
		t.Fatalf("COUNT(field) 应用文本表达式: %s", countField)
	}
	if _, err = rawAccessor.aggregationExpression(bi.Aggregation{Type: "SUM"}); err == nil {
		t.Fatal("SUM 缺字段应报错")
	}

	pgDialect, _ := datasetDialectFor("postgresql")
	subjectAccessor := mustInternalSchema(t, sampleInternalSubjectResolved(), pgDialect)
	pgAvg, err := subjectAccessor.aggregationExpression(bi.Aggregation{Type: "AVG", Field: "面积"})
	if err != nil {
		t.Fatal(err)
	}
	if pgAvg != "AVG((main.attrs_json -> '面积' ->> 'value')::numeric)" {
		t.Fatalf("PG subject AVG 表达式不符: %s", pgAvg)
	}
}

func TestBuildInternalRawMetricSQLMySQL(t *testing.T) {
	dialect, _ := datasetDialectFor("mysql")
	schema := mustInternalSchema(t, sampleInternalRawResolved(), dialect)
	accessor := schema
	aggregation, err := accessor.aggregationExpression(bi.Aggregation{Type: "SUM", Field: "销售额"})
	if err != nil {
		t.Fatal(err)
	}
	conditions := &bi.ConditionNode{Logic: "AND", Items: []bi.ConditionNode{
		{Logic: "OR", Items: []bi.ConditionNode{
			{Field: "小区", Operator: "IN", Value: []any{"华东", "华南"}},
			{Field: "销售额", Operator: ">=", Value: 100},
		}},
		{Field: "销售额", Operator: "BETWEEN", Value: []any{10, 20}},
		{Field: "小区", Operator: "LIKE", Value: "%华%"},
		{Field: "人数", Operator: "IS NOT NULL"},
	}}
	sqlText, args, err := buildMetricSQL(metricQuerySpec{
		dialect:        SourceTypeMySQL,
		tableName:      schema.tableName,
		groupFields:    []string{"小区"},
		aggregation:    aggregation,
		accessor:       accessor,
		conditions:     conditions,
		timeField:      "source_time",
		startTime:      "2026-01-01 00:00:00",
		endTime:        "2026-01-31 23:59:59",
		limit:          maxResultRows,
		baseConditions: schema.baseConditions,
		limitClause:    dialect.LimitClause,
	})
	if err != nil {
		t.Fatalf("生成内置 raw SQL 失败: %v", err)
	}
	expectedFragments := []string{
		`SELECT JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."小区"')) AS g0, SUM(CAST(JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."销售额"')) AS DECIMAL(24,6))) AS val`,
		"FROM `data_raw` AS main",
		"WHERE main.`source_id` = ? AND main.`deleted_at` IS NULL AND main.`status` = ?",
		"main.`source_time` >= ? AND main.`source_time` <= ?",
		`(JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."小区"')) IN (?, ?) OR JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."销售额"')) >= ?)`,
		`JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."销售额"')) BETWEEN ? AND ?`,
		`JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."小区"')) LIKE ?`,
		`JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."人数"')) IS NOT NULL`,
		`GROUP BY JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."小区"'))`,
		"LIMIT 5000",
	}
	for _, fragment := range expectedFragments {
		if !strings.Contains(sqlText, fragment) {
			t.Fatalf("内置 raw SQL 缺少片段: %s\n完整 SQL:\n%s", fragment, sqlText)
		}
	}
	expectedArgs := []any{"raw-source-1", 1, "2026-01-01 00:00:00", "2026-01-31 23:59:59", "华东", "华南", 100, 10, 20, "%华%"}
	if !reflect.DeepEqual(args, expectedArgs) {
		t.Fatalf("内置 raw SQL 参数不符:\n得到 %#v\n期望 %#v", args, expectedArgs)
	}
	if err = assertSelectOnly(sqlText); err != nil {
		t.Fatalf("内置 raw SQL 应通过只读校验: %v", err)
	}
}

func TestBuildInternalSubjectMetricSQLMySQLAndPostgres(t *testing.T) {
	conditions := &bi.ConditionNode{Logic: "AND", Items: []bi.ConditionNode{
		{Field: "出生日期", Operator: "BETWEEN", Value: []any{"1990-01-01", "2000-01-01"}},
		{Field: "小区", Operator: "LIKE", Value: "%甲%"},
		{Field: "面积", Operator: ">", Value: 10},
	}}
	for _, testCase := range []struct {
		engine       string
		expectedPart []string
	}{
		{
			engine: SourceTypeMySQL,
			expectedPart: []string{
				`JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."小区".value'))`,
				`FROM ` + "`data_subject`" + ` AS main`,
				"main.`subject_type` = ? AND main.`deleted_at` IS NULL AND main.`status` = ?",
				`CAST(JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."出生日期".value')) AS DATETIME) >= ?`,
				`CAST(JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."出生日期".value')) AS DATETIME) BETWEEN ? AND ?`,
				`CAST(JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."面积".value')) AS DECIMAL(24,6)) > ?`,
			},
		},
		{
			engine: SourceTypePostgreSQL,
			expectedPart: []string{
				`main.attrs_json -> '小区' ->> 'value'`,
				`FROM "data_subject" AS main`,
				`main."subject_type" = $1 AND main."deleted_at" IS NULL AND main."status" = $2`,
				`(main.attrs_json -> '出生日期' ->> 'value')::timestamp >= $3`,
				`(main.attrs_json -> '面积' ->> 'value')::numeric > $8`,
			},
		},
	} {
		dialect, _ := datasetDialectFor(testCase.engine)
		schema := mustInternalSchema(t, sampleInternalSubjectResolved(), dialect)
		accessor := schema
		aggregation, err := accessor.aggregationExpression(bi.Aggregation{Type: "AVG", Field: "面积"})
		if err != nil {
			t.Fatal(err)
		}
		sqlText, args, err := buildMetricSQL(metricQuerySpec{
			dialect:        testCase.engine,
			tableName:      schema.tableName,
			groupFields:    []string{"小区"},
			aggregation:    aggregation,
			accessor:       accessor,
			conditions:     conditions,
			timeField:      "出生日期",
			startTime:      "2026-01-01 00:00:00",
			endTime:        "2026-01-31 23:59:59",
			limit:          maxResultRows,
			baseConditions: schema.baseConditions,
			limitClause:    dialect.LimitClause,
		})
		if err != nil {
			t.Fatalf("%s 生成内置 subject SQL 失败: %v", testCase.engine, err)
		}
		for _, fragment := range testCase.expectedPart {
			if !strings.Contains(sqlText, fragment) {
				t.Fatalf("%s 内置 subject SQL 缺少片段: %s\n完整 SQL:\n%s", testCase.engine, fragment, sqlText)
			}
		}
		if len(args) < 7 || args[0] != "people" || args[1] != 1 {
			t.Fatalf("%s 参数前缀不符: %#v", testCase.engine, args)
		}
		if err = assertSelectOnly(sqlText); err != nil {
			t.Fatalf("%s 内置 subject SQL 只读校验失败: %v", testCase.engine, err)
		}
	}
}

func TestValidateInternalMetricConfig(t *testing.T) {
	dialect, _ := datasetDialectFor("mysql")
	schema := mustInternalSchema(t, sampleInternalRawResolved(), dialect)
	valid := bi.MetricConfig{
		DataSourceID:    "bi-source-raw",
		MainTableName:   "data_raw",
		SearchTimeField: "source_time",
		Groups:          []bi.MetricGroup{{Field: "小区"}},
		Aggregation:     []bi.Aggregation{{Type: "SUM", Field: "销售额"}},
		Filter: bi.MetricFilter{Conditions: &bi.ConditionNode{Logic: "AND", Items: []bi.ConditionNode{
			{Field: "小区", Operator: "LIKE", Value: "%华%"},
			{Field: "销售额", Operator: ">=", Value: 10},
		}}},
		DefaultTimeRange: &bi.TimeRange{StartTime: "2026-01-01", EndTime: "2026-01-31"},
		Total:            []bi.TotalConfig{{Variant: "current", Strategy: "SUM"}},
	}
	if err := validateInternalMetricConfig(valid, schema); err != nil {
		t.Fatalf("内置数据集合法配置(含中文/非 ASCII 字段)不应报错: %v", err)
	}
	emptyMain := valid
	emptyMain.MainTableName = ""
	if err := validateInternalMetricConfig(emptyMain, schema); err != nil {
		t.Fatalf("未填写主表名应允许: %v", err)
	}

	invalidCases := []struct {
		name   string
		mutate func(config *bi.MetricConfig)
	}{
		{"未知分组字段", func(config *bi.MetricConfig) { config.Groups = []bi.MetricGroup{{Field: "不存在"}} }},
		{"带别名分组字段", func(config *bi.MetricConfig) { config.Groups = []bi.MetricGroup{{Field: "main.小区"}} }},
		{"注入分组字段", func(config *bi.MetricConfig) {
			config.Groups = []bi.MetricGroup{{Field: "小区; DROP TABLE data_raw"}}
		}},
		{"未知时间字段", func(config *bi.MetricConfig) { config.SearchTimeField = "attrs_json" }},
		{"带别名时间字段", func(config *bi.MetricConfig) { config.SearchTimeField = "main.created_at" }},
		{"未知聚合字段", func(config *bi.MetricConfig) { config.Aggregation = []bi.Aggregation{{Type: "SUM", Field: "unknown"}} }},
		{"未知条件字段", func(config *bi.MetricConfig) {
			config.Filter.Conditions = &bi.ConditionNode{Field: "unknown", Operator: "=", Value: 1}
		}},
		{"带点条件字段", func(config *bi.MetricConfig) {
			config.Filter.Conditions = &bi.ConditionNode{Field: "other.小区", Operator: "=", Value: "x"}
		}},
		{"主表名不一致", func(config *bi.MetricConfig) { config.MainTableName = "data_subject" }},
		{"存在跨表关联", func(config *bi.MetricConfig) {
			config.Filter.Joins = []bi.FilterJoin{{Type: "INNER JOIN", Table: "sys_user", Alias: "u", On: "main.id = u.id"}}
		}},
		{"非法聚合", func(config *bi.MetricConfig) {
			config.Aggregation = []bi.Aggregation{{Type: "MEDIAN", Field: "销售额"}}
		}},
		{"缺少聚合", func(config *bi.MetricConfig) { config.Aggregation = nil }},
		{"多个聚合", func(config *bi.MetricConfig) {
			config.Aggregation = []bi.Aggregation{{Type: "SUM", Field: "销售额"}, {Type: "COUNT"}}
		}},
	}
	for _, testCase := range invalidCases {
		config := valid
		testCase.mutate(&config)
		if err := validateInternalMetricConfig(config, schema); err == nil {
			t.Fatalf("%s 应报错", testCase.name)
		}
	}
	multiAggregation := valid
	multiAggregation.Aggregation = []bi.Aggregation{{Type: "SUM", Field: "销售额"}, {Type: "COUNT"}}
	if err := validateInternalMetricConfig(multiAggregation, schema); err == nil || !strings.Contains(err.Error(), "只支持一个主聚合") {
		t.Fatalf("多聚合应返回明确错误: %v", err)
	}
	joinsConfig := valid
	joinsConfig.Filter.Joins = []bi.FilterJoin{{Type: "INNER JOIN", Table: "sys_user", Alias: "u", On: "main.id = u.id"}}
	if err := validateInternalMetricConfig(joinsConfig, schema); err == nil || !strings.Contains(err.Error(), "不支持跨表关联") {
		t.Fatalf("跨表关联应返回明确错误: %v", err)
	}
	invalidMain := valid
	invalidMain.MainTableName = "data_subject"
	if err := validateInternalMetricConfig(invalidMain, schema); err == nil || !strings.Contains(err.Error(), "主表名") {
		t.Fatalf("主表名不一致应返回清晰错误: %v", err)
	}
}

func TestMetricRowsFromRecordsSortsAliases(t *testing.T) {
	records := gdb.Result{
		{"val": gvar.New(int64(10)), "g1": gvar.New("b"), "g0": gvar.New("a")},
		{"g0": gvar.New("c"), "val": gvar.New(int64(20)), "g1": gvar.New("d")},
	}
	columns, rows := metricRowsFromRecords(records)
	if !reflect.DeepEqual(columns, []string{"g0", "g1", "val"}) {
		t.Fatalf("列顺序应按别名排序: %#v", columns)
	}
	if len(rows) != 2 || rows[0][0] != "a" || rows[0][1] != "b" || toFloat64(rows[0][2]) != 10 ||
		rows[1][0] != "c" || rows[1][1] != "d" || toFloat64(rows[1][2]) != 20 {
		t.Fatalf("行数据转换不符: %#v", rows)
	}
	emptyColumns, emptyRows := metricRowsFromRecords(nil)
	if len(emptyColumns) != 0 || len(emptyRows) != 0 || emptyRows == nil {
		t.Fatalf("空结果转换不符: %#v %#v", emptyColumns, emptyRows)
	}
}

func TestEnsureMetricQueryColumns(t *testing.T) {
	filled := ensureMetricQueryColumns(nil, 2)
	if !reflect.DeepEqual(filled, []string{"g0", "g1", "val"}) {
		t.Fatalf("空结果列补齐不符: %#v", filled)
	}
	scalar := ensureMetricQueryColumns(nil, 0)
	if !reflect.DeepEqual(scalar, []string{"val"}) {
		t.Fatalf("标量空结果列补齐不符: %#v", scalar)
	}
	existing := []string{"g0", "val"}
	if got := ensureMetricQueryColumns(existing, 1); !reflect.DeepEqual(got, existing) {
		t.Fatalf("已有完整列不应改动: %#v", got)
	}
}
