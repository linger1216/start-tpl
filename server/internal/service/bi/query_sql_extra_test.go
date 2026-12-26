package bi

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"

	"stacktpl/server/internal/model/bi"
)

func TestFieldPrefixAndQuoting(t *testing.T) {
	if err := validateIdentifier("orders_1", "表名"); err != nil {
		t.Fatalf("合法表名被拒绝: %v", err)
	}
	for _, invalid := range []string{"", "1abc", "a-b", "a.b", "表", "a;drop"} {
		if err := validateIdentifier(invalid, "表名"); err == nil {
			t.Fatalf("非法标识符 %q 应报错", invalid)
		}
	}
	if err := validateFieldIdentifier("main.created_at", "时间字段"); err != nil {
		t.Fatalf("合法字段被拒绝: %v", err)
	}
	for _, invalid := range []string{"", "a.b.c", "main.", ".x", "a-b"} {
		if err := validateFieldIdentifier(invalid, "时间字段"); err == nil {
			t.Fatalf("非法字段 %q 应报错", invalid)
		}
	}

	if got, err := quoteIdentifier(bi.SourceTypeMySQL, " orders "); err != nil || got != "`orders`" {
		t.Fatalf("MySQL 标识符引用不符: %q %v", got, err)
	}
	if got, err := quoteIdentifier(bi.SourceTypePostgreSQL, "orders"); err != nil || got != `"orders"` {
		t.Fatalf("PostgreSQL 标识符引用不符: %q %v", got, err)
	}
	if _, err := quoteIdentifier(bi.SourceTypeMySQL, "bad-name"); err == nil {
		t.Fatal("非法标识符不应被引用")
	}

	if got := prefixMetricField(" amount "); got != "main.amount" {
		t.Fatalf("裸字段应补 main. 前缀: %q", got)
	}
	if got := prefixMetricField("u.amount"); got != "u.amount" {
		t.Fatalf("已有别名前缀应保留: %q", got)
	}
	if got := prefixMetricField("   "); got != "" {
		t.Fatalf("空字段应返回空: %q", got)
	}

	if got, err := quoteMetricField(bi.SourceTypeMySQL, "amount"); err != nil || got != "`main`.`amount`" {
		t.Fatalf("MySQL 指标字段引用不符: %q %v", got, err)
	}
	if got, err := quoteMetricField(bi.SourceTypePostgreSQL, "u.amount"); err != nil || got != `"u"."amount"` {
		t.Fatalf("PostgreSQL 指标字段引用不符: %q %v", got, err)
	}
	if _, err := quoteMetricField(bi.SourceTypeMySQL, "   "); err == nil {
		t.Fatal("空指标字段应报错")
	}
	if _, err := quoteMetricField(bi.SourceTypeMySQL, "a.b.c"); err == nil {
		t.Fatal("三段式字段应报错")
	}
}

func TestJoinTypeAndOnValidation(t *testing.T) {
	for input, want := range map[string]string{
		"left join": "LEFT JOIN", "  INNER   join ": "INNER JOIN", "right join": "RIGHT JOIN",
	} {
		got, err := normalizeJoinType(input)
		if err != nil || got != want {
			t.Fatalf("normalizeJoinType(%q)=%q,%v want %q", input, got, err, want)
		}
	}
	for _, invalid := range []string{"", "FULL JOIN", "CROSS JOIN", "JOIN"} {
		if _, err := normalizeJoinType(invalid); err == nil {
			t.Fatalf("不支持的关联类型 %q 应报错", invalid)
		}
	}

	if err := validateFilterJoinOn(" main.user_id = u.id AND main.amount >= u.limit "); err != nil {
		t.Fatalf("合法 join.on 被拒绝: %v", err)
	}
	for _, invalid := range []string{"", "main.id = u.id; DROP TABLE x", "main.id = 'u'", "main.id = u.id -- x",
		"main.id = u.id /* x */", "main.id = (SELECT 1)"} {
		if err := validateFilterJoinOn(invalid); err == nil {
			t.Fatalf("非法 join.on %q 应报错", invalid)
		}
	}

	validJoins := []bi.FilterJoin{{Type: "LEFT JOIN", Table: "users", Alias: "u", On: "main.user_id = u.id"}}
	if err := validateFilterJoins(validJoins); err != nil {
		t.Fatalf("合法关联配置被拒绝: %v", err)
	}
	if err := validateFilterJoins([]bi.FilterJoin{{Type: "LEFT JOIN", Table: "users", Alias: "u", On: ""}}); err == nil {
		t.Fatal("缺少 on 的关联应报错")
	}
	if err := validateFilterJoins([]bi.FilterJoin{{Type: "LEFT JOIN", Table: "bad-table", Alias: "u", On: "a=b"}}); err == nil {
		t.Fatal("非法关联表名应报错")
	}
}

