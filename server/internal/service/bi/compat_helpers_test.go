package bi

import (
	"testing"

	"stacktpl/server/internal/model/bi"
)

func TestCompatRowKeyAndColumnHelpers(t *testing.T) {
	group, ok := getRowKeyGroup(Metric{ResourceMeta: ResourceMeta{ID: "m1"}, Config: bi.MetricConfig{
		Groups: []bi.MetricGroup{
			{Field: "province", GroupMappingID: "map-province"},
			{Field: " region ", GroupMappingID: " map-region "},
			{Field: "   "},
		},
	}})
	if !ok || group.Field != "region" || group.GroupMappingID != "map-region" {
		t.Fatalf("行键分组应取最后一个非空 field: %+v %v", group, ok)
	}
	if group, ok = getRowKeyGroup(Metric{Config: bi.MetricConfig{Groups: []bi.MetricGroup{{Field: " "}}}}); ok || group != (RowKeyGroup{}) {
		t.Fatalf("无有效分组应返回 false: %+v %v", group, ok)
	}
	if got := getRowKeyField(Metric{Config: bi.MetricConfig{Groups: []bi.MetricGroup{{Field: "region"}}}}); got != "region" {
		t.Fatalf("getRowKeyField 不符: %q", got)
	}
	if got := getRowKeyField(Metric{}); got != "" {
		t.Fatalf("无分组时 getRowKeyField 应为空: %q", got)
	}

	columnCases := []struct {
		data any
		want string
	}{
		{map[string]any{"id": "  m1 "}, "m1"},
		{map[string]any{"id": 12}, ""},
		{map[string]any{}, ""},
		{map[string]string{"id": " m2 "}, "m2"},
		{map[string]string{}, ""},
		{nil, ""},
		{"m3", ""},
	}
	for index, testCase := range columnCases {
		if got := sheetColumnMetricID(bi.SheetColumnConfig{Data: testCase.data}); got != testCase.want {
			t.Fatalf("第 %d 个列节点 metric ID 不符: got=%q want=%q", index, got, testCase.want)
		}
	}
}

func TestCompatDisplayValuesAndSetHelpers(t *testing.T) {
	mappedMetric := Metric{ResourceMeta: ResourceMeta{ID: "m1"}, Config: bi.MetricConfig{
		Groups: []bi.MetricGroup{{Field: "region", GroupMappingID: "map-1"}},
	}}
	values, ok := getCompatDisplayValues(mappedMetric, CompatContext{
		MappingTargets: map[string][]string{"map-1": {"华东", "华南"}},
	}, "region")
	if !ok || len(values) != 2 || !values["华东"] || !values["华南"] {
		t.Fatalf("已配置映射时应优先返回 target 集合: %v %v", values, ok)
	}
	values, ok = getCompatDisplayValues(mappedMetric, CompatContext{
		RawValuesByMetric: map[string]map[string][]string{"m1": {"region": {"东区"}}},
	}, "region")
	if !ok || len(values) != 1 || !values["东区"] {
		t.Fatalf("映射缺少 target 时应回退原始值: %v %v", values, ok)
	}
	if values, ok = getCompatDisplayValues(mappedMetric, CompatContext{}, "region"); ok || values != nil {
		t.Fatalf("既无映射也无原始值应返回 false: %v %v", values, ok)
	}

	rawMetric := Metric{ResourceMeta: ResourceMeta{ID: "m2"}, Config: bi.MetricConfig{
		Groups: []bi.MetricGroup{{Field: "region"}},
	}}
	if values, ok = getCompatDisplayValues(rawMetric, CompatContext{
		RawValuesByMetric: map[string]map[string][]string{"m2": {"region": {"北区", "南区"}}},
	}, "region"); !ok || len(values) != 2 || !values["北区"] || !values["南区"] {
		t.Fatalf("未配置映射应返回原始值集合: %v %v", values, ok)
	}

	left := map[string]bool{"a": true}
	right := map[string]bool{"a": true, "b": true}
	if !compatSubsetOrEqual(left, right) || compatSubsetOrEqual(right, left) || !compatSubsetOrEqual(nil, right) {
		t.Fatal("compatSubsetOrEqual 判断不符")
	}
	if !compatSetsEqual(left, map[string]bool{"a": true}) || compatSetsEqual(left, right) ||
		compatSetsEqual(left, map[string]bool{"a": false}) || !compatSetsEqual(nil, map[string]bool{}) {
		t.Fatal("compatSetsEqual 判断不符")
	}

	if got := describeCompatMappingImpact(false, false, "现有", "新"); got != "" {
		t.Fatalf("双方均未映射应返回空串: %q", got)
	}
	if got := describeCompatMappingImpact(true, true, "现有", "新"); got != `"新" 的分组映射会被 "现有" 的映射覆盖` {
		t.Fatalf("双方映射文案不符: %q", got)
	}
	if got := describeCompatMappingImpact(true, false, "现有", "新"); got != `"新" 的分组值会按 "现有" 的映射展示` {
		t.Fatalf("现有映射文案不符: %q", got)
	}
	if got := describeCompatMappingImpact(false, true, "现有", "新"); got != `"新" 的分组映射不生效 ("现有" 未配置映射)` {
		t.Fatalf("新映射文案不符: %q", got)
	}
}

func TestCompatShapeDecisions(t *testing.T) {
	scalar := Metric{ResourceMeta: ResourceMeta{ID: "s1", Name: "标量"}}
	groupedRegion := Metric{ResourceMeta: ResourceMeta{ID: "g1", Name: "分组"}, Config: bi.MetricConfig{
		Groups: []bi.MetricGroup{{Field: "region"}},
	}}
	groupedMapped := Metric{ResourceMeta: ResourceMeta{ID: "g2", Name: "映射"}, Config: bi.MetricConfig{
		Groups: []bi.MetricGroup{{Field: "province", GroupMappingID: "map-1"}},
	}}

	if _, _, result, decided := checkMetricCompatShape(scalar, scalar); !decided || !result.OK {
		t.Fatalf("双标量应直接通过: decided=%v result=%+v", decided, result)
	}
	if _, _, result, decided := checkMetricCompatShape(groupedRegion, scalar); !decided || result.OK || result.Reason != "分组指标不能与标量指标混合在同一表格中" {
		t.Fatalf("分组与标量混用应拒绝: decided=%v result=%+v", decided, result)
	}
	if _, _, result, decided := checkMetricCompatShape(scalar, groupedRegion); !decided || result.OK || result.Reason != "标量指标不能与分组指标混合在同一表格中" {
		t.Fatalf("标量与分组混用应拒绝: decided=%v result=%+v", decided, result)
	}
	if _, _, result, decided := checkMetricCompatShape(
		Metric{Config: bi.MetricConfig{Groups: []bi.MetricGroup{{Field: "province"}}}}, groupedRegion,
	); !decided || result.OK || result.Reason != `分组字段 "region" 和 "province" 都未配置映射, 值无法对齐` {
		t.Fatalf("异字段且无映射应拒绝: decided=%v result=%+v", decided, result)
	}
	existingRowKey, newRowKey, result, decided := checkMetricCompatShape(groupedMapped, groupedRegion)
	if decided || result.OK || existingRowKey.Field != "region" || newRowKey.Field != "province" || newRowKey.GroupMappingID != "map-1" {
		t.Fatalf("存在映射时不应提前决定: decided=%v existing=%+v new=%+v result=%+v", decided, existingRowKey, newRowKey, result)
	}
}
