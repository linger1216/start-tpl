package bi

import (
	"context"
	"strconv"
	"strings"

	"stacktpl/server/internal/model/bi"
)

// RowKeyGroup 是 metric 分组里最细粒度的行 key 字段与映射。
type RowKeyGroup struct {
	Field          string
	GroupMappingID string
}

// CompatContext 是兼容性检查预取的数据:
// mappingTargets: groupMappingId -> target 去重集合;
// rawValuesByMetric: metricId -> field -> distinct raw values。
type CompatContext struct {
	MappingTargets    map[string][]string
	RawValuesByMetric map[string]map[string][]string
}

// getRowKeyGroup 取 metric groups 数组最后一个非空 field 及其映射。
func getRowKeyGroup(metric Metric) (RowKeyGroup, bool) {
	groups := metric.Config.Groups
	for index := len(groups) - 1; index >= 0; index-- {
		field := strings.TrimSpace(groups[index].Field)
		if field != "" {
			return RowKeyGroup{Field: field, GroupMappingID: strings.TrimSpace(groups[index].GroupMappingID)}, true
		}
	}
	return RowKeyGroup{}, false
}

// getRowKeyField 取 metric 的行 key field 名;无分组返回空串。
func getRowKeyField(metric Metric) string {
	group, ok := getRowKeyGroup(metric)
	if !ok {
		return ""
	}
	return group.Field
}

// sheetColumnMetricID 从列节点 data 中读取绑定的 metric ID。
func sheetColumnMetricID(column bi.SheetColumnConfig) string {
	switch data := column.Data.(type) {
	case map[string]any:
		value, _ := data["id"].(string)
		return strings.TrimSpace(value)
	case map[string]string:
		return strings.TrimSpace(data["id"])
	}
	return ""
}

// getCompatDisplayValues 取 metric 在某字段上的展示值集合:mapping target 优先,否则 raw。
func getCompatDisplayValues(metric Metric, context CompatContext, fieldName string) (map[string]bool, bool) {
	var mappingID string
	for _, group := range metric.Config.Groups {
		if strings.TrimSpace(group.Field) == fieldName {
			mappingID = strings.TrimSpace(group.GroupMappingID)
			break
		}
	}
	if mappingID != "" {
		if targets := context.MappingTargets[mappingID]; len(targets) > 0 {
			values := make(map[string]bool, len(targets))
			for _, value := range targets {
				values[value] = true
			}
			return values, true
		}
	}
	byField := context.RawValuesByMetric[metric.ID]
	if byField == nil {
		return nil, false
	}
	raw := byField[fieldName]
	if len(raw) == 0 {
		return nil, false
	}
	values := make(map[string]bool, len(raw))
	for _, value := range raw {
		values[value] = true
	}
	return values, true
}

func compatSubsetOrEqual(left, right map[string]bool) bool {
	for value := range left {
		if !right[value] {
			return false
		}
	}
	return true
}

func compatSetsEqual(left, right map[string]bool) bool {
	if len(left) != len(right) {
		return false
	}
	return compatSubsetOrEqual(left, right)
}

func describeCompatMappingImpact(aMapped, bMapped bool, existingName, newName string) string {
	switch {
	case aMapped && bMapped:
		return `"` + newName + `" 的分组映射会被 "` + existingName + `" 的映射覆盖`
	case aMapped && !bMapped:
		return `"` + newName + `" 的分组值会按 "` + existingName + `" 的映射展示`
	case !aMapped && bMapped:
		return `"` + newName + `" 的分组映射不生效 ("` + existingName + `" 未配置映射)`
	}
	return ""
}

// checkMetricCompatShape 只按指标定义判定分组形状是否兼容;decided 为 false 表示需继续比对值集合。
func checkMetricCompatShape(newMetric, existingMetric Metric) (RowKeyGroup, RowKeyGroup, bi.SheetCompatResult, bool) {
	existingRowKey, existingGrouped := getRowKeyGroup(existingMetric)
	newRowKey, newGrouped := getRowKeyGroup(newMetric)
	if existingGrouped && !newGrouped {
		return RowKeyGroup{}, RowKeyGroup{}, bi.SheetCompatResult{OK: false, Reason: "标量指标不能与分组指标混合在同一表格中"}, true
	}
	if !existingGrouped && newGrouped {
		return RowKeyGroup{}, RowKeyGroup{}, bi.SheetCompatResult{OK: false, Reason: "分组指标不能与标量指标混合在同一表格中"}, true
	}
	if !existingGrouped && !newGrouped {
		return RowKeyGroup{}, RowKeyGroup{}, bi.SheetCompatResult{OK: true}, true
	}
	if existingRowKey.Field != newRowKey.Field && existingRowKey.GroupMappingID == "" && newRowKey.GroupMappingID == "" {
		return existingRowKey, newRowKey, bi.SheetCompatResult{
			OK:     false,
			Reason: `分组字段 "` + existingRowKey.Field + `" 和 "` + newRowKey.Field + `" 都未配置映射, 值无法对齐`,
		}, true
	}
	return existingRowKey, newRowKey, bi.SheetCompatResult{}, false
}

