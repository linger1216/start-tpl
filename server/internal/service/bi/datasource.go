package bi

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

func normalizeResourceStatus(status int) (int, error) {
	if status != 0 && status != 1 {
		return 0, badRequestError("状态只能是 0 或 1")
	}
	return status, nil
}

// decodeDataSourceRecord 解析数据源记录,保留真实连接参数供内部使用。
func decodeDataSourceRecord(record gdb.Record) (DataSource, error) {
	item := DataSource{
		ID:         recordString(record, "id"),
		Name:       recordString(record, "name"),
		SourceType: normalizeSourceType(recordString(record, "source_type")),
		RefID:      recordString(record, "ref_id"),
		Share:      recordInt(record, "share"),
		Status:     recordInt(record, "status"),
		CreatedBy:  recordString(record, "created_by"),
		UpdatedBy:  recordString(record, "updated_by"),
		CreatedAt:  recordTime(record, "created_at"),
		UpdatedAt:  recordTime(record, "updated_at"),
	}
	if err := decodeJSONDocument(recordString(record, "connection_json"), "数据源连接配置", &item.Connection); err != nil {
		return DataSource{}, err
	}
	return item, nil
}

func dataSourceWithAccess(item DataSource, actor Actor) DataSource {
	item.CanManage = canManageResource(actor, item.CreatedBy)
	// 接口一律不回显密码。
	item.Connection.Password = ""
	return item
}

// ListDataSources 返回当前用户可见的数据源分页列表。
func ListDataSources(ctx context.Context, actor Actor, filter ListFilter) ([]DataSource, int, error) {
	base := g.DB().Model(dataSourceKind.table).WhereNull("deleted_at")
	model, err := applyResourceScope(ctx, base, dataSourceKind, actor, filter.Scope)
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
	items := make([]DataSource, 0, len(records))
	creatorIDs := make([]string, 0, len(records))
	for _, record := range records {
		item, decodeErr := decodeDataSourceRecord(record)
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
	}
	if err = attachDataSourceRefNames(ctx, items); err != nil {
		return nil, 0, err
	}
	for index := range items {
		items[index] = dataSourceWithAccess(items[index], actor)
	}
	return items, total, nil
}

// GetDataSource 读取一条可见数据源。
func GetDataSource(ctx context.Context, actor Actor, id string) (DataSource, error) {
	record, err := visibleResourceRecord(ctx, dataSourceKind, actor, id, "数据源")
	if err != nil {
		return DataSource{}, err
	}
	item, err := decodeDataSourceRecord(record)
	if err != nil {
		return DataSource{}, err
	}
	names, err := userNamesByIDs(ctx, []string{item.CreatedBy})
	if err != nil {
		return DataSource{}, err
	}
	item.CreatedByName = names[item.CreatedBy]
	items := []DataSource{item}
	if err = attachDataSourceRefNames(ctx, items); err != nil {
		return DataSource{}, err
	}
	return dataSourceWithAccess(items[0], actor), nil
}

// CreateDataSource 新建数据源。
func CreateDataSource(ctx context.Context, actor Actor, input DataSourceInput) (DataSource, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return DataSource{}, badRequestError("数据源名称不能为空")
	}
	sourceType := normalizeSourceType(input.SourceType)
	if sourceType != bi.SourceTypeMySQL && sourceType != bi.SourceTypePostgreSQL {
		return DataSource{}, badRequestError("数据源类型只支持 mysql 或 postgresql")
	}
	connection := normalizeDataSourceConnection(input.Connection)
	if err := validateDataSourceConnection(connection); err != nil {
		return DataSource{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, 1))
	if err != nil {
		return DataSource{}, err
	}
	document, err := encodeJSONDocument(connection, "数据源连接配置")
	if err != nil {
		return DataSource{}, err
	}
	id := ids.New()
	now := gtime.Now()
	if _, err = g.DB().Model(dataSourceKind.table).Data(g.Map{
		"id":              id,
		"name":            name,
		"source_type":     sourceType,
		"connection_json": document,
		"ref_id":          "",
		"share":           normalizeResourceShare(input.Share),
		"status":          status,
		"created_at":      now,
		"updated_at":      now,
		"created_by":      actor.ID,
		"updated_by":      actor.ID,
	}).Insert(); err != nil {
		return DataSource{}, err
	}
	return GetDataSource(ctx, actor, id)
}

