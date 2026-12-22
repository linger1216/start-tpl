package bi

import (
	"strings"
	"testing"

	"stacktpl/server/internal/model/bi"
)

func TestDecodeInternalDataSourceConfigFlexPort(t *testing.T) {
	numberConfig, err := decodeInternalDataSourceConfig(`{
		"fields":[{"key":"name","label":"姓名"}],
		"database":{"type":"mysql","host":"db.local","port":3306,"name":"demo","user":"root","password":"pw"}
	}`)
	if err != nil {
		t.Fatalf("解析数字端口失败: %v", err)
	}
	if numberConfig.Database == nil || int(numberConfig.Database.Port) != 3306 {
		t.Fatalf("数字端口解析不符: %+v", numberConfig.Database)
	}
	if len(numberConfig.Fields) != 1 || numberConfig.Fields[0].Key != "name" {
		t.Fatalf("字段解析不符: %+v", numberConfig.Fields)
	}
	stringConfig, err := decodeInternalDataSourceConfig(`{"database":{"port":"5432"}}`)
	if err != nil {
		t.Fatalf("解析字符串端口失败: %v", err)
	}
	if stringConfig.Database == nil || int(stringConfig.Database.Port) != 5432 {
		t.Fatalf("字符串端口解析不符: %+v", stringConfig.Database)
	}
	if _, err = decodeInternalDataSourceConfig(`{"database":{"port":"abc"}}`); err == nil {
		t.Fatal("非法端口应报错")
	}
}

func TestReferencedDatabaseConnectionMapsFields(t *testing.T) {
	engine, connection, err := referencedDatabaseConnection(internalDataSourceConfig{
		Database: &internalDatabaseConfig{
			Host: " 10.0.0.8 ", Port: 3306, Name: " demo ", User: " root ", Password: "secret",
		},
	})
	if err != nil {
		t.Fatalf("空引擎应默认 MySQL: %v", err)
	}
	if engine != bi.SourceTypeMySQL {
		t.Fatalf("引擎应为 mysql, 得到 %q", engine)
	}
	if connection.Host != "10.0.0.8" || connection.Port != 3306 || connection.Database != "demo" ||
		connection.Username != "root" || connection.Password != "secret" {
		t.Fatalf("字段映射不符: %+v", connection)
	}
	engine, _, err = referencedDatabaseConnection(internalDataSourceConfig{
		Database: &internalDatabaseConfig{Type: "postgresql", Host: "h", Port: 5432, Name: "d", User: "u"},
	})
	if err != nil || engine != bi.SourceTypePostgreSQL {
		t.Fatalf("PG 引擎映射失败: %q %v", engine, err)
	}
	if _, _, err = referencedDatabaseConnection(internalDataSourceConfig{}); err == nil || !strings.Contains(err.Error(), "数据库连接") {
		t.Fatalf("缺少 database 配置应报错: %v", err)
	}
	if _, _, err = referencedDatabaseConnection(internalDataSourceConfig{
		Database: &internalDatabaseConfig{Type: "oracle", Host: "h", Port: 1521, Name: "d", User: "u"},
	}); err == nil || !strings.Contains(err.Error(), "不支持") {
		t.Fatalf("不支持的引擎应报错: %v", err)
	}
}

func TestBuildInternalRawTableSchema(t *testing.T) {
	table := buildInternalRawTableSchema(resolvedSource{
		Name:    "演示原始数据",
		RefName: "演示原始数据",
		Fields: []resolvedField{
			{Key: "name", Label: "姓名", Type: "text"},
			{Key: "id", Label: "冲突ID", Type: "text"},
			{Key: "source_time", Label: "冲突时间", Type: "text"},
			{Key: "age", Label: "年龄", Type: "text"},
		},
	})
	if table.Name != "data_raw" || !strings.Contains(table.Comment, "演示原始数据") {
		t.Fatalf("虚拟表名或注释不符: %+v", table)
	}
	columnTypes := map[string]string{}
	counts := map[string]int{}
	for _, column := range table.Columns {
		columnTypes[column.Name] = column.Type
		counts[column.Name]++
	}
	for _, reserved := range []string{"source_time", "source_key", "created_at", "updated_at", "id"} {
		if counts[reserved] != 1 {
			t.Fatalf("系统列 %s 应恰好出现一次, 实际 %d; columns=%+v", reserved, counts[reserved], table.Columns)
		}
	}
	if columnTypes["source_time"] != "datetime" || columnTypes["source_key"] != "text" ||
		columnTypes["created_at"] != "datetime" || columnTypes["updated_at"] != "datetime" || columnTypes["id"] != "text" {
		t.Fatalf("系统列类型不符: %+v", columnTypes)
	}
	if counts["name"] != 1 || columnTypes["name"] != "text" || counts["age"] != 1 {
		t.Fatalf("业务字段列不符: %+v", table.Columns)
	}
}

func TestBuildInternalSubjectTableSchema(t *testing.T) {
	table := buildInternalSubjectTableSchema(resolvedSource{
		RefName: "人",
		Fields: []resolvedField{
			{Key: "name", Label: "姓名", Type: "text"},
			{Key: "born", Label: "出生日期", Type: "date"},
			{Key: "id", Label: "冲突ID", Type: "text"},
			{Key: "updated_at", Label: "冲突更新时间", Type: "text"},
		},
	})
	if table.Name != "data_subject" || !strings.Contains(table.Comment, "人") {
		t.Fatalf("虚拟表名或注释不符: %+v", table)
	}
	columnTypes := map[string]string{}
	counts := map[string]int{}
	for _, column := range table.Columns {
		columnTypes[column.Name] = column.Type
		counts[column.Name]++
	}
	if counts["name"] != 1 || columnTypes["name"] != "text" {
		t.Fatalf("文本字段不符: %+v", table.Columns)
	}
	if counts["born"] != 1 || columnTypes["born"] != "date" {
		t.Fatalf("日期字段应保留原类型: %+v", table.Columns)
	}
	for _, reserved := range []string{"updated_at", "created_at", "id"} {
		if counts[reserved] != 1 {
			t.Fatalf("系统列 %s 应恰好出现一次, 实际 %d; columns=%+v", reserved, counts[reserved], table.Columns)
		}
	}
	if columnTypes["updated_at"] != "datetime" || columnTypes["created_at"] != "datetime" || columnTypes["id"] != "text" {
		t.Fatalf("系统列类型不符: %+v", columnTypes)
	}
}
