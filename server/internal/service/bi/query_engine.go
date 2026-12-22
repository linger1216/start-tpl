package bi

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
)

// previewColumns 是 PreviewResult 固定的列顺序。
func previewColumns() []string {
	return []string{"group", bi.VariantCurrent, bi.VariantLY, bi.VariantLP, bi.VariantYoY, bi.VariantMoM, bi.VariantShare}
}

// parseMetricDate 解析时间参数(YYYY-MM-DD 或 RFC3339)并归一到 UTC 当日零点。
func parseMetricDate(value string) (time.Time, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return time.Time{}, badRequestError("时间参数不能为空")
	}
	var parsed time.Time
	var err error
	if len(raw) == 10 {
		parsed, err = time.Parse("2006-01-02", raw)
	} else {
		layouts := []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"}
		for _, layout := range layouts {
			parsed, err = time.Parse(layout, raw)
			if err == nil {
				break
			}
		}
	}
	if err != nil {
		return time.Time{}, badRequestError("时间格式无效(需要 YYYY-MM-DD 或 RFC3339): " + value)
	}
	utc := parsed.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC), nil
}

func formatMetricDay(value time.Time) string {
	return value.UTC().Format("2006-01-02")
}

func metricDayStart(value time.Time) string {
	return formatMetricDay(value) + " 00:00:00"
}

func metricDayEnd(value time.Time) string {
	return formatMetricDay(value) + " 23:59:59"
}

// shiftMetricRange 按变体平移时间范围:ly 按年位移,lp 按区间长度位移。
func shiftMetricRange(start, end time.Time, variant string) (time.Time, time.Time) {
	switch variant {
	case bi.VariantLY:
		return start.AddDate(-1, 0, 0), end.AddDate(-1, 0, 0)
	case bi.VariantLP:
		spanDays := int(math.Round(end.Sub(start).Hours() / 24))
		offset := spanDays + 1
		return start.AddDate(0, 0, -offset), end.AddDate(0, 0, -offset)
	default:
		return start, end
	}
}

func floatPointer(value float64) *float64 {
	return &value
}

func roundRatio(value float64) float64 {
	return math.Round(value*1e6) / 1e6
}

// ratioValue 计算比率,分母为 0 时返回 null。
func ratioValue(numerator, denominator float64) *float64 {
	if denominator == 0 {
		return nil
	}
	return floatPointer(roundRatio(numerator / denominator))
}

// cellText 把 SQL 扫描出的值转成映射/键使用的字符串,nil 视为空串。
func cellText(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case []byte:
		return string(typed)
	case string:
		return typed
	case time.Time:
		return typed.Format("2006-01-02 15:04:05")
	default:
		return fmt.Sprint(value)
	}
}

// groupPartText 把分组列值转成最终展示的分组键片段,nil 输出 "-"。
func groupPartText(value any) string {
	if value == nil {
		return "-"
	}
	if at, ok := value.(time.Time); ok {
		return at.Format("2006-01-02 15:04:05")
	}
	return cellText(value)
}

// toFloat64 把 SQL 扫描出的值转成 float64。
func toFloat64(value any) float64 {
	switch typed := value.(type) {
	case nil:
		return 0
	case int:
		return float64(typed)
	case int8:
		return float64(typed)
	case int16:
		return float64(typed)
	case int32:
		return float64(typed)
	case int64:
		return float64(typed)
	case uint:
		return float64(typed)
	case uint8:
		return float64(typed)
	case uint16:
		return float64(typed)
	case uint32:
		return float64(typed)
	case uint64:
		return float64(typed)
	case float32:
		return float64(typed)
	case float64:
		return typed
	case bool:
		if typed {
			return 1
		}
		return 0
	case []byte:
		return parseFloatText(string(typed))
	case string:
		return parseFloatText(typed)
	default:
		return parseFloatText(fmt.Sprint(value))
	}
}

func parseFloatText(text string) float64 {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0
	}
	return value
}

// queryTable 是一次聚合查询的原始结果(分组列在前,聚合值列在最后)。
type queryTable struct {
	Columns []string
	Rows    [][]any
}

