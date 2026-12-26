package datasystem

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/library/ids"
)

func randomTableSuffix(t *testing.T, length int) string {
	t.Helper()
	suffix := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, strings.ToLower(ids.New()))
	if len(suffix) < length {
		t.Fatalf("随机后缀过短: %q", suffix)
	}
	return suffix[:length]
}

func TestFetchDatabaseConditions(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL")
	}
	parsed, err := url.Parse(cfg.DatabaseURL)
	if err != nil || parsed.Scheme != "mysql" {
		t.Skip("数据库筛选集成测试只支持 MySQL")
	}
	port := 3306
	if parsed.Port() != "" {
		port, err = strconv.Atoi(parsed.Port())
		if err != nil {
			t.Fatal(err)
		}
	}
	password, _ := parsed.User.Password()
	host := parsed.Hostname()
	name := strings.TrimPrefix(parsed.Path, "/")
	user := parsed.User.Username()
	ctx := t.Context()
	db, err := gdb.New(gdb.ConfigNode{
		Type: "mysql", Host: host, Port: strconv.Itoa(port), Name: name, User: user, Pass: password,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(ctx)
	table := "tmp_ds_filter_" + randomTableSuffix(t, 8)
	if _, err = db.Exec(ctx, "CREATE TABLE `"+table+"` (`id` int PRIMARY KEY, `name` varchar(20), `score` int, `status` varchar(10))"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), "DROP TABLE IF EXISTS `"+table+"`")
	})
	if _, err = db.Exec(ctx, "INSERT INTO `"+table+"` (`id`,`name`,`score`,`status`) VALUES (1,'张三',90,'open'),(2,'李四',50,'closed'),(3,'张五',70,'open'),(4,NULL,80,'open'),(5,'王六',NULL,'closed')"); err != nil {
		t.Fatal(err)
	}
	sourceWith := func(conditions ...DatabaseCondition) Source {
		return Source{
			SourceType: SourceTypeDatabase,
			Config: SourceConfig{
				Fields: []SourceField{
					{Key: "id", Label: "ID"}, {Key: "name", Label: "姓名"},
					{Key: "score", Label: "分数"}, {Key: "status", Label: "状态"},
				},
				Database: &DatabaseSource{
					Type: "mysql", Host: host, Port: port, Name: name, User: user, Password: password,
					Table: table, OrderBy: "id asc", Conditions: conditions,
				},
			},
		}
	}
	cases := []struct {
		name       string
		conditions []DatabaseCondition
		wantIDs    string
	}{
		{"等于", []DatabaseCondition{{Column: "status", Operator: "=", Value: "open"}}, "1,3,4"},
		{"不等于", []DatabaseCondition{{Column: "status", Operator: "!=", Value: "closed"}}, "1,3,4"},
		{"大于", []DatabaseCondition{{Column: "score", Operator: ">", Value: "70"}}, "1,4"},
		{"大于等于", []DatabaseCondition{{Column: "score", Operator: ">=", Value: "70"}}, "1,3,4"},
		{"小于", []DatabaseCondition{{Column: "score", Operator: "<", Value: "70"}}, "2"},
		{"小于等于", []DatabaseCondition{{Column: "score", Operator: "<=", Value: "70"}}, "2,3"},
		{"IN", []DatabaseCondition{{Column: "id", Operator: "in", Value: "1, 4，2"}}, "1,2,4"},
		{"NOT IN", []DatabaseCondition{{Column: "id", Operator: "not_in", Value: "1,2"}}, "3,4,5"},
		{"LIKE", []DatabaseCondition{{Column: "name", Operator: "like", Value: "%张%"}}, "1,3"},
		{"NOT LIKE", []DatabaseCondition{{Column: "name", Operator: "not_like", Value: "%张%"}}, "2,5"},
		{"为空", []DatabaseCondition{{Column: "name", Operator: "is_null"}}, "4"},
		{"不为空", []DatabaseCondition{{Column: "score", Operator: "is_not_null"}}, "1,2,3,4"},
		{"多条件 AND", []DatabaseCondition{{Column: "status", Operator: "=", Value: "open"}, {Column: "score", Operator: ">=", Value: "80"}}, "1,4"},
		{"未选中的列作筛选", []DatabaseCondition{{Column: "status", Operator: "=", Value: "closed"}}, "2,5"},
	}
	for _, item := range cases {
		rows, truncated, issues, err := FetchRows(ctx, sourceWith(item.conditions...), nil)
		if err != nil || truncated || len(issues) > 0 {
			t.Fatalf("%s: rows=%d truncated=%v issues=%v err=%v", item.name, len(rows), truncated, issues, err)
		}
		ids := make([]string, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.Cells["id"])
		}
		if got := strings.Join(ids, ","); got != item.wantIDs {
			t.Fatalf("%s: got ids %q, want %q", item.name, got, item.wantIDs)
		}
	}
}
