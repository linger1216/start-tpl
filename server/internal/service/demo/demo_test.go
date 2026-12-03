package demo_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	datascopesvc "stacktpl/server/internal/service/datascope"
	demosvc "stacktpl/server/internal/service/demo"
)

func TestListGridsAppliesDataScope(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过网格履职集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	userID := ids.New()
	pluginKey := "test_grid_" + suffix
	gridCols := dao.DemoGrid.Columns()
	grids, err := dao.DemoGrid.Ctx(ctx).WhereNull(gridCols.DeletedAt).Limit(2).All()
	if err != nil || len(grids) < 2 {
		t.Skip("网格数据不足,跳过集成测试")
	}
	targetID := grids[0][gridCols.Id].String()
	userCols := dao.SysUser.Columns()
	t.Cleanup(func() {
		policyCols := dao.SysDataPolicy.Columns()
		_, _ = dao.SysDataPolicy.Ctx(ctx).Where(policyCols.Subject, "user:"+userID).Unscoped().Delete()
		pluginCols := dao.SysDataPlugin.Columns()
		_, _ = dao.SysDataPlugin.Ctx(ctx).WhereLike(pluginCols.PluginKey, "test_grid_"+suffix+"%").Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(userCols.Id, userID).Unscoped().Delete()
	})
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "网格数据权限测试", Email: "grid-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("创建测试用户: %v", err)
	}

	if err = datascopesvc.CreatePlugin(ctx, pluginKey, "网格测试值域", []datascopesvc.Output{{Key: "grid_id", Value: targetID}}, "", 1, userID); err != nil {
		t.Fatalf("创建插件: %v", err)
	}
	if _, err = datascopesvc.CreatePolicy(ctx, "user:"+userID, "demo_grid",
		ptr("id"), ptr("grid_id"), ptr(pluginKey), nil, ptrInt(datascopesvc.PolicyLive), userID); err != nil {
		t.Fatalf("创建规则: %v", err)
	}
	scoped, err := demosvc.List(ctx, userID)
	if err != nil || len(scoped) != 1 || scoped[0].Id != targetID {
		t.Fatalf("数据范围未生效: rows=%d err=%v", len(scoped), err)
	}
}

func ptr(value string) *string { return &value }
func ptrInt(value int) *int    { return &value }

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
