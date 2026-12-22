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
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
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

func TestMenuValidationRules(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过菜单集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	createdIDs := make([]string, 0, 8)
	t.Cleanup(func() {
		cols := dao.SysMenu.Columns()
		for _, id := range createdIDs {
			_, _ = dao.SysMenu.Ctx(ctx).Where(cols.Id, id).Unscoped().Delete()
		}
		// 兜底:测试中途失败时,也按唯一后缀清掉本次可能创建但未 track 到的脏行。
		records, _ := dao.SysMenu.Ctx(ctx).
			Fields(cols.Id).
			Where(cols.Path+" LIKE ? OR "+cols.Name+" LIKE ?", "%"+suffix+"%", "%"+suffix+"%").
			All()
		for _, record := range records {
			id := record[cols.Id].String()
			_, _ = dao.SysMenu.Ctx(ctx).Where(cols.Id, id).Unscoped().Delete()
			_, _ = dao.SysCasbinRule.Ctx(ctx).
				Where(dao.SysCasbinRule.Columns().Ptype, "p").
				Where(dao.SysCasbinRule.Columns().V1, "menu:"+id).
				Unscoped().Delete()
		}
	})
	track := func(row *entity.SysMenu) *entity.SysMenu {
		if row != nil {
			createdIDs = append(createdIDs, row.Id)
		}
		return row
	}

	parent, err := menusvc.Create(ctx, "", nil, "校验父菜单"+suffix, "/validate-parent-"+suffix, nil, true, 1, nil)
	if err != nil {
		t.Fatalf("创建校验父菜单: %v", err)
	}
	track(parent)

	assertBadRequest := func(label string, err error) {
		t.Helper()
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("%s 应 400,得到 %v", label, err)
		}
	}
	assertBadRequestMsg := func(label string, err error, want string) {
		t.Helper()
		assertBadRequest(label, err)
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%s 错误文案应包含 %q,得到 %v", label, want, err)
		}
	}

	// type 服务层校验
	for _, menuType := range []int{0, 4, -1} {
		if _, err = menusvc.Create(ctx, "", nil, "非法类型"+suffix, "/bad-type-"+suffix+"-"+string(rune('a'+menuType+2)), nil, true, menuType, nil); err == nil {
			t.Fatalf("非法类型 %d 应被拒绝", menuType)
		} else {
			assertBadRequest("非法类型创建", err)
		}
	}
	if _, err = menusvc.Update(ctx, "", parent.Id, parent.Name, parent.Path, nil, true, 9, nil); err == nil {
		t.Fatal("非法类型更新应被拒绝")
	} else {
		assertBadRequest("非法类型更新", err)
	}

	// name / path 长度
	longName := strings.Repeat("名", 129)
	assertBadRequest("菜单名超长创建", func() error {
		_, err := menusvc.Create(ctx, "", nil, longName, "/long-name-"+suffix, nil, true, 1, nil)
		return err
	}())
	assertBadRequest("菜单名超长更新", func() error {
		_, err := menusvc.Update(ctx, "", parent.Id, longName, parent.Path, nil, true, 1, nil)
		return err
	}())
	longPath := "/" + strings.Repeat("p", 255)
	assertBadRequest("路径超长创建", func() error {
		_, err := menusvc.Create(ctx, "", nil, "超长路径"+suffix, longPath, nil, true, 1, nil)
		return err
	}())
	assertBadRequest("路径超长更新", func() error {
		_, err := menusvc.Update(ctx, "", parent.Id, parent.Name, longPath, nil, true, 1, nil)
		return err
	}())
	exactName, err := menusvc.Create(ctx, "", nil, strings.Repeat("名", 128), "/exact-name-"+suffix, nil, true, 1, nil)
	if err != nil {
		t.Fatalf("128 字菜单名应允许: %v", err)
	}
	track(exactName)

	// perm 长度与格式
	longPerm := "sys:" + strings.Repeat("a", 61)
	assertBadRequest("权限标识超长", func() error {
		_, err := menusvc.Create(ctx, "", nil, "超长权限"+suffix, "/long-perm-"+suffix, nil, true, 2, ptrMenu(longPerm))
		return err
	}())
	for _, badPerm := range []string{"sys:menu", "Sys:Menu:Add", "sys:menu:add:extra", "sys:menu-add:edit", "sys::add"} {
		value := badPerm
		assertBadRequest("非法权限标识 "+badPerm, func() error {
			_, err := menusvc.Create(ctx, "", nil, "非法权限"+suffix, "/bad-perm-"+suffix+"-"+randomHex(4), nil, true, 2, &value)
			return err
		}())
	}
	validPerm, err := menusvc.Create(ctx, "", &parent.Id, "合法权限"+suffix, "/valid-perm-"+suffix, nil, true, 2, ptrMenu("sys:menu:add"))
	if err != nil || validPerm.Perm != "sys:menu:add" {
		t.Fatalf("合法权限应保存: %+v %v", validPerm, err)
	}
	track(validPerm)
	wildcardPerm, err := menusvc.Create(ctx, "", &parent.Id, "通配权限"+suffix, "/wild-perm-"+suffix, nil, true, 2, ptrMenu("sys:*:*"))
	if err != nil || wildcardPerm.Perm != "sys:*:*" {
		t.Fatalf("通配权限应保存: %+v %v", wildcardPerm, err)
	}
	track(wildcardPerm)
	allWildcard, err := menusvc.Create(ctx, "", nil, "全通配"+suffix, "/all-wild-"+suffix, nil, true, 2, ptrMenu("*:*:*"))
	if err != nil || allWildcard.Perm != "*:*:*" {
		t.Fatalf("全通配权限应保存: %+v %v", allWildcard, err)
	}
	track(allWildcard)
	blankPerm, err := menusvc.Create(ctx, "", nil, "空白权限"+suffix, "/blank-perm-"+suffix, nil, true, 2, ptrMenu("   "))
	if err != nil || blankPerm.Perm != "" {
		t.Fatalf("空白权限应归一为空: %+v %v", blankPerm, err)
	}
	track(blankPerm)

	// 按钮必须填写合法 perm
	assertBadRequestMsg("按钮无权限标识", func() error {
		_, err := menusvc.Create(ctx, "", &parent.Id, "无权限按钮"+suffix, "#perm/missing-"+suffix, nil, true, 3, nil)
		return err
	}(), "按钮必须填写权限标识")
	assertBadRequestMsg("按钮空白权限标识", func() error {
		_, err := menusvc.Create(ctx, "", &parent.Id, "空白权限按钮"+suffix, "#perm/blank-"+suffix, nil, true, 3, ptrMenu(" "))
		return err
	}(), "按钮必须填写权限标识")
	button, err := menusvc.Create(ctx, "", &parent.Id, "合法按钮"+suffix, "#perm/btn-"+suffix, nil, true, 3, ptrMenu("sys:menu:sort"))
	if err != nil || button.Perm != "sys:menu:sort" {
		t.Fatalf("合法按钮应创建: %+v %v", button, err)
	}
	track(button)

	// 按钮下不能新增子菜单
	assertBadRequestMsg("按钮下新增子菜单", func() error {
		_, err := menusvc.Create(ctx, "", &button.Id, "按钮子菜单"+suffix, "/under-button-"+suffix, nil, true, 2, nil)
		return err
	}(), "按钮下不能新增子菜单")

	// 有子菜单的节点不能改成按钮
	pageWithChild, err := menusvc.Create(ctx, "", &parent.Id, "有子节点"+suffix, "/with-child-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建有子节点菜单: %v", err)
	}
	track(pageWithChild)
	childOfPage, err := menusvc.Create(ctx, "", &pageWithChild.Id, "子节点"+suffix, "/with-child-sub-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建子节点: %v", err)
	}
	track(childOfPage)
	assertBadRequestMsg("改按钮带子节点", func() error {
		_, err := menusvc.Update(ctx, "", pageWithChild.Id, pageWithChild.Name, pageWithChild.Path, nil, true, 3, ptrMenu("sys:menu:edit"))
		return err
	}(), "有子菜单的菜单不能改为按钮")

	// 脏数据:按钮节点下已有子节点,继续把该节点保存为按钮也要拒绝
	dirtyChildID := ids.New()
	if _, err = dao.SysMenu.Ctx(ctx).Data(do.SysMenu{
		Id: dirtyChildID, ParentId: button.Id, Name: "脏按钮子节点" + suffix, Path: "/dirty-button-child-" + suffix,
		Sort: 1, Visible: 1, Type: 2, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("写入脏按钮子节点: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Id, dirtyChildID).Unscoped().Delete()
	})
	assertBadRequestMsg("脏按钮带子节点", func() error {
		_, err := menusvc.Update(ctx, "", button.Id, button.Name, button.Path, nil, true, 3, ptrMenu("sys:menu:sort"))
		return err
	}(), "有子菜单的菜单不能改为按钮")

	// 无子节点的菜单可以改为按钮
	convertible, err := menusvc.Create(ctx, "", nil, "可改按钮"+suffix, "/convertible-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建可改按钮菜单: %v", err)
	}
	track(convertible)
	if updated, err := menusvc.Update(ctx, "", convertible.Id, convertible.Name, convertible.Path, nil, true, 3, ptrMenu("sys:menu:remove")); err != nil || updated.Type != 3 || updated.Perm != "sys:menu:remove" {
		t.Fatalf("无子菜单改按钮应成功: %+v %v", updated, err)
	}

	// 删除菜单同时清掉 casbin p 规则,并写墓碑
	ruleID := ids.New()
	removeTarget, err := menusvc.Create(ctx, "", nil, "待删除菜单"+suffix, "/remove-target-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建待删除菜单: %v", err)
	}
	track(removeTarget)
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ruleID, Ptype: "p", V0: "role:test-menu-remove", V1: "menu:" + removeTarget.Id, V2: "access",
	}).Insert(); err != nil {
		t.Fatalf("插入菜单授权: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().Id, ruleID).Unscoped().Delete()
	})
	if err = menusvc.Remove(ctx, removeTarget.Id, ""); err != nil {
		t.Fatalf("删除待删除菜单: %v", err)
	}
	count, err := dao.SysCasbinRule.Ctx(ctx).
		Where(dao.SysCasbinRule.Columns().Ptype, "p").
		Where(dao.SysCasbinRule.Columns().V1, "menu:"+removeTarget.Id).
		Count()
	if err != nil || count != 0 {
		t.Fatalf("删除菜单应清理 p 规则: count=%d err=%v", count, err)
	}

	// 同级重排:父菜单下两个子节点互换顺序
	reorderParent, err := menusvc.Create(ctx, "", nil, "重排父菜单"+suffix, "/reorder-parent-"+suffix, nil, true, 1, nil)
	if err != nil {
		t.Fatalf("创建重排父菜单: %v", err)
	}
	track(reorderParent)
	reorderA, err := menusvc.Create(ctx, "", &reorderParent.Id, "重排A"+suffix, "/reorder-a-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建重排 A: %v", err)
	}
	track(reorderA)
	reorderB, err := menusvc.Create(ctx, "", &reorderParent.Id, "重排B"+suffix, "/reorder-b-"+suffix, nil, true, 2, nil)
	if err != nil {
		t.Fatalf("创建重排 B: %v", err)
	}
	track(reorderB)
	updatedCount, _, err := menusvc.Reorder(ctx, &reorderParent.Id, []string{reorderB.Id, reorderA.Id})
	if err != nil || updatedCount != 2 {
		t.Fatalf("同级重排应成功: %d %v", updatedCount, err)
	}
	first, err := dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Id, reorderB.Id).One()
	if err != nil || first[dao.SysMenu.Columns().Sort].Int() != 0 {
		t.Fatalf("重排后 B 应排第一: %v %v", first, err)
	}
	second, err := dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Id, reorderA.Id).One()
	if err != nil || second[dao.SysMenu.Columns().Sort].Int() != 1 {
		t.Fatalf("重排后 A 应排第二: %v %v", second, err)
	}
}
