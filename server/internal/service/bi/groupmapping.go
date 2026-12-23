package bi

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
)

func decodeGroupMappingRecord(record gdb.Record) (GroupMapping, error) {
	item := GroupMapping{
		ResourceMeta: resourceMetaFromRecord(record),
		Config:       []bi.GroupMappingRow{},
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
	return listResourceItems(ctx, groupMappingKind, actor, filter, decodeGroupMappingRecord, func(item *GroupMapping) *ResourceMeta {
		return &item.ResourceMeta
	})
}

// GetGroupMapping 读取一条可见分组映射。
func GetGroupMapping(ctx context.Context, actor Actor, id string) (GroupMapping, error) {
	return getResourceItem(ctx, groupMappingKind, actor, id, "分组映射", decodeGroupMappingRecord, func(item *GroupMapping) *ResourceMeta {
		return &item.ResourceMeta
	})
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
	id, err := insertResourceRow(ctx, groupMappingKind, actor, g.Map{
		"name":        name,
		"config_json": document,
		"share":       normalizeResourceShare(input.Share),
		"status":      status,
	})
	if err != nil {
		return GroupMapping{}, err
	}
	return GetGroupMapping(ctx, actor, id)
}

// UpdateGroupMapping 更新分组映射。
func UpdateGroupMapping(ctx context.Context, actor Actor, id string, input GroupMappingInput) (GroupMapping, error) {
	previous, err := getManagedResource(ctx, groupMappingKind, actor, id, "分组映射", decodeGroupMappingRecord)
	if err != nil {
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
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, previous.Status))
	if err != nil {
		return GroupMapping{}, err
	}
	document, err := encodeJSONDocument(config, "分组映射配置")
	if err != nil {
		return GroupMapping{}, err
	}
	if err = updateResourceRow(ctx, groupMappingKind, actor, id, g.Map{
		"name":        name,
		"config_json": document,
		"share":       normalizeResourceShare(input.Share),
		"status":      status,
	}); err != nil {
		return GroupMapping{}, err
	}
	return GetGroupMapping(ctx, actor, id)
}

// RemoveGroupMapping 软删分组映射。
func RemoveGroupMapping(ctx context.Context, actor Actor, id string) error {
	return removeManagedResource(ctx, groupMappingKind, actor, id, "分组映射", nil)
}
