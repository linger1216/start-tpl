package permission_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/perm"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
)

func TestPermissionChecks(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过权限集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	userID := ids.New()
	roleID := ids.New()
	menuA := ids.New()
	menuB := ids.New()
	codeA := "test:permission:" + suffix
	pathA := "/perm-a-" + suffix
	pathB := "/perm-b-" + suffix

	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "权限测试" + suffix, Email: "perm-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	if _, err = dao.SysRole.Ctx(ctx).Data(do.SysRole{
		Id: roleID, Name: "权限角色" + suffix, Sort: 99, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入角色: %v", err)
	}
	menus := []do.SysMenu{
		{Id: menuA, Name: "权限菜单A" + suffix, Path: pathA, Sort: 1, Visible: 1, Type: 2, Perm: codeA, Status: 1},
		{Id: menuB, Name: "权限菜单B" + suffix, Path: pathB, Sort: 2, Visible: 1, Type: 2, Perm: "test:other:" + suffix, Status: 1},
	}
	for _, row := range menus {
		if _, err = dao.SysMenu.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("插入菜单: %v", err)
		}
	}
	t.Cleanup(func() {
		ruleCols := dao.SysCasbinRule.Columns()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(ruleCols.V0, "user:"+userID).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(ruleCols.V0, "role:"+roleID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, roleID).Unscoped().Delete()
		_, _ = dao.SysMenu.Ctx(ctx).WhereIn(dao.SysMenu.Columns().Id, []string{menuA, menuB}).Unscoped().Delete()
		permission.InvalidateCache()
	})

	// 用户 → 角色 → 菜单
	for _, row := range []do.SysCasbinRule{
		{Id: ids.New(), Ptype: "g", V0: "user:" + userID, V1: "role:" + roleID, V2: ""},
		{Id: ids.New(), Ptype: "p", V0: "role:" + roleID, V1: "menu:" + menuA, V2: "access"},
	} {
		if _, err = dao.SysCasbinRule.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("插入策略: %v", err)
		}
	}
	permission.InvalidateCache()

	if allowed, err := permission.HasAnyPermission(ctx, userID, codeA); err != nil || !allowed {
		t.Fatalf("应命中菜单权限码: %v %v", allowed, err)
	}
	if allowed, err := permission.HasAnyPermission(ctx, userID, "test:none"); err != nil || allowed {
		t.Fatalf("不应命中未授权码: %v %v", allowed, err)
	}
	objs, err := permission.PermissionObjectsOf(ctx, userID)
	if err != nil || !contains(objs, "menu:"+menuA) || !contains(objs, codeA) {
		t.Fatalf("权限对象不完整: %v %v", objs, err)
	}
	rows, perms, err := permission.VisibleMenusAndPermissions(ctx, userID)
	if err != nil {
		t.Fatalf("可见菜单: %v", err)
	}
	if !hasMenu(rows, menuA) || hasMenu(rows, menuB) || !contains(perms, perm.PagePermission(pathA)) {
		t.Fatalf("可见菜单/权限码不正确: %v %v", rows, perms)
	}
	if allowed, _, err := permission.CanViewPath(ctx, userID, pathA); err != nil || !allowed {
		t.Fatalf("有权限页面应可访问: %v %v", allowed, err)
	}
	if allowed, _, err := permission.CanViewPath(ctx, userID, pathB); err != nil || allowed {
		t.Fatalf("无权限页面应拒绝: %v %v", allowed, err)
	}
	if admin, err := permission.IsAdmin(ctx, userID); err != nil || admin {
		t.Fatalf("普通用户不应是管理员: %v %v", admin, err)
	}
	if allowed, _, err := permission.CanViewPath(ctx, userID, "/not-a-page-"+suffix); err != nil || !allowed {
		t.Fatalf("未知页面应放行: %v %v", allowed, err)
	}
	if allowed, err := permission.HasAnyPermission(ctx, "", codeA); err != nil || allowed {
		t.Fatalf("空用户不应有权限: %v %v", allowed, err)
	}
	if _, err := permission.PermissionObjectsOf(ctx, ""); err != nil {
		t.Fatalf("空用户权限对象: %v", err)
	}

	// 管理员:通配策略生效
	adminRoleID, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Name, "系统管理员").
		WhereNull(dao.SysRole.Columns().DeletedAt).
		Value(dao.SysRole.Columns().Id)
	if err != nil || adminRoleID.IsNil() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ids.New(), Ptype: "g", V0: "user:" + userID, V1: "role:" + adminRoleID.String(), V2: "",
	}).Insert(); err != nil {
		t.Fatalf("授予管理员角色: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).
			Where(dao.SysCasbinRule.Columns().V0, "user:"+userID).
			Where(dao.SysCasbinRule.Columns().V1, "role:"+adminRoleID.String()).
			Unscoped().Delete()
		permission.InvalidateCache()
	})
	permission.InvalidateCache()
	if admin, err := permission.IsAdmin(ctx, userID); err != nil || !admin {
		t.Fatalf("应识别为管理员: %v %v", admin, err)
	}
	if admin, err := permission.IsAdminRole(ctx, adminRoleID.String()); err != nil || !admin {
		t.Fatalf("应识别管理员角色: %v %v", admin, err)
	}
	if allowed, err := permission.HasAnyPermission(ctx, userID, "any:permission"); err != nil || !allowed {
		t.Fatalf("管理员应命中通配权限: %v %v", allowed, err)
	}
	if _, perms, err := permission.VisibleMenusAndPermissions(ctx, userID); err != nil || len(perms) == 0 {
		t.Fatalf("管理员应看到全部权限码: %d %v", len(perms), err)
	}

	// 空用户 / 有角色但无菜单授权
	if rows, perms, err := permission.VisibleMenusAndPermissions(ctx, ""); err != nil || len(rows) != 0 || len(perms) != 0 {
		t.Fatalf("空用户不应有菜单: %v %v %v", rows, perms, err)
	}
	user2 := ids.New()
	role2 := ids.New()
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: user2, Name: "权限空用户" + suffix, Email: "perm2-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入空用户: %v", err)
	}
	if _, err = dao.SysRole.Ctx(ctx).Data(do.SysRole{
		Id: role2, Name: "权限空角色" + suffix, Sort: 98, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入空角色: %v", err)
	}
	for _, row := range []do.SysCasbinRule{
		{Id: ids.New(), Ptype: "g", V0: "user:" + user2, V1: "role:" + role2, V2: ""},
	} {
		if _, err = dao.SysCasbinRule.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("插入空角色关系: %v", err)
		}
	}
	t.Cleanup(func() {
		ruleCols := dao.SysCasbinRule.Columns()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(ruleCols.V0, "user:"+user2).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(ruleCols.V0, "role:"+role2).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, user2).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, role2).Unscoped().Delete()
		permission.InvalidateCache()
	})
	permission.InvalidateCache()
	if rows, perms, err := permission.VisibleMenusAndPermissions(ctx, user2); err != nil || len(rows) != 0 || len(perms) != 0 {
		t.Fatalf("无授权角色不应有菜单: %v %v %v", rows, perms, err)
	}
	// 角色继承 + 非 menu 前缀的 p 行忽略
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ids.New(), Ptype: "g", V0: "role:" + role2, V1: "role:" + roleID, V2: "",
	}).Insert(); err != nil {
		t.Fatalf("插入角色继承: %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ids.New(), Ptype: "p", V0: "role:" + role2, V1: "other:" + suffix, V2: "access",
	}).Insert(); err != nil {
		t.Fatalf("插入非菜单策略: %v", err)
	}
	permission.InvalidateCache()
	if allowed, err := permission.HasAnyPermission(ctx, user2, codeA); err != nil || !allowed {
		t.Fatalf("角色继承应生效: %v %v", allowed, err)
	}
	// 空 act 的 p 行按 access 处理
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ids.New(), Ptype: "p", V0: "role:" + role2, V1: "menu:" + menuB, V2: "",
	}).Insert(); err != nil {
		t.Fatalf("插入空 act 策略: %v", err)
	}
	permission.InvalidateCache()
	if allowed, err := permission.HasAnyPermission(ctx, user2, "test:other:"+suffix); err != nil || !allowed {
		t.Fatalf("空 act 策略应生效: %v %v", allowed, err)
	}
	if rows, _, err := permission.VisibleMenusAndPermissions(ctx, user2); err != nil || !hasMenu(rows, menuB) {
		t.Fatalf("空 act 策略应可见菜单: %v %v", rows, err)
	}
	if _, err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, role2).Data(do.SysRole{Status: 0}).Update(); err != nil {
		t.Fatal(err)
	}
	permission.InvalidateCache()
	for _, code := range []string{codeA, "test:other:" + suffix} {
		if ok, err := permission.HasAnyPermission(ctx, user2, code); err != nil || ok {
			t.Fatalf("停用角色后仍有权限 %s: %v %v", code, ok, err)
		}
	}

}

func hasMenu(rows []entity.SysMenu, menuID string) bool {
	for _, row := range rows {
		if row.Id == menuID {
			return true
		}
	}
	return false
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