func TestSliceValues(t *testing.T) {
	if values, ok := sliceValues(nil); ok || values != nil {
		t.Fatalf("nil 不应视为数组: %v %v", values, ok)
	}
	if _, ok := sliceValues("abc"); ok {
		t.Fatal("字符串不应视为数组")
	}
	if _, ok := sliceValues([]byte("abc")); ok {
		t.Fatal("[]byte 不应视为数组")
	}
	if values, ok := sliceValues([]any{"a", 2}); !ok || !reflect.DeepEqual(values, []any{"a", 2}) {
		t.Fatalf("[]any 解析不符: %v %v", values, ok)
	}
	if values, ok := sliceValues([]int{1, 2}); !ok || !reflect.DeepEqual(values, []any{1, 2}) {
		t.Fatalf("[]int 解析不符: %v %v", values, ok)
	}
	if values, ok := sliceValues([2]string{"x", "y"}); !ok || !reflect.DeepEqual(values, []any{"x", "y"}) {
		t.Fatalf("数组解析不符: %v %v", values, ok)
	}
}

func TestNormalizeLogicAndOperator(t *testing.T) {
	if normalizeLogic(" or ") != bi.LogicOr || normalizeLogic("and") != bi.LogicAnd || normalizeLogic("") != bi.LogicAnd || normalizeLogic("xor") != bi.LogicAnd {
		t.Fatal("normalizeLogic 结果不符")
	}
	if got := normalizeOperator("  not   in "); got != "NOT IN" {
		t.Fatalf("normalizeOperator 结果不符: %q", got)
	}
	if got := normalizeOperator("is   null"); got != "IS NULL" {
		t.Fatalf("normalizeOperator 结果不符: %q", got)
	}
}

func TestValidateConditionNodeRules(t *testing.T) {
	checkField := func(name string) error {
		if name == "forbidden" {
			return badRequestError("字段不允许: " + name)
		}
		return nil
	}
	if err := validateConditionNodeWithFieldCheck(nil, checkField); err != nil {
		t.Fatalf("nil 节点应通过: %v", err)
	}
	valid := &bi.ConditionNode{Logic: "or", Items: []bi.ConditionNode{
		{Field: "status", Operator: "=", Value: 1},
		{Field: "region", Operator: "in", Value: []any{"a"}},
		{Field: "amount", Operator: "between", Value: []any{1, 5}},
		{Field: "deleted_at", Operator: "is null"},
	}}
	if err := validateConditionNodeWithFieldCheck(valid, checkField); err != nil {
		t.Fatalf("合法条件树被拒绝: %v", err)
	}
	invalidNodes := []*bi.ConditionNode{
		{Logic: "xor"},
		{Logic: "or", Items: []bi.ConditionNode{{Field: "status", Operator: "=", Value: 1}}, Field: "x"},
		{Field: "forbidden", Operator: "=", Value: 1},
		{Field: "status", Operator: "REGEXP", Value: "x"},
		{Field: "region", Operator: "IN", Value: "a"},
		{Field: "amount", Operator: "BETWEEN", Value: []any{1}},
		{Field: "status", Operator: "=", Value: nil},
		{Field: "status", Operator: "=", Value: []any{1, 2}},
	}
	for index, node := range invalidNodes {
		if err := validateConditionNodeWithFieldCheck(node, checkField); err == nil {
			t.Fatalf("第 %d 个非法条件节点应报错: %+v", index, node)
		}
	}
}

