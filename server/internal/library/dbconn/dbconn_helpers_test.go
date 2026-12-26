package dbconn

import (
	"context"
	"strings"
	"testing"
)

// 校验连接配置清洗会去除主机、库名、用户名字段空白并归一化引擎名，密码保持原样。
func TestNormalizeConfigTrimsFieldsAndDefaultsEngine(t *testing.T) {
	normalized := NormalizeConfig(Config{
		Type: " Postgres ", Host: " 127.0.0.1 ", Port: 5432,
		Database: " demo ", Username: " root ", Password: " p ass ",
	})
	if normalized.Type != EnginePostgreSQL || normalized.Host != "127.0.0.1" || normalized.Database != "demo" || normalized.Username != "root" {
		t.Fatalf("配置清洗结果错误: %+v", normalized)
	}
	if normalized.Password != " p ass " {
		t.Fatalf("密码不应被去除空白: %q", normalized.Password)
	}
	defaulted := NormalizeConfig(Config{Type: "", Host: "h"})
	if defaulted.Type != EngineMySQL {
		t.Fatalf("空引擎应默认 MySQL: %q", defaulted.Type)
	}
}

// 校验合法 MySQL 与 PostgreSQL 配置能构造连接对象且不触发网络连接。
func TestOpenBuildsConnectionForSupportedEngines(t *testing.T) {
	for _, config := range []Config{
		{Type: EngineMySQL, Host: "127.0.0.1", Port: 3306, Database: "demo", Username: "root"},
		{Type: "pgsql", Host: "127.0.0.1", Port: 5432, Database: "demo", Username: "root", Password: "secret"},
	} {
		db, err := Open(config)
		if err != nil || db == nil {
			t.Fatalf("构造连接失败: %+v %v", config, err)
		}
		if err = db.Close(); err != nil {
			t.Fatalf("关闭连接失败: %v", err)
		}
	}
	if _, err := Open(Config{Type: "oracle", Host: "h", Port: 1521, Database: "d", Username: "u"}); err == nil || !strings.Contains(err.Error(), "暂不支持") {
		t.Fatalf("不支持引擎应报错: %v", err)
	}
}

// 校验探测拒绝空连接对象且不发起调用。
func TestProbeRejectsNilDatabase(t *testing.T) {
	if err := Probe(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "连接为空") {
		t.Fatalf("空连接应报错: %v", err)
	}
}

// 校验结构读取接口对不支持引擎直接报错，不依赖数据库连接。
func TestSchemaHelpersRejectUnsupportedEngine(t *testing.T) {
	if _, err := LoadSchema(context.Background(), nil, "oracle"); err == nil || !strings.Contains(err.Error(), "暂不支持") {
		t.Fatalf("LoadSchema 应拒绝不支持引擎: %v", err)
	}
	if _, err := TableColumns(context.Background(), nil, "oracle", "orders"); err == nil || !strings.Contains(err.Error(), "暂不支持") {
		t.Fatalf("TableColumns 应拒绝不支持引擎: %v", err)
	}
}

// 校验未知引擎引用标识符与占位符时回退为 MySQL 规则。
func TestQuoteIdentifierAndPlaceholderFallbackForUnknownEngine(t *testing.T) {
	if got := QuoteIdentifier("oracle", "a`b"); got != "`a``b`" {
		t.Fatalf("未知引擎应回退 MySQL 引号: %q", got)
	}
	if got := Placeholder("oracle", 3); got != "?" {
		t.Fatalf("未知引擎应回退问号占位符: %q", got)
	}
}
