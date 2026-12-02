package user_test

import (
	"os"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/model/do"
)

// 临时冒烟数据:SMOKE_SEED=1 建号,SMOKE_CLEANUP=1 清理。仅供本地联调。
func TestSmokeSeed(t *testing.T) {
	if os.Getenv("SMOKE_SEED") != "1" {
		t.Skip("未开启 SMOKE_SEED")
	}
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Fatalf("数据库未配置: %v", err)
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	email := "smoke-" + randomHex(4) + "@example.com"
	userID := ids.New()
	hash, err := password.Hash("SmokeTest!123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{Id: userID, Name: "冒烟管理员", Email: email}).Insert(); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if _, err = dao.SysAccount.Ctx(ctx).Data(do.SysAccount{
		Id: ids.New(), AccountId: email, ProviderId: "credential", UserId: userID, Password: hash,
	}).Insert(); err != nil {
		t.Fatalf("insert account: %v", err)
	}
	roleCols := dao.SysRole.Columns()
	roleID, err := dao.SysRole.Ctx(ctx).Where(roleCols.Name, "系统管理员").WhereNull(roleCols.DeletedAt).Value(roleCols.Id)
	if err == nil && !roleID.IsNil() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
			Id: ids.New(), Ptype: "g", V0: "user:" + userID, V1: "role:" + roleID.String(), V2: "",
		}).Insert()
	}
	t.Logf("SMOKE_EMAIL=%s SMOKE_USER=%s", email, userID)
}

func TestSmokeCaptchaOff(t *testing.T) {
	if os.Getenv("SMOKE_CAPTCHA_OFF") != "1" {
		t.Skip("未开启 SMOKE_CAPTCHA_OFF")
	}
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Fatalf("数据库未配置: %v", err)
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	cols := dao.SysPara.Columns()
	_, err = dao.SysPara.Ctx(ctx).Where(cols.ParaKey, "login.captcha_enabled").Data(do.SysPara{ParaValue: "false"}).Update()
	if err != nil {
		t.Fatalf("关闭验证码: %v", err)
	}
}

func TestSmokeCleanup(t *testing.T) {
	if os.Getenv("SMOKE_CLEANUP") != "1" {
		t.Skip("未开启 SMOKE_CLEANUP")
	}
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Fatalf("数据库未配置: %v", err)
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userCols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).Unscoped().WhereLike(userCols.Email, "smoke-%@example.com").Fields(userCols.Id).All()
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	for _, record := range records {
		id := record[userCols.Id].String()
		_, _ = dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().UserId, id).Unscoped().Delete()
		_, _ = dao.SysAccount.Ctx(ctx).Where(dao.SysAccount.Columns().UserId, id).Unscoped().Delete()
		_, _ = dao.SysUserDept.Ctx(ctx).Where(dao.SysUserDept.Columns().UserId, id).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V0, "user:"+id).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Unscoped().Where(userCols.Id, id).Unscoped().Delete()
	}
	// 冒烟期间创建的业务行也一并清掉(含软删墓碑)。
	_, _ = dao.SysMenu.Ctx(ctx).Unscoped().WhereLike(dao.SysMenu.Columns().Path, "/smoke-menu-%").Unscoped().Delete()
	_, _ = dao.SysDept.Ctx(ctx).Unscoped().WhereLike(dao.SysDept.Columns().Name, "冒烟部门%").Unscoped().Delete()
	roleCols := dao.SysRole.Columns()
	_, _ = dao.SysRole.Ctx(ctx).Unscoped().WhereLike(roleCols.Name, "冒烟角色%").Unscoped().Delete()
}

var _ = strings.TrimSpace
