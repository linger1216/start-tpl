package dbconn

import (
	"strings"
	"testing"
)

func TestNormalizeEngine(t *testing.T) {
	cases := map[string]string{
		"":            EngineMySQL,
		" MySQL ":     EngineMySQL,
		"mysql":       EngineMySQL,
		"postgresql":  EnginePostgreSQL,
		"PostgreSQL":  EnginePostgreSQL,
		"postgres":    EnginePostgreSQL,
		"pgsql":       EnginePostgreSQL,
		"oracle":      "oracle",
		"unknown-db ": "unknown-db",
	}
	for input, want := range cases {
		if got := NormalizeEngine(input); got != want {
			t.Fatalf("NormalizeEngine(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestValidateConfig(t *testing.T) {
	valid := Config{Type: " mysql ", Host: " 127.0.0.1 ", Port: 3306, Database: " demo ", Username: " root "}
	if err := ValidateConfig(valid); err != nil {
		t.Fatalf("合法配置不应报错: %v", err)
	}
	if err := ValidateConfig(Config{Host: "h", Port: 3306, Database: "d", Username: "u"}); err != nil {
		t.Fatalf("空引擎应按 MySQL 通过: %v", err)
	}
	cases := []struct {
		name   string
		config Config
		want   string
	}{
		{"engine", Config{Type: "oracle", Host: "h", Port: 1521, Database: "d", Username: "u"}, "暂不支持"},
		{"host", Config{Type: "mysql", Port: 3306, Database: "d", Username: "u"}, "主机"},
		{"port low", Config{Type: "mysql", Host: "h", Port: 0, Database: "d", Username: "u"}, "端口"},
		{"port high", Config{Type: "mysql", Host: "h", Port: 70000, Database: "d", Username: "u"}, "端口"},
		{"database", Config{Type: "postgresql", Host: "h", Port: 5432, Username: "u"}, "数据库名"},
		{"username", Config{Type: "mysql", Host: "h", Port: 3306, Database: "d"}, "用户名"},
	}
	for _, tc := range cases {
		err := ValidateConfig(tc.config)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: 期望包含 %q,得到 %v", tc.name, tc.want, err)
		}
	}
}

func TestQuoteIdentifierAndPlaceholder(t *testing.T) {
	if got := QuoteIdentifier(EngineMySQL, "orders"); got != "`orders`" {
		t.Fatalf("MySQL 引号: %q", got)
	}
	if got := QuoteIdentifier(EngineMySQL, "a`b"); got != "`a``b`" {
		t.Fatalf("MySQL 反引号转义: %q", got)
	}
	if got := QuoteIdentifier(EnginePostgreSQL, "orders"); got != `"orders"` {
		t.Fatalf("PG 引号: %q", got)
	}
	if got := QuoteIdentifier(EnginePostgreSQL, `a"b`); got != `"a""b"` {
		t.Fatalf("PG 双引号转义: %q", got)
	}
	if got := Placeholder(EngineMySQL, 3); got != "?" {
		t.Fatalf("MySQL 占位符: %q", got)
	}
	if got := Placeholder(EnginePostgreSQL, 3); got != "$3" {
		t.Fatalf("PG 占位符: %q", got)
	}
	if got := Placeholder(EnginePostgreSQL, 0); got != "$1" {
		t.Fatalf("PG 非法序号兜底: %q", got)
	}
}
