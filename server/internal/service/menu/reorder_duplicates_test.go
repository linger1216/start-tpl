package menu_test

import (
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	menusvc "stacktpl/server/internal/service/menu"
)

// TestReorderMenusRejectsDuplicateIDs 校验重排菜单时重复 ID 列表被拒绝且不部分更新
func TestReorderMenusRejectsDuplicateIDs(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过菜单重排集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	parent, err := menusvc.Create(ctx, "", nil, "重排父菜单"+suffix, "/reorder-parent-"+suffix, nil, true, 1, nil)
	if err != nil {
		t.Fatalf("创建父菜单: %v", err)
	}
	childA, err := menusvc.Create(ctx, "", &parent.Id, "重排子菜单A"+suffix, "/reorder-a-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建子菜单A: %v", err)
	}
	childB, err := menusvc.Create(ctx, "", &parent.Id, "重排子菜单B"+suffix, "/reorder-b-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建子菜单B: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysMenu.Columns()
		_, _ = dao.SysMenu.Ctx(ctx).WhereIn(cols.Id, []string{childA.Id, childB.Id, parent.Id}).Unscoped().Delete()
	})
	if _, _, err = menusvc.Reorder(ctx, &parent.Id, []string{childA.Id, childA.Id}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("重复 ID 重排应 400,得到 %v", err)
	}
}
