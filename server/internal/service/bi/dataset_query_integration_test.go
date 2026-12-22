package bi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

func insertTestBiDataSourceRow(t *testing.T, ctx context.Context, name, sourceType, refID, createdBy string) string {
	t.Helper()
	id := ids.New()
	if _, err := g.DB().Model("bi_data_source").Data(g.Map{
		"id":              id,
		"name":            name,
		"source_type":     sourceType,
		"connection_json": "{}",
		"ref_id":          refID,
		"share":           0,
		"status":          1,
		"created_by":      createdBy,
		"updated_by":      createdBy,
	}).Insert(); err != nil {
		t.Fatalf("插入内置 BI 数据源失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_data_source").Where("id", id).Unscoped().Delete()
	})
	return id
}

func insertTestRawDatasetRow(
	t *testing.T,
	ctx context.Context,
	sourceID string,
	attrs map[string]string,
	sourceTime string,
	status int,
	deleted bool,
) string {
	t.Helper()
	id := ids.New()
	attrsJSON, err := json.Marshal(attrs)
	if err != nil {
		t.Fatal(err)
	}
	data := g.Map{
		"id":          id,
		"source_id":   sourceID,
		"attrs_json":  string(attrsJSON),
		"source_time": sourceTime,
		"source_key":  id,
		"status":      status,
		"created_by":  "test",
		"updated_by":  "test",
		"created_at":  "2026-01-01 00:00:00",
		"updated_at":  "2026-01-01 00:00:00",
	}
	if deleted {
		data["deleted_at"] = "2026-01-02 00:00:00"
	}
	if _, err = g.DB().Model("data_raw").Data(data).Insert(); err != nil {
		t.Fatalf("插入测试原始数据失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("data_raw").Where("id", id).Unscoped().Delete()
	})
	return id
}

