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

var supportedReportCanvases = map[string]bool{
	"grid": true, "white": true, "dot": true, "transparent": true,
}

func decodeReportRecord(record gdb.Record) (Report, error) {
	item := Report{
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
	if err := decodeJSONDocument(recordString(record, "config_json"), "报告配置", &item.Config); err != nil {
		return Report{}, err
	}
	item.Config = normalizeReportConfig(item.Config)
	return item, nil
}

func normalizeReportConfig(config bi.ReportConfig) bi.ReportConfig {
	if config.Components == nil {
		config.Components = []map[string]any{}
	}
	return config
}

func validateReportConfig(config bi.ReportConfig) error {
	canvas := strings.TrimSpace(config.Canvas)
	if canvas != "" && !supportedReportCanvases[canvas] {
		return badRequestError("不支持的画布类型: " + config.Canvas)
	}
	return nil
}

func truncateReportName(value string) string {
	runes := []rune(value)
	if len(runes) <= 191 {
		return value
	}
	return string(runes[:191])
}

// ListReports 返回当前用户可见报告分页列表。
func ListReports(ctx context.Context, actor Actor, filter ListFilter) ([]Report, int, error) {
	base := g.DB().Model(reportKind.table).WhereNull("deleted_at")
	model, err := applyResourceScope(ctx, base, reportKind, actor, filter.Scope)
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
	items := make([]Report, 0, len(records))
	creatorIDs := make([]string, 0, len(records))
	for _, record := range records {
		item, decodeErr := decodeReportRecord(record)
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

// GetReport 读取一条可见报告。
func GetReport(ctx context.Context, actor Actor, id string) (Report, error) {
	record, err := visibleResourceRecord(ctx, reportKind, actor, id, "报告")
	if err != nil {
		return Report{}, err
	}
	item, err := decodeReportRecord(record)
	if err != nil {
		return Report{}, err
	}
	names, err := userNamesByIDs(ctx, []string{item.CreatedBy})
	if err != nil {
		return Report{}, err
	}
	item.CreatedByName = names[item.CreatedBy]
	item.CanManage = canManageResource(actor, item.CreatedBy)
	return item, nil
}

// CreateReport 新建报告。
func CreateReport(ctx context.Context, actor Actor, input ReportInput) (Report, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Report{}, badRequestError("报告名称不能为空")
	}
	config := normalizeReportConfig(input.Config)
	if err := validateReportConfig(config); err != nil {
		return Report{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, 1))
	if err != nil {
		return Report{}, err
	}
	document, err := encodeJSONDocument(config, "报告配置")
	if err != nil {
		return Report{}, err
	}
	id := ids.New()
	now := gtime.Now()
	if _, err = g.DB().Model(reportKind.table).Data(g.Map{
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
		return Report{}, err
	}
	return GetReport(ctx, actor, id)
}

// UpdateReport 更新报告。
func UpdateReport(ctx context.Context, actor Actor, id string, input ReportInput) (Report, error) {
	record, err := visibleResourceRecord(ctx, reportKind, actor, id, "报告")
	if err != nil {
		return Report{}, err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "报告"); err != nil {
		return Report{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Report{}, badRequestError("报告名称不能为空")
	}
	config := normalizeReportConfig(input.Config)
	if err = validateReportConfig(config); err != nil {
		return Report{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, recordInt(record, "status")))
	if err != nil {
		return Report{}, err
	}
	document, err := encodeJSONDocument(config, "报告配置")
	if err != nil {
		return Report{}, err
	}
	if _, err = g.DB().Model(reportKind.table).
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
		return Report{}, err
	}
	return GetReport(ctx, actor, id)
}

// RemoveReport 软删报告,并连带失效关联分享。
func RemoveReport(ctx context.Context, actor Actor, id string) error {
	record, err := visibleResourceRecord(ctx, reportKind, actor, id, "报告")
	if err != nil {
		return err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "报告"); err != nil {
		return err
	}
	if err = invalidateTargetShares(ctx, bi.TargetTypeReport, id, actor.ID); err != nil {
		return err
	}
	removed, err := softDeleteResource(ctx, reportKind.table, id, actor.ID)
	if err != nil {
		return err
	}
	if removed == 0 {
		return notFoundError("报告")
	}
	return nil
}

// CloneReport 复制报告:名称追加 "-复制",新 owner 持有且不共享。
func CloneReport(ctx context.Context, actor Actor, id string) (Report, error) {
	record, err := visibleResourceRecord(ctx, reportKind, actor, id, "报告")
	if err != nil {
		return Report{}, err
	}
	source, err := decodeReportRecord(record)
	if err != nil {
		return Report{}, err
	}
	if err = requireResourceManager(actor, source.CreatedBy, "报告"); err != nil {
		return Report{}, err
	}
	document, err := encodeJSONDocument(normalizeReportConfig(source.Config), "报告配置")
	if err != nil {
		return Report{}, err
	}
	newID := ids.New()
	now := gtime.Now()
	if _, err = g.DB().Model(reportKind.table).Data(g.Map{
		"id":          newID,
		"name":        truncateReportName(source.Name + "-复制"),
		"description": source.Description,
		"config_json": document,
		"share":       0,
		"status":      1,
		"created_at":  now,
		"updated_at":  now,
		"created_by":  actor.ID,
		"updated_by":  actor.ID,
	}).Insert(); err != nil {
		return Report{}, err
	}
	return GetReport(ctx, actor, newID)
}
