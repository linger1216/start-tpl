package bi

import (
	"context"
	"errors"
	"strings"
	"testing"

	"stacktpl/server/internal/model/bi"
)

func compatMetric(id, name string, groups ...bi.MetricGroup) Metric {
	return Metric{ResourceMeta: ResourceMeta{ID: id, Name: name}, Config: bi.MetricConfig{Groups: groups}}
}

func compatMetricPointer(metric Metric) *Metric {
	return &metric
}

func compatColumns(metricIDs ...string) []bi.SheetColumnConfig {
	columns := make([]bi.SheetColumnConfig, 0, len(metricIDs))
	for _, id := range metricIDs {
		columns = append(columns, bi.SheetColumnConfig{
			ID: "col-" + id, Label: id, Mode: "metric", Data: map[string]any{"id": id},
		})
	}
	return columns
}

func runCompat(newMetric Metric, existingMetric *Metric, context CompatContext) bi.SheetCompatResult {
	return checkMetricCompat(newMetric, existingMetric, context)
}

func TestCheckMetricCompatNoExisting(t *testing.T) {
	result := runCompat(compatMetric("m2", "新"), nil, CompatContext{})
	if !result.OK {
		t.Fatalf("无现有列应放行: %+v", result)
	}
}

func TestLoadCompatExistingMetricSelectsFirstAvailable(t *testing.T) {
	newMetric := compatMetric("m2", "新")
	columns := []bi.SheetColumnConfig{
		{ID: "col-text", Mode: "text"},
		{ID: "col-empty", Mode: "metric", Data: map[string]any{}},
		{ID: "col-missing", Mode: "metric", Data: map[string]any{"id": "m-missing"}},
		{ID: "col-first", Mode: "metric", Data: map[string]any{"id": "m-first"}},
		{ID: "col-second", Mode: "metric", Data: map[string]any{"id": "m-second"}},
	}
	looked := make([]string, 0)
	existing, ok := loadCompatExistingMetric(context.Background(), Actor{}, columns, newMetric, func(_ context.Context, _ Actor, metricID string) (Metric, error) {
		looked = append(looked, metricID)
		if metricID == "m-first" {
			return compatMetric("m-first", "现有", bi.MetricGroup{Field: "region"}), nil
		}
		return Metric{}, errors.New("不可用")
	})
	if !ok || existing.ID != "m-first" {
		t.Fatalf("应取首个可用指标: ok=%v existing=%+v", ok, existing)
	}
	if strings.Join(looked, ",") != "m-missing,m-first" {
		t.Fatalf("不应读取后续无关指标: queried=%v", looked)
	}

	if _, ok = loadCompatExistingMetric(context.Background(), Actor{}, compatColumns("missing"), newMetric, func(_ context.Context, _ Actor, _ string) (Metric, error) {
		return Metric{}, errors.New("不可用")
	}); ok {
		t.Fatal("所有指标均不可用时应返回 false")
	}
}

func TestLoadCompatExistingMetricReusesNewMetric(t *testing.T) {
	newMetric := compatMetric("m-new", "新", bi.MetricGroup{Field: "region"})
	lookupCount := 0
	existing, ok := loadCompatExistingMetric(context.Background(), Actor{}, compatColumns("m-new", "m-other"), newMetric, func(_ context.Context, _ Actor, _ string) (Metric, error) {
		lookupCount++
		return Metric{}, errors.New("不应查询")
	})
	if !ok || existing.ID != "m-new" || lookupCount != 0 {
		t.Fatalf("首列引用新指标时应直接复用: ok=%v existing=%+v lookups=%d", ok, existing, lookupCount)
	}
}