func subjectAttrsJSON(t *testing.T, values map[string]struct {
	typeName string
	value    string
}) string {
	t.Helper()
	attrs := map[string]any{}
	for key, item := range values {
		attrs[key] = map[string]any{
			"type":  item.typeName,
			"label": key,
			"value": item.value,
		}
	}
	data, err := json.Marshal(attrs)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func insertTestSubjectDatasetRow(
	t *testing.T,
	ctx context.Context,
	subjectType string,
	attrsJSON string,
	status int,
	updatedAt string,
	deleted bool,
) string {
	t.Helper()
	id := ids.New()
	data := g.Map{
		"id":           id,
		"subject_type": subjectType,
		"attrs_json":   attrsJSON,
		"history_json": "{}",
		"status":       status,
		"created_by":   "test",
		"updated_by":   "test",
		"created_at":   updatedAt,
		"updated_at":   updatedAt,
	}
	if deleted {
		data["deleted_at"] = "2026-01-02 00:00:00"
	}
	if _, err := g.DB().Model("data_subject").Data(data).Insert(); err != nil {
		t.Fatalf("插入测试主体档案失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("data_subject").Where("id", id).Unscoped().Delete()
	})
	return id
}

func previewRowCurrentByGroup(t *testing.T, result bi.PreviewResult) map[string]float64 {
	t.Helper()
	values := map[string]float64{}
	for _, row := range result.Rows {
		if row.Current == nil {
			t.Fatalf("分组 %q 的 current 不应为 nil", row.Group)
		}
		values[row.Group] = *row.Current
	}
	return values
}

func assertCurrentValue(t *testing.T, values map[string]float64, group string, want float64) {
	t.Helper()
	got, found := values[group]
	if !found {
		t.Fatalf("结果缺少分组 %q: %v", group, values)
	}
	if diff := got - want; diff > 1e-6 || diff < -1e-6 {
		t.Fatalf("分组 %q 期望 %v,实际 %v", group, want, got)
	}
}

func TestInternalRawDatasetMetricQuery(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	actor := Actor{ID: ids.New()}
	stamp := ids.New()

	rawSourceID := ids.New()
	rawFieldsJSON := `{"fields":[{"key":"小区","label":"小区"},{"key":"销售额","label":"销售额"},{"key":"人数","label":"人数"}]}`
	insertTestDataSourceRow(t, ctx, rawSourceID, "原始数据-"+stamp, "excel", rawFieldsJSON, actor.ID, 0)
	biRawSourceID := insertTestBiDataSourceRow(t, ctx, "BI原始数据-"+stamp, SourceTypeInternalRaw, rawSourceID, actor.ID)

	otherSourceID := ids.New()
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华东", "销售额": "100", "人数": "1"}, "2026-01-10 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华东", "销售额": "50.5", "人数": "2"}, "2026-01-20 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华南", "销售额": "30", "人数": "1"}, "2026-01-12 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华南", "销售额": "999", "人数": "1"}, "2026-01-12 09:00:00", 0, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华南", "销售额": "888", "人数": "1"}, "2026-01-12 09:00:00", 1, true)
	insertTestRawDatasetRow(t, ctx, otherSourceID, map[string]string{"小区": "华东", "销售额": "10000", "人数": "1"}, "2026-01-10 09:00:00", 1, false)

	baseConfig := bi.MetricConfig{
		DataSourceID:    biRawSourceID,
		MainTableName:   "data_raw",
		SearchTimeField: "source_time",
		Groups:          []bi.MetricGroup{{Field: "小区"}},
		Aggregation:     []bi.Aggregation{{Type: "SUM", Field: "销售额"}},
		DefaultTimeRange: &bi.TimeRange{
			StartTime: "2026-01-01", EndTime: "2026-01-31",
		},
		Total: []bi.TotalConfig{
			{Variant: "current", Strategy: "SUM"},
			{Variant: "ly", Strategy: "SUM"},
			{Variant: "lp", Strategy: "SUM"},
		},
	}
	result, err := PreviewMetricConfig(ctx, actor, baseConfig, MetricView{})
	if err != nil {
		t.Fatalf("预览内置原始数据指标: %v", err)
	}
	values := previewRowCurrentByGroup(t, result)
	if len(values) != 2 {
		t.Fatalf("分组数应为 2: %v", values)
	}
	assertCurrentValue(t, values, "华东", 150.5)
	assertCurrentValue(t, values, "华南", 30)
	if result.Total.Current == nil || *result.Total.Current < 180.499999 || *result.Total.Current > 180.500001 {
		t.Fatalf("合计 current 应为 180.5: %+v", result.Total)
	}
	if len(result.Columns) != 7 || result.Columns[0] != "group" || result.Columns[1] != "current" {
		t.Fatalf("返回列不符: %v", result.Columns)
	}
	if result.Meta.StartTime != "2026-01-01" || result.Meta.EndTime != "2026-01-31" {
		t.Fatalf("meta 时间范围不符: %+v", result.Meta)
	}

	rangeResult, err := PreviewMetricConfig(ctx, actor, baseConfig, MetricView{
		TimeRange: &bi.TimeRange{StartTime: "2026-01-15", EndTime: "2026-01-31"},
	})
	if err != nil {
		t.Fatalf("按时间范围查询内置原始数据: %v", err)
	}
	rangeValues := previewRowCurrentByGroup(t, rangeResult)
	if len(rangeValues) != 1 {
		t.Fatalf("时间范围过滤后应只剩 1 个分组: %v", rangeValues)
	}
	assertCurrentValue(t, rangeValues, "华东", 50.5)

	conditionConfig := baseConfig
	conditionConfig.Filter.Conditions = &bi.ConditionNode{Logic: "AND", Items: []bi.ConditionNode{
		{Logic: "OR", Items: []bi.ConditionNode{
			{Field: "销售额", Operator: "BETWEEN", Value: []any{"50", "60"}},
			{Field: "小区", Operator: "=", Value: "华南"},
		}},
		{Field: "小区", Operator: "LIKE", Value: "%华%"},
		{Field: "人数", Operator: "IS NOT NULL"},
	}}
	conditionResult, err := PreviewMetricConfig(ctx, actor, conditionConfig, MetricView{})
	if err != nil {
		t.Fatalf("条件树查询内置原始数据: %v", err)
	}
	conditionValues := previewRowCurrentByGroup(t, conditionResult)
	assertCurrentValue(t, conditionValues, "华东", 50.5)
	assertCurrentValue(t, conditionValues, "华南", 30)

	mapping, err := CreateGroupMapping(ctx, actor, GroupMappingInput{
		Name: "内置映射-" + stamp,
		Config: []bi.GroupMappingRow{
			{Source: "华东", Target: "东部"},
			{Source: "华南", Target: "南部"},
			{Source: "华北", Target: "北部"},
		},
	})
	if err != nil {
		t.Fatalf("创建分组映射: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_group_mapping").Where("id", mapping.ID).Unscoped().Delete()
	})
	mappingConfig := baseConfig
	mappingConfig.Groups = []bi.MetricGroup{{Field: "小区", GroupMappingID: mapping.ID, ForceFill: true}}
	mappingResult, err := PreviewMetricConfig(ctx, actor, mappingConfig, MetricView{})
	if err != nil {
		t.Fatalf("分组映射查询: %v", err)
	}
	mappedValues := previewRowCurrentByGroup(t, mappingResult)
	if len(mappedValues) != 3 {
		t.Fatalf("forceFill 应补齐 3 个目标分组: %v", mappedValues)
	}
	assertCurrentValue(t, mappedValues, "东部", 150.5)
	assertCurrentValue(t, mappedValues, "南部", 30)
	assertCurrentValue(t, mappedValues, "北部", 0)

	emptyMapped, err := PreviewMetricConfig(ctx, actor, mappingConfig, MetricView{
		TimeRange: &bi.TimeRange{StartTime: "2025-01-01", EndTime: "2025-01-31"},
	})
	if err != nil {
		t.Fatalf("空结果分组映射查询: %v", err)
	}
	emptyValues := previewRowCurrentByGroup(t, emptyMapped)
	if len(emptyValues) != 3 {
		t.Fatalf("空结果 forceFill 也应补齐 3 个目标分组: %v", emptyValues)
	}
	assertCurrentValue(t, emptyValues, "东部", 0)
	assertCurrentValue(t, emptyValues, "北部", 0)

	joinsConfig := baseConfig
	joinsConfig.Filter.Joins = []bi.FilterJoin{{Type: "INNER JOIN", Table: "sys_user", Alias: "u", On: "main.id = u.id"}}
	if _, err = PreviewMetricConfig(ctx, actor, joinsConfig, MetricView{}); err == nil || !strings.Contains(err.Error(), "不支持跨表关联") {
		t.Fatalf("内置数据集关联查询应报错: %v", err)
	}

	invalidGroupConfig := baseConfig
	invalidGroupConfig.Groups = []bi.MetricGroup{{Field: "main.小区"}}
	if _, err = PreviewMetricConfig(ctx, actor, invalidGroupConfig, MetricView{}); err == nil {
		t.Fatal("带别名分组字段应被拒绝")
	}

	created, err := CreateMetric(ctx, actor, MetricInput{Name: "内置原始指标-" + stamp, Config: baseConfig})
	if err != nil {
		t.Fatalf("创建内置原始指标: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_metric").Where("id", created.ID).Unscoped().Delete()
	})
	queried, err := QueryMetric(ctx, actor, created.ID, MetricView{})
	if err != nil {
		t.Fatalf("查询已保存的内置原始指标: %v", err)
	}
	queriedValues := previewRowCurrentByGroup(t, queried)
	assertCurrentValue(t, queriedValues, "华东", 150.5)
	assertCurrentValue(t, queriedValues, "华南", 30)
}