// applyGroupMappingRows 按映射规则把 source 归并为 target,并对重复行求和。
// fill=true 时补齐映射中所有缺失的 target 行(数值为 0)。
func applyGroupMappingRows(columns []string, rows [][]any, rules []bi.GroupMappingRow, groupColumnIndex int, fill bool) [][]any {
	if len(rules) == 0 {
		return rows
	}
	columnCount := len(columns)
	valueColumnIndex := columnCount - 1
	if valueColumnIndex < 0 || groupColumnIndex >= columnCount {
		return rows
	}
	valueToGroup := map[string]string{}
	targetValues := make([]string, 0, len(rules))
	seenTarget := map[string]bool{}
	for _, rule := range rules {
		if !seenTarget[rule.Target] {
			seenTarget[rule.Target] = true
			targetValues = append(targetValues, rule.Target)
		}
		valueToGroup[rule.Source] = rule.Target
	}
	keyOf := func(row []any) string {
		parts := make([]string, 0, columnCount-1)
		for index := 0; index < columnCount; index++ {
			if index == valueColumnIndex {
				continue
			}
			text := ""
			if index < len(row) {
				text = cellText(row[index])
			}
			if index == groupColumnIndex {
				if target, found := valueToGroup[text]; found {
					text = target
				}
			}
			parts = append(parts, text)
		}
		return strings.Join(parts, bi.SEP)
	}
	if len(rows) == 0 {
		if !fill {
			return rows
		}
		filled := make([][]any, 0, len(targetValues))
		for _, target := range targetValues {
			row := make([]any, columnCount)
			row[groupColumnIndex] = target
			row[valueColumnIndex] = 0.0
			filled = append(filled, row)
		}
		return filled
	}
	type groupedEntry struct {
		target   *string
		template []any
		count    float64
	}
	order := make([]string, 0, len(rows))
	grouped := make(map[string]*groupedEntry, len(rows))
	presentTargets := map[string]bool{}
	for _, row := range rows {
		sourceText := ""
		if groupColumnIndex < len(row) {
			sourceText = cellText(row[groupColumnIndex])
		}
		var target *string
		if mapped, found := valueToGroup[sourceText]; found {
			target = &mapped
		}
		key := keyOf(row)
		entry, exists := grouped[key]
		if !exists {
			template := make([]any, columnCount)
			copy(template, row)
			entry = &groupedEntry{target: target, template: template}
			grouped[key] = entry
			order = append(order, key)
		}
		if valueColumnIndex < len(row) {
			entry.count += toFloat64(row[valueColumnIndex])
		}
		if target != nil {
			presentTargets[*target] = true
		}
	}
	newRows := make([][]any, 0, len(order)+len(targetValues))
	for _, key := range order {
		entry := grouped[key]
		row := make([]any, columnCount)
		copy(row, entry.template)
		if entry.target != nil {
			row[groupColumnIndex] = *entry.target
		}
		row[valueColumnIndex] = entry.count
		newRows = append(newRows, row)
	}
	if fill {
		for _, target := range targetValues {
			if presentTargets[target] {
				continue
			}
			row := make([]any, columnCount)
			row[groupColumnIndex] = target
			row[valueColumnIndex] = 0.0
			newRows = append(newRows, row)
		}
	}
	return newRows
}

// applyGroupMappingsToTable 按分组字段顺序依次应用分组映射。
func applyGroupMappingsToTable(columns []string, rows [][]any, groups []bi.MetricGroup, rulesByID map[string][]bi.GroupMappingRow) [][]any {
	for index, group := range groups {
		mappingID := strings.TrimSpace(group.GroupMappingID)
		if mappingID == "" {
			continue
		}
		rules := rulesByID[mappingID]
		if len(rules) == 0 {
			continue
		}
		rows = applyGroupMappingRows(columns, rows, rules, index, group.ForceFill)
	}
	return rows
}

// loadGroupMappingRules 批量读取指标引用到的分组映射规则。
func loadGroupMappingRules(ctx context.Context, groups []bi.MetricGroup) (map[string][]bi.GroupMappingRow, error) {
	result := map[string][]bi.GroupMappingRow{}
	ids := make([]string, 0, len(groups))
	seen := map[string]bool{}
	for _, group := range groups {
		mappingID := strings.TrimSpace(group.GroupMappingID)
		if mappingID == "" || seen[mappingID] {
			continue
		}
		seen[mappingID] = true
		ids = append(ids, mappingID)
	}
	if len(ids) == 0 {
		return result, nil
	}
	records, err := g.DB().Model(groupMappingKind.table).
		WhereNull("deleted_at").
		WhereIn("id", ids).
		Fields("id", "config_json").
		All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		mappingID := recordString(record, "id")
		var rules []bi.GroupMappingRow
		if err = decodeJSONDocument(recordString(record, "config_json"), "分组映射配置", &rules); err != nil {
			return nil, err
		}
		result[mappingID] = rules
	}
	return result, nil
}

