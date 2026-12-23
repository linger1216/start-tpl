package bi

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/library/dbconn"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

func integrationDatabaseConfig(t *testing.T) dbconn.Config {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("读取配置: %v", err)
	}
	parsed, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("解析 DATABASE_URL: %v", err)
	}
	port := 3306
	if parsed.Port() != "" {
		port, err = strconv.Atoi(parsed.Port())
		if err != nil {
			t.Fatalf("解析端口: %v", err)
		}
	}
	username, _ := url.PathUnescape(parsed.User.Username())
	password, _ := parsed.User.Password()
	return dbconn.Config{
		Type:     "mysql",
		Host:     parsed.Hostname(),
		Port:     port,
		Database: strings.TrimPrefix(parsed.Path, "/"),
		Username: username,
		Password: password,
	}
}

func insertTestDataSourceRow(t *testing.T, ctx context.Context, id, name, sourceType, configJSON, createdBy string, share int) {
	t.Helper()
	_, err := g.DB().Model("data_source").Data(g.Map{
		"id":          id,
		"name":        name,
		"source_type": sourceType,
		"config_json": configJSON,
		"share":       share,
		"status":      1,
		"created_by":  createdBy,
		"updated_by":  createdBy,
	}).Insert()
	if err != nil {
		t.Fatalf("插入测试数据源失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("data_source").Where("id", id).Unscoped().Delete()
	})
}

func insertTestSubjectTypeRow(t *testing.T, ctx context.Context, id, code, name, fieldsJSON string, status int, createdBy string) {
	t.Helper()
	_, err := g.DB().Model("data_subject_type").Data(g.Map{
		"id":          id,
		"code":        code,
		"name":        name,
		"fields_json": fieldsJSON,
		"status":      status,
		"created_by":  createdBy,
		"updated_by":  createdBy,
	}).Insert()
	if err != nil {
		t.Fatalf("插入测试主体类型失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("data_subject_type").Where("id", id).Unscoped().Delete()
	})
}

func insertTestRawRow(t *testing.T, ctx context.Context, sourceID string, status int) {
	t.Helper()
	id := ids.New()
	_, err := g.DB().Model("data_raw").Data(g.Map{
		"id":         id,
		"source_id":  sourceID,
		"attrs_json": `{"name":"张三"}`,
		"status":     status,
		"created_by": "test",
		"updated_by": "test",
	}).Insert()
	if err != nil {
		t.Fatalf("插入测试原始数据失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("data_raw").Where("id", id).Unscoped().Delete()
	})
}

func insertTestSubjectRow(t *testing.T, ctx context.Context, subjectType string, status int) {
	t.Helper()
	id := ids.New()
	_, err := g.DB().Model("data_subject").Data(g.Map{
		"id":           id,
		"subject_type": subjectType,
		"attrs_json":   `{"name":{"type":"text","label":"姓名","value":"张三"}}`,
		"history_json": `{}`,
		"status":       status,
		"created_by":   "test",
		"updated_by":   "test",
	}).Insert()
	if err != nil {
		t.Fatalf("插入测试主体档案失败: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("data_subject").Where("id", id).Unscoped().Delete()
	})
}

