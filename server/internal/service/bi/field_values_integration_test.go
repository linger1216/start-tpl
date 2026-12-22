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

func fieldValuesTableName(prefix, stamp string) string {
	cleaned := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, stamp)
	return prefix + "_" + cleaned
}

func insertTestFieldValuesBiSource(
	t *testing.T,
	ctx context.Context,
	actorID, sourceType, connectionJSON, refID, name string,
) string {
	t.Helper()
	id := ids.New()
	if _, err := g.DB().Model("bi_data_source").Data(g.Map{
		"id":              id,
		"name":            name,
		"source_type":     sourceType,
		"connection_json": connectionJSON,
		"ref_id":          refID,
		"share":           0,
		"status":          1,
		"created_by":      actorID,
		"updated_by":      actorID,
	}).Insert(); err != nil {
		t.Fatalf("插入测试 BI 数据源失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_data_source").Where("id", id).Unscoped().Delete()
	})
	return id
}

func fieldValuesCountByName(result bi.FieldValuesResult) map[string]int {
	counts := map[string]int{}
	for _, item := range result.Values {
		counts[item.Value] = item.Count
	}
	return counts
}

func assertFieldValueCounts(t *testing.T, result bi.FieldValuesResult, want map[string]int) {
	t.Helper()
	if result.Values == nil {
		t.Fatal("values 应为空数组而非 null")
	}
	if len(result.Values) != len(want) {
		t.Fatalf("返回值数量不符: got=%+v want=%v", result.Values, want)
	}
	counts := fieldValuesCountByName(result)
	for value, count := range want {
		if counts[value] != count {
			t.Fatalf("值 %q 计数不符: got=%d want=%d; all=%+v", value, counts[value], count, result.Values)
		}
	}
	for _, item := range result.Values {
		if item.Value == "" {
			t.Fatalf("空值不应出现在结果中: %+v", result.Values)
		}
	}
	for index := 1; index < len(result.Values); index++ {
		if result.Values[index-1].Count < result.Values[index].Count {
			t.Fatalf("结果应按出现次数降序: %+v", result.Values)
		}
	}
}

