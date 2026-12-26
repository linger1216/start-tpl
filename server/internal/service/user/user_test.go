package user_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/do"
	deptsvc "stacktpl/server/internal/service/department"
	rolesvc "stacktpl/server/internal/service/role"
	usersvc "stacktpl/server/internal/service/user"
)

// boolRef 返回布尔值的指针，便于构造 PATCH 请求中的可选布尔字段。
func boolRef(value bool) *bool { return &value }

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
	t.Setenv("SMTP_HOST", "")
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
	dept, err := deptsvc.Create(ctx, "", nil, "测试部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建部门: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, caller.Id).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, role.Id).Unscoped().Delete()
		_, _ = dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, dept.Id).Unscoped().Delete()
	})

	// 分页搜索
	page, err := usersvc.Page(ctx, email, 1, 20, nil, true)
	if err != nil {
		t.Fatalf("分页: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("搜索应命中 1 条,得到 total=%d items=%d", page.Total, len(page.Items))
	}

	if err := usersvc.Update(ctx, "missing-"+suffix, "不存在", "missing-"+suffix+"@example.com", nil, nil, nil, boolRef(false), nil, nil, caller.Id, false); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("更新不存在的用户应返回 404: %v", err)
	}
	// 分配角色与部门
	if err = usersvc.Update(
		ctx,
		target.Id, target.Name, target.Email,
		nil, nil,
		nil,
		boolRef(true),
		[]string{role.Id}, []string{dept.Id},
		caller.Id,
		true,
	); err != nil {
		t.Fatalf("更新用户: %v", err)
	}
	roles, err := usersvc.DirectRoles(ctx, target.Id)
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

	// 非管理员不能把管理员角色分配给任何人。
	adminRoleID, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Name, "系统管理员").
		WhereNull(dao.SysRole.Columns().DeletedAt).
		Value(dao.SysRole.Columns().Id)
	if err != nil || adminRoleID.IsNil() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if err := rolesvc.AddUser(ctx, adminRoleID.String(), target.Id, caller.Id); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("普通成员管理者应被拒绝: %v", err)
	}
	if err := rolesvc.RemoveUser(ctx, adminRoleID.String(), target.Id, caller.Id); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("普通成员管理者不得移除管理员成员: %v", err)
	}
	err = usersvc.Update(
		ctx,
		target.Id, target.Name, target.Email,
		nil, nil,
		nil,
		boolRef(false),
		[]string{adminRoleID.String()}, nil,
		caller.Id,
		false,
	)
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非管理员分配管理员角色应 403,得到 %v", err)
	}

	// 单人读取(个人资料复用)
	row, err := usersvc.GetByID(ctx, target.Id, true)
	if err != nil || row.User.Email != target.Email || len(row.RoleIDs) != 1 || len(row.DepartmentIDs) != 1 {
		t.Fatalf("Get 返回不完整: %+v %v", row, err)
	}

	// 状态筛选
	zero, one := 0, 1
	if page, err = usersvc.Page(ctx, email, 1, 20, &one, true); err != nil || page.Total != 1 {
		t.Fatalf("启用状态应命中 1 条: %v %v", page, err)
	}
	if page, err = usersvc.Page(ctx, email, 1, 20, &zero, true); err != nil || page.Total != 0 {
		t.Fatalf("停用状态不应命中: %v %v", page, err)
	}

	// 不能给自己重置密码(应走个人资料改密)。
	if err = usersvc.ResetPassword(ctx, target.Id, "NewPassw0rd!456", target.Id, true); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("自己重置自己应 403,得到 %v", err)
	}

	// 管理员重置密码
	if err = usersvc.ResetPassword(ctx, target.Id, "NewPassw0rd!456", caller.Id, true); err != nil {
		t.Fatalf("重置密码: %v", err)
	}
	account, err := dao.SysAccount.Ctx(ctx).
		Where(dao.SysAccount.Columns().UserId, target.Id).
		Where(dao.SysAccount.Columns().Provider, "credential").One()
	if err != nil || account.IsEmpty() {
		t.Fatalf("读取账号: %v", err)
	}
	if ok, verr := password.Verify(account[dao.SysAccount.Columns().Password].String(), "NewPassw0rd!456"); verr != nil || !ok {
		t.Fatalf("新密码应可校验: %v %v", ok, verr)
	}

	// 重置密码后应解除登录锁定。
	if _, err = dao.SysAccountLockout.Ctx(ctx).Data(do.SysAccountLockout{
		Email:          target.Email,
		FailedAttempts: 5,
		LockedUntil:    gtime.New(gtime.Now().Add(15 * time.Minute)),
	}).Insert(); err != nil {
		t.Fatalf("写入锁定: %v", err)
	}
	token, _, err := session.CreateSession(ctx, target.Id, "", "rollback-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.RevokeSession(ctx, token) })
	rollback := errors.New("回滚重置操作")
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := usersvc.ResetCredentialsTx(ctx, tx, target.Id, target.Email, "discarded", caller.Id); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	stored, err := dao.SysAccount.Ctx(ctx).Where(dao.SysAccount.Columns().UserId, target.Id).Value(dao.SysAccount.Columns().Password)
	if err != nil || stored.String() != account[dao.SysAccount.Columns().Password].String() {
		t.Fatalf("回滚后密码发生变化: %v", err)
	}
	if locked, err := dao.SysAccountLockout.Ctx(ctx).Where(dao.SysAccountLockout.Columns().Email, target.Email).Exist(); err != nil || !locked {
		t.Fatalf("回滚后锁定丢失: %v", err)
	}
	if identity, err := session.ResolveIdentity(ctx, token); err != nil || identity == nil {
		t.Fatalf("回滚后会话丢失: %v", err)
	}
	if err = usersvc.ResetPassword(ctx, target.Id, "LockClear!123", caller.Id, true); err != nil {
		t.Fatalf("重置密码(解锁): %v", err)
	}
	if count, err := dao.SysAccountLockout.Ctx(ctx).
		Where(dao.SysAccountLockout.Columns().Email, target.Email).Count(); err != nil || count != 0 {
		t.Fatalf("重置后锁定应清除,得到 %d %v", count, err)
	}

	if identity, err := session.ResolveIdentity(ctx, token); err != nil || identity != nil {
		t.Fatalf("成功重置后旧会话应失效: %v", err)
	}
	// 停用账号
	if err = usersvc.Update(
		ctx,
		target.Id, target.Name, target.Email,
		nil, nil,
		&zero,
		boolRef(false),
		[]string{role.Id}, []string{dept.Id},
		caller.Id,
		true,
	); err != nil {
		t.Fatalf("停用用户: %v", err)
	}
	if page, err = usersvc.Page(ctx, email, 1, 20, &zero, true); err != nil || page.Total != 1 {
		t.Fatalf("停用状态应命中 1 条: %v %v", page, err)
	}

	// Excel 导入:只建不改,重复/非法行逐条报错。
	importEmail := "import-" + suffix + "@example.com"
	importResult, err := usersvc.Import(ctx, []map[string]string{
		{"name": "导入用户", "email": importEmail, "password": "Passw0rd!123", "roles": role.Name, "departments": dept.Name},
		{"name": "重复邮箱", "email": target.Email, "password": "Passw0rd!123"},
		{"name": "非法邮箱", "email": "bad-email", "password": "Passw0rd!123"},
		{"name": "同批重复", "email": importEmail, "password": "Passw0rd!123"},
		{"name": "重复调用者", "email": caller.Email, "password": "Passw0rd!123"},
		{"name": "坏角色", "email": "import-role-" + suffix + "@example.com", "password": "Passw0rd!123", "roles": "不存在角色"},
		{"name": "坏部门", "email": "import-dept-" + suffix + "@example.com", "password": "Passw0rd!123", "departments": "不存在部门"},
	}, caller.Id)
	if err != nil {
		t.Fatalf("导入用户: %v", err)
	}
	if importResult.Created != 1 || len(importResult.Duplicates) != 2 || len(importResult.Errors) != 4 {
		t.Fatalf("导入结果不符: %+v", importResult)
	}
	imported, err := usersvc.GetByID(ctx, mustUserIDByEmail(t, ctx, importEmail), true)
	if err != nil || len(imported.RoleIDs) != 1 || len(imported.DepartmentIDs) != 1 {
		t.Fatalf("导入用户的角色/部门未落库: %+v %v", imported, err)
	}
	if _, err = usersvc.Remove(ctx, []string{imported.User.Id}, caller.Id, true); err != nil {
		t.Fatalf("删除导入用户: %v", err)
	}

	// 非管理员导入管理员角色应逐行拒绝。
	deniedEmail := "import-admin-" + suffix + "@example.com"
	denied, err := usersvc.Import(ctx, []map[string]string{
		{"name": "越权导入", "email": deniedEmail, "password": "Passw0rd!123", "roles": "系统管理员"},
	}, caller.Id)
	if err != nil {
		t.Fatalf("导入越权测试: %v", err)
	}
	if denied.Created != 0 || len(denied.Errors) != 1 {
		t.Fatalf("管理员角色应被拒绝: %+v", denied)
	}
	if count, err := dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Email, deniedEmail).Count(); err != nil || count != 0 {
		t.Fatalf("越权行不应建号: %d %v", count, err)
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

func mustUserIDByEmail(t *testing.T, ctx context.Context, email string) string {
	t.Helper()
	cols := dao.SysUser.Columns()
	value, err := dao.SysUser.Ctx(ctx).Where(cols.Email, email).WhereNull(cols.DeletedAt).Value(cols.Id)
	if err != nil || value.IsNil() {
		t.Fatalf("按邮箱找用户失败: %v %v", email, err)
	}
	return value.String()
}
