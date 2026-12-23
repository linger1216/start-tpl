package bi

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
)

func importedDataSourceKey(sourceType, refID string) string {
	return normalizeSourceType(sourceType) + "\x00" + strings.TrimSpace(refID)
}

func loadImportedDataSourceKeys(ctx context.Context, actorID string) (map[string]bool, error) {
	keys := map[string]bool{}
	records, err := g.DB().Model(dataSourceKind.table).Ctx(ctx).
		WhereNull("deleted_at").
		Where("created_by", actorID).
		Where("ref_id <> ?", "").
		Fields("source_type", "ref_id").
		All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		refID := strings.TrimSpace(recordString(record, "ref_id"))
		if refID == "" {
			continue
		}
		keys[importedDataSourceKey(recordString(record, "source_type"), refID)] = true
	}
	return keys, nil
}

// 统计目标表/列只接受内部常量,不受请求参数影响。
const (
	rawRowCountTable      = "data_raw"
	rawRowCountColumn     = "source_id"
	subjectRowCountTable  = "data_subject"
	subjectRowCountColumn = "subject_type"
)

// countActiveRowsByColumn 按内部表/列统计启用且未删记录的分组行数。
func countActiveRowsByColumn(ctx context.Context, table, column string, ids []string) (map[string]int, error) {
	counts := map[string]int{}
	if len(ids) == 0 {
		return counts, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	records, err := g.DB().GetAll(ctx,
		"SELECT "+column+" AS id, COUNT(*) AS total FROM "+table+" WHERE status = 1 AND deleted_at IS NULL AND "+column+" IN ("+placeholders+") GROUP BY "+column,
		args...)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		counts[recordString(record, "id")] = recordInt(record, "total")
	}
	return counts, nil
}

// ListImportableDataSources 列出当前用户可导入的数据系统数据源、原始数据与主体类型。
// 可见性口径与数据系统一致:数据源本人/共享/管理员,主体类型启用且未删;不额外要求数据系统菜单权限。
func ListImportableDataSources(ctx context.Context, actor Actor) (bi.ImportableDataSources, error) {
	result := bi.ImportableDataSources{
		Databases:  make([]bi.ImportableDatabaseSource, 0),
		RawSources: make([]bi.ImportableRawSource, 0),
		Subjects:   make([]bi.ImportableSubject, 0),
	}
	importedKeys, err := loadImportedDataSourceKeys(ctx, actor.ID)
	if err != nil {
		return result, err
	}

	sourceModel := g.DB().Model("data_source").Ctx(ctx).WhereNull("deleted_at")
	if !actor.Admin {
		sourceModel = sourceModel.Where("(created_by = ? OR share = 1)", actor.ID)
	}
	sourceRecords, err := sourceModel.
		Fields("id", "name", "source_type", "config_json", "share").
		OrderAsc("name").OrderAsc("id").All()
	if err != nil {
		return result, err
	}
	rawIDs := make([]string, 0, len(sourceRecords))
	for _, record := range sourceRecords {
		sourceID := recordString(record, "id")
		name := recordString(record, "name")
		sourceType := recordString(record, "source_type")
		config, configErr := decodeInternalDataSourceConfig(recordString(record, "config_json"))
		fieldCount := 0
		if configErr == nil {
			fieldCount = len(config.Fields)
		}
		if sourceType == "database" && configErr == nil && config.Database != nil {
			engine, connection, connErr := referencedDatabaseConnection(config)
			if connErr == nil {
				result.Databases = append(result.Databases, bi.ImportableDatabaseSource{
					SourceID: sourceID,
					Name:     name,
					Engine:   engine,
					Host:     connection.Host,
					Port:     connection.Port,
					Database: connection.Database,
					Username: connection.Username,
					Share:    recordInt(record, "share"),
					Imported: importedKeys[importedDataSourceKey(engine, sourceID)],
				})
			}
		}
		result.RawSources = append(result.RawSources, bi.ImportableRawSource{
			SourceID:   sourceID,
			Name:       name,
			SourceType: sourceType,
			FieldCount: fieldCount,
			Imported:   importedKeys[importedDataSourceKey(SourceTypeInternalRaw, sourceID)],
		})
		rawIDs = append(rawIDs, sourceID)
	}
	rawCounts, err := countActiveRowsByColumn(ctx, rawRowCountTable, rawRowCountColumn, rawIDs)
	if err != nil {
		return result, err
	}
	for index := range result.RawSources {
		result.RawSources[index].RowCount = rawCounts[result.RawSources[index].SourceID]
	}

	typeRecords, err := g.DB().Model("data_subject_type").Ctx(ctx).
		WhereNull("deleted_at").
		Where("status", 1).
		Fields("code", "name", "fields_json").
		OrderAsc("code").All()
	if err != nil {
		return result, err
	}
	subjectCodes := make([]string, 0, len(typeRecords))
	for _, record := range typeRecords {
		code := recordString(record, "code")
		fieldCount := 0
		var fields []internalSourceField
		if raw := strings.TrimSpace(recordString(record, "fields_json")); raw != "" {
			if json.Unmarshal([]byte(raw), &fields) == nil {
				fieldCount = len(fields)
			}
		}
		result.Subjects = append(result.Subjects, bi.ImportableSubject{
			Code:       code,
			Name:       recordString(record, "name"),
			FieldCount: fieldCount,
			Imported:   importedKeys[importedDataSourceKey(SourceTypeInternalSubject, code)],
		})
		subjectCodes = append(subjectCodes, code)
	}
	subjectCounts, err := countActiveRowsByColumn(ctx, subjectRowCountTable, subjectRowCountColumn, subjectCodes)
	if err != nil {
		return result, err
	}
	for index := range result.Subjects {
		result.Subjects[index].RowCount = subjectCounts[result.Subjects[index].Code]
	}
	return result, nil
}

