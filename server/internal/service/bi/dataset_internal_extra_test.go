package bi

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"stacktpl/server/internal/model/bi"
)

func TestNormalizeInternalFieldType(t *testing.T) {
	numberTypes := []string{"number", "NUMERIC", "decimal", " integer ", "int", "bigint", "smallint", "float", "double", "currency", "amount", "money"}
	for _, value := range numberTypes {
		if got := normalizeInternalFieldType(value); got != "number" {
			t.Fatalf("字段类型 %q 应归一为 number, 得到 %q", value, got)
		}
	}
	dateTypes := []string{"date", "datetime", "timestamp", "TIME"}
	for _, value := range dateTypes {
		if got := normalizeInternalFieldType(value); got != "date" {
			t.Fatalf("字段类型 %q 应归一为 date, 得到 %q", value, got)
		}
	}
	for _, value := range []string{"text", "varchar", "boolean", "", "unknown"} {
		if got := normalizeInternalFieldType(value); got != "text" {
			t.Fatalf("字段类型 %q 应归一为 text, 得到 %q", value, got)
		}
	}
}

func TestNewInternalDatasetSchemaRejectsInvalidResolvedSource(t *testing.T) {
	cases := []struct {
		resolved resolvedSource
		wantSub  string
	}{
		{resolvedSource{SourceType: "mysql", RefID: "x"}, "不是内置数据集数据源"},
		{resolvedSource{SourceType: SourceTypeInternalRaw, RefID: "x", TableName: "other"}, "data_raw"},
		{resolvedSource{SourceType: SourceTypeInternalSubject, RefID: "x", TableName: "other"}, "data_subject"},
		{resolvedSource{SourceType: SourceTypeInternalRaw, RefID: "  "}, "缺少引用来源"},
		{resolvedSource{SourceType: SourceTypeInternalSubject}, "缺少引用来源"},
	}
	for index, testCase := range cases {
		if _, err := newInternalDatasetSchema(testCase.resolved); err == nil || !strings.Contains(err.Error(), testCase.wantSub) {
			t.Fatalf("第 %d 个非法 schema 应包含 %q: %v", index, testCase.wantSub, err)
		}
	}

	schema, err := newInternalDatasetSchema(resolvedSource{
		SourceType: " INTERNAL_RAW ",
		RefID:      " ref-1 ",
		Fields: []resolvedField{
			{Key: "amount", Label: "金额", Type: "numeric"},
			{Key: "  ", Label: "空键", Type: "text"},
			{Key: "id", Label: "冲突ID", Type: "number"},
		},
	})
	if err != nil {
		t.Fatalf("默认表名与空白裁剪应通过: %v", err)
	}
	if schema.tableName != virtualRawTableName || schema.refID != "ref-1" || schema.refColumn != "source_id" {
		t.Fatalf("schema 元信息不符: %+v", schema)
	}
	if field, err := schema.lookupField("amount"); err != nil || field.system || field.jsonKey != "amount" || field.typeName != "number" {
		t.Fatalf("业务字段解析不符: %+v %v", field, err)
	}
	idField, err := schema.lookupField("ID")
	if err != nil || !idField.system || idField.column != "id" || idField.typeName != "text" {
		t.Fatalf("系统列应不区分大小写并优先: %+v %v", idField, err)
	}
	if err = schema.validateQueryField("amount"); err != nil {
		t.Fatalf("白名单字段校验应通过: %v", err)
	}
	for _, invalid := range []string{"", "a.b", "missing", "amount;drop"} {
		if err = schema.validateQueryField(invalid); err == nil {
			t.Fatalf("非法查询字段 %q 应报错", invalid)
		}
	}

	subject, err := newInternalDatasetSchema(resolvedSource{SourceType: SourceTypeInternalSubject, RefID: "people"})
	if err != nil || subject.tableName != virtualSubjectTable || subject.refColumn != "subject_type" {
		t.Fatalf("主体数据集默认 schema 不符: %+v %v", subject, err)
	}
	if _, found := subject.system["source_key"]; found {
		t.Fatal("主体数据集不应有 source_key 系统列")
	}
}

