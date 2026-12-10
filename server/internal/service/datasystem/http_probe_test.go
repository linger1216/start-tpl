package datasystem

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbeHTTPSourceInfersParams(t *testing.T) {
	var seen string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"rows":[
			{"deviceId":"SB-1","name":"一号","meta":{"floor":"1"},"updated_at":"2026-12-01 09:00:00"},
			{"deviceId":"SB-2","name":"二号","meta":{"floor":"2"},"updated_at":"2026-12-01 10:00:00"}
		]}}`))
	}))
	defer server.Close()

	probe, err := ProbeHTTPSource(context.Background(), &HTTPSource{
		URL:            server.URL + "/devices?page=9&pageSize=999&startTime=old&endTime=old&tenant=t1",
		Method:         "GET",
		PageParam:      "page",
		PageSizeParam:  "pageSize",
		PageSize:       20,
		StartTimeParam: "startTime",
		EndTimeParam:   "endTime",
		WindowMinutes:  60,
		WindowColumn:   "updated_at",
		KeyColumn:      "deviceId",
	})
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if probe.Error != "" {
		t.Fatalf("unexpected error: %s", probe.Error)
	}
	if probe.Status != http.StatusOK || probe.RowCount != 2 {
		t.Fatalf("status=%d rows=%d", probe.Status, probe.RowCount)
	}
	if probe.RowsPath != "data.rows" {
		t.Fatalf("rowsPath=%q", probe.RowsPath)
	}
	if probe.PageParam != "page" || probe.PageSizeParam != "pageSize" ||
		probe.StartTimeParam != "startTime" || probe.EndTimeParam != "endTime" {
		t.Fatalf("params=%q/%q/%q/%q", probe.PageParam, probe.PageSizeParam, probe.StartTimeParam, probe.EndTimeParam)
	}
	if probe.WindowColumn != "updated_at" || probe.KeyColumn != "deviceId" {
		t.Fatalf("columns=%q/%q", probe.WindowColumn, probe.KeyColumn)
	}
	fields := strings.Join(probe.Fields, ",")
	if !strings.Contains(fields, "meta.floor") || !strings.Contains(fields, "name") {
		t.Fatalf("fields=%s", fields)
	}
	if len(probe.Rows) != 2 || probe.Rows[0]["name"] != "一号" {
		t.Fatalf("rows=%v", probe.Rows)
	}
	// 地址里的示例分页/时间值要被覆盖,而不是追加成重复键。
	if strings.Contains(seen, "page=9") || strings.Contains(seen, "pageSize=999") || strings.Contains(seen, "startTime=old") {
		t.Fatalf("query not replaced: %s", seen)
	}
	if !strings.Contains(seen, "page=1") || !strings.Contains(seen, "pageSize=20") || !strings.Contains(seen, "tenant=t1") {
		t.Fatalf("query=%s", seen)
	}
}

func TestProbeHTTPSourceKeepsBodyOnBadJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html>not json</html>`))
	}))
	defer server.Close()

	probe, err := ProbeHTTPSource(context.Background(), &HTTPSource{URL: server.URL})
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if probe.Status != http.StatusOK {
		t.Fatalf("status=%d", probe.Status)
	}
	if probe.Error == "" || !strings.Contains(probe.Body, "not json") {
		t.Fatalf("err=%q body=%q", probe.Error, probe.Body)
	}
}

func TestProbeHTTPSourceFallsBackFromWrongRowsPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"list":[{"id":1,"updated_at":"2026-12-01 09:00:00"}]}`))
	}))
	defer server.Close()

	probe, err := ProbeHTTPSource(context.Background(), &HTTPSource{URL: server.URL, RowsPath: "data.rows"})
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if probe.RowsPath != "list" || probe.RowCount != 1 {
		t.Fatalf("rowsPath=%q rows=%d err=%q", probe.RowsPath, probe.RowCount, probe.Error)
	}
	if probe.KeyColumn != "id" {
		t.Fatalf("key=%q", probe.KeyColumn)
	}
}

func TestProbeHTTPSourceRequiresURL(t *testing.T) {
	if _, err := ProbeHTTPSource(context.Background(), &HTTPSource{}); err == nil {
		t.Fatal("want error for empty url")
	}
}

func TestProbeHTTPSourceRetriesWithoutPastedWindow(t *testing.T) {
	var queries []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.RawQuery)
		// 带窗口参数时一行没有;去掉后才能拿到数据。
		if r.URL.Query().Get("startTime") != "" {
			_, _ = w.Write([]byte(`{"data":{"rows":[]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"rows":[{"id":1,"updated_at":"2026-12-01 09:00:00"}]}}`))
	}))
	defer server.Close()

	probe, err := ProbeHTTPSource(context.Background(), &HTTPSource{
		URL: server.URL + "/?page=1&pageSize=200&startTime=2026-12-10%2013:18:46&endTime=2026-12-10",
	})
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if probe.Error != "" || probe.RowCount != 1 || probe.RowsPath != "data.rows" {
		t.Fatalf("err=%q rows=%d path=%q", probe.Error, probe.RowCount, probe.RowsPath)
	}
	if len(queries) != 2 || strings.Contains(queries[1], "startTime") || strings.Contains(queries[1], "endTime") {
		t.Fatalf("queries=%v", queries)
	}
	if strings.Contains(probe.URL, "startTime") {
		t.Fatalf("url=%q", probe.URL)
	}
}
