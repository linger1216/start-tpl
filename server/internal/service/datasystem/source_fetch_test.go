package datasystem

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestValidateSourceByType(t *testing.T) {
	fields := []SourceField{{Key: "xing_ming", Label: "姓名"}}
	cases := []struct {
		name       string
		sourceType string
		config     SourceConfig
		wantErr    string
	}{
		{"excel ok", SourceTypeExcel, SourceConfig{Excel: &ExcelSource{Sheet: "Sheet1", HeaderRow: 1, DataStartRow: 2}, Fields: fields}, ""},
		{"excel no sheet", SourceTypeExcel, SourceConfig{Excel: &ExcelSource{HeaderRow: 1, DataStartRow: 2}, Fields: fields}, "请选择工作表"},
		{"http ok", SourceTypeHTTP, SourceConfig{Fields: fields, HTTP: &HTTPSource{URL: "https://example.com/rows", Method: "GET"}}, ""},
		{"http no url", SourceTypeHTTP, SourceConfig{Fields: fields, HTTP: &HTTPSource{Method: "GET"}}, "请填写接口地址"},
		{"http bad scheme", SourceTypeHTTP, SourceConfig{Fields: fields, HTTP: &HTTPSource{URL: "file:///etc/passwd"}}, "只支持 http 或 https"},
		{"http bad method", SourceTypeHTTP, SourceConfig{Fields: fields, HTTP: &HTTPSource{URL: "https://example.com", Method: "PUT"}}, "只支持 GET 或 POST"},
		{"db ok", SourceTypeDatabase, SourceConfig{Fields: fields, Database: &DatabaseSource{
			Type: "mysql", Host: "127.0.0.1", Port: 3306, Name: "db", User: "u", Table: "t",
		}}, ""},
		{"db other driver", SourceTypeDatabase, SourceConfig{Fields: fields, Database: &DatabaseSource{
			Type: "pgsql", Host: "127.0.0.1", Port: 5432, Name: "db", User: "u", Table: "t",
		}}, "数据库只支持 mysql"},
		{"db order injection", SourceTypeDatabase, SourceConfig{Fields: fields, Database: &DatabaseSource{
			Type: "mysql", Host: "h", Port: 3306, Name: "db", User: "u", Table: "t", OrderBy: "id; drop table x",
		}}, "排序规则"},
		{"db condition ok", SourceTypeDatabase, SourceConfig{Fields: fields, Database: &DatabaseSource{
			Type: "mysql", Host: "h", Port: 3306, Name: "db", User: "u", Table: "t",
			Conditions: []DatabaseCondition{{Column: "status", Operator: "=", Value: "1"}, {Column: "name", Operator: "like", Value: "%张%"}, {Column: "id", Operator: "in", Value: "1,2"}, {Column: "deleted_at", Operator: "is_null"}},
		}}, ""},
		{"db condition bad column", SourceTypeDatabase, SourceConfig{Fields: fields, Database: &DatabaseSource{
			Type: "mysql", Host: "h", Port: 3306, Name: "db", User: "u", Table: "t",
			Conditions: []DatabaseCondition{{Column: "status; drop table x", Operator: "=", Value: "1"}},
		}}, "字段只能包含"},
		{"db condition bad operator", SourceTypeDatabase, SourceConfig{Fields: fields, Database: &DatabaseSource{
			Type: "mysql", Host: "h", Port: 3306, Name: "db", User: "u", Table: "t",
			Conditions: []DatabaseCondition{{Column: "status", Operator: "==", Value: "1"}},
		}}, "操作符无效"},
		{"db condition missing value", SourceTypeDatabase, SourceConfig{Fields: fields, Database: &DatabaseSource{
			Type: "mysql", Host: "h", Port: 3306, Name: "db", User: "u", Table: "t",
			Conditions: []DatabaseCondition{{Column: "status", Operator: "=", Value: "  "}},
		}}, "值不能为空"},
		{"db condition empty in", SourceTypeDatabase, SourceConfig{Fields: fields, Database: &DatabaseSource{
			Type: "mysql", Host: "h", Port: 3306, Name: "db", User: "u", Table: "t",
			Conditions: []DatabaseCondition{{Column: "id", Operator: "in", Value: " , ，"}},
		}}, "值不能为空"},
		{"no fields", SourceTypeExcel, SourceConfig{Excel: &ExcelSource{Sheet: "Sheet1", HeaderRow: 1, DataStartRow: 2}}, "请选择 1 至"},
	}
	for _, item := range cases {
		err := ValidateSource(item.sourceType, item.config)
		switch {
		case item.wantErr == "" && err != nil:
			t.Fatalf("%s: 期望通过,得到 %v", item.name, err)
		case item.wantErr != "" && (err == nil || !strings.Contains(err.Error(), item.wantErr)):
			t.Fatalf("%s: 期望包含 %q,得到 %v", item.name, item.wantErr, err)
		}
	}
}