func TestCollectCompatMetricsOnlyKeepsNewAndExisting(t *testing.T) {
	newMetric := compatMetric("m-new", "新")
	existing := compatMetric("m-existing", "现有")
	if metrics := collectCompatMetrics(newMetric, nil); len(metrics) != 1 || metrics[0].ID != "m-new" {
		t.Fatalf("无现有指标时只应保留新指标: %+v", metrics)
	}
	if metrics := collectCompatMetrics(newMetric, &existing); len(metrics) != 2 || metrics[0].ID != "m-new" || metrics[1].ID != "m-existing" {
		t.Fatalf("应保留新指标与首个现有指标: %+v", metrics)
	}
	if metrics := collectCompatMetrics(newMetric, &newMetric); len(metrics) != 1 {
		t.Fatalf("新指标与现有指标相同时应去重: %+v", metrics)
	}
}

func TestLoadCompatRawValuesQueriesOnlyNeededMetrics(t *testing.T) {
	newMetric := compatMetric("m-new", "新", bi.MetricGroup{Field: "province"})
	existing := compatMetric("m-existing", "现有", bi.MetricGroup{Field: "region"})
	metrics := collectCompatMetrics(newMetric, &existing)
	queried := make([]string, 0)
	raw := loadCompatRawValues(context.Background(), Actor{}, metrics, func(_ context.Context, _ Actor, metricID string, _ MetricView) (bi.PreviewResult, error) {
		queried = append(queried, metricID)
		if metricID == "m-new" {
			return bi.PreviewResult{Rows: []bi.PreviewRow{
				{Group: "华东" + bi.SEP + "华东区"},
				{Group: "华东" + bi.SEP + "华东区"},
			}}, nil
		}
		return bi.PreviewResult{}, errors.New("查询失败")
	})
	if strings.Join(queried, ",") != "m-new,m-existing" {
		t.Fatalf("只应查询新指标与首个现有指标: queried=%v", queried)
	}
	values := raw["m-new"]["province"]
	if len(values) != 1 || values[0] != "华东区" {
		t.Fatalf("row key 去重值不符: %+v", values)
	}
	if _, exists := raw["m-existing"]; exists {
		t.Fatalf("查询失败的指标应跳过: %+v", raw)
	}

	queried = queried[:0]
	scalarMetrics := collectCompatMetrics(compatMetric("m-s1", "标量"), compatMetricPointer(compatMetric("m-s2", "标量")))
	if raw = loadCompatRawValues(context.Background(), Actor{}, scalarMetrics, func(_ context.Context, _ Actor, metricID string, _ MetricView) (bi.PreviewResult, error) {
		queried = append(queried, metricID)
		return bi.PreviewResult{}, nil
	}); len(queried) != 0 || len(raw) != 0 {
		t.Fatalf("标量指标不应查询值集合: queried=%v raw=%+v", queried, raw)
	}
}

func TestCheckMetricCompatScalarGroupedAreExclusive(t *testing.T) {
	existing := compatMetric("m1", "现有")
	newGrouped := compatMetric("m2", "分组", bi.MetricGroup{Field: "region"})
	result := runCompat(newGrouped, compatMetricPointer(existing), CompatContext{})
	if result.OK || !strings.Contains(result.Reason, "标量指标") {
		t.Fatalf("标量→分组应拒绝: %+v", result)
	}
	existingGrouped := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})
	newScalar := compatMetric("m2", "标量")
	result = runCompat(newScalar, compatMetricPointer(existingGrouped), CompatContext{})
	if result.OK || !strings.Contains(result.Reason, "分组指标") {
		t.Fatalf("分组→标量应拒绝: %+v", result)
	}
	result = runCompat(compatMetric("m2", "标量2"), compatMetricPointer(existing), CompatContext{})
	if !result.OK {
		t.Fatalf("双标量应通过: %+v", result)
	}
}

func TestCheckMetricCompatDifferentFieldsWithoutMappingRejected(t *testing.T) {
	existing := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})
	newMetric := compatMetric("m2", "新", bi.MetricGroup{Field: "province"})
	result := runCompat(newMetric, compatMetricPointer(existing), CompatContext{})
	if result.OK || !strings.Contains(result.Reason, "都未配置映射") {
		t.Fatalf("异字段且都未映射应拒绝: %+v", result)
	}
}