func TestFieldValuesInternalRaw(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	stranger := Actor{ID: ids.New()}
	stamp := ids.New()

	rawSourceID := ids.New()
	rawFieldsJSON := `{"fields":[{"key":"小区","label":"小区"},{"key":"备注","label":"备注"}]}`
	insertTestDataSourceRow(t, ctx, rawSourceID, "字段值原始表-"+stamp, "excel", rawFieldsJSON, owner.ID, 0)
	biRawSourceID := insertTestFieldValuesBiSource(
		t, ctx, owner.ID, SourceTypeInternalRaw, "{}", rawSourceID, "字段值BI原始-"+stamp,
	)

	otherSourceID := ids.New()
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华东"}, "2026-01-01 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华东"}, "2026-01-02 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华东"}, "2026-01-03 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华南"}, "2026-01-04 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华南"}, "2026-01-05 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "华北"}, "2026-01-06 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": ""}, "2026-01-07 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"其他": "无小区"}, "2026-01-08 09:00:00", 1, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "停用"}, "2026-01-09 09:00:00", 0, false)
	insertTestRawDatasetRow(t, ctx, rawSourceID, map[string]string{"小区": "已删除"}, "2026-01-10 09:00:00", 1, true)
	insertTestRawDatasetRow(t, ctx, otherSourceID, map[string]string{"小区": "其他来源"}, "2026-01-11 09:00:00", 1, false)

	result, err := ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_raw", "小区", 0)
	if err != nil {
		t.Fatalf("提取内置原始数据字段值: %v", err)
	}
	assertFieldValueCounts(t, result, map[string]int{"华东": 3, "华南": 2, "华北": 1})
	if result.Truncated {
		t.Fatalf("缺省 limit 不应截断: %+v", result)
	}
	if result.Values[0].Value != "华东" || result.Values[1].Value != "华南" {
		t.Fatalf("降序结果不符: %+v", result.Values)
	}

	prefixed, err := ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_raw", "main.小区", 100)
	if err != nil {
		t.Fatalf("带 main. 前缀字段提取失败: %v", err)
	}
	assertFieldValueCounts(t, prefixed, map[string]int{"华东": 3, "华南": 2, "华北": 1})

	limited, err := ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_raw", "小区", 2)
	if err != nil {
		t.Fatalf("limit=2 提取失败: %v", err)
	}
	if !limited.Truncated || len(limited.Values) != 2 {
		t.Fatalf("limit=2 应截断为 2 条: %+v", limited)
	}
	if limited.Values[0].Value != "华东" || limited.Values[1].Value != "华南" {
		t.Fatalf("limit=2 前两条不符: %+v", limited.Values)
	}

	empty, err := ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_raw", "备注", 100)
	if err != nil {
		t.Fatalf("提取空字段值: %v", err)
	}
	if empty.Values == nil || len(empty.Values) != 0 || empty.Truncated {
		t.Fatalf("空结果应返回 values: []: %+v", empty)
	}

	if _, err = ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_raw", "小区", 201); err == nil ||
		!strings.Contains(err.Error(), "limit") {
		t.Fatalf("limit 超过 200 应报错: %v", err)
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_raw", "小区", -1); err == nil ||
		!strings.Contains(err.Error(), "limit") {
		t.Fatalf("limit 小于 1 应报错: %v", err)
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_raw", "未知字段", 100); err == nil ||
		!strings.Contains(err.Error(), "不允许") {
		t.Fatalf("未知字段应报错: %v", err)
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_subject", "小区", 100); err == nil ||
		!strings.Contains(err.Error(), "主表名") {
		t.Fatalf("错误主表名应报错: %v", err)
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, biRawSourceID, "data_raw", "main.小区.x", 100); err == nil {
		t.Fatal("多段字段路径应被拒绝")
	}
	if _, err = ListDataSourceFieldValues(ctx, stranger, biRawSourceID, "data_raw", "小区", 100); err == nil ||
		!strings.Contains(err.Error(), "不可访问") {
		t.Fatalf("不可见用户应被拒绝: %v", err)
	}
}

func TestFieldValuesInternalSubject(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	stamp := ids.New()

	subjectCode := "bi-fv-subject-" + stamp
	subjectFieldsJSON, err := json.Marshal([]map[string]any{
		{"key": "小区", "label": "小区", "type": "text"},
		{"key": "等级", "label": "等级", "type": "text"},
	})
	if err != nil {
		t.Fatal(err)
	}
	insertTestSubjectTypeRow(t, ctx, ids.New(), subjectCode, "字段值主体-"+stamp, string(subjectFieldsJSON), 1, owner.ID)
	biSubjectID := insertTestFieldValuesBiSource(
		t, ctx, owner.ID, SourceTypeInternalSubject, "{}", subjectCode, "字段值BI主体-"+stamp,
	)

	attrs := func(values map[string]string) string {
		converted := map[string]struct {
			typeName string
			value    string
		}{}
		for key, value := range values {
			converted[key] = struct {
				typeName string
				value    string
			}{typeName: "text", value: value}
		}
		return subjectAttrsJSON(t, converted)
	}
	insertTestSubjectDatasetRow(t, ctx, subjectCode, attrs(map[string]string{"小区": "甲"}), 1, "2026-01-01 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, attrs(map[string]string{"小区": "甲"}), 1, "2026-01-02 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, attrs(map[string]string{"小区": "乙"}), 1, "2026-01-03 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, attrs(map[string]string{"小区": ""}), 1, "2026-01-04 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, attrs(map[string]string{"等级": "重点"}), 1, "2026-01-05 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, attrs(map[string]string{"小区": "停用"}), 0, "2026-01-06 09:00:00", false)
	insertTestSubjectDatasetRow(t, ctx, subjectCode, attrs(map[string]string{"小区": "已删"}), 1, "2026-01-07 09:00:00", true)
	insertTestSubjectDatasetRow(t, ctx, "other-subject-"+stamp, attrs(map[string]string{"小区": "其他类型"}), 1, "2026-01-08 09:00:00", false)

	result, err := ListDataSourceFieldValues(ctx, owner, biSubjectID, "data_subject", "main.小区", 100)
	if err != nil {
		t.Fatalf("提取内置主体字段值: %v", err)
	}
	assertFieldValueCounts(t, result, map[string]int{"甲": 2, "乙": 1})
	if result.Values[0].Value != "甲" || result.Values[0].Count != 2 {
		t.Fatalf("主体字段值降序不符: %+v", result.Values)
	}
	if result.Truncated {
		t.Fatalf("limit=100 不应截断: %+v", result)
	}

	if _, err = ListDataSourceFieldValues(ctx, owner, biSubjectID, "data_subject", "不存在字段", 100); err == nil ||
		!strings.Contains(err.Error(), "不允许") {
		t.Fatalf("主体未知字段应报错: %v", err)
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, biSubjectID, "data_raw", "小区", 100); err == nil ||
		!strings.Contains(err.Error(), "主表名") {
		t.Fatalf("主体错误主表名应报错: %v", err)
	}
}

func TestFieldValuesExternalMySQL(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	stranger := Actor{ID: ids.New()}
	stamp := ids.New()
	dbConfig := integrationDatabaseConfig(t)

	tableName := fieldValuesTableName("bi_fv_ext", stamp)
	if _, err := g.DB().Exec(ctx,
		"CREATE TABLE `"+tableName+"` (`id` INT NOT NULL AUTO_INCREMENT, `region` VARCHAR(64) NULL, `long_text` VARCHAR(255) NULL, PRIMARY KEY (`id`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
	); err != nil {
		t.Fatalf("创建临时外部表失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DROP TABLE IF EXISTS `"+tableName+"`")
	})
	for _, value := range []any{"华东", "华东", "华东", "华南", "华南", "华北", "", nil} {
		if _, err := g.DB().Exec(ctx, "INSERT INTO `"+tableName+"` (`region`) VALUES (?)", value); err != nil {
			t.Fatalf("插入临时外部表数据失败: %v", err)
		}
	}
	longValue := strings.Repeat("长", 220)
	if _, err := g.DB().Exec(ctx, "UPDATE `"+tableName+"` SET `long_text` = ? WHERE `region` = ?", longValue, "华北"); err != nil {
		t.Fatalf("更新临时外部表长文本失败: %v", err)
	}

	connectionJSON, err := json.Marshal(bi.Connection{
		Host: dbConfig.Host, Port: dbConfig.Port, Database: dbConfig.Database,
		Username: dbConfig.Username, Password: dbConfig.Password,
	})
	if err != nil {
		t.Fatal(err)
	}
	sourceID := insertTestFieldValuesBiSource(
		t, ctx, owner.ID, SourceTypeMySQL, string(connectionJSON), "", "字段值外部MySQL-"+stamp,
	)

	result, err := ListDataSourceFieldValues(ctx, owner, sourceID, tableName, "region", 0)
	if err != nil {
		t.Fatalf("提取外部 MySQL 字段值: %v", err)
	}
	assertFieldValueCounts(t, result, map[string]int{"华东": 3, "华南": 2, "华北": 1})
	if result.Truncated {
		t.Fatalf("缺省 limit 不应截断: %+v", result)
	}
	if result.Values[0].Value != "华东" || result.Values[1].Value != "华南" {
		t.Fatalf("外部 MySQL 降序不符: %+v", result.Values)
	}

	prefixed, err := ListDataSourceFieldValues(ctx, owner, sourceID, tableName, "main.region", 100)
	if err != nil {
		t.Fatalf("外部 MySQL 带 main. 前缀提取失败: %v", err)
	}
	assertFieldValueCounts(t, prefixed, map[string]int{"华东": 3, "华南": 2, "华北": 1})

	limited, err := ListDataSourceFieldValues(ctx, owner, sourceID, tableName, "region", 2)
	if err != nil {
		t.Fatalf("外部 MySQL limit=2 提取失败: %v", err)
	}
	if !limited.Truncated || len(limited.Values) != 2 {
		t.Fatalf("外部 MySQL limit=2 应截断为 2 条: %+v", limited)
	}

	longResult, err := ListDataSourceFieldValues(ctx, owner, sourceID, tableName, "long_text", 100)
	if err != nil {
		t.Fatalf("提取外部 MySQL 长文本失败: %v", err)
	}
	assertFieldValueCounts(t, longResult, map[string]int{longValue: 1})

	emptyResult, err := ListDataSourceFieldValues(ctx, owner, sourceID, tableName, "region", 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range emptyResult.Values {
		if item.Value == "" {
			t.Fatalf("空串不应被提取: %+v", emptyResult.Values)
		}
	}

	if _, err = ListDataSourceFieldValues(ctx, owner, sourceID, tableName, "missing_column", 100); err == nil {
		t.Fatal("外部 MySQL 未知字段应报错")
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, sourceID, tableName+"_missing", "region", 100); err == nil {
		t.Fatal("外部 MySQL 未知表应报错")
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, sourceID, tableName, "region;drop", 100); err == nil {
		t.Fatal("非法字段标识符应报错")
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, sourceID, tableName+"`;drop", "region", 100); err == nil {
		t.Fatal("非法表标识符应报错")
	}
	if _, err = ListDataSourceFieldValues(ctx, owner, sourceID, tableName, "region", 201); err == nil ||
		!strings.Contains(err.Error(), "limit") {
		t.Fatalf("外部 MySQL limit 超过 200 应报错: %v", err)
	}
	if _, err = ListDataSourceFieldValues(ctx, stranger, sourceID, tableName, "region", 100); err == nil ||
		!strings.Contains(err.Error(), "不可访问") {
		t.Fatalf("不可见用户应被拒绝: %v", err)
	}
}

func TestFieldValuesReferencedDatabaseSource(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	stamp := ids.New()
	dbConfig := integrationDatabaseConfig(t)

	tableName := fieldValuesTableName("bi_fv_ref", stamp)
	if _, err := g.DB().Exec(ctx,
		"CREATE TABLE `"+tableName+"` (`id` INT NOT NULL AUTO_INCREMENT, `region` VARCHAR(64) NULL, PRIMARY KEY (`id`)) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
	); err != nil {
		t.Fatalf("创建引用库临时表失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DROP TABLE IF EXISTS `"+tableName+"`")
	})
	for _, value := range []any{"引用甲", "引用甲", "引用乙", "", nil} {
		if _, err := g.DB().Exec(ctx, "INSERT INTO `"+tableName+"` (`region`) VALUES (?)", value); err != nil {
			t.Fatalf("插入引用库临时表数据失败: %v", err)
		}
	}

	dataSourceConfigJSON, err := json.Marshal(map[string]any{
		"fields": []map[string]string{{"key": "region", "label": "地区"}},
		"database": map[string]any{
			"type": "mysql", "host": dbConfig.Host, "port": dbConfig.Port,
			"name": dbConfig.Database, "user": dbConfig.Username, "password": dbConfig.Password,
			"table": tableName,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	dataSourceID := ids.New()
	insertTestDataSourceRow(t, ctx, dataSourceID, "字段值引用库-"+stamp, "database", string(dataSourceConfigJSON), owner.ID, 0)
	biSourceID := insertTestFieldValuesBiSource(
		t, ctx, owner.ID, SourceTypeMySQL, "{}", dataSourceID, "字段值引用BI-"+stamp,
	)

	result, err := ListDataSourceFieldValues(ctx, owner, biSourceID, tableName, "region", 100)
	if err != nil {
		t.Fatalf("提取引用型数据库字段值: %v", err)
	}
	assertFieldValueCounts(t, result, map[string]int{"引用甲": 2, "引用乙": 1})
	if result.Values[0].Value != "引用甲" || result.Values[0].Count != 2 {
		t.Fatalf("引用型数据库结果降序不符: %+v", result.Values)
	}
}
