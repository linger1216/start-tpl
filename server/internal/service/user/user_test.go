package user_test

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
	deptsvc "stacktpl/server/internal/service/department"
	rolesvc "stacktpl/server/internal/service/role"
	usersvc "stacktpl/server/internal/service/user"
)

func TestUserRoleDepartmentFlow(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过用户集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	email := "user-test-" + suffix + "@example.com"

	caller, err := usersvc.Create(ctx, "测试调用者", "caller-"+suffix+"@example.com", "Passw0rd!123", "")
	if err != nil {
		t.Fatalf("创建调用者: %v", err)
	}
	target, err := usersvc.Create(ctx, "测试用户", email, "Passw0rd!123", "")
	if err != nil {
		t.Fatalf("创建用户: %v", err)
	}
	role, err := rolesvc.Create(ctx, "测试角色"+suffix, nil, nil, "")
	if err != nil {
		t.Fatalf("创建角色: %v", err)
	}
	dept, err := deptsvc.Create(ctx, deptsvc.CreateInput{Name: "测试部门" + suffix})
	if err != nil {
		t.Fatalf("创建部门: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, caller.Id).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, role.Id).Unscoped().Delete()
		_, _ = dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, dept.Id).Unscoped().Delete()
	})

	// 分页搜索
	page, err := usersvc.Page(ctx, usersvc.PageInput{Keyword: email, Page: 1, PageSize: 20, ShowPhone: true})
	if err != nil {
		t.Fatalf("分页: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("搜索应命中 1 条,得到 total=%d items=%d", page.Total, len(page.Items))
	}

	// 分配角色与部门
	if err = usersvc.Update(ctx, usersvc.UpdateInput{
		ID:            target.Id,
		Name:          target.Name,
		Email:         target.Email,
		EmailVerified: true,
		RoleIDs:       []string{role.Id},
		DepartmentIDs: []string{dept.Id},
		CallerID:      caller.Id,
		CallerIsAdmin: true,
	}); err != nil {
		t.Fatalf("更新用户: %v", err)
	}
	roles, err := usersvc.Roles(ctx, target.Id)
	if err != nil || len(roles) != 1 || roles[0].RoleID != role.Id {
		t.Fatalf("角色分配未生效: %v %v", roles, err)
	}
	// 有成员时角色不可删
	if _, err = rolesvc.Remove(ctx, []string{role.Id}, ""); gerror.Code(err).Code() != consts.CodePreconditionFailed.Code() {
		t.Fatalf("有成员角色应 412,得到 %v", err)
	}
	// 部门成员可见
	members, err := deptsvc.Members(ctx, dept.Id)
	if err != nil || len(members) != 1 || members[0].UserID != target.Id {
		t.Fatalf("部门成员不正确: %v %v", members, err)
	}

	// 删除用户,邮箱写墓碑、账号硬删
	if _, err = usersvc.Remove(ctx, []string{target.Id}, caller.Id, true); err != nil {
		t.Fatalf("删除用户: %v", err)
	}
	userCols := dao.SysUser.Columns()
	record, err := dao.SysUser.Ctx(ctx).Unscoped().Where(userCols.Id, target.Id).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("删除行应保留: %v", err)
	}
	if !strings.Contains(record[userCols.Email].String(), "#d#") {
		t.Fatalf("邮箱应写墓碑,得到 %s", record[userCols.Email].String())
	}
	accountCount, err := dao.SysAccount.Ctx(ctx).Where(dao.SysAccount.Columns().UserId, target.Id).Count()
	if err != nil || accountCount != 0 {
		t.Fatalf("账号应硬删,得到 %d %v", accountCount, err)
	}

	// 墓碑让位:同邮箱可重新创建
	if _, err = usersvc.Create(ctx, "重建用户", email, "Passw0rd!123", ""); err != nil {
		t.Fatalf("删除后同邮箱应可重建: %v", err)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