func TestInternalSubjectDatasetMetricQuery(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	actor := Actor{ID: ids.New()}
	stamp := ids.New()

	subjectCode := "bi-subject-" + stamp
	subjectFieldsJSON, err := json.Marshal([]map[string]any{
		{"key": "小区", "label": "小区", "type": "text"},
		{"key": "面积", "label": "面积", "type": "number"},
		{"key": "出生日期", "label": "出生日期", "type": "date"},
	})
	if err != nil {
		t.Fatal(err)
	}
	insertTestSubjectTypeRow(t, ctx, ids.New(), subjectCode, "主体-"+stamp, string(subjectFieldsJSON), 1, actor.ID)
	biSubjectID := insertTestBiDataSourceRow(t, ctx, "BI主体-"+stamp, SourceTypeInternalSubject, subjectCode, actor.ID)

	insertTestSubjectDatasetRow(t, ctx, subjectCode, subjectAttrsJSON(t, map[string]struct {
		typeName string
		value    string
	}{
		"小区":   {"text", "甲"},
		"面积":   {"number", "120.5"},
		"出生日期": {"date", "1990-05-01"},
	}), 1, "2026-01-10 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, subjectAttrsJSON(t, map[string]struct {
		typeName string
		value    string
	}{
		"小区":   {"text", "甲"},
		"面积":   {"number", "80"},
		"出生日期": {"date", "2020-06-01"},
	}), 1, "2026-01-20 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, subjectAttrsJSON(t, map[string]struct {
		typeName string
		value    string
	}{
		"小区":   {"text", "乙"},
		"面积":   {"number", "60"},
		"出生日期": {"date", "2020-11-01"},
	}), 1, "2026-01-15 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, subjectAttrsJSON(t, map[string]struct {
		typeName string
		value    string
	}{
		"小区":   {"text", "乙"},
		"面积":   {"number", "999"},
		"出生日期": {"date", "2020-11-01"},
	}), 0, "2026-01-15 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, subjectAttrsJSON(t, map[string]struct {
		typeName string
		value    string
	}{
		"小区":   {"text", "乙"},
		"面积":   {"number", "888"},
		"出生日期": {"date", "2020-11-01"},
	}), 1, "2026-01-15 09:00:00", true)
	otherCode := "bi-other-" + stamp
	insertTestSubjectDatasetRow(t, ctx, otherCode, subjectAttrsJSON(t, map[string]struct {
		typeName string
		value    string
	}{
		"小区":   {"text", "乙"},
		"面积":   {"number", "10000"},
		"出生日期": {"date", "2020-11-01"},
	}), 1, "2026-01-15 09:00:00", false)

	baseConfig := bi.MetricConfig{
		DataSourceID:    biSubjectID,
		MainTableName:   "data_subject",
		SearchTimeField: "updated_at",
		Groups:          []bi.MetricGroup{{Field: "小区"}},
		Aggregation:     []bi.Aggregation{{Type: "SUM", Field: "面积"}},
		DefaultTimeRange: &bi.TimeRange{
			StartTime: "2026-01-01", EndTime: "2026-01-31",
		},
	}
	result, err := PreviewMetricConfig(ctx, actor, baseConfig, MetricView{})
	if err != nil {
		t.Fatalf("预览内置主体指标: %v", err)
	}
	values := previewRowCurrentByGroup(t, result)
	if len(values) != 2 {
		t.Fatalf("主体分组数应为 2: %v", values)
	}
	assertCurrentValue(t, values, "甲", 200.5)
	assertCurrentValue(t, values, "乙", 60)
	if result.Total.Current == nil || *result.Total.Current < 260.499999 || *result.Total.Current > 260.500001 {
		t.Fatalf("主体合计应为 260.5: %+v", result.Total)
	}

	dateFilterConfig := baseConfig
	dateFilterConfig.Filter.Conditions = &bi.ConditionNode{Logic: "AND", Items: []bi.ConditionNode{
		{Field: "出生日期", Operator: ">=", Value: "2000-01-01"},
	}}
	dateFiltered, err := PreviewMetricConfig(ctx, actor, dateFilterConfig, MetricView{})
	if err != nil {
		t.Fatalf("日期条件筛选主体: %v", err)
	}
	dateValues := previewRowCurrentByGroup(t, dateFiltered)
	assertCurrentValue(t, dateValues, "甲", 80)
	assertCurrentValue(t, dateValues, "乙", 60)

	numberFilterConfig := baseConfig
	numberFilterConfig.Filter.Conditions = &bi.ConditionNode{Field: "面积", Operator: ">", Value: 100}
	numberFiltered, err := PreviewMetricConfig(ctx, actor, numberFilterConfig, MetricView{})
	if err != nil {
		t.Fatalf("数值条件筛选主体: %v", err)
	}
	numberValues := previewRowCurrentByGroup(t, numberFiltered)
	if len(numberValues) != 1 {
		t.Fatalf("数值条件过滤后应只剩 1 个分组: %v", numberValues)
	}
	assertCurrentValue(t, numberValues, "甲", 120.5)

	timeFieldConfig := baseConfig
	timeFieldConfig.SearchTimeField = "出生日期"
	timeFiltered, err := PreviewMetricConfig(ctx, actor, timeFieldConfig, MetricView{
		TimeRange: &bi.TimeRange{StartTime: "2020-01-01", EndTime: "2020-12-31"},
	})
	if err != nil {
		t.Fatalf("JSON 日期字段时间筛选: %v", err)
	}
	timeValues := previewRowCurrentByGroup(t, timeFiltered)
	assertCurrentValue(t, timeValues, "甲", 80)
	assertCurrentValue(t, timeValues, "乙", 60)

	countConfig := baseConfig
	countConfig.Aggregation = []bi.Aggregation{{Type: "COUNT", Field: "面积"}}
	countResult, err := PreviewMetricConfig(ctx, actor, countConfig, MetricView{})
	if err != nil {
		t.Fatalf("主体 COUNT(字段) 聚合: %v", err)
	}
	countValues := previewRowCurrentByGroup(t, countResult)
	assertCurrentValue(t, countValues, "甲", 2)
	assertCurrentValue(t, countValues, "乙", 1)

	created, err := CreateMetric(ctx, actor, MetricInput{Name: "内置主体指标-" + stamp, Config: baseConfig})
	if err != nil {
		t.Fatalf("创建内置主体指标: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_metric").Where("id", created.ID).Unscoped().Delete()
	})
	queried, err := QueryMetric(ctx, actor, created.ID, MetricView{})
	if err != nil {
		t.Fatalf("查询已保存的内置主体指标: %v", err)
	}
	queriedValues := previewRowCurrentByGroup(t, queried)
	assertCurrentValue(t, queriedValues, "甲", 200.5)
	assertCurrentValue(t, queriedValues, "乙", 60)
}

