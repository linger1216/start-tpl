package datascope

import (
	"testing"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
)

// TestStreetSubtreeExcludesDisabledDepartments 校验街镇子树排除停用部门
func TestStreetSubtreeExcludesDisabledDepartments(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过街镇子树集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	rootID, activeID, disabledID := ids.New(), ids.New(), ids.New()
	cols := dao.SysDept.Columns()
	t.Cleanup(func() {
		_, _ = dao.SysDept.Ctx(ctx).WhereIn(cols.Id, []string{rootID, activeID, disabledID}).Unscoped().Delete()
	})
	rows := []do.SysDept{
		{Id: rootID, Name: "测试街镇" + rootID, Status: 1},
		{Id: activeID, ParentId: rootID, Name: "启用居村", Status: 1},
		{Id: disabledID, ParentId: rootID, Name: "停用居村", Status: 0},
	}
	for _, row := range rows {
		if _, err = dao.SysDept.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("创建部门: %v", err)
		}
	}
	items := streetSubtree(ctx, rootID)
	foundActive, foundDisabled := false, false
	for _, item := range items {
		if item.ID == activeID {
			foundActive = true
		}
		if item.ID == disabledID {
			foundDisabled = true
		}
	}
	if !foundActive {
		t.Fatalf("启用部门应包含在街镇子树中: %+v", items)
	}
	if foundDisabled {
		t.Fatalf("停用部门不应包含在街镇子树中: %+v", items)
	}
}
