package datasystem_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"stacktpl/server/internal/library/ids"
)

func TestDataSubjectFieldFilters(t *testing.T) {
	base, tokens := startDataSystemTest(t)
	admin := tokens[0]
	request := func(method, path string, input any, want int) map[string]any {
		t.Helper()
		var body io.Reader
		if input != nil {
			data, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			body = bytes.NewReader(data)
		}
		req, err := http.NewRequestWithContext(t.Context(), method, base+path, body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Access-Token", admin)
		res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var envelope struct {
			Code    int            `json:"code"`
			Message string         `json:"message"`
			Data    map[string]any `json:"data"`
		}
		if err = json.NewDecoder(res.Body).Decode(&envelope); err != nil || res.StatusCode != want {
			t.Fatalf("%s %s: HTTP %d, code %d, %s, %v (want %d)", method, path, res.StatusCode, envelope.Code, envelope.Message, err, want)
		}
		return envelope.Data
	}
	create := func(path string, input map[string]any) string {
		t.Helper()
		result := request(http.MethodPost, path, input, http.StatusOK)
		id, _ := result["id"].(string)
		if id == "" {
			t.Fatalf("%s missing ID: %#v", path, result)
		}
		t.Cleanup(func() {
			if err := deleteDataSystemTestRow(t, path, id); err != nil {
				t.Errorf("cleanup %s: %v", path, err)
			}
		})
		return id
	}

	subjectType := "filter-" + ids.New()[:8]
	create("/data-subject-types", map[string]any{
		"code": subjectType, "name": "筛选测试",
		"fields": []map[string]any{
			{"key": "qu", "label": "区", "type": "text", "fixed": true},
			{"key": "ok", "label": "启用", "type": "boolean", "fixed": true},
			{"key": "tags", "label": "标签", "type": "array", "fixed": true},
			{"key": "num", "label": "数字", "type": "number", "fixed": true},
		},
	})
	attr := func(fieldType string, value any) map[string]any {
		return map[string]any{"type": fieldType, "value": value}
	}
	create("/data-subjects", map[string]any{
		"subjectType": subjectType, "status": 1, "attrs": map[string]any{
			"qu": attr("text", "A"), "ok": attr("boolean", true),
			"tags": attr("array", []string{"x", "y"}), "num": attr("number", 1),
			"extra": attr("text", "扩展"),
		},
	})
	create("/data-subjects", map[string]any{
		"subjectType": subjectType, "status": 1, "attrs": map[string]any{
			"qu": attr("text", "B"), "ok": attr("boolean", false),
			"tags": attr("array", []string{"z"}), "num": attr("number", 2),
		},
	})
	create("/data-subjects", map[string]any{
		"subjectType": subjectType, "status": 1, "attrs": map[string]any{
			"qu": attr("text", "A"), "ok": attr("boolean", true),
			"tags": attr("array", []string{"z", "w"}), "num": attr("number", 2),
		},
	})

	options := request(http.MethodGet, "/data-subjects/filter-options?subjectType="+url.QueryEscape(subjectType), nil, http.StatusOK)
	fields, _ := options["fields"].([]any)
	valuesByKey := map[string]map[string]bool{}
	for _, raw := range fields {
		field, _ := raw.(map[string]any)
		key, _ := field["key"].(string)
		values := map[string]bool{}
		for _, v := range field["values"].([]any) {
			values[fmt.Sprint(v)] = true
		}
		valuesByKey[key] = values
	}
	for key, want := range map[string][]string{
		"qu": {"A", "B"}, "ok": {"true", "false"}, "tags": {"x", "y", "z", "w"}, "extra": {"扩展"},
	} {
		for _, value := range want {
			if !valuesByKey[key][value] {
				t.Fatalf("options[%s] missing %q: %#v", key, value, valuesByKey[key])
			}
		}
	}

	count := func(filters []map[string]string) float64 {
		t.Helper()
		encoded, err := json.Marshal(filters)
		if err != nil {
			t.Fatal(err)
		}
		result := request(http.MethodGet,
			"/data-subjects?subjectType="+url.QueryEscape(subjectType)+"&filters="+url.QueryEscape(string(encoded)),
			nil, http.StatusOK)
		total, _ := result["total"].(float64)
		return total
	}
	cases := []struct {
		name    string
		filters []map[string]string
		want    float64
	}{
		{"文本相等", []map[string]string{{"field": "qu", "type": "text", "value": "A"}}, 2},
		{"布尔", []map[string]string{{"field": "ok", "type": "boolean", "value": "false"}}, 1},
		{"数组包含", []map[string]string{{"field": "tags", "type": "array", "value": "x"}}, 1},
		{"数字", []map[string]string{{"field": "num", "type": "number", "value": "2"}}, 2},
		{"多条件同时满足", []map[string]string{
			{"field": "qu", "type": "text", "value": "A"},
			{"field": "tags", "type": "array", "value": "z"},
		}, 1},
		{"扩展字段", []map[string]string{{"field": "extra", "type": "text", "value": "扩展"}}, 1},
	}
	for _, tc := range cases {
		if got := count(tc.filters); got != tc.want {
			t.Fatalf("%s: total=%v, want %v", tc.name, got, tc.want)
		}
	}
	request(http.MethodGet,
		"/data-subjects?subjectType="+url.QueryEscape(subjectType)+"&filters="+url.QueryEscape(`[{"field":"qu","type":"text","value":""}]`),
		nil, http.StatusBadRequest)
}
