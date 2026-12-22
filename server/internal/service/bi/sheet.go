package bi

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

// defaultSheetTotalConfigs 是报表预览未配置合计策略时的默认口径。
var defaultSheetTotalConfigs = []bi.TotalConfig{
	{Variant: bi.VariantCurrent, Strategy: bi.AggregationSum},
	{Variant: bi.VariantLY, Strategy: bi.AggregationSum},
	{Variant: bi.VariantLP, Strategy: bi.AggregationSum},
	{Variant: bi.VariantYoY, Strategy: bi.TotalStrategyNone},
	{Variant: bi.VariantMoM, Strategy: bi.TotalStrategyNone},
	{Variant: bi.VariantShare, Strategy: bi.TotalStrategyNone},
}

var sheetTotalVariantOrder = []string{
	bi.VariantCurrent, bi.VariantLY, bi.VariantLP,
	bi.VariantYoY, bi.VariantMoM, bi.VariantShare,
}

func decodeSheetRecord(record gdb.Record) (Sheet, error) {
	item := Sheet{
		ID:          recordString(record, "id"),
		Name:        recordString(record, "name"),
		Description: recordString(record, "description"),
		Share:       recordInt(record, "share"),
		Status:      recordInt(record, "status"),
		CreatedBy:   recordString(record, "created_by"),
		UpdatedBy:   recordString(record, "updated_by"),
		CreatedAt:   recordTime(record, "created_at"),
		UpdatedAt:   recordTime(record, "updated_at"),
	}
	if err := decodeJSONDocument(recordString(record, "config_json"), "报表配置", &item.Config); err != nil {
		return Sheet{}, err
	}
	item.Config = normalizeSheetConfig(item.Config)
	return item, nil
}

// normalizeSheetConfig 补齐返回给前端的空集合,避免 null。
func normalizeSheetConfig(config bi.SheetConfig) bi.SheetConfig {
	if config.Columns == nil {
		config.Columns = []bi.SheetColumnConfig{}
	}
	if config.Total.Strategies == nil {
		config.Total.Strategies = map[string]string{}
	}
	if config.Appearance == nil {
		config.Appearance = map[string]any{}
	}
	return config
}

func validateSheetConfig(config bi.SheetConfig) error {
	if len(config.Columns) == 0 {
		return badRequestError("报表至少需要一列")
	}
	for _, column := range config.Columns {
		if strings.TrimSpace(column.ID) == "" {
			return badRequestError("报表列 ID 不能为空")
		}
	}
	return nil
}

// ListSheets 返回当前用户可见报表分页列表。
func ListSheets(ctx context.Context, actor Actor, filter ListFilter) ([]Sheet, int, error) {
	base := g.DB().Model(sheetKind.table).WhereNull("deleted_at")
	model, err := applyResourceScope(ctx, base, sheetKind, actor, filter.Scope)
	if err != nil {
		return nil, 0, err
	}
	model = listFilterModel(model, filter)
	total, err := model.Count()
	if err != nil {
		return nil, 0, err
	}
	page, size := PageBounds(filter.Page, filter.PageSize)
	records, err := model.OrderDesc("created_at").OrderAsc("id").Page(page, size).All()
	if err != nil {
		return nil, 0, err
	}
	items := make([]Sheet, 0, len(records))
	creatorIDs := make([]string, 0, len(records))
	for _, record := range records {
		item, decodeErr := decodeSheetRecord(record)
		if decodeErr != nil {
			return nil, 0, decodeErr
		}
		items = append(items, item)
		creatorIDs = append(creatorIDs, item.CreatedBy)
	}
	names, err := userNamesByIDs(ctx, creatorIDs)
	if err != nil {
		return nil, 0, err
	}
	for index := range items {
		items[index].CreatedByName = names[items[index].CreatedBy]
		items[index].CanManage = canManageResource(actor, items[index].CreatedBy)
	}
	return items, total, nil
}

// GetSheet 读取一条可见报表。
func GetSheet(ctx context.Context, actor Actor, id string) (Sheet, error) {
	record, err := visibleResourceRecord(ctx, sheetKind, actor, id, "报表")
	if err != nil {
		return Sheet{}, err
	}
	item, err := decodeSheetRecord(record)
	if err != nil {
		return Sheet{}, err
	}
	names, err := userNamesByIDs(ctx, []string{item.CreatedBy})
	if err != nil {
		return Sheet{}, err
	}
	item.CreatedByName = names[item.CreatedBy]
	item.CanManage = canManageResource(actor, item.CreatedBy)
	return item, nil
}

// CreateSheet 新建报表。
func CreateSheet(ctx context.Context, actor Actor, input SheetInput) (Sheet, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Sheet{}, badRequestError("报表名称不能为空")
	}
	config := normalizeSheetConfig(input.Config)
	if err := validateSheetConfig(config); err != nil {
		return Sheet{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, 1))
	if err != nil {
		return Sheet{}, err
	}
	document, err := encodeJSONDocument(config, "报表配置")
	if err != nil {
		return Sheet{}, err
	}
	id := ids.New()
	now := gtime.Now()
	if _, err = g.DB().Model(sheetKind.table).Data(g.Map{
		"id":          id,
		"name":        name,
		"description": strings.TrimSpace(input.Description),
		"config_json": document,
		"share":       normalizeResourceShare(input.Share),
		"status":      status,
		"created_at":  now,
		"updated_at":  now,
		"created_by":  actor.ID,
		"updated_by":  actor.ID,
	}).Insert(); err != nil {
		return Sheet{}, err
	}
	return GetSheet(ctx, actor, id)
}

