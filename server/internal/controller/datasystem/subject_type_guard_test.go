package datasystem_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
)

func TestDataSubjectTypeGuardsAndKeywordSearch(t *testing.T) {
	base, tokens := startDataSystemTest(t)
	admin := tokens[0]
	request := func(method, path string, input any, want int) (map[string]any, string) {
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
		return envelope.Data, envelope.Message
	}
	create := func(path string, input map[string]any) map[string]any {
		t.Helper()
		result, _ := request(http.MethodPost, path, input, http.StatusOK)
		id, _ := result["id"].(string)
		if id != "" {
			t.Cleanup(func() {
				if err := deleteDataSystemTestRow(t, path, id); err != nil {
					t.Errorf("cleanup %s: %v", path, err)
				}
			})
		}
		return result
	}
	suffix := ids.New()[:8]
	typeA, typeB, typeC := "guard-"+suffix, "dup-"+suffix, "other-"+suffix
	fields := []map[string]any{{
		"key": "code", "label": "编码", "type": "text", "fixed": true,
	}, {
		"key": "note", "label": "备注", "type": "text", "fixed": true,
	}}
	createdA := create("/data-subject-types", map[string]any{"code": typeA, "name": "守卫测试", "fields": fields})
	create("/data-subject-types", map[string]any{"code": typeB, "name": "重复码", "fields": []any{}})
	createdC := create("/data-subject-types", map[string]any{"code": typeC, "name": "无映射", "fields": []any{}})
	idA, _ := createdA["id"].(string)
	idC, _ := createdC["id"].(string)

	mappingID := ids.New()
	if _, err := dao.DataMapping.Ctx(t.Context()).Data(do.DataMapping{
		Id: mappingID, PipelineId: "pipeline-" + suffix, Name: "引用测试映射",
		TargetSubjectType: typeA, MappingJson: `{"matchStrategies":[],"fieldMap":{"note":{"from":["x"]}}}`,
		Status: 1, CreatedBy: "test", UpdatedBy: "test",
	}).Insert(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = dao.DataMapping.Ctx(context.Background()).Where("id", mappingID).Unscoped().Delete()
	})

	// 删除仍被映射引用的字段应被拦截。
	_, message := request(http.MethodPut, "/data-subject-types/"+idA, map[string]any{
		"code": typeA, "name": "守卫测试", "fields": fields[:1],
	}, http.StatusBadRequest)
	if !strings.Contains(message, "note") {
		t.Fatalf("删除被引用字段的提示异常: %s", message)
	}

	// 改类型码时仍被映射引用应拒绝。
	_, message = request(http.MethodPut, "/data-subject-types/"+idA, map[string]any{
		"code": typeC, "name": "守卫测试", "fields": fields,
	}, http.StatusBadRequest)
	if !strings.Contains(message, "数据映射") {
		t.Fatalf("改类型码被映射引用时的提示异常: %s", message)
	}

	// 改成已有类型码应拒绝。
	_, message = request(http.MethodPut, "/data-subject-types/"+idC, map[string]any{
		"code": typeB, "name": "无映射", "fields": []any{},
	}, http.StatusBadRequest)
	if !strings.Contains(message, "已存在") {
		t.Fatalf("重复类型码提示异常: %s", message)
	}

	// 没有任何固定字段的类型，关键字筛选应返回空，不能退化成无过滤。
	createdCSubject := create("/data-subjects", map[string]any{
		"subjectType": typeC, "status": 1,
		"attrs": map[string]any{"code": map[string]any{"type": "text", "label": "编码", "value": "Alpha"}},
	})
	_ = createdCSubject
	noFixed, _ := request(http.MethodGet, "/data-subjects?subjectType="+url.QueryEscape(typeC)+"&page=1&pageSize=10&keyword="+url.QueryEscape("Alpha"), nil, http.StatusOK)
	if total, _ := noFixed["total"].(float64); total != 0 {
		t.Fatalf("无固定字段的类型不应忽略关键字返回全部档案: total=%v", total)
	}

	// 手工建档时属性类型必须与主体类型字段定义一致。
	_, message = request(http.MethodPost, "/data-subjects", map[string]any{
		"subjectType": typeA, "status": 1,
		"attrs": map[string]any{"code": map[string]any{"type": "array", "value": []string{"Alpha"}}},
	}, http.StatusBadRequest)
	if !strings.Contains(message, "文本") {
		t.Fatalf("手工建档类型不一致提示异常: %s", message)
	}

	createdSubject := create("/data-subjects", map[string]any{
		"subjectType": typeA, "status": 1,
		"attrs": map[string]any{
			"code": map[string]any{"type": "text", "label": "编码", "value": "Alpha"},
		},
	})
	subjectID, _ := createdSubject["id"].(string)
	list := func(keyword string) float64 {
		t.Helper()
		data, _ := request(http.MethodGet, "/data-subjects?subjectType="+url.QueryEscape(typeA)+"&page=1&pageSize=10&keyword="+url.QueryEscape(keyword), nil, http.StatusOK)
		total, _ := data["total"].(float64)
		return total
	}
	if got := list("text"); got != 0 {
		t.Fatalf("关键字误命中属性类型对象: total=%v", got)
	}
	if got := list("Alpha"); got != 1 {
		t.Fatalf("关键字未命中字段值: total=%v", got)
	}
	allTypes, _ := request(http.MethodGet, "/data-subjects?page=1&pageSize=10&keyword="+url.QueryEscape("Alpha"), nil, http.StatusOK)
	if total, _ := allTypes["total"].(float64); total != 1 {
		t.Fatalf("未指定类型时关键字应匹配所有类型的固定字段: total=%v", total)
	}

	// 字段类型可以修改；存量文本值由用户打开档案后按新类型保存。
	request(http.MethodPut, "/data-subject-types/"+idA, map[string]any{
		"code": typeA, "name": "守卫测试",
		"fields": []map[string]any{{
			"key": "code", "label": "编码", "type": "array", "fixed": true,
		}, {
			"key": "note", "label": "备注", "type": "text", "fixed": true,
		}},
	}, http.StatusOK)
	_, message = request(http.MethodPut, "/data-subjects/"+subjectID, map[string]any{
		"subjectType": typeA, "status": 1,
		"attrs": map[string]any{
			"code": map[string]any{"type": "array", "label": "编码"},
		},
	}, http.StatusBadRequest)
	if !strings.Contains(message, "请提供新类型的值") {
		t.Fatalf("类型已变化却省略 value 时应拒绝: %s", message)
	}
	request(http.MethodPut, "/data-subjects/"+subjectID, map[string]any{
		"subjectType": typeA, "status": 1,
		"attrs": map[string]any{
			"code": map[string]any{"type": "array", "label": "编码", "value": []string{"Alpha"}},
		},
	}, http.StatusOK)
	record, err := dao.DataSubject.Ctx(t.Context()).Where("id", subjectID).One()
	if err != nil {
		t.Fatal(err)
	}
	var attrs map[string]struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal([]byte(record["attrs_json"].String()), &attrs); err != nil || attrs["code"].Type != "array" {
		t.Fatalf("档案类型未按新定义保存: %s (%v)", record["attrs_json"].String(), err)
	}

	// 标量字段清空时前端会提交 null，后端应允许保存为空而不是校验失败。
	typeD := "clear-" + suffix
	createdD := create("/data-subject-types", map[string]any{
		"code": typeD, "name": "清空测试",
		"fields": []map[string]any{
			{"key": "num", "label": "数量", "type": "number", "fixed": true},
			{"key": "day", "label": "日期", "type": "date", "fixed": true},
			{"key": "active", "label": "启用", "type": "boolean", "fixed": true},
		},
	})
	_ = createdD
	createdClear := create("/data-subjects", map[string]any{
		"subjectType": typeD, "status": 1,
		"attrs": map[string]any{
			"num":    map[string]any{"type": "number", "label": "数量", "value": 2},
			"day":    map[string]any{"type": "date", "label": "日期", "value": "2026-01-02 00:00:00"},
			"active": map[string]any{"type": "boolean", "label": "启用", "value": true},
		},
	})
	clearID, _ := createdClear["id"].(string)
	request(http.MethodPut, "/data-subjects/"+clearID, map[string]any{
		"subjectType": typeD, "status": 1,
		"attrs": map[string]any{
			"num":    map[string]any{"type": "number", "label": "数量", "value": nil},
			"day":    map[string]any{"type": "date", "label": "日期", "value": nil},
			"active": map[string]any{"type": "boolean", "label": "启用", "value": nil},
		},
	}, http.StatusOK)
	cleared, err := dao.DataSubject.Ctx(t.Context()).Where("id", clearID).One()
	if err != nil {
		t.Fatal(err)
	}
	var clearedAttrs map[string]struct {
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal([]byte(cleared["attrs_json"].String()), &clearedAttrs); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"num", "day", "active"} {
		if strings.TrimSpace(string(clearedAttrs[key].Value)) != "null" {
			t.Fatalf("字段 %s 未按 null 清空: %s", key, clearedAttrs[key].Value)
		}
	}
}