func TestBuildConditionSQL(t *testing.T) {
	builder := &sqlArgumentBuilder{dialect: bi.SourceTypeMySQL}
	node := &bi.ConditionNode{Logic: "and", Items: []bi.ConditionNode{
		{Field: "status", Operator: "=", Value: 1},
		{Field: "region", Operator: "in", Value: []any{"east", "west"}},
		{Field: "amount", Operator: "between", Value: []any{10, 20}},
		{Field: "deleted_at", Operator: "is null"},
		{Field: "region", Operator: "not in", Value: []any{}},
	}}
	sqlText, err := builder.buildConditionSQL(node)
	if err != nil {
		t.Fatalf("条件 SQL 生成失败: %v", err)
	}
	want := "(`main`.`status` = ? AND `main`.`region` IN (?, ?) AND `main`.`amount` BETWEEN ? AND ? AND `main`.`deleted_at` IS NULL)"
	if sqlText != want {
		t.Fatalf("条件 SQL 不符:\n got=%s\nwant=%s", sqlText, want)
	}
	if !reflect.DeepEqual(builder.args, []any{1, "east", "west", 10, 20}) {
		t.Fatalf("参数顺序不符: %v", builder.args)
	}

	if got, err := builder.buildConditionSQL(&bi.ConditionNode{Field: "status", Operator: "=", Value: "x"}); err != nil || got != "`main`.`status` = ?" {
		t.Fatalf("单条件 SQL 不符: %q %v", got, err)
	}
	if got, err := builder.buildConditionSQL(&bi.ConditionNode{Logic: "or", Items: []bi.ConditionNode{
		{Field: "status", Operator: "=", Value: 1},
	}}); err != nil || got != "`main`.`status` = ?" {
		t.Fatalf("单子节点组应不加括号: %q %v", got, err)
	}
	if got, err := builder.buildConditionSQL(&bi.ConditionNode{Logic: "and"}); err != nil || got != "" {
		t.Fatalf("空条件组应返回空串: %q %v", got, err)
	}
	if _, err := builder.buildConditionSQL(&bi.ConditionNode{Field: "status", Operator: "bad", Value: 1}); err == nil {
		t.Fatal("不支持的操作符应报错")
	}

	pgBuilder := &sqlArgumentBuilder{dialect: bi.SourceTypePostgreSQL}
	pgSQL, err := pgBuilder.buildConditionSQL(&bi.ConditionNode{Field: "status", Operator: "!=", Value: 1})
	if err != nil || pgSQL != `"main"."status" != $1` || !reflect.DeepEqual(pgBuilder.args, []any{1}) {
		t.Fatalf("PostgreSQL 条件占位符不符: %q %v %v", pgSQL, pgBuilder.args, err)
	}
}

func TestBuildAggregationRulesAndExpression(t *testing.T) {
	resolver := func(field string, numeric bool) (string, error) {
		if field == "bad" {
			return "", badRequestError("字段不合法")
		}
		if numeric {
			return "NUM(" + field + ")", nil
		}
		return "TEXT(" + field + ")", nil
	}
	cases := []struct {
		aggregation bi.Aggregation
		want        string
	}{
		{bi.Aggregation{Type: "count"}, "COUNT(*)"},
		{bi.Aggregation{Type: " COUNT ", Field: "id"}, "COUNT(TEXT(id))"},
		{bi.Aggregation{Type: "sum", Field: "amount"}, "SUM(NUM(amount))"},
		{bi.Aggregation{Type: "avg", Field: "amount"}, "AVG(NUM(amount))"},
		{bi.Aggregation{Type: "max", Field: "amount"}, "MAX(NUM(amount))"},
		{bi.Aggregation{Type: "min", Field: "amount"}, "MIN(NUM(amount))"},
	}
	for _, testCase := range cases {
		got, err := buildAggregationSQL(testCase.aggregation, resolver)
		if err != nil || got != testCase.want {
			t.Fatalf("聚合 SQL(%+v)=%q,%v want %q", testCase.aggregation, got, err, testCase.want)
		}
	}
	for _, invalid := range []bi.Aggregation{
		{Type: "sum"},
		{Type: "median", Field: "amount"},
		{Type: "sum", Field: "bad"},
		{Type: "count", Field: "bad"},
	} {
		if _, err := buildAggregationSQL(invalid, resolver); err == nil {
			t.Fatalf("非法聚合 %+v 应报错", invalid)
		}
	}

	got, err := buildAggregationExpression(bi.SourceTypeMySQL, bi.Aggregation{Type: "sum", Field: "amount"})
	if err != nil || got != "SUM(`main`.`amount`)" {
		t.Fatalf("MySQL 聚合表达式不符: %q %v", got, err)
	}
	got, err = buildAggregationExpression(bi.SourceTypePostgreSQL, bi.Aggregation{Type: "count", Field: "u.id"})
	if err != nil || got != `COUNT("u"."id")` {
		t.Fatalf("PostgreSQL 聚合表达式不符: %q %v", got, err)
	}
}

