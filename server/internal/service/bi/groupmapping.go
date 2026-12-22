package bi

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

func decodeGroupMappingRecord(record gdb.Record) (GroupMapping, error) {
	item := GroupMapping{
		ID:        recordString(record, "id"),
		Name:      recordString(record, "name"),
		Config:    []bi.GroupMappingRow{},
		Share:     recordInt(record, "share"),
		Status:    recordInt(record, "status"),
		CreatedBy: recordString(record, "created_by"),
		UpdatedBy: recordString(record, "updated_by"),
		CreatedAt: recordTime(record, "created_at"),
		UpdatedAt: recordTime(record, "updated_at"),
	}
	if err := decodeJSONDocument(recordString(record, "config_json"), "分组映射配置", &item.Config); err != nil {
		return GroupMapping{}, err
	}
	if item.Config == nil {
		item.Config = []bi.GroupMappingRow{}
	}
	return item, nil
}

// validateGroupMappingConfig 清理并校验分组映射配置。
func validateGroupMappingConfig(config []bi.GroupMappingRow) ([]bi.GroupMappingRow, error) {
	result := make([]bi.GroupMappingRow, 0, len(config))
	for index, row := range config {
		source := strings.TrimSpace(row.Source)
		target := strings.TrimSpace(row.Target)
		if source == "" {
			return nil, badRequestError(fmt.Sprintf("第 %d 条映射的源值不能为空", index+1))
		}
		if target == "" {
			return nil, badRequestError(fmt.Sprintf("第 %d 条映射的目标值不能为空", index+1))
		}
		if utf8.RuneCountInString(source) > 191 || utf8.RuneCountInString(target) > 191 {
			return nil, badRequestError(fmt.Sprintf("第 %d 条映射的源值或目标值超过长度上限", index+1))
		}
		result = append(result, bi.GroupMappingRow{Source: source, Target: target})
	}
	return result, nil
}

// ListGroupMappings 返回可见分组映射分页列表。
func ListGroupMappings(ctx context.Context, actor Actor, filter ListFilter) ([]GroupMapping, int, error) {
	base := g.DB().Model(groupMappingKind.table).WhereNull("deleted_at")
	model, err := applyResourceScope(ctx, base, groupMappingKind, actor, filter.Scope)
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
	items := make([]GroupMapping, 0, len(records))
	creatorIDs := make([]string, 0, len(records))
	for _, record := range records {
		item, decodeErr := decodeGroupMappingRecord(record)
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

// GetGroupMapping 读取一条可见分组映射。
func GetGroupMapping(ctx context.Context, actor Actor, id string) (GroupMapping, error) {
	record, err := visibleResourceRecord(ctx, groupMappingKind, actor, id, "分组映射")
	if err != nil {
		return GroupMapping{}, err
	}
	item, err := decodeGroupMappingRecord(record)
	if err != nil {
		return GroupMapping{}, err
	}
	names, err := userNamesByIDs(ctx, []string{item.CreatedBy})
	if err != nil {
		return GroupMapping{}, err
	}
	item.CreatedByName = names[item.CreatedBy]
	item.CanManage = canManageResource(actor, item.CreatedBy)
	return item, nil
}

// CreateGroupMapping 新建分组映射。
func CreateGroupMapping(ctx context.Context, actor Actor, input GroupMappingInput) (GroupMapping, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return GroupMapping{}, badRequestError("分组映射名称不能为空")
	}
	config, err := validateGroupMappingConfig(input.Config)
	if err != nil {
		return GroupMapping{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, 1))
	if err != nil {
		return GroupMapping{}, err
	}
	document, err := encodeJSONDocument(config, "分组映射配置")
	if err != nil {
		return GroupMapping{}, err
	}
	id := ids.New()
	now := gtime.Now()
	if _, err = g.DB().Model(groupMappingKind.table).Data(g.Map{
		"id":          id,
		"name":        name,
		"config_json": document,
		"share":       normalizeResourceShare(input.Share),
		"status":      status,
		"created_at":  now,
		"updated_at":  now,
		"created_by":  actor.ID,
		"updated_by":  actor.ID,
	}).Insert(); err != nil {
		return GroupMapping{}, err
	}
	return GetGroupMapping(ctx, actor, id)
}

// UpdateGroupMapping 更新分组映射。
func UpdateGroupMapping(ctx context.Context, actor Actor, id string, input GroupMappingInput) (GroupMapping, error) {
	record, err := visibleResourceRecord(ctx, groupMappingKind, actor, id, "分组映射")
	if err != nil {
		return GroupMapping{}, err
	}
	createdBy := recordString(record, "created_by")
	if err = requireResourceManager(actor, createdBy, "分组映射"); err != nil {
		return GroupMapping{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return GroupMapping{}, badRequestError("分组映射名称不能为空")
	}
	config, err := validateGroupMappingConfig(input.Config)
	if err != nil {
		return GroupMapping{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, recordInt(record, "status")))
	if err != nil {
		return GroupMapping{}, err
	}
	document, err := encodeJSONDocument(config, "分组映射配置")
	if err != nil {
		return GroupMapping{}, err
	}
	if _, err = g.DB().Model(groupMappingKind.table).
		Where("id", id).
		WhereNull("deleted_at").
		Data(g.Map{
			"name":        name,
			"config_json": document,
			"share":       normalizeResourceShare(input.Share),
			"status":      status,
			"updated_at":  gtime.Now(),
			"updated_by":  actor.ID,
		}).Update(); err != nil {
		return GroupMapping{}, err
	}
	return GetGroupMapping(ctx, actor, id)
}

// RemoveGroupMapping 软删分组映射。
func RemoveGroupMapping(ctx context.Context, actor Actor, id string) error {
	record, err := visibleResourceRecord(ctx, groupMappingKind, actor, id, "分组映射")
	if err != nil {
		return err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "分组映射"); err != nil {
		return err
	}
	removed, err := softDeleteResource(ctx, groupMappingKind.table, id, actor.ID)
	if err != nil {
		return err
	}
	if removed == 0 {
		return notFoundError("分组映射")
	}
	return nil
}