// UpdateSheet 更新报表。
func UpdateSheet(ctx context.Context, actor Actor, id string, input SheetInput) (Sheet, error) {
	record, err := visibleResourceRecord(ctx, sheetKind, actor, id, "报表")
	if err != nil {
		return Sheet{}, err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "报表"); err != nil {
		return Sheet{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Sheet{}, badRequestError("报表名称不能为空")
	}
	config := normalizeSheetConfig(input.Config)
	if err = validateSheetConfig(config); err != nil {
		return Sheet{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, recordInt(record, "status")))
	if err != nil {
		return Sheet{}, err
	}
	document, err := encodeJSONDocument(config, "报表配置")
	if err != nil {
		return Sheet{}, err
	}
	if _, err = g.DB().Model(sheetKind.table).
		Where("id", id).
		WhereNull("deleted_at").
		Data(g.Map{
			"name":        name,
			"description": strings.TrimSpace(input.Description),
			"config_json": document,
			"share":       normalizeResourceShare(input.Share),
			"status":      status,
			"updated_at":  gtime.Now(),
			"updated_by":  actor.ID,
		}).Update(); err != nil {
		return Sheet{}, err
	}
	return GetSheet(ctx, actor, id)
}

// RemoveSheet 软删报表,并连带失效关联分享。
func RemoveSheet(ctx context.Context, actor Actor, id string) error {
	record, err := visibleResourceRecord(ctx, sheetKind, actor, id, "报表")
	if err != nil {
		return err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "报表"); err != nil {
		return err
	}
	if err = invalidateTargetShares(ctx, bi.TargetTypeSheet, id, actor.ID); err != nil {
		return err
	}
	removed, err := softDeleteResource(ctx, sheetKind.table, id, actor.ID)
	if err != nil {
		return err
	}
	if removed == 0 {
		return notFoundError("报表")
	}
	return nil
}

// strategiesToTotalConfigs 把报表 total.strategies 转成合计策略列表,过滤 NONE。
func strategiesToTotalConfigs(strategies map[string]string) []bi.TotalConfig {
	if len(strategies) == 0 {
		return nil
	}
	normalized := make(map[string]string, len(strategies))
	for variant, strategy := range strategies {
		normalized[strings.ToLower(strings.TrimSpace(variant))] = strings.ToUpper(strings.TrimSpace(strategy))
	}
	configs := make([]bi.TotalConfig, 0, len(strategies))
	for _, variant := range sheetTotalVariantOrder {
		strategy := normalized[variant]
		if strategy == "" || strategy == bi.TotalStrategyNone || !supportedTotalStrategies[strategy] {
			continue
		}
		configs = append(configs, bi.TotalConfig{Variant: variant, Strategy: strategy})
	}
	return configs
}

// resolveSheetTotalConfigs 依次取报表策略、指标配置策略与默认策略。
func resolveSheetTotalConfigs(strategies map[string]string, metricTotals []bi.TotalConfig) []bi.TotalConfig {
	if len(strategies) > 0 {
		return strategiesToTotalConfigs(strategies)
	}
	if len(metricTotals) > 0 {
		return metricTotals
	}
	return defaultSheetTotalConfigs
}

// computeSheetPreviewTotal 按策略计算报表列合计;current/ly/lp 缺失时回退 0。
func computeSheetPreviewTotal(rows []bi.PreviewRow, totals []bi.TotalConfig) bi.PreviewRow {
	total := computeTotalRowByStrategy(rows, totals)
	if total.Current == nil {
		total.Current = floatPointer(0)
	}
	if total.LY == nil {
		total.LY = floatPointer(0)
	}
	if total.LP == nil {
		total.LP = floatPointer(0)
	}
	return total
}

// PreviewSheet 按列并发查询已保存指标并计算各列合计;单列失败返回空数组。
func PreviewSheet(ctx context.Context, actor Actor, columns []bi.SheetPreviewColumn, total *bi.SheetTotalConfig) bi.SheetPreviewResult {
	result := bi.SheetPreviewResult{
		Rows:   make(map[string][]bi.PreviewRow, len(columns)),
		Totals: make(map[string]bi.PreviewRow, len(columns)),
	}
	var sheetStrategies map[string]string
	if total != nil {
		sheetStrategies = total.Strategies
	}
	for _, column := range columns {
		columnID := strings.TrimSpace(column.ColumnID)
		if columnID == "" {
			continue
		}
		result.Rows[columnID] = []bi.PreviewRow{}
		result.Totals[columnID] = computeSheetPreviewTotal(nil, nil)
		metric, err := GetMetric(ctx, actor, strings.TrimSpace(column.MetricID))
		if err != nil {
			g.Log().Warningf(ctx, "报表预览列指标不可用 column=%s metric=%s: %v", columnID, column.MetricID, err)
			continue
		}
		queried, err := QueryMetric(ctx, actor, metric.ID, MetricView{TimeRange: column.TimeRange})
		if err != nil {
			g.Log().Warningf(ctx, "报表预览列查询失败 column=%s metric=%s: %v", columnID, metric.ID, err)
			continue
		}
		rows := queried.Rows
		if rows == nil {
			rows = []bi.PreviewRow{}
		}
		result.Rows[columnID] = rows
		configs := resolveSheetTotalConfigs(sheetStrategies, metric.Config.Total)
		result.Totals[columnID] = computeSheetPreviewTotal(rows, configs)
	}
	return result
}
