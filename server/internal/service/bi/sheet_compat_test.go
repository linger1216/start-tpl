package bi

import (
	"strings"
	"testing"

	"stacktpl/server/internal/model/bi"
)

func compatMetric(id, name string, groups ...bi.MetricGroup) Metric {
	return Metric{ID: id, Name: name, Config: bi.MetricConfig{Groups: groups}}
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

func runCompat(newMetric Metric, existing []Metric, columns []bi.SheetColumnConfig, context CompatContext) bi.SheetCompatResult {
	metrics := map[string]Metric{newMetric.ID: newMetric}
	for _, metric := range existing {
		metrics[metric.ID] = metric
	}
	return checkMetricCompat(newMetric, columns, metrics, context)
}

func TestCheckMetricCompatNoExisting(t *testing.T) {
	result := runCompat(compatMetric("m2", "新"), nil, nil, CompatContext{})
	if !result.OK {
		t.Fatalf("无现有列应放行: %+v", result)
	}
	result = runCompat(compatMetric("m2", "新"), nil, compatColumns("missing"), CompatContext{})
	if !result.OK {
		t.Fatalf("现有指标不在 map 应放行: %+v", result)
	}
}

func TestCheckMetricCompatScalarGroupedAreExclusive(t *testing.T) {
	existing := compatMetric("m1", "现有")
	newGrouped := compatMetric("m2", "分组", bi.MetricGroup{Field: "region"})
	result := runCompat(newGrouped, []Metric{existing}, compatColumns("m1"), CompatContext{})
	if result.OK || !strings.Contains(result.Reason, "标量指标") {
		t.Fatalf("标量→分组应拒绝: %+v", result)
	}
	existingGrouped := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})
	newScalar := compatMetric("m2", "标量")
	result = runCompat(newScalar, []Metric{existingGrouped}, compatColumns("m1"), CompatContext{})
	if result.OK || !strings.Contains(result.Reason, "分组指标") {
		t.Fatalf("分组→标量应拒绝: %+v", result)
	}
	result = runCompat(compatMetric("m2", "标量2"), []Metric{existing}, compatColumns("m1"), CompatContext{})
	if !result.OK {
		t.Fatalf("双标量应通过: %+v", result)
	}
}

func TestCheckMetricCompatDifferentFieldsWithoutMappingRejected(t *testing.T) {
	existing := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})
	newMetric := compatMetric("m2", "新", bi.MetricGroup{Field: "province"})
	result := runCompat(newMetric, []Metric{existing}, compatColumns("m1"), CompatContext{})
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
	if result := runCompat(newMapped, []Metric{existing}, compatColumns("m1"), context); !result.OK {
		t.Fatalf("两边映射 target 相等应通过: %+v", result)
	}
	context.MappingTargets["map-b"] = []string{"华东", "华北"}
	result := runCompat(newMapped, []Metric{existing}, compatColumns("m1"), context)
	if result.OK || !strings.Contains(result.Reason, "映射值集合不一致") {
		t.Fatalf("映射 target 不等应拒绝: %+v", result)
	}
	if result = runCompat(newRaw, []Metric{existing}, compatColumns("m1"), context); !result.OK {
		t.Fatalf("A mapped + B raw ⊆ A target 应通过: %+v", result)
	}
	context.RawValuesByMetric["m3"] = map[string][]string{"province": {"华北"}}
	result = runCompat(newRaw, []Metric{existing}, compatColumns("m1"), context)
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
	if result = runCompat(newMapped, []Metric{existingRaw}, compatColumns("m4"), context); !result.OK {
		t.Fatalf("A raw + B target ⊆ A raw 应通过: %+v", result)
	}
	context.MappingTargets["map-b"] = []string{"华北"}
	result = runCompat(newMapped, []Metric{existingRaw}, compatColumns("m4"), context)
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
	if result := runCompat(newMetric, []Metric{existing}, compatColumns("m1"), context); !result.OK {
		t.Fatalf("同字段且子集应通过: %+v", result)
	}
	context.RawValuesByMetric["m2"] = map[string][]string{
		"region": {"华东", "华北", "西南", "东北"},
	}
	result := runCompat(newMetric, []Metric{existing}, compatColumns("m1"), context)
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
	result = runCompat(newMetric, []Metric{existingMapped}, compatColumns("m5"), context)
	if !result.OK || len(result.Warnings) != 1 || !strings.Contains(result.Warnings[0], "映射展示") {
		t.Fatalf("同字段映射影响应通过并给 warning: %+v", result)
	}
}

func TestCheckMetricCompatSkipsWhenDataMissing(t *testing.T) {
	existing := compatMetric("m1", "现有", bi.MetricGroup{Field: "region"})
	newMetric := compatMetric("m2", "新", bi.MetricGroup{Field: "region"})
	if result := runCompat(newMetric, []Metric{existing}, compatColumns("m1"), CompatContext{}); !result.OK {
		t.Fatalf("数据不足应放行: %+v", result)
	}
}