// buildGroupKey 用 SEP 拼接多个分组字段值。
func buildGroupKey(row []any, groupCount int) string {
	if groupCount <= 1 {
		if len(row) > 0 {
			return groupPartText(row[0])
		}
		return "-"
	}
	parts := make([]string, groupCount)
	for index := 0; index < groupCount; index++ {
		if index < len(row) {
			parts[index] = groupPartText(row[index])
		} else {
			parts[index] = "-"
		}
	}
	return strings.Join(parts, bi.SEP)
}

// buildGroupValueMap 把查询结果转成 group → 聚合值 的映射。
func buildGroupValueMap(rows [][]any, groupCount int) map[string]float64 {
	result := make(map[string]float64, len(rows))
	for _, row := range rows {
		if len(row) <= groupCount {
			continue
		}
		result[buildGroupKey(row, groupCount)] = toFloat64(row[len(row)-1])
	}
	return result
}

// computeVariantRows 根据本期/去年同期/上期结果集计算 6 个变体值。
func computeVariantRows(currentRows, lyRows, lpRows [][]any, groupCount int) []bi.PreviewRow {
	lyMap := buildGroupValueMap(lyRows, groupCount)
	lpMap := buildGroupValueMap(lpRows, groupCount)
	rows := make([]bi.PreviewRow, 0, len(currentRows))
	values := make([]float64, 0, len(currentRows))
	grandTotal := 0.0
	for _, row := range currentRows {
		if len(row) <= groupCount {
			continue
		}
		key := buildGroupKey(row, groupCount)
		current := toFloat64(row[len(row)-1])
		ly := lyMap[key]
		lp := lpMap[key]
		grandTotal += current
		rows = append(rows, bi.PreviewRow{
			Group:   key,
			Current: floatPointer(current),
			LY:      floatPointer(ly),
			LP:      floatPointer(lp),
			YoY:     ratioValue(current-ly, ly),
			MoM:     ratioValue(current-lp, lp),
		})
		values = append(values, current)
	}
	for index := range rows {
		if grandTotal == 0 {
			rows[index].Share = nil
			continue
		}
		rows[index].Share = floatPointer(roundRatio(values[index] / grandTotal))
	}
	return rows
}

// computeTotalRowByStrategy 按配置的合计策略计算合计行。
func computeTotalRowByStrategy(rows []bi.PreviewRow, totals []bi.TotalConfig) bi.PreviewRow {
	total := bi.PreviewRow{Group: "合计"}
	if len(rows) == 0 {
		return total
	}
	lookup := make(map[string]string, len(totals))
	for _, config := range totals {
		lookup[strings.ToLower(strings.TrimSpace(config.Variant))] = strings.ToUpper(strings.TrimSpace(config.Strategy))
	}
	aggregate := func(variant string, pick func(bi.PreviewRow) *float64) *float64 {
		strategy := lookup[variant]
		if strategy == "" {
			strategy = bi.TotalStrategyNone
		}
		if strategy == bi.TotalStrategyNone {
			return nil
		}
		values := make([]float64, 0, len(rows))
		for _, row := range rows {
			value := pick(row)
			if value == nil || math.IsNaN(*value) {
				continue
			}
			values = append(values, *value)
		}
		if len(values) == 0 {
			return nil
		}
		var result float64
		switch strategy {
		case bi.AggregationSum:
			for _, value := range values {
				result += value
			}
		case bi.AggregationAvg:
			for _, value := range values {
				result += value
			}
			result = result / float64(len(values))
		case bi.AggregationCount:
			result = float64(len(values))
		case bi.AggregationMax:
			result = values[0]
			for _, value := range values[1:] {
				if value > result {
					result = value
				}
			}
		case bi.AggregationMin:
			result = values[0]
			for _, value := range values[1:] {
				if value < result {
					result = value
				}
			}
		default:
			return nil
		}
		return floatPointer(result)
	}
	total.Current = aggregate(bi.VariantCurrent, func(row bi.PreviewRow) *float64 { return row.Current })
	total.LY = aggregate(bi.VariantLY, func(row bi.PreviewRow) *float64 { return row.LY })
	total.LP = aggregate(bi.VariantLP, func(row bi.PreviewRow) *float64 { return row.LP })
	total.YoY = aggregate(bi.VariantYoY, func(row bi.PreviewRow) *float64 { return row.YoY })
	total.MoM = aggregate(bi.VariantMoM, func(row bi.PreviewRow) *float64 { return row.MoM })
	total.Share = aggregate(bi.VariantShare, func(row bi.PreviewRow) *float64 { return row.Share })
	return total
}