func TestBuildMetricSQLClauses(t *testing.T) {
	spec := metricQuerySpec{
		dialect:     bi.SourceTypeMySQL,
		tableName:   "orders",
		groupFields: []string{"region"},
		aggregation: "SUM(`main`.`amount`)",
		joins: []bi.FilterJoin{{
			Type: "left join", Table: "users", Alias: "u", On: " main.user_id = u.id ",
		}},
		conditions: &bi.ConditionNode{Logic: "or", Items: []bi.ConditionNode{
			{Field: "status", Operator: "=", Value: 1},
			{Field: "region", Operator: "in", Value: []any{"east", "west"}},
		}},
		timeField: "created_at",
		startTime: "2026-01-01 00:00:00",
		endTime:   "2026-01-31 23:59:59",
		limit:     2,
		baseConditions: func(builder *sqlArgumentBuilder) []string {
			return []string{"main.tenant_id = " + builder.add("t1")}
		},
	}
	sqlText, args, err := buildMetricSQL(spec)
	if err != nil {
		t.Fatalf("指标 SQL 生成失败: %v", err)
	}
	lines := []string{
		"SELECT `main`.`region` AS g0, SUM(`main`.`amount`) AS val",
		"FROM `orders` AS main LEFT JOIN `users` AS `u` ON main.user_id = u.id",
		"WHERE main.tenant_id = ? AND `main`.`created_at` >= ? AND `main`.`created_at` <= ? AND (`main`.`status` = ? OR `main`.`region` IN (?, ?))",
		"GROUP BY `main`.`region`",
		"LIMIT 2",
	}
	want := strings.Join(lines, "\n")
	if sqlText != want {
		t.Fatalf("指标 SQL 不符:\n got=%s\nwant=%s", sqlText, want)
	}
	if !reflect.DeepEqual(args, []any{"t1", "2026-01-01 00:00:00", "2026-01-31 23:59:59", 1, "east", "west"}) {
		t.Fatalf("指标 SQL 参数顺序不符: %v", args)
	}

	pgSpec := metricQuerySpec{
		dialect: bi.SourceTypePostgreSQL, tableName: "orders", groupFields: []string{"amount"}, aggregation: "COUNT(*)",
		limit: 5, limitClause: func(limit int) string { return fmt.Sprintf("FETCH FIRST %d ROWS ONLY", limit) },
		conditions: &bi.ConditionNode{Field: "status", Operator: "=", Value: 2},
	}
	pgSQL, pgArgs, err := buildMetricSQL(pgSpec)
	if err != nil {
		t.Fatalf("PostgreSQL 指标 SQL 生成失败: %v", err)
	}
	wantPG := "SELECT \"main\".\"amount\" AS g0, COUNT(*) AS val\nFROM \"orders\" AS main\nWHERE \"main\".\"status\" = $1\nGROUP BY \"main\".\"amount\"\nFETCH FIRST 5 ROWS ONLY"
	if pgSQL != wantPG || !reflect.DeepEqual(pgArgs, []any{2}) {
		t.Fatalf("PostgreSQL 指标 SQL 不符:\n got=%s\nargs=%v", pgSQL, pgArgs)
	}

	if _, _, err = buildMetricSQL(metricQuerySpec{dialect: bi.SourceTypeMySQL, tableName: "orders"}); err == nil {
		t.Fatal("缺少聚合表达式应报错")
	}
	if _, _, err = buildMetricSQL(metricQuerySpec{
		dialect: bi.SourceTypeMySQL, tableName: "orders", aggregation: "COUNT(*)",
		startTime: "2026-01-01", endTime: "2026-01-02",
	}); err == nil {
		t.Fatal("有时间范围但缺少时间字段应报错")
	}
	if _, _, err = buildMetricSQL(metricQuerySpec{dialect: bi.SourceTypeMySQL, tableName: "bad-table", aggregation: "COUNT(*)"}); err == nil {
		t.Fatal("非法表名应报错")
	}
}