func TestInternalSchemaTypedExpressions(t *testing.T) {
	mysqlDialect, _ := datasetDialectFor(SourceTypeMySQL)
	subject := mustInternalSchema(t, sampleInternalSubjectResolved(), mysqlDialect)

	areaField, err := subject.lookupField("面积")
	if err != nil {
		t.Fatal(err)
	}
	areaText := `JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."面积".value'))`
	typed, err := subject.typedJSONExpression(areaField, ">")
	if err != nil || typed != "CAST("+areaText+" AS DECIMAL(24,6))" {
		t.Fatalf("数值字段比较应强转 DECIMAL: %q %v", typed, err)
	}
	likeTyped, err := subject.typedJSONExpression(areaField, "like")
	if err != nil || likeTyped != areaText {
		t.Fatalf("LIKE 不应做强转: %q %v", likeTyped, err)
	}
	dateField, err := subject.lookupField("出生日期")
	if err != nil {
		t.Fatal(err)
	}
	dateTyped, err := subject.typedJSONExpression(dateField, ">=")
	if err != nil || !strings.HasPrefix(dateTyped, "CAST(") || !strings.HasSuffix(dateTyped, " AS DATETIME)") {
		t.Fatalf("日期字段应强转 DATETIME: %q %v", dateTyped, err)
	}
	textField, err := subject.lookupField("小区")
	if err != nil {
		t.Fatal(err)
	}
	textTyped, err := subject.typedJSONExpression(textField, "=")
	if err != nil || textTyped != `JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."小区".value'))` {
		t.Fatalf("文本字段不应强转: %q %v", textTyped, err)
	}
	timeExpr, err := subject.timeExpression("出生日期")
	if err != nil || !strings.HasSuffix(timeExpr, " AS DATETIME)") {
		t.Fatalf("业务时间字段表达式不符: %q %v", timeExpr, err)
	}
	if timeExpr, err = subject.timeExpression("updated_at"); err != nil || timeExpr != "main.`updated_at`" {
		t.Fatalf("系统时间列表达式不符: %q %v", timeExpr, err)
	}
	if conditionExpr, err := subject.conditionExpression("面积", "LIKE"); err != nil || conditionExpr != areaText {
		t.Fatalf("条件字段文本表达式不符: %q %v", conditionExpr, err)
	}

	systemTime, err := subject.lookupField("updated_at")
	if err != nil {
		t.Fatal(err)
	}
	if typed, err = subject.typedJSONExpression(systemTime, "="); err != nil || typed != "main.`updated_at`" {
		t.Fatalf("系统列表达式不符: %q %v", typed, err)
	}

	builder := &sqlArgumentBuilder{dialect: SourceTypeMySQL}
	conditions := subject.baseConditions(builder)
	wantConditions := []string{
		"main.`subject_type` = ?",
		"main.`deleted_at` IS NULL",
		"main.`status` = ?",
	}
	if !reflect.DeepEqual(conditions, wantConditions) || !reflect.DeepEqual(builder.args, []any{"people", 1}) {
		t.Fatalf("主体数据集基础条件不符: conditions=%v args=%v", conditions, builder.args)
	}

	rawPG := mustInternalSchema(t, resolvedSource{
		SourceType: SourceTypeInternalRaw, RefID: "raw-1",
		Fields: []resolvedField{{Key: "amount", Type: "number"}, {Key: "biz_date", Type: "date"}},
	}, mustPostgresDialect(t))
	amountField, err := rawPG.lookupField("amount")
	if err != nil {
		t.Fatal(err)
	}
	if typed, err = rawPG.typedJSONExpression(amountField, ">"); err != nil ||
		typed != "(main.attrs_json ->> 'amount')::numeric" {
		t.Fatalf("PostgreSQL 原始数据数值表达式不符: %q %v", typed, err)
	}
	dateField, err = rawPG.lookupField("biz_date")
	if err != nil {
		t.Fatal(err)
	}
	if typed, err = rawPG.typedJSONExpression(dateField, ">="); err != nil ||
		typed != "(main.attrs_json ->> 'biz_date')::timestamp" {
		t.Fatalf("PostgreSQL 原始数据日期表达式不符: %q %v", typed, err)
	}
	if textExpr, err := rawPG.textExpression(amountField); err != nil || textExpr != "main.attrs_json ->> 'amount'" {
		t.Fatalf("PostgreSQL 原始数据文本表达式不符: %q %v", textExpr, err)
	}
}