// buildDefaultTotalRow 在未配置合计策略时按求和口径生成合计行。
func buildDefaultTotalRow(rows []bi.PreviewRow) bi.PreviewRow {
	total := bi.PreviewRow{Group: "合计"}
	if len(rows) == 0 {
		return total
	}
	var sumCurrent, sumLY, sumLP float64
	for _, row := range rows {
		if row.Current != nil {
			sumCurrent += *row.Current
		}
		if row.LY != nil {
			sumLY += *row.LY
		}
		if row.LP != nil {
			sumLP += *row.LP
		}
	}
	total.Current = floatPointer(sumCurrent)
	total.LY = floatPointer(sumLY)
	total.LP = floatPointer(sumLP)
	total.YoY = ratioValue(sumCurrent-sumLY, sumLY)
	total.MoM = ratioValue(sumCurrent-sumLP, sumLP)
	total.Share = floatPointer(1)
	return total
}

// applyMetricView 应用 groupValue 单行筛选与分页。
func applyMetricView(result bi.PreviewResult, view MetricView) bi.PreviewResult {
	if strings.TrimSpace(view.GroupValue) != "" {
		matchedIndex := -1
		for index := range result.Rows {
			if result.Rows[index].Group == view.GroupValue {
				matchedIndex = index
				break
			}
		}
		if matchedIndex >= 0 {
			row := result.Rows[matchedIndex]
			result.Rows = []bi.PreviewRow{row}
			result.Total = row
		} else {
			result.Rows = []bi.PreviewRow{}
		}
	}
	if view.Page > 0 && view.PageSize > 0 {
		start := (view.Page - 1) * view.PageSize
		if start >= len(result.Rows) {
			result.Rows = []bi.PreviewRow{}
		} else {
			end := min(start+view.PageSize, len(result.Rows))
			result.Rows = result.Rows[start:end]
		}
	}
	if result.Rows == nil {
		result.Rows = []bi.PreviewRow{}
	}
	return result
}

// metricQueryPlan 封装一次指标查询的方言、字段解析器、固定过滤与执行函数。
type metricQueryPlan struct {
	dialect        string
	tableName      string
	queryRows      func(ctx context.Context, sqlText string, args []any) ([]string, [][]any, error)
	accessor       metricFieldAccessor
	baseConditions func(*sqlArgumentBuilder) []string
	limitClause    func(int) string
	validate       func(bi.MetricConfig) error
}

// ensureMetricQueryColumns 在空结果集时补齐分组列与聚合值列,保证分组映射 fill 正常。
func ensureMetricQueryColumns(columns []string, groupCount int) []string {
	expected := groupCount + 1
	if len(columns) >= expected {
		return columns
	}
	filled := make([]string, 0, expected)
	for index := 0; index < groupCount; index++ {
		filled = append(filled, "g"+strconv.Itoa(index))
	}
	filled = append(filled, "val")
	return filled
}

