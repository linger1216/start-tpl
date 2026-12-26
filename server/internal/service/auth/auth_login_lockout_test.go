package auth_test

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/library/ratelimit"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/service/auth"
)

// IP 限流窗口已达上限时，登录应先返回 429 且不再查询账号。
func TestLoginEnforcesIPRateLimit(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过登录限流集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	restore := disableCaptcha(t, ctx)
	t.Cleanup(restore)
	ip := "rate-" + randomHex(4)
	key := ratelimit.LoginKey(ip)
	t.Cleanup(func() {
		_, _ = dao.SysRateLimit.Ctx(ctx).Where(dao.SysRateLimit.Columns().Key, key).Delete()
	})
	if _, err = dao.SysRateLimit.Ctx(ctx).Data(do.SysRateLimit{
		Key:       key,
		Count:     ratelimit.LoginLimit,
		ExpiresAt: gtime.New(time.Now().Add(time.Minute)),
	}).Insert(); err != nil {
		t.Fatalf("插入限流窗口: %v", err)
	}
	_, _, _, err = auth.Login(ctx, "nobody@example.com", "Passw0rd!123", "", 0, 0, "", ip, "go-test")
	if gerror.Code(err).Code() != consts.CodeTooManyRequests.Code() || err.Error() != "登录尝试过于频繁,请稍后再试" {
		t.Fatalf("达到 IP 限流应返回 429: %v", err)
	}
}

// 失败登录应记入锁定表，成功登录后应清理该账号的锁定记录。
func TestLoginSuccessResetsLockout(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过登录锁定重置集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	restore := disableCaptcha(t, ctx)
	t.Cleanup(restore)
	email := "lockout-reset-" + randomHex(4) + "@example.com"
	userID := randomHex(16)
	hash, err := password.Hash("Passw0rd!123")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "锁定重置测试", Email: email, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	if _, err = dao.SysAccount.Ctx(ctx).Data(do.SysAccount{
		Id: randomHex(16), Identifier: email, Provider: "credential", UserId: userID, Password: hash,
	}).Insert(); err != nil {
		t.Fatalf("插入账号: %v", err)
	}
	lockCols := dao.SysAccountLockout.Columns()
	t.Cleanup(func() {
		_, _ = dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysAccount.Ctx(ctx).Where(dao.SysAccount.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysAccountLockout.Ctx(ctx).Where(lockCols.Email, email).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})

	if _, _, _, err = auth.Login(ctx, email, "wrong-password", "", 0, 0, "", "", "go-test"); gerror.Code(err).Code() != consts.CodeUnauthorized.Code() {
		t.Fatalf("错误密码应返回 401: %v", err)
	}
	if count, err := dao.SysAccountLockout.Ctx(ctx).Where(lockCols.Email, email).Count(); err != nil || count != 1 {
		t.Fatalf("失败登录应写入一条锁定记录: %d %v", count, err)
	}
	token, _, _, err := auth.Login(ctx, email, "Passw0rd!123", "", 0, 0, "", "", "go-test")
	if err != nil || token == "" {
		t.Fatalf("正确密码登录失败: %q %v", token, err)
	}
	if count, err := dao.SysAccountLockout.Ctx(ctx).Where(lockCols.Email, email).Count(); err != nil || count != 0 {
		t.Fatalf("登录成功应清除锁定记录: %d %v", count, err)
	}
}