// checkMetricCompat 检查新指标能否加入已有报表列树(规则与归档 metric-compat 一致)。
func checkMetricCompat(newMetric Metric, existingMetric *Metric, context CompatContext) bi.SheetCompatResult {
	if existingMetric == nil {
		return bi.SheetCompatResult{OK: true}
	}

	existingRowKey, newRowKey, result, decided := checkMetricCompatShape(newMetric, *existingMetric)
	if decided {
		return result
	}

	sameField := existingRowKey.Field == newRowKey.Field
	aMapped := existingRowKey.GroupMappingID != ""
	bMapped := newRowKey.GroupMappingID != ""

	aValues, aOK := getCompatDisplayValues(*existingMetric, context, existingRowKey.Field)
	bValues, bOK := getCompatDisplayValues(newMetric, context, newRowKey.Field)
	if !aOK || !bOK {
		return bi.SheetCompatResult{OK: true}
	}

	if !sameField {
		switch {
		case aMapped && !bMapped:
			if !compatSubsetOrEqual(bValues, aValues) {
				return bi.SheetCompatResult{
					OK:     false,
					Reason: `"` + newMetric.Name + `" 的原始值不在 "` + existingMetric.Name + `" 的分组映射范围内`,
				}
			}
		case aMapped && bMapped:
			if !compatSetsEqual(aValues, bValues) {
				return bi.SheetCompatResult{
					OK:     false,
					Reason: `"` + existingMetric.Name + `" 与 "` + newMetric.Name + `" 的分组映射值集合不一致`,
				}
			}
		case !aMapped && bMapped:
			if !compatSubsetOrEqual(bValues, aValues) {
				return bi.SheetCompatResult{
					OK:     false,
					Reason: `"` + newMetric.Name + `" 的分组映射值不在 "` + existingMetric.Name + `" 的分组范围内`,
				}
			}
		}
	}

	missing := make([]string, 0)
	for value := range bValues {
		if !aValues[value] {
			missing = append(missing, value)
		}
	}
	if len(missing) > 0 {
		preview := make([]string, 0, 3)
		for index, value := range missing {
			if index >= 3 {
				break
			}
			preview = append(preview, `"`+value+`"`)
		}
		reason := `"` + newMetric.Name + `" 的分组值 ` + strings.Join(preview, ", ")
		if len(missing) > 3 {
			reason += ` 等 ` + strconv.Itoa(len(missing)) + ` 个`
		}
		reason += ` 不在 "` + existingMetric.Name + `" 的分组范围内`
		return bi.SheetCompatResult{OK: false, Reason: reason}
	}

	if sameField {
		if warning := describeCompatMappingImpact(aMapped, bMapped, existingMetric.Name, newMetric.Name); warning != "" {
			return bi.SheetCompatResult{OK: true, Warnings: []string{warning}}
		}
	}
	return bi.SheetCompatResult{OK: true}
}

// loadCompatExistingMetric 读取现有列树中第一个可用的 metric 指标定义;不可见/不存在跳过。
func loadCompatExistingMetric(
	ctx context.Context,
	actor Actor,
	columns []bi.SheetColumnConfig,
	newMetric Metric,
	getMetric func(context.Context, Actor, string) (Metric, error),
) (Metric, bool) {
	for _, column := range columns {
		if column.Mode != "metric" {
			continue
		}
		metricID := sheetColumnMetricID(column)
		if metricID == "" {
			continue
		}
		if metricID == newMetric.ID {
			return newMetric, true
		}
		metric, err := getMetric(ctx, actor, metricID)
		if err != nil {
			continue
		}
		return metric, true
	}
	return Metric{}, false
}

// collectCompatMetrics 返回兼容检查需要的指标:新指标与首个现有指标(去重)。
func collectCompatMetrics(newMetric Metric, existingMetric *Metric) []Metric {
	metrics := []Metric{newMetric}
	if existingMetric != nil && existingMetric.ID != newMetric.ID {
		metrics = append(metrics, *existingMetric)
	}
	return metrics
}

