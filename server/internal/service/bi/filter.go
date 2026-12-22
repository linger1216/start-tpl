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

func decodeFilterRecord(record gdb.Record) (Filter, error) {
	item := Filter{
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
	if err := decodeJSONDocument(recordString(record, "config_json"), "筛选条件配置", &item.Config); err != nil {
		return Filter{}, err
	}
	if item.Config.Joins == nil {
		item.Config.Joins = []bi.FilterJoin{}
	}
	return item, nil
}

// ListFilters 返回可见筛选条件分页列表。
func ListFilters(ctx context.Context, actor Actor, filter ListFilter) ([]Filter, int, error) {
	base := g.DB().Model(filterKind.table).WhereNull("deleted_at")
	model, err := applyResourceScope(ctx, base, filterKind, actor, filter.Scope)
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
	items := make([]Filter, 0, len(records))
	creatorIDs := make([]string, 0, len(records))
	for _, record := range records {
		item, decodeErr := decodeFilterRecord(record)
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

// GetFilter 读取一条可见筛选条件。
func GetFilter(ctx context.Context, actor Actor, id string) (Filter, error) {
	record, err := visibleResourceRecord(ctx, filterKind, actor, id, "筛选条件")
	if err != nil {
		return Filter{}, err
	}
	item, err := decodeFilterRecord(record)
	if err != nil {
		return Filter{}, err
	}
	names, err := userNamesByIDs(ctx, []string{item.CreatedBy})
	if err != nil {
		return Filter{}, err
	}
	item.CreatedByName = names[item.CreatedBy]
	item.CanManage = canManageResource(actor, item.CreatedBy)
	return item, nil
}

// CreateFilter 新建筛选条件。
func CreateFilter(ctx context.Context, actor Actor, input FilterInput) (Filter, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Filter{}, badRequestError("筛选条件名称不能为空")
	}
	if err := validateFilterConfig(input.Config); err != nil {
		return Filter{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, 1))
	if err != nil {
		return Filter{}, err
	}
	config := input.Config
	if config.Joins == nil {
		config.Joins = []bi.FilterJoin{}
	}
	document, err := encodeJSONDocument(config, "筛选条件配置")
	if err != nil {
		return Filter{}, err
	}
	id := ids.New()
	now := gtime.Now()
	if _, err = g.DB().Model(filterKind.table).Data(g.Map{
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
		return Filter{}, err
	}
	return GetFilter(ctx, actor, id)
}

// UpdateFilter 更新筛选条件。
func UpdateFilter(ctx context.Context, actor Actor, id string, input FilterInput) (Filter, error) {
	record, err := visibleResourceRecord(ctx, filterKind, actor, id, "筛选条件")
	if err != nil {
		return Filter{}, err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "筛选条件"); err != nil {
		return Filter{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Filter{}, badRequestError("筛选条件名称不能为空")
	}
	if err = validateFilterConfig(input.Config); err != nil {
		return Filter{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, recordInt(record, "status")))
	if err != nil {
		return Filter{}, err
	}
	config := input.Config
	if config.Joins == nil {
		config.Joins = []bi.FilterJoin{}
	}
	document, err := encodeJSONDocument(config, "筛选条件配置")
	if err != nil {
		return Filter{}, err
	}
	if _, err = g.DB().Model(filterKind.table).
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
		return Filter{}, err
	}
	return GetFilter(ctx, actor, id)
}

// RemoveFilter 软删筛选条件。
func RemoveFilter(ctx context.Context, actor Actor, id string) error {
	record, err := visibleResourceRecord(ctx, filterKind, actor, id, "筛选条件")
	if err != nil {
		return err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "筛选条件"); err != nil {
		return err
	}
	removed, err := softDeleteResource(ctx, filterKind.table, id, actor.ID)
	if err != nil {
		return err
	}
	if removed == 0 {
		return notFoundError("筛选条件")
	}
	return nil
}
