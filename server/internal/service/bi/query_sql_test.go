package bi

import (
	"reflect"
	"strings"
	"testing"

	"stacktpl/server/internal/model/bi"
)

func TestIdentifierValidationAndQuoting(t *testing.T) {
	for _, valid := range []string{"orders", "_tmp", "col_1"} {
		if err := validateIdentifier(valid, "表名"); err != nil {
			t.Fatalf("合法标识符 %q 不应报错: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", "orders; DROP TABLE x", "main.orders", "orders--", "1orders", "orders`"} {
		if err := validateIdentifier(invalid, "表名"); err == nil {
			t.Fatalf("非法标识符 %q 应报错", invalid)
		}
	}
	for _, valid := range []string{"amount", "main.created_at", "o.amount"} {
		if err := validateFieldIdentifier(valid, "字段"); err != nil {
			t.Fatalf("合法字段 %q 不应报错: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", "main.a.b", "amount;", "amount --", "main.created_at /*x*/"} {
		if err := validateFieldIdentifier(invalid, "字段"); err == nil {
			t.Fatalf("非法字段 %q 应报错", invalid)
		}
	}

	mysql, err := quoteMetricField(bi.SourceTypeMySQL, "created_at")
	if err != nil || mysql != "`main`.`created_at`" {
		t.Fatalf("MySQL 字段引用: %q %v", mysql, err)
	}
	pg, err := quoteMetricField(bi.SourceTypePostgreSQL, "o.amount")
	if err != nil || pg != `"o"."amount"` {
		t.Fatalf("PG 字段引用: %q %v", pg, err)
	}
	if _, err = quoteMetricField(bi.SourceTypeMySQL, "amount; DROP TABLE x"); err == nil {
		t.Fatal("注入字段应被拒绝")
	}
}

func sampleMetricCondition() *bi.ConditionNode {
	return &bi.ConditionNode{Logic: "AND", Items: []bi.ConditionNode{
		{Field: "status", Operator: "=", Value: 1},
		{Logic: "OR", Items: []bi.ConditionNode{
			{Field: "region", Operator: "IN", Value: []any{"华东", "华南"}},
			{Field: "amount", Operator: "BETWEEN", Value: []any{10, 20}},
		}},
		{Field: "deleted_at", Operator: "IS NULL"},
		{Field: "name", Operator: "LIKE", Value: "%foo%"},
	}}
}

func sampleMetricSQLSpec(dialect string) metricQuerySpec {
	aggregation, _ := buildAggregationExpression(dialect, bi.Aggregation{Type: "SUM", Field: "amount"})
	return metricQuerySpec{
		dialect:     dialect,
		tableName:   "orders",
		groupFields: []string{"region"},
		aggregation: aggregation,
		joins: []bi.FilterJoin{{
			Type: "left join", Table: "order_items", Alias: "oi", On: "main.id = oi.order_id",
		}},
		conditions: sampleMetricCondition(),
		timeField:  "created_at",
		startTime:  "2026-01-01 00:00:00",
		endTime:    "2026-01-31 23:59:59",
		limit:      5000,
	}
}

func TestBuildMetricSQLMySQL(t *testing.T) {
	sqlText, args, err := buildMetricSQL(sampleMetricSQLSpec(bi.SourceTypeMySQL))
	if err != nil {
		t.Fatalf("生成 SQL 失败: %v", err)
	}
	expectedSQL := "SELECT `main`.`region` AS g0, SUM(`main`.`amount`) AS val\n" +
		"FROM `orders` AS main LEFT JOIN `order_items` AS `oi` ON main.id = oi.order_id\n" +
		"WHERE `main`.`created_at` >= ? AND `main`.`created_at` <= ? AND " +
		"(`main`.`status` = ? AND (`main`.`region` IN (?, ?) OR `main`.`amount` BETWEEN ? AND ?) " +
		"AND `main`.`deleted_at` IS NULL AND `main`.`name` LIKE ?)\n" +
		"GROUP BY `main`.`region`\nLIMIT 5000"
	if sqlText != expectedSQL {
		t.Fatalf("MySQL SQL 不符合预期:\n%s\n---期望---\n%s", sqlText, expectedSQL)
	}
	expectedArgs := []any{"2026-01-01 00:00:00", "2026-01-31 23:59:59", 1, "华东", "华南", 10, 20, "%foo%"}
	if !reflect.DeepEqual(args, expectedArgs) {
		t.Fatalf("MySQL 参数顺序不符: %v", args)
	}
	if err = assertSelectOnly(sqlText); err != nil {
		t.Fatalf("生成的查询应通过只读校验: %v", err)
	}
}

func TestBuildMetricSQLPostgres(t *testing.T) {
	sqlText, args, err := buildMetricSQL(sampleMetricSQLSpec(bi.SourceTypePostgreSQL))
	if err != nil {
		t.Fatalf("生成 SQL 失败: %v", err)
	}
	expectedSQL := "SELECT \"main\".\"region\" AS g0, SUM(\"main\".\"amount\") AS val\n" +
		"FROM \"orders\" AS main LEFT JOIN \"order_items\" AS \"oi\" ON main.id = oi.order_id\n" +
		"WHERE \"main\".\"created_at\" >= $1 AND \"main\".\"created_at\" <= $2 AND " +
		"(\"main\".\"status\" = $3 AND (\"main\".\"region\" IN ($4, $5) OR \"main\".\"amount\" BETWEEN $6 AND $7) " +
		"AND \"main\".\"deleted_at\" IS NULL AND \"main\".\"name\" LIKE $8)\n" +
		"GROUP BY \"main\".\"region\"\nLIMIT 5000"
	if sqlText != expectedSQL {
		t.Fatalf("PG SQL 不符合预期:\n%s\n---期望---\n%s", sqlText, expectedSQL)
	}
	if len(args) != 8 || args[3] != "华东" || args[7] != "%foo%" {
		t.Fatalf("PG 参数不符: %v", args)
	}
}

func TestBuildMetricSQLRejectsInjection(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(spec *metricQuerySpec)
	}{
		{"表名注入", func(spec *metricQuerySpec) { spec.tableName = "orders; DROP TABLE users" }},
		{"分组字段注入", func(spec *metricQuerySpec) { spec.groupFields = []string{"region; DROP TABLE users"} }},
		{"关联表注入", func(spec *metricQuerySpec) { spec.joins[0].Table = "order_items --" }},
		{"关联类型非法", func(spec *metricQuerySpec) { spec.joins[0].Type = "CROSS JOIN" }},
		{"关联条件注入", func(spec *metricQuerySpec) { spec.joins[0].On = "main.id = oi.order_id; DROP TABLE x" }},
		{"关联条件引号", func(spec *metricQuerySpec) { spec.joins[0].On = "main.id = '1'" }},
	}
	for _, testCase := range cases {
		spec := sampleMetricSQLSpec(bi.SourceTypeMySQL)
		testCase.mutate(&spec)
		if _, _, err := buildMetricSQL(spec); err == nil {
			t.Fatalf("%s 应报错", testCase.name)
		}
	}
}

func TestBuildMetricSQLRejectsBadConditions(t *testing.T) {
	nodes := []bi.ConditionNode{
		{Field: "region; DROP TABLE x", Operator: "=", Value: "a"},
		{Field: "region", Operator: "; DELETE", Value: "a"},
		{Field: "region", Operator: "IN", Value: "not-array"},
		{Field: "region", Operator: "BETWEEN", Value: []any{1}},
		{Field: "main.a.b", Operator: "=", Value: 1},
	}
	for index, node := range nodes {
		builder := &sqlArgumentBuilder{dialect: bi.SourceTypeMySQL}
		if _, err := builder.buildConditionSQL(&node); err == nil {
			t.Fatalf("第 %d 个非法条件应报错", index)
		}
	}
}

func TestBuildMetricSQLRequiresTimeField(t *testing.T) {
	spec := sampleMetricSQLSpec(bi.SourceTypeMySQL)
	spec.timeField = ""
	if _, _, err := buildMetricSQL(spec); err == nil {
		t.Fatal("有时间范围但缺少时间字段应报错")
	}
}

func TestAssertSelectOnly(t *testing.T) {
	if err := assertSelectOnly("select * from t where id = ?"); err != nil {
		t.Fatalf("SELECT 应通过: %v", err)
	}
	for _, bad := range []string{
		"UPDATE t SET a = 1",
		"DELETE FROM t",
		"INSERT INTO t VALUES (1)",
		"DROP TABLE t",
		"SELECT 1; DROP TABLE t",
		"SELECT 1 -- DROP",
		"SELECT 1 /* x */",
		"SELECT * FROM t WHERE name = 'CREATE'",
	} {
		if err := assertSelectOnly(bad); err == nil {
			t.Fatalf("应拒绝: %q", bad)
		}
	}
}

func TestBuildAggregationExpression(t *testing.T) {
	if got, err := buildAggregationExpression(bi.SourceTypeMySQL, bi.Aggregation{Type: "count"}); err != nil || got != "COUNT(*)" {
		t.Fatalf("COUNT: %q %v", got, err)
	}
	if got, err := buildAggregationExpression(bi.SourceTypePostgreSQL, bi.Aggregation{Type: "AVG", Field: "amount"}); err != nil || got != `AVG("main"."amount")` {
		t.Fatalf("AVG: %q %v", got, err)
	}
	if _, err := buildAggregationExpression(bi.SourceTypeMySQL, bi.Aggregation{Type: "SUM"}); err == nil {
		t.Fatal("SUM 缺字段应报错")
	}
	if _, err := buildAggregationExpression(bi.SourceTypeMySQL, bi.Aggregation{Type: "MEDIAN", Field: "x"}); err == nil {
		t.Fatal("不支持的聚合应报错")
	}
}

func TestValidateConditionAndFilterConfig(t *testing.T) {
	valid := bi.FilterConfig{
		DataSourceID:  "ds1",
		MainTableName: "orders",
		Joins: []bi.FilterJoin{{
			Type: "INNER JOIN", Table: "customers", Alias: "c", On: "main.customer_id = c.id",
		}},
		Conditions: sampleMetricCondition(),
	}
	if err := validateFilterConfig(valid); err != nil {
		t.Fatalf("合法筛选配置不应报错: %v", err)
	}
	invalid := valid
	invalid.MainTableName = "orders; DROP TABLE x"
	if err := validateFilterConfig(invalid); err == nil {
		t.Fatal("非法主表名应报错")
	}
	invalid = valid
	invalid.Joins = []bi.FilterJoin{{Type: "INNER JOIN", Table: "customers", Alias: "c", On: "main.id = c.id OR 1=1;--"}}
	if err := validateFilterConfig(invalid); err == nil {
		t.Fatal("非法 join.on 应报错")
	}
	badLogic := &bi.ConditionNode{Logic: "XOR", Items: []bi.ConditionNode{{Field: "a", Operator: "=", Value: 1}}}
	if err := validateFilterConditionNode(badLogic); err == nil {
		t.Fatal("非法逻辑符应报错")
	}
	if err := validateFilterConditionNode(&bi.ConditionNode{Logic: "AND", Items: []bi.ConditionNode{}}); err != nil {
		t.Fatalf("空条件组应允许: %v", err)
	}
	if err := validateFilterConditionNode(&bi.ConditionNode{Field: "a", Operator: "LIKE"}); err == nil {
		t.Fatal("单值操作符缺值应报错")
	}
	if err := validateFilterConditionNode(&bi.ConditionNode{Field: "a", Operator: "IS NULL"}); err != nil {
		t.Fatalf("IS NULL 不应要求值: %v", err)
	}
}

func TestValidateMetricConfig(t *testing.T) {
	valid := bi.MetricConfig{
		DataSourceID:    "ds1",
		MainTableName:   "orders",
		SearchTimeField: "main.created_at",
		Groups:          []bi.MetricGroup{{Field: "region"}},
		Aggregation:     []bi.Aggregation{{Type: "SUM", Field: "amount"}},
		DefaultTimeRange: &bi.TimeRange{
			StartTime: "2026-01-01", EndTime: "2026-01-31",
		},
		Total: []bi.TotalConfig{{Variant: "current", Strategy: "SUM"}},
	}
	if err := validateMetricConfig(valid); err != nil {
		t.Fatalf("合法指标配置不应报错: %v", err)
	}
	invalid := valid
	invalid.Aggregation = nil
	if err := validateMetricConfig(invalid); err == nil || !strings.Contains(err.Error(), "只支持一个主聚合") {
		t.Fatal("缺少聚合应报错")
	}
	invalid = valid
	invalid.Aggregation = []bi.Aggregation{{Type: "SUM", Field: "amount"}, {Type: "COUNT"}}
	if err := validateMetricConfig(invalid); err == nil || !strings.Contains(err.Error(), "只支持一个主聚合") {
		t.Fatal("多聚合应报错")
	}
	invalid = valid
	invalid.Aggregation = []bi.Aggregation{{Type: "SUM"}}
	if err := validateMetricConfig(invalid); err == nil {
		t.Fatal("SUM 缺字段应报错")
	}
	invalid = valid
	invalid.SearchTimeField = ""
	if err := validateMetricConfig(invalid); err == nil {
		t.Fatal("缺少时间字段应报错")
	}
	invalid = valid
	invalid.Total = []bi.TotalConfig{{Variant: "foo", Strategy: "SUM"}}
	if err := validateMetricConfig(invalid); err == nil {
		t.Fatal("非法合计变体应报错")
	}
	invalid = valid
	invalid.DefaultTimeRange = &bi.TimeRange{StartTime: "2026-02-01", EndTime: "2026-01-01"}
	if err := validateMetricConfig(invalid); err == nil {
		t.Fatal("时间范围倒置应报错")
	}
}

func TestBuildMetricSQLWithoutTimeFieldErrorContainsField(t *testing.T) {
	spec := sampleMetricSQLSpec(bi.SourceTypeMySQL)
	spec.timeField = ""
	_, _, err := buildMetricSQL(spec)
	if err == nil || !strings.Contains(err.Error(), "时间字段") {
		t.Fatalf("错误文案应说明时间字段: %v", err)
	}
}