func mustPostgresDialect(t *testing.T) datasetDialect {
	t.Helper()
	dialect, err := datasetDialectFor("pgsql")
	if err != nil {
		t.Fatalf("解析 postgresql 方言失败: %v", err)
	}
	return dialect
}

func TestValidateMetricConfigWithResolvedSourceDispatch(t *testing.T) {
	if err := validateMetricConfigWithResolvedSource(bi.MetricConfig{}, resolvedSource{SourceType: SourceTypeInternalRaw}); err == nil {
		t.Fatal("缺少数据源 ID 应报错")
	}
	rawResolved := sampleInternalRawResolved()
	validInternal := bi.MetricConfig{
		DataSourceID: "bi-source-raw", MainTableName: "data_raw", SearchTimeField: "source_time",
		Groups:      []bi.MetricGroup{{Field: "小区"}},
		Aggregation: []bi.Aggregation{{Type: bi.AggregationSum, Field: "销售额"}},
	}
	if err := validateMetricConfigWithResolvedSource(validInternal, rawResolved); err != nil {
		t.Fatalf("合法内置指标配置被拒绝: %v", err)
	}
	badCondition := validInternal
	badCondition.Filter.Conditions = &bi.ConditionNode{Field: "missing_field", Operator: "=", Value: 1}
	if err := validateMetricConfigWithResolvedSource(badCondition, rawResolved); err == nil {
		t.Fatal("内置数据集条件字段必须走白名单校验")
	}
	badJoin := validInternal
	badJoin.Filter.Joins = []bi.FilterJoin{{Type: "INNER JOIN", Table: "sys_user", Alias: "u", On: "main.id = u.id"}}
	if err := validateMetricConfigWithResolvedSource(badJoin, rawResolved); err == nil || !strings.Contains(err.Error(), "不支持跨表关联") {
		t.Fatalf("内置数据集应拒绝跨表关联: %v", err)
	}

	externalResolved := resolvedSource{SourceType: "mysql"}
	validExternal := bi.MetricConfig{
		DataSourceID: "ds-1", MainTableName: "orders", SearchTimeField: "created_at",
		Aggregation: []bi.Aggregation{{Type: bi.AggregationSum, Field: "amount"}},
	}
	if err := validateMetricConfigWithResolvedSource(validExternal, externalResolved); err != nil {
		t.Fatalf("合法外部指标配置被拒绝: %v", err)
	}
	badExternal := validExternal
	badExternal.Filter.Conditions = &bi.ConditionNode{Field: "missing.field.extra", Operator: "=", Value: 1}
	if err := validateMetricConfigWithResolvedSource(badExternal, externalResolved); err == nil {
		t.Fatal("外部数据源应执行标识符规则校验")
	}
}

func TestFlexIntUnmarshalJSONEdges(t *testing.T) {
	cases := []struct {
		body     string
		want     int
		wantFail bool
	}{
		{`{"port":3306}`, 3306, false},
		{`{"port":"3306"}`, 3306, false},
		{`{"port":" 3306 "}`, 3306, false},
		{`{"port":3306.9}`, 3306, false},
		{`{"port":null}`, 0, false},
		{`{"port":""}`, 0, false},
		{`{"port":"   "}`, 0, false},
		{`{"port":"abc"}`, 0, true},
	}
	for _, testCase := range cases {
		var payload struct {
			Port flexInt `json:"port"`
		}
		err := json.Unmarshal([]byte(testCase.body), &payload)
		if testCase.wantFail {
			if err == nil || !strings.Contains(err.Error(), "无效的端口") {
				t.Fatalf("%s 应报无效端口: %v", testCase.body, err)
			}
			continue
		}
		if err != nil || int(payload.Port) != testCase.want {
			t.Fatalf("%s 解析结果不符: port=%d err=%v", testCase.body, payload.Port, err)
		}
	}
}

func TestIsInternalSourceTypeNormalization(t *testing.T) {
	for _, value := range []string{SourceTypeInternalRaw, " INTERNAL_RAW ", SourceTypeInternalSubject, "internal_subject"} {
		if !isInternalSourceType(value) {
			t.Fatalf("%q 应识别为内置数据源", value)
		}
	}
	for _, value := range []string{"mysql", "postgresql", "", "internal"} {
		if isInternalSourceType(value) {
			t.Fatalf("%q 不应识别为内置数据源", value)
		}
	}
}