func TestParseMetricDateAndShiftRange(t *testing.T) {
	date, err := parseMetricDate("2026-03-04")
	if err != nil || date.Format(time.RFC3339) != "2026-03-04T00:00:00Z" {
		t.Fatalf("日期解析不符: %v %v", date, err)
	}
	date, err = parseMetricDate("2026-03-04T20:30:00+08:00")
	if err != nil || date.Format(time.RFC3339) != "2026-03-04T00:00:00Z" {
		t.Fatalf("RFC3339 应归一到 UTC 当日零点: %v %v", date, err)
	}
	date, err = parseMetricDate("2026-03-04 15:04:05")
	if err != nil || date.Format(time.RFC3339) != "2026-03-04T00:00:00Z" {
		t.Fatalf("日期时间解析不符: %v %v", date, err)
	}
	for _, invalid := range []string{"", "   ", "2026/03/04", "not-a-date"} {
		if _, err := parseMetricDate(invalid); err == nil {
			t.Fatalf("非法日期 %q 应报错", invalid)
		}
	}
	if formatMetricDay(date) != "2026-03-04" || metricDayStart(date) != "2026-03-04 00:00:00" || metricDayEnd(date) != "2026-03-04 23:59:59" {
		t.Fatal("日期格式化 helper 结果不符")
	}

	start := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	lyStart, lyEnd := shiftMetricRange(start, end, bi.VariantLY)
	if formatMetricDay(lyStart) != "2025-03-04" || formatMetricDay(lyEnd) != "2025-03-10" {
		t.Fatalf("去年同期平移不符: %v %v", lyStart, lyEnd)
	}
	lpStart, lpEnd := shiftMetricRange(start, end, bi.VariantLP)
	if formatMetricDay(lpStart) != "2026-02-25" || formatMetricDay(lpEnd) != "2026-03-03" {
		t.Fatalf("上期平移不符: %v %v", lpStart, lpEnd)
	}
	singleStart, singleEnd := shiftMetricRange(start, start, bi.VariantLP)
	if formatMetricDay(singleStart) != "2026-03-03" || formatMetricDay(singleEnd) != "2026-03-03" {
		t.Fatalf("单日上期应取前一天: %v %v", singleStart, singleEnd)
	}
	sameStart, sameEnd := shiftMetricRange(start, end, "current")
	if !sameStart.Equal(start) || !sameEnd.Equal(end) {
		t.Fatal("未知变体应返回原范围")
	}
}

func TestMetricColumnAliasSorting(t *testing.T) {
	index, ok := parseMetricGroupAlias("g12")
	if !ok || index != 12 {
		t.Fatalf("g12 解析不符: %d %v", index, ok)
	}
	for _, invalid := range []string{"g", "gx", "g-1", "x1", "val"} {
		if _, ok := parseMetricGroupAlias(invalid); ok {
			t.Fatalf("%q 不应识别为分组别名", invalid)
		}
	}
	if !metricColumnSortsBefore("g0", "g1") || metricColumnSortsBefore("g1", "g0") ||
		!metricColumnSortsBefore("g9", "val") || metricColumnSortsBefore("val", "g0") ||
		!metricColumnSortsBefore("val", "other") || !metricColumnSortsBefore("a", "b") {
		t.Fatal("指标列排序规则不符")
	}

	records := gdb.Result{
		gdb.Record{"val": gvar.New(3), "g1": gvar.New("b"), "g0": gvar.New("a"), "extra": gvar.New(nil)},
		gdb.Record{"val": gvar.New(nil), "g1": gvar.New("d"), "g0": gvar.New("c"), "extra": gvar.New(9)},
	}
	columns, rows := metricRowsFromRecords(records)
	if !reflect.DeepEqual(columns, []string{"g0", "g1", "val", "extra"}) {
		t.Fatalf("列排序不符: %v", columns)
	}
	if len(rows) != 2 || !reflect.DeepEqual(rows[0], []any{"a", "b", 3, nil}) {
		t.Fatalf("第一行数据不符: %v", rows)
	}
	if !reflect.DeepEqual(rows[1], []any{"c", "d", nil, 9}) {
		t.Fatalf("第二行数据不符: %v", rows[1])
	}
	emptyColumns, emptyRows := metricRowsFromRecords(gdb.Result{})
	if emptyColumns != nil || emptyRows == nil || len(emptyRows) != 0 {
		t.Fatalf("空结果应返回 nil 列与空行数组: %v %v", emptyColumns, emptyRows)
	}
}

