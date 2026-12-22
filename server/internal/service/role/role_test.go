package role_test

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	rolesvc "stacktpl/server/internal/service/role"
)

func TestRoleCRUDAndGrants(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过角色集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)

	userID := ids.New()
	secondUserID := ids.New()
	deptID := ids.New()
	parentMenuID := ids.New()
	childMenuID := ids.New()
	wildcardMenuID := ids.New()
	otherMenuID := ids.New()
	now := suffix

	userCols := dao.SysUser.Columns()
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "角色测试" + suffix, Email: "role-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: secondUserID, Name: "角色测试二" + suffix, Email: "role2-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入第二用户: %v", err)
	}
	if _, err = dao.SysDept.Ctx(ctx).Data(do.SysDept{
		Id: deptID, Name: "角色部门" + suffix, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入部门: %v", err)
	}
	if _, err = dao.SysUserDept.Ctx(ctx).Data(do.SysUserDept{
		Id: ids.New(), DepartmentId: deptID, UserId: userID,
	}).Insert(); err != nil {
		t.Fatalf("插入部门成员: %v", err)
	}
	menuRows := []do.SysMenu{
		{Id: parentMenuID, Name: "角色父菜单" + suffix, Path: "/role-parent-" + suffix, Sort: 1, Visible: 1, Type: 1, Status: 1},
		{Id: childMenuID, ParentId: parentMenuID, Name: "角色子菜单" + suffix, Path: "/role-child-" + suffix, Sort: 1, Visible: 1, Type: 2, Perm: "test:role:" + suffix, Status: 1},
		{Id: wildcardMenuID, Name: "通配菜单" + suffix, Path: "/role-wild-" + suffix, Sort: 2, Visible: 1, Type: 2, Perm: "test:*", Status: 1},
		{Id: otherMenuID, Name: "其它菜单" + suffix, Path: "/role-other-" + suffix, Sort: 3, Visible: 1, Type: 2, Perm: "test:other:" + suffix, Status: 1},
	}
	for _, row := range menuRows {
		if _, err = dao.SysMenu.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("插入菜单: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).WhereLike(dao.SysCasbinRule.Columns().V0, "user:"+userID).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).WhereLike(dao.SysCasbinRule.Columns().V1, "user:"+userID).Unscoped().Delete()
		_, _ = dao.SysUserDept.Ctx(ctx).Where(dao.SysUserDept.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).WhereIn(userCols.Id, []string{userID, secondUserID}).Unscoped().Delete()
		_, _ = dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, deptID).Unscoped().Delete()
		for _, id := range []string{parentMenuID, childMenuID, wildcardMenuID, otherMenuID} {
			_, _ = dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Id, id).Unscoped().Delete()
		}
	})

	roleName := "测试角色" + now
	sortValue := 7
	remark := "角色备注"
	role, err := rolesvc.Create(ctx, roleName, &sortValue, &remark, "")
	if err != nil {
		t.Fatalf("创建角色: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V0, "role:"+role.Id).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V1, "role:"+role.Id).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, role.Id).Unscoped().Delete()
	})
	if role.Sort != 7 || role.Remark != "角色备注" {
		t.Fatalf("创建参数未落库: %+v", role)
	}
	if _, err = rolesvc.Create(ctx, roleName, nil, nil, ""); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("重名应 409,得到 %v", err)
	}
	if _, err = rolesvc.Create(ctx, "", nil, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空角色名应 400,得到 %v", err)
	}
	if _, err = rolesvc.Update(ctx, role.Id, "", nil, true, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("更新空名应 400,得到 %v", err)
	}
	if _, err = rolesvc.Update(ctx, "missing", "x", nil, true, nil, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("更新不存在应 404,得到 %v", err)
	}
	if _, err = rolesvc.Users(ctx, "missing"); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("成员列表不存在应 404,得到 %v", err)
	}
	if _, err = rolesvc.MenuIDs(ctx, "missing"); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("菜单读取不存在应 404,得到 %v", err)
	}

	second, err := rolesvc.Create(ctx, "第二角色"+now, nil, nil, "")
	if err != nil {
		t.Fatalf("创建第二角色: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V0, "role:"+second.Id).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V1, "role:"+second.Id).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, second.Id).Unscoped().Delete()
	})
	if _, err = rolesvc.Update(ctx, second.Id, roleName, nil, true, nil, ""); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("改名撞名应 409,得到 %v", err)
	}
	newSort := 9
	updated, err := rolesvc.Update(ctx, role.Id, roleName+"改", &newSort, false, nil, "")
	if err != nil || updated.Name != roleName+"改" || updated.Status != 0 || updated.Sort != 9 {
		t.Fatalf("更新角色: %+v %v", updated, err)
	}
	if updated, err = rolesvc.Update(ctx, role.Id, updated.Name, nil, true, nil, ""); err != nil || updated.Status != 1 {
		t.Fatalf("恢复启用: %+v %v", updated, err)
	}

	// 成员关系
	if err = rolesvc.AddUser(ctx, role.Id, userID, ""); err != nil {
		t.Fatalf("加入角色: %v", err)
	}
	if err = rolesvc.AddUser(ctx, role.Id, userID, ""); err != nil {
		t.Fatalf("重复加入应幂等: %v", err)
	}
	if err = rolesvc.AddUser(ctx, role.Id, "missing", ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("不存在用户应 404,得到 %v", err)
	}
	rows, err := rolesvc.Users(ctx, role.Id)
	if err != nil || len(rows) != 1 || rows[0].UserID != userID || len(rows[0].DepartmentNames) != 1 {
		t.Fatalf("角色成员不正确: %+v %v", rows, err)
	}
	list, err := rolesvc.List(ctx)
	if err != nil {
		t.Fatalf("角色列表: %v", err)
	}
	found := false
	for _, item := range list {
		if item.Role.Id == role.Id && item.MemberCount == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("列表应包含成员数 1: %+v", list)
	}
	if err = rolesvc.AddUser(ctx, role.Id, secondUserID, ""); err != nil {
		t.Fatalf("加入第二成员: %v", err)
	}
	if rows, err = rolesvc.Users(ctx, role.Id); err != nil || len(rows) != 2 {
		t.Fatalf("应有两个成员: %+v %v", rows, err)
	} else {
		emptyDept := false
		for _, row := range rows {
			if row.UserID == secondUserID && len(row.DepartmentNames) == 0 {
				emptyDept = true
			}
		}
		if !emptyDept {
			t.Fatalf("无部门成员应返回空部门: %+v", rows)
		}
	}
	if err = rolesvc.RemoveUser(ctx, role.Id, secondUserID, ""); err != nil {
		t.Fatalf("移出第二成员: %v", err)
	}

	// 菜单授权:子菜单应自动带上父菜单
	if _, err = rolesvc.SetMenus(ctx, role.Id, []string{childMenuID}, ""); err != nil {
		t.Fatalf("授权菜单: %v", err)
	}
	menuIDs, err := rolesvc.MenuIDs(ctx, role.Id)
	if err != nil || !contains(menuIDs, childMenuID) || !contains(menuIDs, parentMenuID) {
		t.Fatalf("授权应包含父子菜单: %v %v", menuIDs, err)
	}
	// 通配菜单在二次授权时保留
	if _, err = rolesvc.SetMenus(ctx, role.Id, []string{wildcardMenuID, wildcardMenuID, ""}, ""); err != nil {
		t.Fatalf("授权通配菜单(含重复/空项): %v", err)
	}
	if _, err = rolesvc.SetMenus(ctx, role.Id, []string{otherMenuID}, ""); err != nil {
		t.Fatalf("再次授权: %v", err)
	}
	menuIDs, err = rolesvc.MenuIDs(ctx, role.Id)
	if err != nil || !contains(menuIDs, wildcardMenuID) || contains(menuIDs, childMenuID) || !contains(menuIDs, otherMenuID) {
		t.Fatalf("通配菜单应保留、旧普通菜单应移除: %v %v", menuIDs, err)
	}
	if count, err := rolesvc.SetMenus(ctx, role.Id, nil, ""); err != nil || count != 0 {
		t.Fatalf("清空授权: %d %v", count, err)
	}
	menuIDs, err = rolesvc.MenuIDs(ctx, role.Id)
	if err != nil || contains(menuIDs, otherMenuID) || !contains(menuIDs, wildcardMenuID) {
		t.Fatalf("清空后仅保留通配菜单: %v %v", menuIDs, err)
	}

	// 有成员时拒绝删除;移出后可删,名称写墓碑
	if _, err = rolesvc.Remove(ctx, []string{role.Id}, ""); gerror.Code(err).Code() != consts.CodePreconditionFailed.Code() {
		t.Fatalf("有成员应 412,得到 %v", err)
	}
	if err = rolesvc.RemoveUser(ctx, role.Id, userID, ""); err != nil {
		t.Fatalf("移出成员: %v", err)
	}
	if rows, err = rolesvc.Users(ctx, role.Id); err != nil || len(rows) != 0 {
		t.Fatalf("移出后成员应为空: %+v %v", rows, err)
	}
	// 移出后重新加入(关联行硬删,不能撞唯一键)
	if err = rolesvc.AddUser(ctx, role.Id, userID, ""); err != nil {
		t.Fatalf("重新加入角色: %v", err)
	}
	if err = rolesvc.RemoveUser(ctx, role.Id, userID, ""); err != nil {
		t.Fatalf("再次移出角色: %v", err)
	}
	if _, err = rolesvc.Remove(ctx, []string{role.Id}, ""); err != nil {
		t.Fatalf("删除角色: %v", err)
	}
	record, err := dao.SysRole.Ctx(ctx).Unscoped().Where(dao.SysRole.Columns().Id, role.Id).One()
	if err != nil || record.IsEmpty() || !strings.Contains(record[dao.SysRole.Columns().Name].String(), "#d#") {
		t.Fatalf("删除应保留墓碑: %v %v", record, err)
	}
	if err = rolesvc.RemoveUser(ctx, "missing", userID, ""); err != nil {
		t.Fatalf("不存在角色移出成员应静默成功: %v", err)
	}
	if _, err = rolesvc.Remove(ctx, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空列表应 400,得到 %v", err)
	}
	tooMany := make([]string, 101)
	for i := range tooMany {
		tooMany[i] = "id"
	}
	if _, err = rolesvc.Remove(ctx, tooMany, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超过 100 个应 400,得到 %v", err)
	}
	if _, err = rolesvc.Remove(ctx, []string{"missing"}, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("删除不存在应 404,得到 %v", err)
	}
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func TestRoleSetMenusValidationAndAdminGuards(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过角色集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)

	parentMenuID := ids.New()
	childMenuID := ids.New()
	deletedMenuID := ids.New()
	cycleMenuA := ids.New()
	cycleMenuB := ids.New()
	roleID := ids.New()
	roleName := "授权校验角色" + suffix

	menuRows := []do.SysMenu{
		{Id: parentMenuID, Name: "授权校验父菜单" + suffix, Path: "/role-check-parent-" + suffix, Sort: 1, Visible: 1, Type: 1, Status: 1},
		{Id: childMenuID, ParentId: parentMenuID, Name: "授权校验子菜单" + suffix, Path: "/role-check-child-" + suffix, Sort: 1, Visible: 1, Type: 2, Status: 1},
		{Id: deletedMenuID, Name: "已删菜单" + suffix, Path: "/role-check-deleted-" + suffix, Sort: 2, Visible: 1, Type: 2, Status: 1, DeletedAt: gtime.Now()},
		// 异常环:自动补全祖先不能死循环
		{Id: cycleMenuA, ParentId: cycleMenuB, Name: "环节点A" + suffix, Path: "/role-cycle-a-" + suffix, Sort: 3, Visible: 1, Type: 2, Status: 1},
		{Id: cycleMenuB, ParentId: cycleMenuA, Name: "环节点B" + suffix, Path: "/role-cycle-b-" + suffix, Sort: 4, Visible: 1, Type: 2, Status: 1},
	}
	for _, row := range menuRows {
		if _, err = dao.SysMenu.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("插入菜单: %v", err)
		}
	}
	if _, err = dao.SysRole.Ctx(ctx).Data(do.SysRole{
		Id: roleID, Name: roleName, Sort: 90, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入角色: %v", err)
	}
	t.Cleanup(func() {
		ruleCols := dao.SysCasbinRule.Columns()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(ruleCols.V0, "role:"+roleID).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, roleID).Unscoped().Delete()
		_, _ = dao.SysMenu.Ctx(ctx).WhereIn(dao.SysMenu.Columns().Id, []string{parentMenuID, childMenuID, deletedMenuID, cycleMenuA, cycleMenuB}).Unscoped().Delete()
	})

	// 不存在的菜单 id 拒绝
	if _, err = rolesvc.SetMenus(ctx, roleID, []string{ids.New()}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "菜单不存在") {
		t.Fatalf("未知菜单应 400 菜单不存在,得到 %v", err)
	}
	// 已软删菜单 id 拒绝
	if _, err = rolesvc.SetMenus(ctx, roleID, []string{deletedMenuID}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "菜单不存在") {
		t.Fatalf("已删菜单应 400 菜单不存在,得到 %v", err)
	}
	// 合法子菜单自动补全父菜单
	count, err := rolesvc.SetMenus(ctx, roleID, []string{childMenuID}, "")
	if err != nil || count != 2 {
		t.Fatalf("授权子菜单应补全父菜单: count=%d err=%v", count, err)
	}
	granted, err := rolesvc.MenuIDs(ctx, roleID)
	if err != nil || !contains(granted, childMenuID) || !contains(granted, parentMenuID) {
		t.Fatalf("授权应含父子菜单: %v %v", granted, err)
	}
	// 环状父链不崩溃
	if _, err = rolesvc.SetMenus(ctx, roleID, []string{cycleMenuA}, ""); err != nil {
		t.Fatalf("环状父链授权不应失败: %v", err)
	}
	granted, err = rolesvc.MenuIDs(ctx, roleID)
	if err != nil || !contains(granted, cycleMenuA) || !contains(granted, cycleMenuB) {
		t.Fatalf("环状父链应被记录且不重复: %v %v", granted, err)
	}

	// 系统管理员角色保护:改名/停用/删除/改菜单授权都拒绝
	adminCols := dao.SysRole.Columns()
	record, err := dao.SysRole.Ctx(ctx).Where(adminCols.Name, "系统管理员").WhereNull(adminCols.DeletedAt).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	var adminRole entity.SysRole
	if err = record.Struct(&adminRole); err != nil {
		t.Fatalf("解析管理员角色: %v", err)
	}
	originalSort := adminRole.Sort
	originalRemark := adminRole.Remark
	originalStatus := adminRole.Status
	t.Cleanup(func() {
		_, _ = dao.SysRole.Ctx(ctx).Where(adminCols.Id, adminRole.Id).Data(do.SysRole{
			Sort: originalSort, Remark: originalRemark, Status: originalStatus,
		}).Update()
	})

	if _, err = rolesvc.Update(ctx, adminRole.Id, "改名管理员"+suffix, nil, true, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("管理员角色改名应 400,得到 %v", err)
	}
	if _, err = rolesvc.Update(ctx, adminRole.Id, adminRole.Name, nil, false, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("管理员角色停用应 400,得到 %v", err)
	}
	if _, err = rolesvc.Update(ctx, adminRole.Id, adminRole.Name, nil, true, nil, ""); err != nil {
		// 角色本身已启用时保持启用不应报错
		t.Fatalf("管理员角色保持启用不应失败: %v", err)
	}
	newSort := originalSort + 7
	remark := "管理员排序备注" + suffix
	updatedAdmin, err := rolesvc.Update(ctx, adminRole.Id, adminRole.Name, &newSort, true, &remark, "")
	if err != nil || updatedAdmin.Sort != newSort || updatedAdmin.Remark != remark {
		t.Fatalf("管理员角色允许改排序/备注: %+v %v", updatedAdmin, err)
	}
	if _, err = rolesvc.Remove(ctx, []string{adminRole.Id}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("删除管理员角色应 400,得到 %v", err)
	}
	if _, err = rolesvc.SetMenus(ctx, adminRole.Id, []string{childMenuID}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("编辑管理员角色菜单授权应 400,得到 %v", err)
	}
	// 管理员的菜单授权未被改动
	adminMenus, err := rolesvc.MenuIDs(ctx, adminRole.Id)
	if err != nil || contains(adminMenus, childMenuID) {
		t.Fatalf("管理员角色授权不应被写入: %v %v", adminMenus, err)
	}

	// 清理 g/p 临时环境同时验证事务回滚后角色仍存活
	exists, err := g.DB().GetValue(ctx, "SELECT COUNT(*) FROM sys_role WHERE id = ? AND deleted_at IS NULL", roleID)
	if err != nil || exists.Int() != 1 {
		t.Fatalf("临时角色应仍存活: %v %v", exists, err)
	}
}
