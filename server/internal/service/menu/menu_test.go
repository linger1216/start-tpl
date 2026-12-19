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

	parent, err := menusvc.Create(ctx, "", nil, "测试父菜单"+suffix, "/test-parent-"+suffix, nil, true, 1, nil)
	if err != nil {
		t.Fatalf("创建父菜单: %v", err)
	}
	child, err := menusvc.Create(ctx, "", &parent.Id, "测试子菜单"+suffix, "/test-child-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建子菜单: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysMenu.Columns()
		_, _ = dao.SysMenu.Ctx(ctx).Where(cols.Id, child.Id).Unscoped().Delete()
		_, _ = dao.SysMenu.Ctx(ctx).Where(cols.Id, parent.Id).Unscoped().Delete()
	})

	// 列表包含新建菜单
	rows, err := menusvc.List(ctx)
	if err != nil {
		t.Fatalf("菜单列表: %v", err)
	}
	found := false
	for _, row := range rows {
		if row.Id == child.Id {
			found = true
		}
	}
	if !found {
		t.Fatal("菜单列表应包含子菜单")
	}

	// 重复路径
	if _, err = menusvc.Create(ctx, "", nil, "重复", parent.Path, nil, true, 1, nil); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("重复路径应 409,得到 %v", err)
	}
	if _, err = menusvc.Update(ctx, "", child.Id, "改名子菜单", parent.Path, nil, true, 2, nil); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("改成已占用路径应 409,得到 %v", err)
	}
	if _, err = menusvc.Create(ctx, "", nil, "", "/empty-name-"+suffix, nil, true, 1, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空名称应 400,得到 %v", err)
	}
	if _, err = menusvc.Create(ctx, "", nil, "空路径", "", nil, true, 1, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空路径应 400,得到 %v", err)
	}
	if _, err = menusvc.Update(ctx, "", child.Id, "空路径", "", nil, true, 2, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("更新空路径应 400,得到 %v", err)
	}
	if _, err = menusvc.Update(ctx, "", child.Id, "", child.Path, nil, true, 2, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("更新空名应 400,得到 %v", err)
	}
	if _, err = menusvc.Create(ctx, "", ptrMenu("missing"), "无父菜单", "/orphan-"+suffix, nil, true, 1, nil); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("父菜单不存在应 404,得到 %v", err)
	}
	if _, err = menusvc.Update(ctx, "", "missing", "x", "/x-"+suffix, nil, true, 1, nil); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("更新不存在应 404,得到 %v", err)
	}
	other, err := menusvc.Create(ctx, "", nil, "其它父菜单"+suffix, "/other-parent-"+suffix, nil, true, 1, nil)
	if err != nil {
		t.Fatalf("创建其它父菜单: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Id, other.Id).Unscoped().Delete()
	})
	if _, _, err = menusvc.Reorder(ctx, &other.Id, []string{child.Id}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("跨父节点排序应 400,得到 %v", err)
	}

	// 有子菜单时拒绝删除
	if err = menusvc.Remove(ctx, parent.Id, ""); gerror.Code(err).Code() != consts.CodePreconditionFailed.Code() {
		t.Fatalf("有子菜单应 412,得到 %v", err)
	}

	// 同级重排必须给全量:这个父节点下只有 child
	if _, _, err = menusvc.Reorder(ctx, &parent.Id, []string{child.Id}); err != nil {
		t.Fatalf("重排子节点: %v", err)
	}
	if _, _, err = menusvc.Reorder(ctx, &parent.Id, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空排序列表应 400,得到 %v", err)
	}
	if _, _, err = menusvc.Reorder(ctx, &parent.Id, []string{child.Id, "extra"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("多余节点应 400,得到 %v", err)
	}
	if _, _, err = menusvc.Reorder(ctx, &parent.Id, []string{"extra"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("等量非子节点应 400,得到 %v", err)
	}

	if _, err = menusvc.Update(ctx, "", child.Id, "改名子菜单", child.Path, nil, false, 2, nil); err != nil {
		t.Fatalf("更新子菜单: %v", err)
	}

	if err = menusvc.Remove(ctx, child.Id, ""); err != nil {
		t.Fatalf("删除子菜单: %v", err)
	}
	if err = menusvc.Remove(ctx, parent.Id, ""); err != nil {
		t.Fatalf("删除父菜单: %v", err)
	}
	if err = menusvc.Remove(ctx, parent.Id, ""); err != nil {
		t.Fatalf("重复删除应幂等: %v", err)
	}
	if err = menusvc.Remove(ctx, "missing", ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("删除不存在应 404,得到 %v", err)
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

func ptrMenu(value string) *string {
	return &value
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func TestReorderRootMenusWithEmptyParentID(t *testing.T) {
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
	cols := dao.SysMenu.Columns()
	records, err := dao.SysMenu.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		Where("(" + cols.ParentId + " IS NULL OR " + cols.ParentId + " = '')").
		OrderAsc(cols.Sort).
		All()
	if err != nil {
		t.Fatalf("查询根菜单: %v", err)
	}
	originalSorts := make(map[string]int, len(records)+1)
	ordered := make([]string, 0, len(records)+1)
	for _, record := range records {
		id := record[cols.Id].String()
		originalSorts[id] = record[cols.Sort].Int()
		ordered = append(ordered, id)
	}

	suffix := randomHex(4)
	temp, err := menusvc.Create(ctx, "", nil, "测试空父ID根菜单"+suffix, "/test-root-empty-"+suffix, nil, true, 1, nil)
	if err != nil {
		t.Fatalf("创建根菜单: %v", err)
	}
	if _, err = dao.SysMenu.Ctx(ctx).Where(cols.Id, temp.Id).Data("parent_id", "").Update(); err != nil {
		t.Fatalf("写入空父 ID: %v", err)
	}
	originalSorts[temp.Id] = temp.Sort
	t.Cleanup(func() {
		_, _ = dao.SysMenu.Ctx(ctx).Where(cols.Id, temp.Id).Unscoped().Delete()
		for id, sort := range originalSorts {
			_, _ = dao.SysMenu.Ctx(ctx).Where(cols.Id, id).Data(cols.Sort, sort).Update()
		}
	})

	// 模拟前端:接口把 NULL 和空串都归一成一级,重排列表里包含全部根菜单。
	moved := append([]string{temp.Id}, ordered...)
	updated, _, err := menusvc.Reorder(ctx, nil, moved)
	if err != nil {
		t.Fatalf("重排根菜单应成功,得到 %v", err)
	}
	if updated != len(moved) {
		t.Fatalf("更新数量应为 %d,得到 %d", len(moved), updated)
	}
	row, err := dao.SysMenu.Ctx(ctx).Where(cols.Id, temp.Id).One()
	if err != nil {
		t.Fatalf("读取菜单: %v", err)
	}
	if row[cols.ParentId].String() != "" || row[cols.Sort].Int() != 0 {
		t.Fatalf("空父 ID 根菜单应排到首位且保持父 ID,得到 parent=%q sort=%d", row[cols.ParentId].String(), row[cols.Sort].Int())
	}
}