func TestValidateMetricRules(t *testing.T) {
	checkField := validateFieldIdentifier
	if err := validateMetricAggregation(bi.Aggregation{Type: "count"}, checkField); err != nil {
		t.Fatalf("COUNT(*) 应合法: %v", err)
	}
	if err := validateMetricAggregation(bi.Aggregation{Type: "count", Field: "id"}, checkField); err != nil {
		t.Fatalf("COUNT(field) 应合法: %v", err)
	}
	if err := validateMetricAggregation(bi.Aggregation{Type: "sum"}, checkField); err == nil {
		t.Fatal("SUM 缺字段应报错")
	}
	if err := validateMetricAggregation(bi.Aggregation{Type: "sum", Field: "a.b.c"}, checkField); err == nil {
		t.Fatal("非法字段应报错")
	}
	if err := validateMetricAggregation(bi.Aggregation{Type: "median", Field: "amount"}, checkField); err == nil {
		t.Fatal("未知聚合类型应报错")
	}

	validConfig := bi.MetricConfig{
		DataSourceID: "ds-1", MainTableName: "orders", SearchTimeField: "created_at",
		Groups:           []bi.MetricGroup{{Field: "region"}},
		Aggregation:      []bi.Aggregation{{Type: "sum", Field: "amount"}},
		Total:            []bi.TotalConfig{{Variant: "current", Strategy: "SUM"}, {Variant: "ly", Strategy: "none"}},
		DefaultTimeRange: &bi.TimeRange{StartTime: "2026-01-01", EndTime: "2026-01-31"},
	}
	if err := validateMetricConfig(validConfig); err != nil {
		t.Fatalf("合法指标配置被拒绝: %v", err)
	}
	invalidConfigs := []bi.MetricConfig{
		{MainTableName: "orders", SearchTimeField: "created_at"},
		{DataSourceID: "ds-1", MainTableName: "bad-table", SearchTimeField: "created_at"},
		{DataSourceID: "ds-1", MainTableName: "orders"},
		{DataSourceID: "ds-1", MainTableName: "orders", SearchTimeField: "created_at"},
		{DataSourceID: "ds-1", MainTableName: "orders", SearchTimeField: "created_at",
			Aggregation: []bi.Aggregation{{Type: "sum", Field: "amount"}},
			Groups:      []bi.MetricGroup{{Field: "region", GroupMappingID: strings.Repeat("x", 37)}}},
		{DataSourceID: "ds-1", MainTableName: "orders", SearchTimeField: "created_at",
			Aggregation: []bi.Aggregation{{Type: "sum", Field: "amount"}, {Type: "count"}}},
		{DataSourceID: "ds-1", MainTableName: "orders", SearchTimeField: "created_at",
			Aggregation: []bi.Aggregation{{Type: "sum", Field: "amount"}},
			Total:       []bi.TotalConfig{{Variant: "bad", Strategy: "SUM"}}},
	}
	for index, config := range invalidConfigs {
		if err := validateMetricConfig(config); err == nil {
			t.Fatalf("第 %d 个非法指标配置应报错: %+v", index, config)
		}
	}

	if err := validateMetricTotalConfigs(nil); err != nil {
		t.Fatalf("空合计配置应合法: %v", err)
	}
	if err := validateMetricTotalConfigs([]bi.TotalConfig{{Variant: "LY", Strategy: "avg"}}); err != nil {
		t.Fatalf("合法合计配置被拒绝: %v", err)
	}
	if err := validateMetricTotalConfigs([]bi.TotalConfig{{Variant: "current", Strategy: "median"}}); err == nil {
		t.Fatal("未知合计策略应报错")
	}

	if err := validateMetricDefaultTimeRange(nil); err != nil {
		t.Fatalf("空默认时间范围应合法: %v", err)
	}
	if err := validateMetricDefaultTimeRange(&bi.TimeRange{StartTime: "2026-02-01", EndTime: "2026-01-01"}); err == nil {
		t.Fatal("开始晚于结束应报错")
	}
	if err := validateMetricDefaultTimeRange(&bi.TimeRange{StartTime: "2026-01-01"}); err == nil {
		t.Fatal("缺少结束时间应报错")
	}
	if err := validateMetricDefaultTimeRange(&bi.TimeRange{StartTime: "bad", EndTime: "2026-01-01"}); err == nil {
		t.Fatal("非法日期应报错")
	}
}