// loadCompatMappingTargets 读取相关分组映射的 target 去重集合。
func loadCompatMappingTargets(ctx context.Context, metrics []Metric) (map[string][]string, error) {
	mappingIDs := make([]string, 0)
	seen := map[string]bool{}
	for _, metric := range metrics {
		for _, group := range metric.Config.Groups {
			mappingID := strings.TrimSpace(group.GroupMappingID)
			if mappingID != "" && !seen[mappingID] {
				seen[mappingID] = true
				mappingIDs = append(mappingIDs, mappingID)
			}
		}
	}
	targets := map[string][]string{}
	if len(mappingIDs) == 0 {
		return targets, nil
	}
	records, err := resourceKindModel(ctx, groupMappingKind).
		WhereNull("deleted_at").
		WhereIn("id", mappingIDs).
		Fields("id", "config_json").
		All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		var rows []bi.GroupMappingRow
		if decodeErr := decodeJSONDocument(recordString(record, "config_json"), "分组映射配置", &rows); decodeErr != nil {
			continue
		}
		unique := make([]string, 0)
		seenTarget := map[string]bool{}
		for _, row := range rows {
			target := strings.TrimSpace(row.Target)
			if target == "" || seenTarget[target] {
				continue
			}
			seenTarget[target] = true
			unique = append(unique, target)
		}
		targets[recordString(record, "id")] = unique
	}
	return targets, nil
}

// loadCompatRawValues 现查必要分组指标的 row key distinct 值;失败跳过不阻塞。
func loadCompatRawValues(
	ctx context.Context,
	actor Actor,
	metrics []Metric,
	queryMetric func(context.Context, Actor, string, MetricView) (bi.PreviewResult, error),
) map[string]map[string][]string {
	raw := map[string]map[string][]string{}
	seenMetric := map[string]bool{}
	for _, metric := range metrics {
		if seenMetric[metric.ID] {
			continue
		}
		seenMetric[metric.ID] = true
		rowKey := getRowKeyField(metric)
		if rowKey == "" {
			continue
		}
		result, err := queryMetric(ctx, actor, metric.ID, MetricView{})
		if err != nil {
			continue
		}
		seen := map[string]bool{}
		values := make([]string, 0)
		for _, row := range result.Rows {
			parts := strings.Split(row.Group, bi.SEP)
			value := parts[len(parts)-1]
			if value == "" || seen[value] {
				continue
			}
			seen[value] = true
			values = append(values, value)
		}
		raw[metric.ID] = map[string][]string{rowKey: values}
	}
	return raw
}

// CheckSheetCompat 读取报表与指标定义,收集数据后执行兼容性检查。
// sheetId 为空、报表不存在、新指标不存在/不可见时直接放行。
func CheckSheetCompat(ctx context.Context, actor Actor, sheetID, newMetricID string) (bi.SheetCompatResult, error) {
	sheetID = strings.TrimSpace(sheetID)
	if sheetID == "" {
		return bi.SheetCompatResult{OK: true}, nil
	}
	newMetricID = strings.TrimSpace(newMetricID)
	if newMetricID == "" {
		return bi.SheetCompatResult{OK: true}, nil
	}
	record, err := resourceKindModel(ctx, sheetKind).
		WhereNull("deleted_at").
		Where("id", sheetID).
		Fields("id", "config_json").
		One()
	if err != nil {
		return bi.SheetCompatResult{}, err
	}
	if record.IsEmpty() {
		return bi.SheetCompatResult{OK: true}, nil
	}
	var config bi.SheetConfig
	if err = decodeJSONDocument(recordString(record, "config_json"), "报表配置", &config); err != nil {
		return bi.SheetCompatResult{}, err
	}
	newMetric, err := GetMetric(ctx, actor, newMetricID)
	if err != nil {
		return bi.SheetCompatResult{OK: true}, nil
	}
	existingMetric, hasExisting := loadCompatExistingMetric(ctx, actor, config.Columns, newMetric, GetMetric)
	if !hasExisting {
		return bi.SheetCompatResult{OK: true}, nil
	}
	if _, _, result, decided := checkMetricCompatShape(newMetric, existingMetric); decided {
		return result, nil
	}
	metrics := collectCompatMetrics(newMetric, &existingMetric)
	mappingTargets, err := loadCompatMappingTargets(ctx, metrics)
	if err != nil {
		return bi.SheetCompatResult{}, err
	}
	rawValues := loadCompatRawValues(ctx, actor, metrics, QueryMetric)
	return checkMetricCompat(newMetric, &existingMetric, CompatContext{
		MappingTargets:    mappingTargets,
		RawValuesByMetric: rawValues,
	}), nil
}
