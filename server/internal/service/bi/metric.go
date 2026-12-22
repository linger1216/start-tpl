package bi

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

var supportedVariants = map[string]bool{
	bi.VariantCurrent: true, bi.VariantLY: true, bi.VariantLP: true,
	bi.VariantYoY: true, bi.VariantMoM: true, bi.VariantShare: true,
}

var supportedTotalStrategies = map[string]bool{
	bi.AggregationSum: true, bi.AggregationAvg: true, bi.AggregationCount: true,
	bi.AggregationMax: true, bi.AggregationMin: true, bi.TotalStrategyNone: true,
}

func decodeMetricRecord(record gdb.Record) (Metric, error) {
	item := Metric{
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
	if err := decodeJSONDocument(recordString(record, "config_json"), "指标配置", &item.Config); err != nil {
		return Metric{}, err
	}
	if item.Config.Groups == nil {
		item.Config.Groups = []bi.MetricGroup{}
	}
	if item.Config.Aggregation == nil {
		item.Config.Aggregation = []bi.Aggregation{}
	}
	if item.Config.Filter.Joins == nil {
		item.Config.Filter.Joins = []bi.FilterJoin{}
	}
	return item, nil
}

// validateMetricConfig 校验指标配置的字段、聚合与合计策略。
func validateMetricConfig(config bi.MetricConfig) error {
	if strings.TrimSpace(config.DataSourceID) == "" {
		return badRequestError("指标必须选择数据源")
	}
	if err := validateIdentifier(config.MainTableName, "主表名"); err != nil {
		return err
	}
	if strings.TrimSpace(config.SearchTimeField) == "" {
		return badRequestError("指标必须配置时间字段")
	}
	if err := validateFieldIdentifier(config.SearchTimeField, "时间字段"); err != nil {
		return err
	}
	for index, group := range config.Groups {
		if strings.TrimSpace(group.Field) == "" {
			return badRequestError("第 " + strconv.Itoa(index+1) + " 个分组字段不能为空")
		}
		if err := validateFieldIdentifier(group.Field, "分组字段"); err != nil {
			return err
		}
		if len(strings.TrimSpace(group.GroupMappingID)) > 36 {
			return badRequestError("分组映射 ID 长度不能超过 36")
		}
	}
	if len(config.Aggregation) == 0 {
		return badRequestError("至少需要一个聚合配置")
	}
	for index, aggregation := range config.Aggregation {
		kind := strings.ToUpper(strings.TrimSpace(aggregation.Type))
		switch kind {
		case bi.AggregationCount:
			if strings.TrimSpace(aggregation.Field) != "" {
				if err := validateFieldIdentifier(aggregation.Field, "聚合字段"); err != nil {
					return err
				}
			}
		case bi.AggregationSum, bi.AggregationAvg, bi.AggregationMax, bi.AggregationMin:
			if strings.TrimSpace(aggregation.Field) == "" {
				return badRequestError("第 " + strconv.Itoa(index+1) + " 个聚合必须配置字段")
			}
			if err := validateFieldIdentifier(aggregation.Field, "聚合字段"); err != nil {
				return err
			}
		default:
			return badRequestError("不支持的聚合类型: " + aggregation.Type)
		}
	}
	if err := validateFilterJoins(config.Filter.Joins); err != nil {
		return err
	}
	if err := validateFilterConditionNode(config.Filter.Conditions); err != nil {
		return err
	}
	if err := validateMetricTotalConfigs(config.Total); err != nil {
		return err
	}
	return validateMetricDefaultTimeRange(config.DefaultTimeRange)
}

// ListMetrics 返回当前用户可见指标分页列表,支持 scope 范围筛选。
func ListMetrics(ctx context.Context, actor Actor, filter ListFilter) ([]Metric, int, error) {
	base := g.DB().Model(metricKind.table).WhereNull("deleted_at")
	model, err := applyResourceScope(ctx, base, metricKind, actor, filter.Scope)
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
	items := make([]Metric, 0, len(records))
	creatorIDs := make([]string, 0, len(records))
	for _, record := range records {
		item, decodeErr := decodeMetricRecord(record)
		if decodeErr != nil {
			return nil, 0, decodeErr
		}
		item.CanManage = canManageResource(actor, item.CreatedBy)
		items = append(items, item)
		creatorIDs = append(creatorIDs, item.CreatedBy)
	}
	names, err := userNamesByIDs(ctx, creatorIDs)
	if err != nil {
		return nil, 0, err
	}
	for index := range items {
		items[index].CreatedByName = names[items[index].CreatedBy]
	}
	return items, total, nil
}

// GetMetric 读取一条可见指标。
func GetMetric(ctx context.Context, actor Actor, id string) (Metric, error) {
	record, err := visibleResourceRecord(ctx, metricKind, actor, id, "指标")
	if err != nil {
		return Metric{}, err
	}
	item, err := decodeMetricRecord(record)
	if err != nil {
		return Metric{}, err
	}
	names, err := userNamesByIDs(ctx, []string{item.CreatedBy})
	if err != nil {
		return Metric{}, err
	}
	item.CreatedByName = names[item.CreatedBy]
	item.CanManage = canManageResource(actor, item.CreatedBy)
	return item, nil
}

// CreateMetric 新建指标。
func CreateMetric(ctx context.Context, actor Actor, input MetricInput) (Metric, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Metric{}, badRequestError("指标名称不能为空")
	}
	if err := validateMetricConfigForDataSource(ctx, input.Config); err != nil {
		return Metric{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, 1))
	if err != nil {
		return Metric{}, err
	}
	document, err := encodeJSONDocument(input.Config, "指标配置")
	if err != nil {
		return Metric{}, err
	}
	id := ids.New()
	now := gtime.Now()
	if _, err = g.DB().Model(metricKind.table).Data(g.Map{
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
		return Metric{}, err
	}
	return GetMetric(ctx, actor, id)
}

// UpdateMetric 更新指标。
func UpdateMetric(ctx context.Context, actor Actor, id string, input MetricInput) (Metric, error) {
	record, err := visibleResourceRecord(ctx, metricKind, actor, id, "指标")
	if err != nil {
		return Metric{}, err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "指标"); err != nil {
		return Metric{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Metric{}, badRequestError("指标名称不能为空")
	}
	if err = validateMetricConfigForDataSource(ctx, input.Config); err != nil {
		return Metric{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, recordInt(record, "status")))
	if err != nil {
		return Metric{}, err
	}
	document, err := encodeJSONDocument(input.Config, "指标配置")
	if err != nil {
		return Metric{}, err
	}
	if _, err = g.DB().Model(metricKind.table).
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
		return Metric{}, err
	}
	return GetMetric(ctx, actor, id)
}

// RemoveMetric 软删指标。
func RemoveMetric(ctx context.Context, actor Actor, id string) error {
	record, err := visibleResourceRecord(ctx, metricKind, actor, id, "指标")
	if err != nil {
		return err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "指标"); err != nil {
		return err
	}
	removed, err := softDeleteResource(ctx, metricKind.table, id, actor.ID)
	if err != nil {
		return err
	}
	if removed == 0 {
		return notFoundError("指标")
	}
	return nil
}

// PreviewMetricConfig 直接执行传入的指标配置,用于编辑器实时预览(不落库)。
func PreviewMetricConfig(ctx context.Context, actor Actor, config bi.MetricConfig, view MetricView) (bi.PreviewResult, error) {
	if strings.TrimSpace(config.DataSourceID) == "" {
		return bi.PreviewResult{}, badRequestError("指标必须选择数据源")
	}
	resolved, err := loadVisibleResolvedDataSource(ctx, actor, config.DataSourceID)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	if err = validateMetricConfigWithResolvedSource(config, resolved); err != nil {
		return bi.PreviewResult{}, err
	}
	return executeMetricQueryWithResolvedSource(ctx, resolved, config, view)
}

// QueryMetric 校验指标访问权限后执行已保存的指标配置。
func QueryMetric(ctx context.Context, actor Actor, metricID string, view MetricView) (bi.PreviewResult, error) {
	metric, err := GetMetric(ctx, actor, metricID)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	if strings.TrimSpace(metric.Config.DataSourceID) == "" {
		return bi.PreviewResult{}, badRequestError("指标必须选择数据源")
	}
	// 指标已授权给调用方,执行时沿用指标配置里的数据源,不再要求数据源本身可见。
	resolved, err := loadResolvedDataSource(ctx, metric.Config.DataSourceID)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	if err = validateMetricConfigWithResolvedSource(metric.Config, resolved); err != nil {
		return bi.PreviewResult{}, err
	}
	return executeMetricQueryWithResolvedSource(ctx, resolved, metric.Config, view)
}

func executeMetricQueryWithResolvedSource(ctx context.Context, resolved resolvedSource, config bi.MetricConfig, view MetricView) (bi.PreviewResult, error) {
	if isInternalSourceType(resolved.SourceType) {
		plan, err := buildInternalMetricQueryPlan(resolved)
		if err != nil {
			return bi.PreviewResult{}, err
		}
		return executeMetricQuery(ctx, plan, config, view)
	}
	executor, err := openSourceExecutor(resolved.SourceType, resolved.Connection)
	if err != nil {
		return bi.PreviewResult{}, err
	}
	defer func() { _ = executor.Close() }()
	plan := &metricQueryPlan{
		dialect:   executor.dialect,
		queryRows: executor.queryRows,
		accessor:  externalMetricFieldAccessor{dialect: executor.dialect},
		validate:  validateMetricConfig,
	}
	return executeMetricQuery(ctx, plan, config, view)
}
