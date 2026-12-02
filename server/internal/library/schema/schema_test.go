package schema_test

import (
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
)

// 流水/认证表只保留时间字段,不参与通用字段校验。
// sys_para 用 para_key 作主键,没有 id 列。
var noIDTables = map[string]bool{"sys_para": true}
var flowTables = map[string]bool{
	"sys_session":               true,
	"sys_verification":          true,
	"sys_rate_limit":            true,
	"sys_account_lockout":       true,
	"sys_log":                   true,
	"sys_notification":          true,
	"sys_notification_delivery": true,
	"sys_notification_attempt":  true,
	"sys_job_execution":         true,
	"tc_log":                    true,
}

func TestUnifiedSchema(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()

	tables, err := g.DB().GetAll(ctx,
		"select table_name as name from information_schema.tables where table_schema = database() and table_type = 'BASE TABLE'")
	if err != nil {
		t.Fatalf("查表: %v", err)
	}
	columns, err := g.DB().GetAll(ctx,
		`select table_name as t, column_name as c, column_type as ty, character_maximum_length as len
		 from information_schema.columns where table_schema = database()`)
	if err != nil {
		t.Fatalf("查列: %v", err)
	}
	byTable := map[string]map[string]map[string]any{}
	for _, row := range columns {
		table := row["t"].String()
		col := row["c"].String()
		if byTable[table] == nil {
			byTable[table] = map[string]map[string]any{}
		}
		byTable[table][col] = map[string]any{
			"type": row["ty"].String(),
			"len":  row["len"].Int(),
		}
	}

	for _, row := range tables {
		table := row["name"].String()
		if flowTables[table] {
			continue
		}
		fields := []string{"created_at", "updated_at", "deleted_at", "created_by", "updated_by", "status"}
		if !noIDTables[table] {
			fields = append([]string{"id"}, fields...)
		}
		for _, field := range fields {
			if byTable[table][field] == nil {
				t.Errorf("%s 缺少通用字段 %s", table, field)
			}
		}
		if id := byTable[table]["id"]; !noIDTables[table] && id != nil && id["len"].(int) != 36 {
			t.Errorf("%s.id 宽度应为 36,实际 %d", table, id["len"].(int))
		}
	}

	fks, err := g.DB().GetAll(ctx,
		"select table_name as t, constraint_name as c from information_schema.referential_constraints where constraint_schema = database()")
	if err != nil {
		t.Fatalf("查外键: %v", err)
	}
	if len(fks) > 0 {
		t.Errorf("不应存在外键,仍有 %d 个", len(fks))
	}
}