func TestInternalSourceImportableAndImport(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	dbConfig := integrationDatabaseConfig(t)
	owner := Actor{ID: ids.New()}
	other := Actor{ID: ids.New()}
	admin := Actor{ID: ids.New(), Admin: true}
	stamp := ids.New()
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_data_source").WhereIn("created_by", []string{owner.ID, other.ID}).Unscoped().Delete()
	})

	databaseConfigJSON, err := json.Marshal(map[string]any{
		"fields": []map[string]string{
			{"key": "xing_ming", "label": "姓名"},
			{"key": "age", "label": "年龄"},
		},
		"database": map[string]any{
			"type": "mysql", "host": dbConfig.Host, "port": dbConfig.Port,
			"name": dbConfig.Database, "user": dbConfig.Username, "password": dbConfig.Password,
			"table": "data_source",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	excelConfigJSON, err := json.Marshal(map[string]any{
		"fields": []map[string]string{
			{"key": "name", "label": "姓名"},
			{"key": "id", "label": "冲突ID"},
		},
		"excel": map[string]any{"sheet": "Sheet1", "headerRow": 1, "dataStartRow": 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	subjectFieldsJSON, err := json.Marshal([]map[string]any{
		{"key": "name", "label": "姓名", "type": "text"},
		{"key": "born", "label": "出生日期", "type": "date"},
		{"key": "id", "label": "冲突ID", "type": "text"},
	})
	if err != nil {
		t.Fatal(err)
	}

	ownDatabaseID := ids.New()
	ownDatabaseName := "集成测试业务库-" + stamp
	insertTestDataSourceRow(t, ctx, ownDatabaseID, ownDatabaseName, "database", string(databaseConfigJSON), owner.ID, 0)
	ownExcelID := ids.New()
	ownExcelName := "集成测试原始表-" + stamp
	insertTestDataSourceRow(t, ctx, ownExcelID, ownExcelName, "excel", string(excelConfigJSON), owner.ID, 0)
	privateDatabaseID := ids.New()
	insertTestDataSourceRow(t, ctx, privateDatabaseID, "集成测试私有库-"+stamp, "database", string(databaseConfigJSON), other.ID, 0)
	sharedDatabaseID := ids.New()
	sharedDatabaseName := "集成测试共享库-" + stamp
	insertTestDataSourceRow(t, ctx, sharedDatabaseID, sharedDatabaseName, "database", string(databaseConfigJSON), other.ID, 1)

	subjectTypeID := ids.New()
	subjectCode := "bi-" + stamp
	subjectName := "集成测试主体-" + stamp
	insertTestSubjectTypeRow(t, ctx, subjectTypeID, subjectCode, subjectName, string(subjectFieldsJSON), 1, owner.ID)
	disabledTypeID := ids.New()
	disabledCode := "bd-" + stamp
	insertTestSubjectTypeRow(t, ctx, disabledTypeID, disabledCode, "停用主体-"+stamp, `[]`, 0, owner.ID)

	insertTestRawRow(t, ctx, ownExcelID, 1)
	insertTestRawRow(t, ctx, ownExcelID, 1)
	insertTestRawRow(t, ctx, ownExcelID, 0)
	insertTestSubjectRow(t, ctx, subjectCode, 1)
	insertTestSubjectRow(t, ctx, subjectCode, 1)
	insertTestSubjectRow(t, ctx, subjectCode, 0)

	importable, err := ListImportableDataSources(ctx, owner)
	if err != nil {
		t.Fatalf("查询可导入资源: %v", err)
	}
	databaseByID := map[string]bi.ImportableDatabaseSource{}
	for _, item := range importable.Databases {
		databaseByID[item.SourceID] = item
	}
	ownDatabase, found := databaseByID[ownDatabaseID]
	if !found || ownDatabase.Name != ownDatabaseName || ownDatabase.Engine != "mysql" ||
		ownDatabase.Host != dbConfig.Host || ownDatabase.Port != dbConfig.Port ||
		ownDatabase.Database != dbConfig.Database || ownDatabase.Username != dbConfig.Username ||
		ownDatabase.Share != 0 || ownDatabase.Imported {
		t.Fatalf("可导入数据库项不符: %+v", ownDatabase)
	}
	if _, found = databaseByID[sharedDatabaseID]; !found {
		t.Fatalf("共享数据库应可见: %+v", importable.Databases)
	}
	if _, found = databaseByID[privateDatabaseID]; found {
		t.Fatalf("其他用户私有数据库不应可见: %+v", importable.Databases)
	}
	rawByID := map[string]bi.ImportableRawSource{}
	for _, item := range importable.RawSources {
		rawByID[item.SourceID] = item
	}
	ownRaw, found := rawByID[ownExcelID]
	if !found || ownRaw.Name != ownExcelName || ownRaw.SourceType != "excel" ||
		ownRaw.FieldCount != 2 || ownRaw.RowCount != 2 || ownRaw.Imported {
		t.Fatalf("可导入原始数据项不符: %+v", ownRaw)
	}
	if _, found = rawByID[privateDatabaseID]; found {
		t.Fatalf("其他用户私有原始数据不应可见: %+v", importable.RawSources)
	}
	subjectByCode := map[string]bi.ImportableSubject{}
	for _, item := range importable.Subjects {
		subjectByCode[item.Code] = item
	}
	subjectItem, found := subjectByCode[subjectCode]
	if !found || subjectItem.Name != subjectName || subjectItem.FieldCount != 3 ||
		subjectItem.RowCount != 2 || subjectItem.Imported {
		t.Fatalf("可导入主体类型不符: %+v", subjectItem)
	}
	if _, found = subjectByCode[disabledCode]; found {
		t.Fatalf("停用主体类型不应出现在可导入清单: %+v", importable.Subjects)
	}
	adminImportable, err := ListImportableDataSources(ctx, admin)
	if err != nil {
		t.Fatalf("管理员查询可导入资源: %v", err)
	}
	adminDatabaseFound := false
	for _, item := range adminImportable.Databases {
		if item.SourceID == privateDatabaseID {
			adminDatabaseFound = true
		}
	}
	if !adminDatabaseFound {
		t.Fatalf("管理员应看到所有数据源: %+v", adminImportable.Databases)
	}

	imported, err := ImportDataSources(ctx, owner, []ImportDataSourceItem{
		{Kind: "database", RefID: ownDatabaseID},
		{Kind: "raw", RefID: ownExcelID},
		{Kind: "subject", RefID: subjectCode},
		{Kind: "raw", RefID: ownExcelID},
		{Kind: "raw", RefID: privateDatabaseID},
		{Kind: "subject", RefID: disabledCode},
		{Kind: "database", RefID: "missing-" + ids.New()},
	})
	if err != nil {
		t.Fatalf("批量导入: %v", err)
	}
	if len(imported.Rows) != 3 || len(imported.Skipped) != 4 {
		t.Fatalf("导入结果数量不符: rows=%d skipped=%+v", len(imported.Rows), imported.Skipped)
	}
	rowByKey := map[string]DataSource{}
	for _, row := range imported.Rows {
		rowByKey[row.SourceType+"\x00"+row.RefID] = row
	}
	databaseRow, found := rowByKey[SourceTypeMySQL+"\x00"+ownDatabaseID]
	if !found || databaseRow.Name != ownDatabaseName || databaseRow.RefName != ownDatabaseName ||
		databaseRow.Connection.Host != dbConfig.Host || databaseRow.Connection.Port != dbConfig.Port ||
		databaseRow.Connection.Database != dbConfig.Database || databaseRow.Connection.Username != dbConfig.Username ||
		databaseRow.Connection.Password != "" || databaseRow.Share != 0 || databaseRow.Status != 1 ||
		databaseRow.CreatedBy != owner.ID || !databaseRow.CanManage {
		t.Fatalf("导入数据库数据源行不符: %+v", databaseRow)
	}
	rawRow, found := rowByKey[SourceTypeInternalRaw+"\x00"+ownExcelID]
	if !found || rawRow.Name != ownExcelName || rawRow.RefName != ownExcelName || rawRow.Connection.Password != "" {
		t.Fatalf("导入原始数据源行不符: %+v", rawRow)
	}
	subjectRow, found := rowByKey[SourceTypeInternalSubject+"\x00"+subjectCode]
	if !found || subjectRow.Name != subjectName || subjectRow.RefName != subjectName {
		t.Fatalf("导入主体档案数据源行不符: %+v", subjectRow)
	}
	for _, skipped := range imported.Skipped {
		if strings.TrimSpace(skipped.Reason) == "" {
			t.Fatalf("跳过项应带原因: %+v", skipped)
		}
	}

	importableAfterImport, err := ListImportableDataSources(ctx, owner)
	if err != nil {
		t.Fatalf("导入后查询可导入资源: %v", err)
	}
	for _, item := range importableAfterImport.Databases {
		if item.SourceID == ownDatabaseID && !item.Imported {
			t.Fatalf("导入后数据库应标记 imported: %+v", item)
		}
	}
	for _, item := range importableAfterImport.RawSources {
		if item.SourceID == ownExcelID && !item.Imported {
			t.Fatalf("导入后原始数据应标记 imported: %+v", item)
		}
	}
	for _, item := range importableAfterImport.Subjects {
		if item.Code == subjectCode && !item.Imported {
			t.Fatalf("导入后主体类型应标记 imported: %+v", item)
		}
	}

	duplicated, err := ImportDataSources(ctx, owner, []ImportDataSourceItem{
		{Kind: "database", RefID: ownDatabaseID},
		{Kind: "raw", RefID: ownExcelID},
		{Kind: "subject", RefID: subjectCode},
	})
	if err != nil {
		t.Fatalf("重复导入: %v", err)
	}
	if len(duplicated.Rows) != 0 || len(duplicated.Skipped) != 3 {
		t.Fatalf("重复导入应全部跳过: rows=%d skipped=%+v", len(duplicated.Rows), duplicated.Skipped)
	}
	for _, skipped := range duplicated.Skipped {
		if !strings.Contains(skipped.Reason, "已导入") {
			t.Fatalf("重复导入跳过原因不符: %+v", skipped)
		}
	}

	resolvedType, credential, err := loadDataSourceCredential(ctx, databaseRow.ID)
	if err != nil {
		t.Fatalf("解析引用数据库凭据: %v", err)
	}
	if resolvedType != SourceTypeMySQL || credential.Host != dbConfig.Host || credential.Port != dbConfig.Port ||
		credential.Database != dbConfig.Database || credential.Username != dbConfig.Username ||
		credential.Password != dbConfig.Password {
		t.Fatalf("引用数据库凭据不符: type=%s conn=%+v", resolvedType, credential)
	}

	updatedDatabase, err := UpdateDataSource(ctx, owner, databaseRow.ID, DataSourceInput{
		Name:       ownDatabaseName + "-改",
		SourceType: "postgresql",
		Connection: bi.Connection{Host: "should-not-overwrite", Port: 1, Database: "x", Username: "y", Password: "z"},
		Share:      1,
		Status:     intPointer(0),
	})
	if err != nil {
		t.Fatalf("更新引用数据库数据源: %v", err)
	}
	if updatedDatabase.Name != ownDatabaseName+"-改" || updatedDatabase.SourceType != SourceTypeMySQL ||
		updatedDatabase.RefID != ownDatabaseID || updatedDatabase.Connection.Host != dbConfig.Host ||
		updatedDatabase.Connection.Database != dbConfig.Database || updatedDatabase.Share != 1 || updatedDatabase.Status != 0 {
		t.Fatalf("引用数据库更新不应覆盖连接与引用: %+v", updatedDatabase)
	}
	updatedRaw, err := UpdateDataSource(ctx, owner, rawRow.ID, DataSourceInput{
		Name:       ownExcelName + "-改",
		SourceType: "mysql",
		Connection: bi.Connection{Host: "should-not-overwrite", Port: 3306, Database: "x", Username: "y", Password: "z"},
		Share:      1,
	})
	if err != nil {
		t.Fatalf("更新内置原始数据源: %v", err)
	}
	if updatedRaw.Name != ownExcelName+"-改" || updatedRaw.SourceType != SourceTypeInternalRaw ||
		updatedRaw.RefID != ownExcelID || updatedRaw.Share != 1 {
		t.Fatalf("内置数据源更新不应覆盖引用与类型: %+v", updatedRaw)
	}

	probeInternal := ProbeDataSource(ctx, owner, ProbeInput{ID: updatedRaw.ID, SourceType: SourceTypeInternalRaw})
	if probeInternal.OK || !strings.Contains(probeInternal.Message, "内置数据集无需测试连接") {
		t.Fatalf("内置数据集探测结果不符: %+v", probeInternal)
	}
	probeDatabase := ProbeDataSource(ctx, owner, ProbeInput{ID: updatedDatabase.ID, SourceType: SourceTypeMySQL})
	if !probeDatabase.OK {
		t.Fatalf("引用数据库应探测成功: %+v", probeDatabase)
	}
	plainDatabase, err := CreateDataSource(ctx, owner, DataSourceInput{
		Name:       "集成测试普通库-" + stamp,
		SourceType: SourceTypeMySQL,
		Connection: bi.Connection{
			Host: dbConfig.Host, Port: dbConfig.Port, Database: dbConfig.Database,
			Username: dbConfig.Username, Password: dbConfig.Password,
		},
	})
	if err != nil {
		t.Fatalf("创建普通数据库数据源: %v", err)
	}
	if probe := ProbeDataSource(ctx, owner, ProbeInput{
		ID:         plainDatabase.ID,
		SourceType: SourceTypeMySQL,
		Connection: bi.Connection{
			Host: dbConfig.Host, Port: dbConfig.Port, Database: dbConfig.Database, Username: dbConfig.Username,
		},
	}); !probe.OK {
		t.Fatalf("密码留空应沿用已存密码: %+v", probe)
	}
	if probe := ProbeDataSource(ctx, owner, ProbeInput{
		ID:         plainDatabase.ID,
		SourceType: SourceTypeMySQL,
		Connection: bi.Connection{
			Host: dbConfig.Host, Port: dbConfig.Port, Database: dbConfig.Database,
			Username: dbConfig.Username, Password: "wrong-" + stamp,
		},
	}); probe.OK {
		t.Fatalf("显式输入密码应覆盖已存密码: %+v", probe)
	}

	rawSchema, err := SchemaDataSource(ctx, owner, updatedRaw.ID)
	if err != nil {
		t.Fatalf("内置原始数据结构: %v", err)
	}
	if len(rawSchema.Tables) != 1 || rawSchema.Tables[0].Name != "data_raw" ||
		!strings.Contains(rawSchema.Tables[0].Comment, ownExcelName) {
		t.Fatalf("内置原始数据虚拟表不符: %+v", rawSchema.Tables)
	}
	rawColumns := map[string]bi.ColumnInfo{}
	rawColumnCounts := map[string]int{}
	for _, column := range rawSchema.Tables[0].Columns {
		rawColumns[column.Name] = column
		rawColumnCounts[column.Name]++
	}
	if rawColumns["name"].Type != "text" || rawColumns["name"].Comment != "姓名" ||
		rawColumns["source_time"].Type != "datetime" || rawColumns["source_key"].Type != "text" ||
		rawColumns["created_at"].Type != "datetime" || rawColumns["updated_at"].Type != "datetime" ||
		rawColumns["id"].Type != "text" || rawColumnCounts["id"] != 1 {
		t.Fatalf("内置原始数据列不符: %+v", rawSchema.Tables[0].Columns)
	}

	subjectSchema, err := SchemaDataSource(ctx, owner, subjectRow.ID)
	if err != nil {
		t.Fatalf("内置主体档案结构: %v", err)
	}
	if len(subjectSchema.Tables) != 1 || subjectSchema.Tables[0].Name != "data_subject" ||
		!strings.Contains(subjectSchema.Tables[0].Comment, subjectName) {
		t.Fatalf("内置主体档案虚拟表不符: %+v", subjectSchema.Tables)
	}
	subjectColumns := map[string]bi.ColumnInfo{}
	subjectColumnCounts := map[string]int{}
	for _, column := range subjectSchema.Tables[0].Columns {
		subjectColumns[column.Name] = column
		subjectColumnCounts[column.Name]++
	}
	if subjectColumns["name"].Type != "text" || subjectColumns["born"].Type != "date" ||
		subjectColumns["updated_at"].Type != "datetime" || subjectColumns["created_at"].Type != "datetime" ||
		subjectColumns["id"].Type != "text" || subjectColumnCounts["id"] != 1 || subjectColumnCounts["updated_at"] != 1 {
		t.Fatalf("内置主体档案列不符: %+v", subjectSchema.Tables[0].Columns)
	}

	databaseSchema, err := SchemaDataSource(ctx, owner, updatedDatabase.ID)
	if err != nil {
		t.Fatalf("引用数据库结构: %v", err)
	}
	databaseTableFound := false
	for _, table := range databaseSchema.Tables {
		if table.Name == "data_source" && len(table.Columns) > 0 {
			databaseTableFound = true
			break
		}
	}
	if !databaseTableFound {
		t.Fatalf("引用数据库结构应含 data_source 表: %+v", databaseSchema.Tables)
	}

	otherImport, err := ImportDataSources(ctx, other, []ImportDataSourceItem{{Kind: "database", RefID: ownDatabaseID}})
	if err != nil {
		t.Fatalf("其他用户导入私有数据源: %v", err)
	}
	if len(otherImport.Rows) != 0 || len(otherImport.Skipped) != 1 ||
		!strings.Contains(otherImport.Skipped[0].Reason, "不存在或不可见") {
		t.Fatalf("其他用户不应导入他人私有数据源: %+v", otherImport)
	}

	if _, err = g.DB().Model("data_source").WhereIn("id", []string{ownDatabaseID, ownExcelID}).Data(g.Map{"deleted_at": gtime.Now()}).Update(); err != nil {
		t.Fatalf("软删被引用数据源: %v", err)
	}
	invalidRow, err := GetDataSource(ctx, owner, updatedDatabase.ID)
	if err != nil {
		t.Fatalf("读取引用失效的数据源行: %v", err)
	}
	if invalidRow.RefName != invalidReferenceName {
		t.Fatalf("引用失效文案不符: %+v", invalidRow)
	}
	if _, err = SchemaDataSource(ctx, owner, updatedRaw.ID); err == nil {
		t.Fatal("引用数据源被删后读取内置原始数据结构应报错")
	}
	invalidProbe := ProbeDataSource(ctx, owner, ProbeInput{ID: updatedDatabase.ID, SourceType: SourceTypeMySQL})
	if invalidProbe.OK {
		t.Fatalf("引用失效后探测不应成功: %+v", invalidProbe)
	}
}
