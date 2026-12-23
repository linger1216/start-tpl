package bi

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
)

func decodeFilterRecord(record gdb.Record) (Filter, error) {
	item := Filter{
		ResourceMeta: resourceMetaFromRecord(record),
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
	return listResourceItems(ctx, filterKind, actor, filter, decodeFilterRecord, func(item *Filter) *ResourceMeta {
		return &item.ResourceMeta
	})
}

// GetFilter 读取一条可见筛选条件。
func GetFilter(ctx context.Context, actor Actor, id string) (Filter, error) {
	return getResourceItem(ctx, filterKind, actor, id, "筛选条件", decodeFilterRecord, func(item *Filter) *ResourceMeta {
		return &item.ResourceMeta
	})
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
	id, err := insertResourceRow(ctx, filterKind, actor, g.Map{
		"name":        name,
		"description": strings.TrimSpace(input.Description),
		"config_json": document,
		"share":       normalizeResourceShare(input.Share),
		"status":      status,
	})
	if err != nil {
		return Filter{}, err
	}
	return GetFilter(ctx, actor, id)
}

// UpdateFilter 更新筛选条件。
func UpdateFilter(ctx context.Context, actor Actor, id string, input FilterInput) (Filter, error) {
	previous, err := getManagedResource(ctx, filterKind, actor, id, "筛选条件", decodeFilterRecord)
	if err != nil {
		return Filter{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Filter{}, badRequestError("筛选条件名称不能为空")
	}
	if err = validateFilterConfig(input.Config); err != nil {
		return Filter{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, previous.Status))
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
	if err = updateResourceRow(ctx, filterKind, actor, id, g.Map{
		"name":        name,
		"description": strings.TrimSpace(input.Description),
		"config_json": document,
		"share":       normalizeResourceShare(input.Share),
		"status":      status,
	}); err != nil {
		return Filter{}, err
	}
	return GetFilter(ctx, actor, id)
}

// RemoveFilter 软删筛选条件。
func RemoveFilter(ctx context.Context, actor Actor, id string) error {
	return removeManagedResource(ctx, filterKind, actor, id, "筛选条件", nil)
}