// UpdateDataSource 更新数据源;密码留空表示沿用原密码。
// 引用型/内置数据源只允许改名称、共享与状态,忽略连接与来源变更。
func UpdateDataSource(ctx context.Context, actor Actor, id string, input DataSourceInput) (DataSource, error) {
	record, err := visibleResourceRecord(ctx, dataSourceKind, actor, id, "数据源")
	if err != nil {
		return DataSource{}, err
	}
	previous, err := decodeDataSourceRecord(record)
	if err != nil {
		return DataSource{}, err
	}
	if err = requireResourceManager(actor, previous.CreatedBy, "数据源"); err != nil {
		return DataSource{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return DataSource{}, badRequestError("数据源名称不能为空")
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, previous.Status))
	if err != nil {
		return DataSource{}, err
	}
	if strings.TrimSpace(previous.RefID) != "" || isInternalSourceType(previous.SourceType) {
		if _, err = g.DB().Model(dataSourceKind.table).
			Where("id", id).
			WhereNull("deleted_at").
			Data(g.Map{
				"name":       name,
				"share":      normalizeResourceShare(input.Share),
				"status":     status,
				"updated_at": gtime.Now(),
				"updated_by": actor.ID,
			}).Update(); err != nil {
			return DataSource{}, err
		}
		return GetDataSource(ctx, actor, id)
	}
	sourceType := previous.SourceType
	if strings.TrimSpace(input.SourceType) != "" {
		sourceType = normalizeSourceType(input.SourceType)
	}
	if sourceType != bi.SourceTypeMySQL && sourceType != bi.SourceTypePostgreSQL {
		return DataSource{}, badRequestError("数据源类型只支持 mysql 或 postgresql")
	}
	connection := normalizeDataSourceConnection(input.Connection)
	if connection.Password == "" {
		connection.Password = previous.Connection.Password
	}
	if err = validateDataSourceConnection(connection); err != nil {
		return DataSource{}, err
	}
	document, err := encodeJSONDocument(connection, "数据源连接配置")
	if err != nil {
		return DataSource{}, err
	}
	if _, err = g.DB().Model(dataSourceKind.table).
		Where("id", id).
		WhereNull("deleted_at").
		Data(g.Map{
			"name":            name,
			"source_type":     sourceType,
			"connection_json": document,
			"ref_id":          previous.RefID,
			"share":           normalizeResourceShare(input.Share),
			"status":          status,
			"updated_at":      gtime.Now(),
			"updated_by":      actor.ID,
		}).Update(); err != nil {
		return DataSource{}, err
	}
	return GetDataSource(ctx, actor, id)
}

// RemoveDataSource 软删数据源。
func RemoveDataSource(ctx context.Context, actor Actor, id string) error {
	record, err := visibleResourceRecord(ctx, dataSourceKind, actor, id, "数据源")
	if err != nil {
		return err
	}
	if err = requireResourceManager(actor, recordString(record, "created_by"), "数据源"); err != nil {
		return err
	}
	removed, err := softDeleteResource(ctx, dataSourceKind.table, id, actor.ID)
	if err != nil {
		return err
	}
	if removed == 0 {
		return notFoundError("数据源")
	}
	return nil
}

