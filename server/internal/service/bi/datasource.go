package bi

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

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
		ResourceMeta: resourceMetaFromRecord(record),
		SourceType:   normalizeSourceType(recordString(record, "source_type")),
		RefID:        recordString(record, "ref_id"),
	}
	if err := decodeJSONDocument(recordString(record, "connection_json"), "数据源连接配置", &item.Connection); err != nil {
		return DataSource{}, err
	}
	return item, nil
}

// ListDataSources 返回当前用户可见的数据源分页列表。
func ListDataSources(ctx context.Context, actor Actor, filter ListFilter) ([]DataSource, int, error) {
	items, total, err := listResourceItems(ctx, dataSourceKind, actor, filter, decodeDataSourceRecord, func(item *DataSource) *ResourceMeta {
		return &item.ResourceMeta
	})
	if err != nil {
		return nil, 0, err
	}
	if err = attachDataSourceRefNames(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// GetDataSource 读取一条可见数据源。
func GetDataSource(ctx context.Context, actor Actor, id string) (DataSource, error) {
	item, err := getResourceItem(ctx, dataSourceKind, actor, id, "数据源", decodeDataSourceRecord, func(item *DataSource) *ResourceMeta {
		return &item.ResourceMeta
	})
	if err != nil {
		return DataSource{}, err
	}
	items := []DataSource{item}
	if err = attachDataSourceRefNames(ctx, items); err != nil {
		return DataSource{}, err
	}
	return items[0], nil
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
	id, err := insertResourceRow(ctx, dataSourceKind, actor, g.Map{
		"name":            name,
		"source_type":     sourceType,
		"connection_json": document,
		"ref_id":          "",
		"share":           normalizeResourceShare(input.Share),
		"status":          status,
	})
	if err != nil {
		return DataSource{}, err
	}
	return GetDataSource(ctx, actor, id)
}

// UpdateDataSource 更新数据源;密码留空表示沿用原密码。
// 引用型/内置数据源只允许改名称、共享与状态,忽略连接与来源变更。
func UpdateDataSource(ctx context.Context, actor Actor, id string, input DataSourceInput) (DataSource, error) {
	previous, err := getManagedResource(ctx, dataSourceKind, actor, id, "数据源", decodeDataSourceRecord)
	if err != nil {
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
		if err = updateResourceRow(ctx, dataSourceKind, actor, id, g.Map{
			"name":   name,
			"share":  normalizeResourceShare(input.Share),
			"status": status,
		}); err != nil {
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
	if err = updateResourceRow(ctx, dataSourceKind, actor, id, g.Map{
		"name":            name,
		"source_type":     sourceType,
		"connection_json": document,
		"ref_id":          previous.RefID,
		"share":           normalizeResourceShare(input.Share),
		"status":          status,
	}); err != nil {
		return DataSource{}, err
	}
	return GetDataSource(ctx, actor, id)
}

// RemoveDataSource 软删数据源。
func RemoveDataSource(ctx context.Context, actor Actor, id string) error {
	return removeManagedResource(ctx, dataSourceKind, actor, id, "数据源", nil)
}

// ProbeDataSource 真实连接外部数据库执行 SELECT 1;引用型数据库源实时解析连接。
func ProbeDataSource(ctx context.Context, actor Actor, input ProbeInput) bi.ProbeResult {
	startedAt := time.Now()
	failed := func(message string) bi.ProbeResult {
		return bi.ProbeResult{OK: false, Message: message, ElapsedMs: time.Since(startedAt).Milliseconds()}
	}
	sourceType := normalizeSourceType(input.SourceType)
	connection := normalizeDataSourceConnection(input.Connection)
	if isInternalSourceType(sourceType) {
		return failed("内置数据集无需测试连接")
	}
	if id := strings.TrimSpace(input.ID); id != "" {
		if resolved, err := loadVisibleResolvedDataSource(ctx, actor, id); err == nil {
			if isInternalSourceType(resolved.SourceType) {
				return failed("内置数据集无需测试连接")
			}
			if resolved.RefID != "" {
				sourceType = resolved.SourceType
				connection = resolved.Connection
			} else {
				if connection.Password == "" {
					connection.Password = resolved.Connection.Password
				}
				if sourceType == "" {
					sourceType = resolved.SourceType
				}
			}
		}
	}
	executor, err := openSourceExecutor(sourceType, connection)
	if err != nil {
		return failed(err.Error())
	}
	defer func() { _ = executor.Close() }()
	if err = executor.probeConnection(ctx); err != nil {
		return failed("连接失败: " + err.Error())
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
