package bi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

// requireBiIntegrationDB 在数据库配置缺失或不可用时跳过集成测试。
func requireBiIntegrationDB(t *testing.T) context.Context {
	t.Helper()
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过 BI 集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	if _, err = g.DB().GetOne(ctx, "SELECT 1"); err != nil {
		t.Skipf("数据库不可用,跳过 BI 集成测试: %v", err)
	}
	return ctx
}

func TestGroupMappingCRUDRoundTrip(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	actor := Actor{ID: ids.New()}
	name := "集成测试分组映射-" + ids.New()

	created, err := CreateGroupMapping(ctx, actor, GroupMappingInput{
		Name:   name,
		Config: []bi.GroupMappingRow{{Source: " 华东区 ", Target: " 华东 "}},
	})
	if err != nil {
		t.Fatalf("创建分组映射: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_group_mapping").Where("id", created.ID).Unscoped().Delete()
	})
	if created.Name != name || len(created.Config) != 1 ||
		created.Config[0].Source != "华东区" || created.Config[0].Target != "华东" {
		t.Fatalf("创建结果不符: %+v", created)
	}
	if !created.CanManage || created.CreatedBy != actor.ID || created.CreatedAt == nil {
		t.Fatalf("创建者/管理权字段不符: %+v", created)
	}

	items, total, err := ListGroupMappings(ctx, actor, ListFilter{Page: 1, PageSize: 10, Keyword: name})
	if err != nil {
		t.Fatalf("列表查询: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != created.ID {
		t.Fatalf("列表结果不符: total=%d items=%+v", total, items)
	}

	other := Actor{ID: ids.New()}
	if _, err = GetGroupMapping(ctx, other, created.ID); err == nil {
		t.Fatal("私有分组映射不应被其他用户看到")
	}

	updatedName := name + "-改"
	updated, err := UpdateGroupMapping(ctx, actor, created.ID, GroupMappingInput{
		Name:   updatedName,
		Config: []bi.GroupMappingRow{{Source: "b", Target: "B"}},
		Share:  1,
	})
	if err != nil {
		t.Fatalf("更新分组映射: %v", err)
	}
	if updated.Name != updatedName || updated.Share != 1 || updated.Config[0].Source != "b" {
		t.Fatalf("更新结果不符: %+v", updated)
	}

	shared, err := GetGroupMapping(ctx, other, created.ID)
	if err != nil {
		t.Fatalf("共享后其他用户应可见: %v", err)
	}
	if shared.CanManage {
		t.Fatal("共享可见不代表可管理")
	}
	if _, err = UpdateGroupMapping(ctx, other, created.ID, GroupMappingInput{Name: updatedName}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建者修改应返回 403: %v", err)
	}

	if err = RemoveGroupMapping(ctx, actor, created.ID); err != nil {
		t.Fatalf("删除分组映射: %v", err)
	}
	if _, err = GetGroupMapping(ctx, actor, created.ID); err == nil {
		t.Fatal("软删后不应再查到")
	}
}

func TestDataSourceCRUDAndPasswordHandling(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	actor := Actor{ID: ids.New()}
	name := "集成测试数据源-" + ids.New()

	created, err := CreateDataSource(ctx, actor, DataSourceInput{
		Name:       name,
		SourceType: "mysql",
		Connection: bi.Connection{
			Host: "127.0.0.1", Port: 3306, Database: "demo", Username: "root", Password: "secret-pw",
		},
	})
	if err != nil {
		t.Fatalf("创建数据源: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_data_source").Where("id", created.ID).Unscoped().Delete()
	})
	if created.Connection.Password != "" {
		t.Fatalf("接口不应回显密码: %+v", created.Connection)
	}
	if !created.CanManage || created.CreatedBy != actor.ID {
		t.Fatalf("创建者/管理权字段不符: %+v", created)
	}
	if stored := storedDataSourcePassword(t, ctx, created.ID); stored != "secret-pw" {
		t.Fatalf("库中应保存真实密码: %q", stored)
	}

	updated, err := UpdateDataSource(ctx, actor, created.ID, DataSourceInput{
		Name:       name + "-改",
		SourceType: "mysql",
		Connection: bi.Connection{
			Host: "127.0.0.1", Port: 3306, Database: "demo2", Username: "root", Password: "",
		},
		Share:  1,
		Status: intPointer(0),
	})
	if err != nil {
		t.Fatalf("更新数据源: %v", err)
	}
	if updated.Connection.Database != "demo2" || updated.Connection.Password != "" || updated.Status != 0 {
		t.Fatalf("更新结果不符: %+v", updated)
	}
	if stored := storedDataSourcePassword(t, ctx, created.ID); stored != "secret-pw" {
		t.Fatalf("密码留空应保留原值: %q", stored)
	}

	if _, err = UpdateDataSource(ctx, actor, created.ID, DataSourceInput{
		Name:       name + "-改",
		SourceType: "mysql",
		Connection: bi.Connection{
			Host: "127.0.0.1", Port: 3306, Database: "demo2", Username: "root", Password: "new-pw",
		},
		Share: 1,
	}); err != nil {
		t.Fatalf("再次更新数据源: %v", err)
	}
	if stored := storedDataSourcePassword(t, ctx, created.ID); stored != "new-pw" {
		t.Fatalf("填写新密码应覆盖: %q", stored)
	}

	other := Actor{ID: ids.New()}
	shared, err := GetDataSource(ctx, other, created.ID)
	if err != nil {
		t.Fatalf("共享后其他用户应可见: %v", err)
	}
	if shared.CanManage || shared.Connection.Password != "" {
		t.Fatalf("共享数据源不应暴露管理权或密码: %+v", shared)
	}
	if err = RemoveDataSource(ctx, other, created.ID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建者删除应返回 403: %v", err)
	}

	items, total, err := ListDataSources(ctx, actor, ListFilter{Page: 1, PageSize: 10, Keyword: name + "-改"})
	if err != nil {
		t.Fatalf("数据源列表: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != created.ID {
		t.Fatalf("数据源列表结果不符: total=%d items=%+v", total, items)
	}

	if err = RemoveDataSource(ctx, actor, created.ID); err != nil {
		t.Fatalf("删除数据源: %v", err)
	}
	if _, err = GetDataSource(ctx, actor, created.ID); err == nil {
		t.Fatal("软删后不应再查到")
	}
}

func intPointer(value int) *int {
	return &value
}

func storedDataSourcePassword(t *testing.T, ctx context.Context, id string) string {
	t.Helper()
	record, err := g.DB().Model("bi_data_source").Where("id", id).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取数据源原始记录失败: %v", err)
	}
	var connection bi.Connection
	if err = json.Unmarshal([]byte(recordString(record, "connection_json")), &connection); err != nil {
		t.Fatalf("解析连接配置失败: %v", err)
	}
	return connection.Password
}