// ProbeDataSource 真实连接外部数据库执行 SELECT 1;引用型数据库源实时解析连接。
func ProbeDataSource(ctx context.Context, actor Actor, input ProbeInput) bi.ProbeResult {
	startedAt := time.Now()
	sourceType := normalizeSourceType(input.SourceType)
	connection := normalizeDataSourceConnection(input.Connection)
	var stored DataSource
	hasStored := false
	if id := strings.TrimSpace(input.ID); id != "" {
		if record, err := visibleResourceRecord(ctx, dataSourceKind, actor, id, "数据源"); err == nil {
			if item, decodeErr := decodeDataSourceRecord(record); decodeErr == nil {
				stored = item
				hasStored = true
			}
		}
	}
	if isInternalSourceType(sourceType) || (hasStored && isInternalSourceType(stored.SourceType)) {
		return bi.ProbeResult{
			OK:        false,
			Message:   "内置数据集无需测试连接",
			ElapsedMs: time.Since(startedAt).Milliseconds(),
		}
	}
	if hasStored && strings.TrimSpace(stored.RefID) != "" {
		resolved, err := resolveDataSourceItem(ctx, stored)
		if err != nil {
			return bi.ProbeResult{
				OK:        false,
				Message:   err.Error(),
				ElapsedMs: time.Since(startedAt).Milliseconds(),
			}
		}
		sourceType = resolved.SourceType
		connection = resolved.Connection
	} else if hasStored {
		if connection.Password == "" {
			connection.Password = stored.Connection.Password
		}
		if sourceType == "" {
			sourceType = stored.SourceType
		}
	}
	executor, err := openSourceExecutor(sourceType, connection)
	if err != nil {
		return bi.ProbeResult{OK: false, Message: err.Error(), ElapsedMs: time.Since(startedAt).Milliseconds()}
	}
	defer func() { _ = executor.Close() }()
	if err = executor.probeConnection(ctx); err != nil {
		return bi.ProbeResult{
			OK:        false,
			Message:   "连接失败: " + err.Error(),
			ElapsedMs: time.Since(startedAt).Milliseconds(),
		}
	}
	return bi.ProbeResult{OK: true, Message: "连接成功", ElapsedMs: time.Since(startedAt).Milliseconds()}
}

// SchemaDataSource 读取数据源的表与列信息;内置数据集返回虚拟表结构。
func SchemaDataSource(ctx context.Context, actor Actor, id string) (bi.SchemaResult, error) {
	resolved, err := loadVisibleResolvedDataSource(ctx, actor, id)
	if err != nil {
		return bi.SchemaResult{}, err
	}
	switch resolved.SourceType {
	case SourceTypeInternalRaw:
		return bi.SchemaResult{Tables: []bi.TableInfo{buildInternalRawTableSchema(resolved)}}, nil
	case SourceTypeInternalSubject:
		return bi.SchemaResult{Tables: []bi.TableInfo{buildInternalSubjectTableSchema(resolved)}}, nil
	}
	executor, err := openSourceExecutor(resolved.SourceType, resolved.Connection)
	if err != nil {
		return bi.SchemaResult{}, err
	}
	defer func() { _ = executor.Close() }()
	tables, err := executor.loadSchemaTables(ctx)
	if err != nil {
		return bi.SchemaResult{}, err
	}
	if tables == nil {
		tables = []bi.TableInfo{}
	}
	return bi.SchemaResult{Tables: tables}, nil
}

// loadDataSourceCredential 读取数据源的真实连接参数(内部查询用,不做可见性过滤)。
func loadDataSourceCredential(ctx context.Context, id string) (string, bi.Connection, error) {
	resolved, err := loadResolvedDataSource(ctx, id)
	if err != nil {
		return "", bi.Connection{}, err
	}
	return resolved.SourceType, resolved.Connection, nil
}

// loadVisibleDataSourceCredential 在可见性校验后读取数据源真实连接参数。
func loadVisibleDataSourceCredential(ctx context.Context, actor Actor, id string) (string, bi.Connection, error) {
	resolved, err := loadVisibleResolvedDataSource(ctx, actor, id)
	if err != nil {
		return "", bi.Connection{}, err
	}
	return resolved.SourceType, resolved.Connection, nil
}