func TestFetchHTTPRows(t *testing.T) {
	body := `{"data":{"rows":[{"name":"张三","phone":"13800138000"},{"name":"","phone":"13900139000"}]}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	source := Source{
		SourceType: SourceTypeHTTP,
		Config: SourceConfig{
			HTTP:   &HTTPSource{URL: server.URL, Method: "GET", Token: "secret", RowsPath: "data.rows"},
			Fields: []SourceField{{Key: "name", Label: "姓名"}, {Key: "phone", Label: "手机号"}},
		},
	}
	items, _, issues, err := FetchRows(t.Context(), source, nil)
	if err != nil {
		t.Fatalf("取数失败: %v", err)
	}
	rows := make([]map[string]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, item.Cells)
	}
	if len(rows) != 2 || len(issues) != 0 {
		t.Fatalf("拿到 %d 行 / %d 个问题,期望 2 / 0", len(rows), len(issues))
	}
	if rows[0]["name"] != "张三" || rows[0]["phone"] != "13800138000" {
		t.Fatalf("首行内容不对: %#v", rows[0])
	}
	// 空值不写入,治理会按「源值为空」处理。
	if _, ok := rows[1]["name"]; ok {
		t.Fatalf("空字段不应写入: %#v", rows[1])
	}
}

func TestFetchHTTPRowsRejectsNonArray(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"rows":{"a":1}}`))
	}))
	defer server.Close()
	source := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{
		HTTP: &HTTPSource{URL: server.URL, Method: "GET"}, Fields: []SourceField{{Key: "a", Label: "a"}},
	}}
	if _, _, _, err := FetchRows(t.Context(), source, nil); err == nil || !strings.Contains(err.Error(), "应为数组") {
		t.Fatalf("期望数组校验失败,得到 %v", err)
	}
}

func TestFetchHTTPRowsRejectsBadToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	source := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{
		HTTP: &HTTPSource{URL: server.URL, Token: "wrong"}, Fields: []SourceField{{Key: "a", Label: "a"}},
	}}
	if _, _, _, err := FetchRows(t.Context(), source, nil); err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("期望状态码报错,得到 %v", err)
	}
}

func TestLocateRows(t *testing.T) {
	var payload any
	if err := json.Unmarshal([]byte(`{"a":{"b":{"c":[1,2]}}}`), &payload); err != nil {
		t.Fatal(err)
	}
	rows, err := locateRows(payload, "a.b.c")
	if err != nil || len(rows) != 2 {
		t.Fatalf("点路径下钻失败: %v %v", rows, err)
	}
	if _, err = locateRows(payload, "a.missing"); err == nil {
		t.Fatal("缺失路径应当报错")
	}
}

func TestNextSyncTimeManual(t *testing.T) {
	if next, err := nextSyncTime(&SyncSchedule{Mode: "manual"}, time.Now()); err != nil || next != nil {
		t.Fatalf("手动模式应不排期: %v %v", next, err)
	}
	next, err := nextSyncTime(&SyncSchedule{Mode: "interval", IntervalSeconds: 60}, time.Now())
	if err != nil {
		t.Fatalf("间隔模式应算出下次时间: %v", err)
	}
	if next == nil || !next.Time.After(time.Now()) {
		t.Fatalf("下次时间应在将来: %v", next)
	}
}

func TestMaskSourceCredentials(t *testing.T) {
	config := SourceConfig{
		HookToken: "hook-secret",
		HTTP:      &HTTPSource{Token: "api-secret"},
		Database:  &DatabaseSource{Password: "db-secret"},
	}
	maskSourceCredentials(&config)
	if config.HookToken != "" || config.HTTP.Token != maskedCredential || config.Database.Password != maskedCredential {
		t.Fatalf("凭据未打码: %#v", config)
	}
}

func TestHTTPWindowPagination(t *testing.T) {
	var starts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		starts = append(starts, r.URL.Query().Get("start"))
		page := r.URL.Query().Get("page")
		rows := []map[string]any{{"id": "1", "ts": "2026-12-01 10:00:00", "name": "甲"}, {"id": "2", "ts": "2026-12-01 11:00:00", "name": "乙"}}
		if page != "1" {
			rows = []map[string]any{{"id": "3", "ts": "2026-12-01 12:00:00", "name": "丙"}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"rows": rows})
	}))
	defer server.Close()

	source := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{
		HTTP: &HTTPSource{
			URL: server.URL, RowsPath: "rows", PageParam: "page", PageSizeParam: "size", PageStart: 1, PageSize: 2, MaxPages: 5,
			StartTimeParam: "start", EndTimeParam: "end", TimeFormat: "datetime",
			WindowColumn: "ts", KeyColumn: "id", WindowMinutes: 60,
		},
		Fields: []SourceField{{Key: "xing_ming", Label: "name"}},
	}}
	win := timeWindow{From: time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local), To: time.Date(2026, 12, 1, 12, 0, 0, 0, time.Local)}
	rows, truncated, issues, err := FetchRows(context.Background(), source, &win)
	if err != nil || len(issues) != 0 || truncated {
		t.Fatalf("rows=%d issues=%v truncated=%v err=%v", len(rows), issues, truncated, err)
	}
	if len(rows) != 3 || rows[0].At.Hour() != 10 || rows[2].At.Hour() != 12 {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if rows[0].Key != "1" {
		t.Fatalf("key = %q", rows[0].Key)
	}
	if len(starts) == 0 || starts[0] != "2026-12-01 09:00:00" {
		t.Fatalf("window param not sent: %v", starts)
	}
}

