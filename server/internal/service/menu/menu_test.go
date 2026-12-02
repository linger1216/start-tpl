package menu_test

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
	menusvc "stacktpl/server/internal/service/menu"
)

func TestMenuCRUD(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过菜单集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)

	parent, err := menusvc.Create(ctx, menusvc.CreateInput{
		Name:    "测试父菜单" + suffix,
		Path:    "/test-parent-" + suffix,
		Visible: true,
		Type:    1,
	})
	if err != nil {
		t.Fatalf("创建父菜单: %v", err)
	}
	child, err := menusvc.Create(ctx, menusvc.CreateInput{
		ParentID: &parent.Id,
		Name:     "测试子菜单" + suffix,
		Path:     "/test-child-" + suffix,
		Visible:  true,
		Type:     2,
	})
	if err != nil {
		t.Fatalf("创建子菜单: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysMenu.Columns()
		_, _ = dao.SysMenu.Ctx(ctx).Where(cols.Id, child.Id).Unscoped().Delete()
		_, _ = dao.SysMenu.Ctx(ctx).Where(cols.Id, parent.Id).Unscoped().Delete()
	})

	// 重复路径
	if _, err = menusvc.Create(ctx, menusvc.CreateInput{Name: "重复", Path: parent.Path, Visible: true, Type: 1}); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("重复路径应 409,得到 %v", err)
	}

	// 有子菜单时拒绝删除
	if err = menusvc.Remove(ctx, parent.Id, ""); gerror.Code(err).Code() != consts.CodePreconditionFailed.Code() {
		t.Fatalf("有子菜单应 412,得到 %v", err)
	}

	// 同级重排必须给全量:这个父节点下只有 child
	if _, _, err = menusvc.Reorder(ctx, &parent.Id, []string{child.Id}); err != nil {
		t.Fatalf("重排子节点: %v", err)
	}

	if _, err = menusvc.Update(ctx, menusvc.UpdateInput{
		ID:      child.Id,
		Name:    "改名子菜单",
		Path:    child.Path,
		Visible: false,
		Type:    2,
	}); err != nil {
		t.Fatalf("更新子菜单: %v", err)
	}

	if err = menusvc.Remove(ctx, child.Id, ""); err != nil {
		t.Fatalf("删除子菜单: %v", err)
	}
	if err = menusvc.Remove(ctx, parent.Id, ""); err != nil {
		t.Fatalf("删除父菜单: %v", err)
	}
	// 软删:行还在,path 已是墓碑
	cols := dao.SysMenu.Columns()
	record, err := dao.SysMenu.Ctx(ctx).Unscoped().Where(cols.Id, parent.Id).One()
	if err != nil {
		t.Fatalf("查删除行: %v", err)
	}
	var row entity.SysMenu
	if err = record.Struct(&row); err != nil {
		t.Fatalf("解析删除行: %v", err)
	}
	if row.DeletedAt == nil || !strings.Contains(row.Path, "#d#") {
		t.Fatalf("删除后应软删并写墓碑,得到 path=%q deleted=%v", row.Path, row.DeletedAt)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