func TestCheckMetricCompatDifferentFieldsMappingCombinations(t *testing.T) {
	existing := compatMetric("m1", "现有", bi.MetricGroup{Field: "region", GroupMappingID: "map-a"})
	newMapped := compatMetric("m2", "新", bi.MetricGroup{Field: "province", GroupMappingID: "map-b"})
	newRaw := compatMetric("m3", "新raw", bi.MetricGroup{Field: "province"})

	context := CompatContext{
		MappingTargets: map[string][]string{"map-a": {"华东", "华南"}, "map-b": {"华东", "华南"}},
		RawValuesByMetric: map[string]map[string][]string{
			"m2": {"province": {"华东", "华南"}},
			"m3": {"province": {"华东"}},
		},
	}
	if result := runCompat(newMapped, compatMetricPointer(existing), context); !result.OK {
		t.Fatalf("两边映射 target 相等应通过: %+v", result)
	}
	context.MappingTargets["map-b"] = []string{"华东", "华北"}
	result := runCompat(newMapped, compatMetricPointer(existing), context)
	if result.OK || !strings.Contains(result.Reason, "映射值集合不一致") {
		t.Fatalf("映射 target 不等应拒绝: %+v", result)
	}
	if result = runCompat(newRaw, compatMetricPointer(existing), context); !result.OK {
		t.Fatalf("A mapped + B raw ⊆ A target 应通过: %+v", result)
	}
	context.RawValuesByMetric["m3"] = map[string][]string{"province": {"华北"}}
	result = runCompat(newRaw, compatMetricPointer(existing), context)
	if result.OK || !strings.Contains(result.Reason, "原始值不在") {
		t.Fatalf("B raw 不在 A target 应拒绝: %+v", result)
	}

	existingRaw := compatMetric("m4", "现有raw", bi.MetricGroup{Field: "region"})
	context = CompatContext{
		MappingTargets: map[string][]string{"map-b": {"华东"}},
		RawValuesByMetric: map[string]map[string][]string{
			"m4": {"region": {"华东", "华南"}},
		},
	}
	if result = runCompat(newMapped, compatMetricPointer(existingRaw), context); !result.OK {
		t.Fatalf("A raw + B target ⊆ A raw 应通过: %+v", result)
	}
	context.MappingTargets["map-b"] = []string{"华北"}
	result = runCompat(newMapped, compatMetricPointer(existingRaw), context)
	if result.OK || !strings.Contains(result.Reason, "分组映射值不在") {
		t.Fatalf("B target 不在 A raw 应拒绝: %+v", result)
	}
}

func TestCheckMetricCompatSubsetAndWarnings(t *testing.T) {
	existing := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})
	newMetric := compatMetric("m2", "新", bi.MetricGroup{Field: "region"})
	context := CompatContext{
		RawValuesByMetric: map[string]map[string][]string{
			"m1": {"region": {"华东", "华南"}},
			"m2": {"region": {"华东"}},
		},
	}
	if result := runCompat(newMetric, compatMetricPointer(existing), context); !result.OK {
		t.Fatalf("同字段且子集应通过: %+v", result)
	}
	context.RawValuesByMetric["m2"] = map[string][]string{
		"region": {"华东", "华北", "西南", "东北"},
	}
	result := runCompat(newMetric, compatMetricPointer(existing), context)
	if result.OK || !strings.Contains(result.Reason, "不在") {
		t.Fatalf("新指标值超集应拒绝: %+v", result)
	}

	existingMapped := compatMetric("m5", "现有mapped", bi.MetricGroup{Field: "region", GroupMappingID: "map-a"})
	context = CompatContext{
		MappingTargets: map[string][]string{"map-a": {"华东", "华南"}},
		RawValuesByMetric: map[string]map[string][]string{
			"m1": {"region": {"华东"}},
			"m2": {"region": {"华东"}},
		},
	}
	result = runCompat(newMetric, compatMetricPointer(existingMapped), context)
	if !result.OK || len(result.Warnings) != 1 || !strings.Contains(result.Warnings[0], "映射展示") {
		t.Fatalf("同字段映射影响应通过并给 warning: %+v", result)
	}
}