func TestFetchHTTPFullInitKeepsWindowMeta(t *testing.T) {
	var queries []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		_ = json.NewEncoder(w).Encode(map[string]any{"rows": []map[string]any{{"id": 7, "ts": "2026-12-01 10:00:00", "name": "甲"}}})
	}))
	defer server.Close()

	source := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{
		HTTP: &HTTPSource{
			URL: server.URL, RowsPath: "rows", TimeFormat: "datetime",
			StartTimeParam: "start", EndTimeParam: "end",
			WindowColumn: "ts", KeyColumn: "id", WindowMinutes: 60,
		},
		Fields: []SourceField{{Key: "name", Label: "姓名"}},
	}}
	rows, truncated, issues, err := FetchRows(context.Background(), source, nil)
	if err != nil || len(issues) != 0 || truncated || len(rows) != 1 {
		t.Fatalf("rows=%d issues=%v truncated=%v err=%v", len(rows), issues, truncated, err)
	}
	// 全量首轮不带窗口参数,但仍要记下时间和唯一键,下一轮增量才能接上。
	if len(queries) == 0 || strings.Contains(queries[0], "start=") {
		t.Fatalf("full fetch should not send window: %v", queries)
	}
	if rows[0].Key != "7" || rows[0].At.Hour() != 10 {
		t.Fatalf("meta lost: %+v", rows[0])
	}
}

func TestFetchHTTPFullStartRange(t *testing.T) {
	var query string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(map[string]any{"rows": []map[string]any{{"id": 1, "ts": "2026-12-01 10:00:00"}}})
	}))
	defer server.Close()

	source := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{
		HTTP: &HTTPSource{
			URL: server.URL, RowsPath: "rows", TimeFormat: "datetime",
			StartTimeParam: "start", EndTimeParam: "end",
			WindowColumn: "ts", KeyColumn: "id", WindowMinutes: 60,
			FullStart: "2020-01-01 00:00:00",
		},
		Fields: []SourceField{{Key: "ts", Label: "时间"}},
	}}
	if _, _, _, err := FetchRows(context.Background(), source, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "start=2020-01-01") {
		t.Fatalf("full start not sent: %s", query)
	}
}

func TestParseWindowTime(t *testing.T) {
	if _, ok := parseWindowTime("2026-12-01 10:00:00", "datetime"); !ok {
		t.Fatal("datetime should parse")
	}
	if _, ok := parseWindowTime("1796000000", "unix"); !ok {
		t.Fatal("unix should parse")
	}
	if _, ok := parseWindowTime("1796000000000", "unix_ms"); !ok {
		t.Fatal("unix_ms should parse")
	}
	if _, ok := parseWindowTime("不是时间", "datetime"); ok {
		t.Fatal("garbage should not parse")
	}
}

func TestValidateWindowConfig(t *testing.T) {
	base := SourceConfig{Fields: []SourceField{{Key: "xing_ming", Label: "name"}}}
	httpConfig := func(config HTTPSource) error {
		config.URL = "http://example.com"
		item := base
		item.HTTP = &config
		return ValidateSource(SourceTypeHTTP, item)
	}
	if err := httpConfig(HTTPSource{WindowColumn: "ts", StartTimeParam: "start", KeyColumn: "id", WindowMinutes: 60}); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if err := httpConfig(HTTPSource{WindowColumn: "ts", KeyColumn: "id", WindowMinutes: 60}); err == nil || !strings.Contains(err.Error(), "开始时间参数") {
		t.Fatalf("want start param error, got %v", err)
	}
	if err := httpConfig(HTTPSource{WindowColumn: "ts", StartTimeParam: "start", KeyColumn: "id", WindowMinutes: 1}); err == nil || !strings.Contains(err.Error(), "同步窗口") {
		t.Fatalf("want window error, got %v", err)
	}
	item := base
	item.Database = &DatabaseSource{Type: "mysql", Host: "h", Port: 3306, Name: "n", User: "u", Table: "t", WindowColumn: "updated at", KeyColumn: "id", WindowMinutes: 60}
	if err := ValidateSource(SourceTypeDatabase, item); err == nil || !strings.Contains(err.Error(), "时间列") {
		t.Fatalf("want column error, got %v", err)
	}
}