// prepareDataSourceImport 读取可见数据源快照并校验类型与配置;失败时返回 skipped 原因。
func prepareDataSourceImport(ctx context.Context, actor Actor, refID, kind string) (string, string, string) {
	snapshot, found, err := loadDataSourceSnapshot(ctx, refID, &actor)
	if err != nil {
		return "", "", "读取数据源失败: " + err.Error()
	}
	if !found {
		return "", "", "数据源不存在或不可见"
	}
	isDatabase := kind == "database"
	if isDatabase && snapshot.SourceType != "database" {
		return "", "", "数据源不是数据库类型"
	}
	config, err := decodeInternalDataSourceConfig(snapshot.ConfigRaw)
	if err != nil {
		return "", "", "数据源配置格式无效"
	}
	if !isDatabase {
		return SourceTypeInternalRaw, snapshot.Name, ""
	}
	engine, _, err := referencedDatabaseConnection(config)
	if err != nil {
		return "", "", err.Error()
	}
	return engine, snapshot.Name, ""
}

func prepareSubjectImport(ctx context.Context, refID string) (string, string, string) {
	record, err := g.DB().Model("data_subject_type").Ctx(ctx).
		WhereNull("deleted_at").
		Where("status", 1).
		Where("code", refID).
		Fields("code", "name").
		One()
	if err != nil {
		return "", "", "读取主体类型失败: " + err.Error()
	}
	if record.IsEmpty() {
		return "", "", "主体类型不存在或未启用"
	}
	return SourceTypeInternalSubject, recordString(record, "name"), ""
}

func insertImportedDataSource(ctx context.Context, actor Actor, name, sourceType, refID string) (DataSource, error) {
	document, err := encodeJSONDocument(bi.Connection{}, "数据源连接配置")
	if err != nil {
		return DataSource{}, err
	}
	id, err := insertResourceRow(ctx, dataSourceKind, actor, g.Map{
		"name":            name,
		"source_type":     sourceType,
		"connection_json": document,
		"ref_id":          refID,
		"share":           0,
		"status":          1,
	})
	if err != nil {
		return DataSource{}, err
	}
	return GetDataSource(ctx, actor, id)
}

// ImportDataSources 把数据系统的数据源/原始数据/主体类型导入为当前用户的 BI 数据源。
// 已存在的相同 source_type + ref_id 会跳过;单项失败只记入 skipped,不影响整批。
func ImportDataSources(ctx context.Context, actor Actor, items []ImportDataSourceItem) (ImportDataSourcesResult, error) {
	result := ImportDataSourcesResult{
		Rows:    make([]DataSource, 0),
		Skipped: make([]ImportSkippedItem, 0),
	}
	if len(items) < 1 || len(items) > 50 {
		return result, badRequestError("一次必须导入 1 至 50 项")
	}
	importedKeys, err := loadImportedDataSourceKeys(ctx, actor.ID)
	if err != nil {
		return result, err
	}
	appendSkipped := func(refID, reason string) {
		result.Skipped = append(result.Skipped, ImportSkippedItem{RefID: refID, Reason: reason})
	}
	for _, entry := range items {
		refID := strings.TrimSpace(entry.RefID)
		kind := strings.ToLower(strings.TrimSpace(entry.Kind))
		if refID == "" {
			appendSkipped(refID, "缺少引用 ID")
			continue
		}
		var sourceType, name, skipReason string
		switch kind {
		case "database", "raw":
			sourceType, name, skipReason = prepareDataSourceImport(ctx, actor, refID, kind)
		case "subject":
			sourceType, name, skipReason = prepareSubjectImport(ctx, refID)
		default:
			skipReason = "不支持的导入类型: " + entry.Kind
		}
		if skipReason != "" {
			appendSkipped(refID, skipReason)
			continue
		}
		key := importedDataSourceKey(sourceType, refID)
		if importedKeys[key] {
			appendSkipped(refID, "该数据源已导入")
			continue
		}
		created, createErr := insertImportedDataSource(ctx, actor, name, sourceType, refID)
		if createErr != nil {
			appendSkipped(refID, "创建失败: "+createErr.Error())
			continue
		}
		importedKeys[key] = true
		result.Rows = append(result.Rows, created)
	}
	return result, nil
}
