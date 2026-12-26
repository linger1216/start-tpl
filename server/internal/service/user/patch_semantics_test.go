package user_test

import (
	"testing"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/do"
	usersvc "stacktpl/server/internal/service/user"
)

// TestUpdateUserPreservesOmittedPatchFields 校验 PATCH 语义：省略的头像/验证状态/角色/部门保持原值
func TestUpdateUserPreservesOmittedPatchFields(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过用户 PATCH 集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(6)
	caller, err := usersvc.Create(ctx, "PATCH调用者", "patch-caller-"+suffix+"@example.com", "Passw0rd!123", "")
	if err != nil {
		t.Fatalf("创建调用者: %v", err)
	}
	target, err := usersvc.Create(ctx, "PATCH目标", "patch-target-"+suffix+"@example.com", "Passw0rd!123", caller.Id)
	if err != nil {
		t.Fatalf("创建目标用户: %v", err)
	}
	roleID, deptID := "patch-role-"+suffix, "patch-dept-"+suffix
	userCols := dao.SysUser.Columns()
	t.Cleanup(func() {
		_, _ = dao.SysUser.Ctx(ctx).WhereIn(userCols.Id, []string{caller.Id, target.Id}).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, roleID).Unscoped().Delete()
		_, _ = dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, deptID).Unscoped().Delete()
	})
	if _, err = dao.SysRole.Ctx(ctx).Data(do.SysRole{Id: roleID, Name: "PATCH角色" + suffix, Status: 1}).Insert(); err != nil {
		t.Fatalf("创建角色: %v", err)
	}
	if _, err = dao.SysDept.Ctx(ctx).Data(do.SysDept{Id: deptID, Name: "PATCH部门" + suffix, Status: 1}).Insert(); err != nil {
		t.Fatalf("创建部门: %v", err)
	}
	image, emailVerified := "https://example.com/avatar.png", true
	if err = usersvc.Update(ctx, target.Id, target.Name, target.Email, nil, &image, nil, &emailVerified, []string{roleID}, []string{deptID}, caller.Id, true); err != nil {
		t.Fatalf("初始化角色部门: %v", err)
	}
	// 省略可选字段：只改姓名。
	if err = usersvc.Update(ctx, target.Id, "只改姓名", target.Email, nil, nil, nil, nil, nil, nil, caller.Id, true); err != nil {
		t.Fatalf("部分更新: %v", err)
	}
	row, err := usersvc.GetByID(ctx, target.Id, true)
	if err != nil {
		t.Fatalf("读取用户: %v", err)
	}
	if row.User.Name != "只改姓名" {
		t.Fatalf("姓名应更新: %+v", row.User.Name)
	}
	if row.User.EmailVerified != 1 {
		t.Fatalf("省略 emailVerified 应保持已验证: %+v", row.User)
	}
	if row.User.Image != image {
		t.Fatalf("省略 image 应保持原值: %+v", row.User.Image)
	}
	if len(row.RoleIDs) != 1 || row.RoleIDs[0] != roleID {
		t.Fatalf("省略 roleIds 应保持角色: %+v", row.RoleIDs)
	}
	if len(row.DepartmentIDs) != 1 || row.DepartmentIDs[0] != deptID {
		t.Fatalf("省略 departmentIds 应保持部门: %+v", row.DepartmentIDs)
	}
	// 显式清空：传非 nil 空切片应清空角色和部门，显式传 false 应取消验证。
	empty := []string{}
	verified := false
	if err = usersvc.Update(ctx, target.Id, target.Name, target.Email, nil, nil, nil, &verified, empty, empty, caller.Id, true); err != nil {
		t.Fatalf("显式清空: %v", err)
	}
	row, err = usersvc.GetByID(ctx, target.Id, true)
	if err != nil {
		t.Fatalf("读取用户: %v", err)
	}
	if row.User.EmailVerified != 0 {
		t.Fatalf("显式 false 应取消邮箱验证: %+v", row.User)
	}
	if len(row.RoleIDs) != 0 || len(row.DepartmentIDs) != 0 {
		t.Fatalf("显式空切片应清空角色部门: %+v %+v", row.RoleIDs, row.DepartmentIDs)
	}
}
