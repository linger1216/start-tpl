package bi

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/ids"
)

// resourceMetaFromRecord 从数据库记录解析各 BI 资源共有的元数据字段。
func resourceMetaFromRecord(record gdb.Record) ResourceMeta {
	return ResourceMeta{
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
}

// applyResourceAccess 填充创建者名称与管理权,并清理资源不应回显的敏感字段。
func applyResourceAccess[T any](item *T, createdByName string, canManage bool, metaOf func(*T) *ResourceMeta) {
	meta := metaOf(item)
	meta.CreatedByName = createdByName
	meta.CanManage = canManage
	if source, ok := any(item).(*DataSource); ok {
		// 接口一律不回显密码。
		source.Connection.Password = ""
	}
}

// listResourceItems 完成资源列表的可见性/Scope 过滤、分页排序与创建者/管理权填充。
func listResourceItems[T any](
	ctx context.Context,
	kind resourceKind,
	actor Actor,
	filter ListFilter,
	decode func(gdb.Record) (T, error),
	metaOf func(*T) *ResourceMeta,
) ([]T, int, error) {
	model := resourceKindModel(ctx, kind).WhereNull("deleted_at")
	model = applyResourceScope(model, kind, actor, filter.Scope)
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
	items := make([]T, 0, len(records))
	creatorIDs := make([]string, 0, len(records))
	for _, record := range records {
		item, decodeErr := decode(record)
		if decodeErr != nil {
			return nil, 0, decodeErr
		}
		creatorIDs = append(creatorIDs, metaOf(&item).CreatedBy)
		items = append(items, item)
	}
	names, err := userNamesByIDs(ctx, creatorIDs)
	if err != nil {
		return nil, 0, err
	}
	for index := range items {
		createdBy := metaOf(&items[index]).CreatedBy
		applyResourceAccess(&items[index], names[createdBy], canManageResource(actor, createdBy), metaOf)
	}
	return items, total, nil
}

// getResourceItem 读取一条可见资源并填充创建者名称与管理权。
func getResourceItem[T any](
	ctx context.Context,
	kind resourceKind,
	actor Actor,
	id, label string,
	decode func(gdb.Record) (T, error),
	metaOf func(*T) *ResourceMeta,
) (T, error) {
	var zero T
	record, err := visibleResourceRecord(ctx, kind, actor, id, label)
	if err != nil {
		return zero, err
	}
	item, err := decode(record)
	if err != nil {
		return zero, err
	}
	createdBy := metaOf(&item).CreatedBy
	names, err := userNamesByIDs(ctx, []string{createdBy})
	if err != nil {
		return zero, err
	}
	applyResourceAccess(&item, names[createdBy], canManageResource(actor, createdBy), metaOf)
	return item, nil
}

// getManagedResource 读取可见资源记录、解码并校验调用方管理权。
// 错误优先级:可见性(404) → 解码(400) → 管理权(403)。
func getManagedResource[T any](
	ctx context.Context,
	kind resourceKind,
	actor Actor,
	id, label string,
	decode func(gdb.Record) (T, error),
) (T, error) {
	var zero T
	record, err := visibleResourceRecord(ctx, kind, actor, id, label)
	if err != nil {
		return zero, err
	}
	item, err := decode(record)
	if err != nil {
		return zero, err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), label); err != nil {
		return zero, err
	}
	return item, nil
}

// removeManagedResource 校验可见性与管理权后软删资源;beforeDelete 用于失效关联数据。
func removeManagedResource(ctx context.Context, kind resourceKind, actor Actor, id, label string, beforeDelete func() error) error {
	if _, err := getManagedResource(ctx, kind, actor, id, label, func(record gdb.Record) (gdb.Record, error) {
		return record, nil
	}); err != nil {
		return err
	}
	if beforeDelete != nil {
		if err := beforeDelete(); err != nil {
			return err
		}
	}
	removed, err := softDeleteResource(ctx, kind, id, actor.ID)
	if err != nil {
		return err
	}
	if removed == 0 {
		return notFoundError(label)
	}
	return nil
}

// insertResourceRow 写入一行资源,统一生成主键与审计字段;fields 为各资源特有列。
func insertResourceRow(ctx context.Context, kind resourceKind, actor Actor, fields g.Map) (string, error) {
	id := ids.New()
	now := gtime.Now()
	fields["id"] = id
	fields["created_at"] = now
	fields["updated_at"] = now
	fields["created_by"] = actor.ID
	fields["updated_by"] = actor.ID
	if kind.kind != "" {
		fields["kind"] = kind.kind
	}
	if _, err := g.DB().Model(kind.table).Ctx(ctx).Data(fields).Insert(); err != nil {
		return "", err
	}
	return id, nil
}

// updateResourceRow 更新一行未删除资源,统一刷新审计字段;fields 为各资源可变列。
func updateResourceRow(ctx context.Context, kind resourceKind, actor Actor, id string, fields g.Map) error {
	fields["updated_at"] = gtime.Now()
	fields["updated_by"] = actor.ID
	_, err := resourceKindModel(ctx, kind).
		Where("id", id).
		WhereNull("deleted_at").
		Data(fields).Update()
	return err
}