func TestReferencedDatabaseDatasetMetricQuery(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	actor := Actor{ID: ids.New()}
	stamp := ids.New()
	dbConfig := integrationDatabaseConfig(t)

	databaseConfigJSON, err := json.Marshal(map[string]any{
		"fields": []map[string]string{{"key": "name", "label": "名称"}},
		"database": map[string]any{
			"type": "mysql", "host": dbConfig.Host, "port": dbConfig.Port,
			"name": dbConfig.Database, "user": dbConfig.Username, "password": dbConfig.Password,
			"table": "sys_user",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	dataSourceID := ids.New()
	insertTestDataSourceRow(t, ctx, dataSourceID, "引用业务库-"+stamp, "database", string(databaseConfigJSON), actor.ID, 0)

	imported, err := ImportDataSources(ctx, actor, []ImportDataSourceItem{{Kind: "database", RefID: dataSourceID}})
	if err != nil {
		t.Fatalf("导入数据库数据源: %v", err)
	}
	if len(imported.Rows) != 1 {
		t.Fatalf("导入应生成 1 个 BI 数据源: %+v", imported)
	}
	importedRow := imported.Rows[0]
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_data_source").Where("id", importedRow.ID).Unscoped().Delete()
	})

	config := bi.MetricConfig{
		DataSourceID:    importedRow.ID,
		MainTableName:   "sys_user",
		SearchTimeField: "created_at",
		Groups:          []bi.MetricGroup{{Field: "status"}},
		Aggregation:     []bi.Aggregation{{Type: "COUNT"}},
		DefaultTimeRange: &bi.TimeRange{
			StartTime: "2000-01-01", EndTime: "2099-12-31",
		},
	}
	result, err := PreviewMetricConfig(ctx, actor, config, MetricView{})
	if err != nil {
		t.Fatalf("查询引用业务库指标: %v", err)
	}
	rowSum := 0.0
	for _, row := range result.Rows {
		if row.Current != nil {
			rowSum += *row.Current
		}
	}
	record, err := g.DB().GetOne(ctx,
		"SELECT COUNT(*) AS total FROM sys_user WHERE created_at >= ? AND created_at <= ?",
		"2000-01-01 00:00:00", "2099-12-31 23:59:59")
	if err != nil {
		t.Fatalf("查询 sys_user 基准行数: %v", err)
	}
	expectedTotal := float64(recordInt(record, "total"))
	if rowSum != expectedTotal {
		t.Fatalf("引用业务库指标总行数不符: got %v want %v rows=%+v", rowSum, expectedTotal, result.Rows)
	}
}