func TestCheckMetricCompatSkipsWhenDataMissing(t *testing.T) {
	existing := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})
	newMetric := compatMetric("m2", "新", bi.MetricGroup{Field: "region"})
	if result := runCompat(newMetric, compatMetricPointer(existing), CompatContext{}); !result.OK {
		t.Fatalf("数据不足应放行: %+v", result)
	}
}

func TestCheckMetricCompatMissingValuesReason(t *testing.T) {
	existing := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})
	newMetric := compatMetric("m2", "新", bi.MetricGroup{Field: "region"})

	single := CompatContext{
		RawValuesByMetric: map[string]map[string][]string{
			"m1": {"region": {"华东"}},
			"m2": {"region": {"华北"}},
		},
	}
	result := runCompat(newMetric, compatMetricPointer(existing), single)
	wantSingle := `"新" 的分组值 "华北" 不在 "现有" 的分组范围内`
	if result.OK || result.Reason != wantSingle {
		t.Fatalf("单值缺失文案不符: %+v", result)
	}

	multiple := CompatContext{
		RawValuesByMetric: map[string]map[string][]string{
			"m1": {"region": {"华东", "华南"}},
			"m2": {"region": {"华北", "西南", "东北", "西北"}},
		},
	}
	result = runCompat(newMetric, compatMetricPointer(existing), multiple)
	if result.OK || !strings.Contains(result.Reason, "等 4 个") || strings.Count(result.Reason, `"`) != 10 {
		t.Fatalf("多值缺失应只预览 3 个并带总数: %+v", result)
	}
}

func TestCheckMetricCompatSameFieldMappingWarnings(t *testing.T) {
	existingMapped := compatMetric("m1", "现有", bi.MetricGroup{Field: "region", GroupMappingID: "map-a"})
	newMapped := compatMetric("m2", "新", bi.MetricGroup{Field: "region", GroupMappingID: "map-b"})
	newRaw := compatMetric("m2", "新", bi.MetricGroup{Field: "region"})
	existingRaw := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})

	targets := map[string][]string{"map-a": {"华东"}, "map-b": {"华东"}}
	result := runCompat(newMapped, compatMetricPointer(existingMapped), CompatContext{MappingTargets: targets})
	if !result.OK || len(result.Warnings) != 1 || result.Warnings[0] != `"新" 的分组映射会被 "现有" 的映射覆盖` {
		t.Fatalf("两边映射 warning 不符: %+v", result)
	}

	result = runCompat(newRaw, compatMetricPointer(existingMapped), CompatContext{
		MappingTargets:    map[string][]string{"map-a": {"华东"}},
		RawValuesByMetric: map[string]map[string][]string{"m2": {"region": {"华东"}}},
	})
	if !result.OK || len(result.Warnings) != 1 || result.Warnings[0] != `"新" 的分组值会按 "现有" 的映射展示` {
		t.Fatalf("现有映射覆盖新原始值 warning 不符: %+v", result)
	}

	result = runCompat(newMapped, compatMetricPointer(existingRaw), CompatContext{
		MappingTargets:    map[string][]string{"map-b": {"华东"}},
		RawValuesByMetric: map[string]map[string][]string{"m1": {"region": {"华东"}}},
	})
	if !result.OK || len(result.Warnings) != 1 || result.Warnings[0] != `"新" 的分组映射不生效 ("现有" 未配置映射)` {
		t.Fatalf("新映射不生效 warning 不符: %+v", result)
	}
}
