package bi

import (
	"strings"
	"testing"
)

func TestDatasetDialectForSupportedEngines(t *testing.T) {
	mysqlDialect, err := datasetDialectFor("mysql")
	if err != nil {
		t.Fatalf("mysql 方言应可用: %v", err)
	}
	if got := mysqlDialect.EngineName(); got != SourceTypeMySQL {
		t.Fatalf("MySQL 引擎名不符: %q", got)
	}
	if got := mysqlDialect.QuoteIdentifier("a`b"); got != "`a``b`" {
		t.Fatalf("MySQL 标识符引用不符: %q", got)
	}
	if got := mysqlDialect.Placeholder(2); got != "?" {
		t.Fatalf("MySQL 占位符应为 ?: %q", got)
	}
	pgDialect, err := datasetDialectFor("PostgreSQL")
	if err != nil {
		t.Fatalf("postgresql 方言应可用: %v", err)
	}
	if got := pgDialect.EngineName(); got != SourceTypePostgreSQL {
		t.Fatalf("PostgreSQL 引擎名不符: %q", got)
	}
	for _, alias := range []string{"postgres", "pgsql"} {
		aliasDialect, aliasErr := datasetDialectFor(alias)
		if aliasErr != nil || aliasDialect.EngineName() != SourceTypePostgreSQL {
			t.Fatalf("别名 %q 应归一到 PostgreSQL: %v", alias, aliasErr)
		}
	}
	if got := pgDialect.QuoteIdentifier(`a"b`); got != `"a""b"` {
		t.Fatalf("PG 标识符引用不符: %q", got)
	}
	if got := pgDialect.Placeholder(2); got != "$2" {
		t.Fatalf("PG 占位符不符: %q", got)
	}
	if got := pgDialect.Placeholder(0); got != "$1" {
		t.Fatalf("PG 非法序号兜底不符: %q", got)
	}
	for _, engine := range []string{"dm", "dameng", "oracle", ""} {
		if _, err = datasetDialectFor(engine); err == nil || !strings.Contains(err.Error(), "方言") {
			t.Fatalf("不支持的引擎 %q 应返回明确错误: %v", engine, err)
		}
	}
}

func TestDatasetDialectJSONTextExpressions(t *testing.T) {
	mysqlDialect, _ := datasetDialectFor("mysql")
	rawMySQL, err := mysqlDialect.RawTextExpression("小区")
	if err != nil {
		t.Fatal(err)
	}
	if rawMySQL != `JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."小区"'))` {
		t.Fatalf("MySQL raw 文本表达式不符: %s", rawMySQL)
	}
	subjectMySQL, err := mysqlDialect.SubjectTextExpression("小区")
	if err != nil {
		t.Fatal(err)
	}
	if subjectMySQL != `JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."小区".value'))` {
		t.Fatalf("MySQL subject 文本表达式不符: %s", subjectMySQL)
	}

	pgDialect, _ := datasetDialectFor("postgresql")
	rawPG, err := pgDialect.RawTextExpression("小区")
	if err != nil {
		t.Fatal(err)
	}
	if rawPG != "main.attrs_json ->> '小区'" {
		t.Fatalf("PG raw 文本表达式不符: %s", rawPG)
	}
	subjectPG, err := pgDialect.SubjectTextExpression("小区")
	if err != nil {
		t.Fatal(err)
	}
	if subjectPG != "main.attrs_json -> '小区' ->> 'value'" {
		t.Fatalf("PG subject 文本表达式不符: %s", subjectPG)
	}
}

func TestDatasetDialectEscapesSpecialJSONKeys(t *testing.T) {
	mysqlDialect, _ := datasetDialectFor("mysql")
	special := `a"b\c'd`
	rawMySQL, err := mysqlDialect.RawTextExpression(special)
	if err != nil {
		t.Fatalf("MySQL 特殊 key 转义失败: %v", err)
	}
	expectedMySQL := `JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '$."a\\"b\\\\c''d"'))`
	if rawMySQL != expectedMySQL {
		t.Fatalf("MySQL 特殊 key 转义不符:\n%s\n---期望---\n%s", rawMySQL, expectedMySQL)
	}
	injectionKey := "x' OR '1'='1"
	rawInjection, err := mysqlDialect.RawTextExpression(injectionKey)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rawInjection, "';") || !strings.Contains(rawInjection, "''") {
		t.Fatalf("MySQL 注入 key 应转义单引号: %s", rawInjection)
	}
	if _, err = mysqlDialect.RawTextExpression("bad\x00key"); err == nil {
		t.Fatal("MySQL 含空字符 key 应报错")
	}

	pgDialect, _ := datasetDialectFor("postgresql")
	rawPG, err := pgDialect.RawTextExpression(`a'b\c`)
	if err != nil {
		t.Fatalf("PG 特殊 key 转义失败: %v", err)
	}
	if rawPG != `main.attrs_json ->> 'a''b\c'` {
		t.Fatalf("PG 特殊 key 转义不符: %s", rawPG)
	}
	subjectPG, err := pgDialect.SubjectTextExpression("x' OR '1'='1")
	if err != nil {
		t.Fatal(err)
	}
	if subjectPG != "main.attrs_json -> 'x'' OR ''1''=''1' ->> 'value'" {
		t.Fatalf("PG subject 注入 key 转义不符: %s", subjectPG)
	}
	if _, err = pgDialect.RawTextExpression("bad\x00key"); err == nil {
		t.Fatal("PG 含空字符 key 应报错")
	}
}

func TestDatasetDialectNumericDateAndLimit(t *testing.T) {
	mysqlDialect, _ := datasetDialectFor("mysql")
	if got := mysqlDialect.NumericExpression("main.x"); got != "CAST(main.x AS DECIMAL(24,6))" {
		t.Fatalf("MySQL 数值表达式不符: %q", got)
	}
	if got := mysqlDialect.DateTimeExpression("main.x"); got != "CAST(main.x AS DATETIME)" {
		t.Fatalf("MySQL 日期表达式不符: %q", got)
	}
	if got := mysqlDialect.LimitClause(10); got != "LIMIT 10" {
		t.Fatalf("MySQL LIMIT 不符: %q", got)
	}
	if got := mysqlDialect.LimitClause(0); got != "" {
		t.Fatalf("MySQL 无限制不应输出 LIMIT: %q", got)
	}

	pgDialect, _ := datasetDialectFor("postgresql")
	if got := pgDialect.NumericExpression("main.x"); got != "(main.x)::numeric" {
		t.Fatalf("PG 数值表达式不符: %q", got)
	}
	if got := pgDialect.DateTimeExpression("main.x"); got != "(main.x)::timestamp" {
		t.Fatalf("PG 日期表达式不符: %q", got)
	}
	if got := pgDialect.LimitClause(20); got != "LIMIT 20" {
		t.Fatalf("PG LIMIT 不符: %q", got)
	}
}