// executeMetricQuery 是查询引擎入口:计算本期/同期/上期并输出 PreviewResult。
func executeMetricQuery(ctx context.Context, plan *metricQueryPlan, config bi.MetricConfig, view MetricView) (bi.PreviewResult, error) {
	if plan == nil || plan.queryRows == nil {
		return bi.PreviewResult{}, badRequestError("指标查询执行器未初始化")
	}
	if plan.validate != nil {
		if err := plan.validate(config); err != nil {
			return bi.PreviewResult{}, err
		}
	} else if err := validateMetricConfig(config); err != nil {
		return bi.PreviewResult{}, err
	}
	rangeInput := view.TimeRange
	if rangeInput == nil || strings.TrimSpace(rangeInput.StartTime) == "" || strings.TrimSpace(rangeInput.EndTime) == "" {
		rangeInput = config.DefaultTimeRange
	}
	if rangeInput == nil {
		return bi.PreviewResult{}, badRequestError("缺少查询时间范围")
	}
	startDate, err := parseMetricDate(rangeInput.StartTime)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	endDate, err := parseMetricDate(rangeInput.EndTime)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	if startDate.After(endDate) {
		return bi.PreviewResult{}, badRequestError("开始时间不能晚于结束时间")
	}
	aggregation, err := resolveMetricAggregationExpression(plan, config.Aggregation[0])
	if err != nil {
		return bi.PreviewResult{}, err
	}
	groups := make([]bi.MetricGroup, 0, len(config.Groups))
	groupFields := make([]string, 0, len(config.Groups))
	for _, group := range config.Groups {
		if strings.TrimSpace(group.Field) == "" {
			continue
		}
		groups = append(groups, group)
		groupFields = append(groupFields, group.Field)
	}
	mappingRules, err := loadGroupMappingRules(ctx, groups)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	limit := 0
	if len(groupFields) > 0 {
		limit = maxResultRows
	}
	tableName := config.MainTableName
	if strings.TrimSpace(plan.tableName) != "" {
		tableName = plan.tableName
	}
	runQuery := func(rangeStart, rangeEnd time.Time) (*queryTable, error) {
		sqlText, args, buildErr := buildMetricSQL(metricQuerySpec{
			dialect:        plan.dialect,
			tableName:      tableName,
			groupFields:    groupFields,
			aggregation:    aggregation,
			accessor:       plan.accessor,
			joins:          config.Filter.Joins,
			conditions:     config.Filter.Conditions,
			timeField:      config.SearchTimeField,
			startTime:      metricDayStart(rangeStart),
			endTime:        metricDayEnd(rangeEnd),
			limit:          limit,
			baseConditions: plan.baseConditions,
			limitClause:    plan.limitClause,
		})
		if buildErr != nil {
			return nil, buildErr
		}
		columns, rows, queryErr := plan.queryRows(ctx, sqlText, args)
		if queryErr != nil {
			return nil, queryErr
		}
		columns = ensureMetricQueryColumns(columns, len(groupFields))
		return &queryTable{Columns: columns, Rows: rows}, nil
	}
	currentTable, err := runQuery(startDate, endDate)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	lpStart, lpEnd := shiftMetricRange(startDate, endDate, bi.VariantLP)
	lpTable, err := runQuery(lpStart, lpEnd)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	lyStart, lyEnd := shiftMetricRange(startDate, endDate, bi.VariantLY)
	lyTable, err := runQuery(lyStart, lyEnd)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	for _, table := range []*queryTable{currentTable, lpTable, lyTable} {
		table.Rows = applyGroupMappingsToTable(table.Columns, table.Rows, groups, mappingRules)
	}
	meta := bi.PreviewMeta{StartTime: formatMetricDay(startDate), EndTime: formatMetricDay(endDate)}

	if len(groupFields) == 0 {
		current := scalarAggregateValue(currentTable.Rows)
		ly := scalarAggregateValue(lyTable.Rows)
		lp := scalarAggregateValue(lpTable.Rows)
		share := 1.0
		row := bi.PreviewRow{
			Group:   "",
			Current: floatPointer(current),
			LY:      floatPointer(ly),
			LP:      floatPointer(lp),
			YoY:     ratioValue(current-ly, ly),
			MoM:     ratioValue(current-lp, lp),
			Share:   &share,
		}
		total := row
		total.Group = "合计"
		result := bi.PreviewResult{
			Rows:    []bi.PreviewRow{row},
			Total:   total,
			Columns: previewColumns(),
			Meta:    meta,
		}
		return applyMetricView(result, view), nil
	}

	rows := computeVariantRows(currentTable.Rows, lyTable.Rows, lpTable.Rows, len(groupFields))
	var total bi.PreviewRow
	if len(config.Total) > 0 {
		total = computeTotalRowByStrategy(rows, config.Total)
	} else {
		total = buildDefaultTotalRow(rows)
	}
	result := bi.PreviewResult{
		Rows:    rows,
		Total:   total,
		Columns: previewColumns(),
		Meta:    meta,
	}
	return applyMetricView(result, view), nil
}

func resolveMetricAggregationExpression(plan *metricQueryPlan, aggregation bi.Aggregation) (string, error) {
	if plan.accessor != nil {
		return plan.accessor.aggregationExpression(aggregation)
	}
	return buildAggregationExpression(plan.dialect, aggregation)
}

func scalarAggregateValue(rows [][]any) float64 {
	if len(rows) == 0 || len(rows[0]) == 0 {
		return 0
	}
	return toFloat64(rows[0][len(rows[0])-1])
}
