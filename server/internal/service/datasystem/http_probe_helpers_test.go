package datasystem

import (
	"encoding/json"
	"strings"
	"testing"
)

// 校验数据行探测优先选择名称像数据行的对象数组，同分时取层级更浅的。
func TestDetectRowsPrefersRowNamedArrays(t *testing.T) {
	rowsPayload := map[string]any{
		"data":   map[string]any{"rows": []any{map[string]any{"id": "1"}}},
		"others": []any{map[string]any{"id": "2"}},
	}
	path, records, ok := detectRows(rowsPayload)
	if !ok || path != "data.rows" || len(records) != 1 {
		t.Fatalf("应优先选择 rows 路径: path=%q records=%v ok=%v", path, records, ok)
	}

	tiePayload := map[string]any{
		"data":  map[string]any{"rows": []any{map[string]any{"id": "1"}}},
		"items": []any{map[string]any{"id": "2"}},
	}
	path, records, ok = detectRows(tiePayload)
	if !ok || path != "items" || len(records) != 1 {
		t.Fatalf("同分应取更浅的 items: path=%q records=%v ok=%v", path, records, ok)
	}
}

// 校验数据行探测在同分同层时回退到按字典序遍历的浅层对象数组，并忽略标量和空数组。
func TestDetectRowsFallsBackToShallowestArray(t *testing.T) {
	payload := map[string]any{
		"a":      []any{map[string]any{"id": "1"}},
		"nested": map[string]any{"deep": []any{map[string]any{"id": "2"}}},
	}
	path, records, ok := detectRows(payload)
	if !ok || path != "a" || len(records) != 1 {
		t.Fatalf("应选择最浅的对象数组: path=%q records=%v ok=%v", path, records, ok)
	}
	if _, _, ok = detectRows(map[string]any{
		"nums":  []any{1, 2},
		"empty": []any{},
		"rows":  []any{},
		"text":  "x",
	}); ok {
		t.Fatal("没有对象数组时应返回 false")
	}
	if _, _, ok = detectRows([]any{}); ok {
		t.Fatal("空根数组应返回 false")
	}
}

// 校验查询参数识别按每页条数优先、再识别页码与起止时间参数。
func TestDetectQueryParamsFindsPagingAndWindowNames(t *testing.T) {
	pageParam, pageSizeParam, startParam, endParam := detectQueryParams(
		"https://example.com/api?pageSize=10&page=2&startTime=1&endTime=2&tenant=a")
	if pageParam != "page" || pageSizeParam != "pageSize" || startParam != "startTime" || endParam != "endTime" {
		t.Fatalf("识别结果错误: %q %q %q %q", pageParam, pageSizeParam, startParam, endParam)
	}
	pageParam, pageSizeParam, startParam, endParam = detectQueryParams("https://example.com/api?per_page=20&pageno=3&from=1&to=9")
	if pageParam != "pageno" || pageSizeParam != "per_page" || startParam != "from" || endParam != "to" {
		t.Fatalf("别名识别错误: %q %q %q %q", pageParam, pageSizeParam, startParam, endParam)
	}
	pageParam, pageSizeParam, startParam, endParam = detectQueryParams("https://example.com/api?tenant=a")
	if pageParam != "" || pageSizeParam != "" || startParam != "" || endParam != "" {
		t.Fatalf("无关参数不应被识别: %q %q %q %q", pageParam, pageSizeParam, startParam, endParam)
	}
}

// 校验探测字段展开嵌套对象为点路径，样例行把值转成文本。
func TestProbeFieldsAndSampleRowsFlattenNestedObjects(t *testing.T) {
	records := []any{
		map[string]any{
			"id": "1", "name": "甲",
			"meta": map[string]any{"floor": json.Number("2")},
			"tags": []any{"a", "b"},
		},
	}
	fields := probeFields(records)
	if strings.Join(fields, ",") != "id,meta.floor,name,tags" {
		t.Fatalf("字段展开错误: %v", fields)
	}
	rows := probeSampleRows(records)
	if len(rows) != 1 || rows[0]["id"] != "1" || rows[0]["meta.floor"] != "2" || rows[0]["tags"] != `["a","b"]` {
		t.Fatalf("样例行展开错误: %#v", rows)
	}
	if samples := probeSampleRows([]any{"not-object", map[string]any{"id": "3"}}); len(samples) != 1 || samples[0]["id"] != "3" {
		t.Fatalf("非对象行应跳过: %#v", samples)
	}
}

// 校验时间列与唯一列探测按偏好顺序选择，并避开布尔有效性字段。
func TestDetectWindowAndKeyColumnsPreferKnownNames(t *testing.T) {
	fields := []string{"meta.created_at", "meta.device_id", "name"}
	if got := detectWindowColumn(fields); got != "meta.created_at" {
		t.Fatalf("时间列探测错误: %q", got)
	}
	if got := detectKeyColumn(fields); got != "meta.device_id" {
		t.Fatalf("唯一列探测错误: %q", got)
	}
	if got := detectWindowColumn([]string{"name", "value"}); got != "" {
		t.Fatalf("没有时间列应返回空串: %q", got)
	}
	if got := detectKeyColumn([]string{"is_valid", "created_date"}); got != "" {
		t.Fatalf("有效性字段不应被当作唯一列: %q", got)
	}
	if got := detectWindowColumn([]string{"meta.update_time"}); got != "meta.update_time" {
		t.Fatalf("更新时间列应优先识别: %q", got)
	}
}

// 校验路径末段、按字符截断和查询参数剥离等文本辅助逻辑。
func TestTruncateRunesLastSegmentAndStripQueryParams(t *testing.T) {
	if got := truncateRunes("张三李四", 2); got != "张三…" {
		t.Fatalf("按字符截断结果错误: %q", got)
	}
	if got := truncateRunes("abc", 3); got != "abc" {
		t.Fatalf("未超长不应追加省略号: %q", got)
	}
	if lastSegment("a.b.c") != "c" || lastSegment("c") != "c" {
		t.Fatal("路径末段取值错误")
	}
	stripped := stripQueryParams("https://example.com/api?start=a&keep=1&end=b", "start", "end", "")
	parsed := strings.Contains(stripped, "keep=1") && !strings.Contains(stripped, "start=") && !strings.Contains(stripped, "end=")
	if !parsed {
		t.Fatalf("查询参数剥离错误: %s", stripped)
	}
	payload := map[string]any{"data": map[string]any{"rows": []any{map[string]any{"a": 1}}}}
	records, path, ok := probeRecords(payload, "data.rows")
	if !ok || path != "data.rows" || len(records) != 1 {
		t.Fatalf("给定路径应直接命中: path=%q records=%v ok=%v", path, records, ok)
	}
	records, path, ok = probeRecords(payload, "wrong.path")
	if !ok || path != "data.rows" || len(records) != 1 {
		t.Fatalf("路径失效应回退探测: path=%q records=%v ok=%v", path, records, ok)
	}
	records, path, ok = probeRecords([]any{map[string]any{"a": 1}}, "")
	if !ok || path != "" || len(records) != 1 {
		t.Fatalf("根数组应直接返回: path=%q records=%v ok=%v", path, records, ok)
	}
}
