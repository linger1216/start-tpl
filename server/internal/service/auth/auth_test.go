package auth_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/captcha"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/service/auth"
	"stacktpl/server/internal/service/authz"
)

func TestAuthFlow(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过认证集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	restoreCaptcha := disableCaptcha(t, ctx)
	t.Cleanup(restoreCaptcha)

	email := fmt.Sprintf("auth-test-%s@example.com", randomHex(4))
	userID := randomHex(16)
	const (
		oldPassword = "Passw0rd!123"
		newPassword = "NewPassw0rd!456"
	)
	hash, err := password.Hash(oldPassword)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id:    userID,
		Name:  "认证测试",
		Email: email,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	if _, err = dao.SysAccount.Ctx(ctx).Data(do.SysAccount{
		Id:         randomHex(16),
		Identifier: email,
		Provider:   "credential",
		UserId:     userID,
		Password:   hash,
	}).Insert(); err != nil {
		t.Fatalf("插入账号: %v", err)
	}
	restorePara := disableCaptcha(t, ctx)
	t.Cleanup(func() {
		restorePara()
		_, _ = dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysAccount.Ctx(ctx).Where(dao.SysAccount.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysAccountLockout.Ctx(ctx).Where(dao.SysAccountLockout.Columns().Email, email).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})

	// 连续 5 次错误 → 第 6 次返回 429。
	for i := 0; i < 5; i++ {
		_, err = auth.Login(ctx, auth.LoginInput{Email: email, Password: "wrong-password"})
		if gerror.Code(err).Code() != consts.CodeUnauthorized.Code() {
			t.Fatalf("第 %d 次错误密码应返回 401,得到 %v", i+1, err)
		}
	}
	_, err = auth.Login(ctx, auth.LoginInput{Email: email, Password: "wrong-password"})
	if gerror.Code(err).Code() != consts.CodeTooManyRequests.Code() {
		t.Fatalf("第 6 次应被锁定,得到 %v", err)
	}

	// 清掉锁定,用正确密码登录。
	_, _ = dao.SysAccountLockout.Ctx(ctx).Where(dao.SysAccountLockout.Columns().Email, email).Unscoped().Delete()
	out, err := auth.Login(ctx, auth.LoginInput{Email: email, Password: oldPassword})
	if err != nil {
		t.Fatalf("正确密码登录失败: %v", err)
	}
	identity, err := auth.Me(ctx, out.Token)
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if identity.Email != email {
		t.Fatalf("Me 返回邮箱不符: %s", identity.Email)
	}

	// 权限链路:无权用户拿不到菜单;根路径始终可看。
	if _, perms, err := authz.MenusFor(ctx, identity.ID); err != nil {
		t.Fatalf("MenusFor: %v", err)
	} else if perms != nil && len(perms) != 0 {
		t.Fatalf("新用户不应有权限码,得到 %v", perms)
	}
	if allowed, _, err := authz.CanViewPath(ctx, identity.ID, "/"); err != nil || !allowed {
		t.Fatalf("根路径应可访问: allowed=%v err=%v", allowed, err)
	}

	// 改密后旧密码失效、新密码可用。
	if err = auth.ChangePassword(ctx, out.Token, oldPassword, newPassword); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if _, err = auth.Login(ctx, auth.LoginInput{Email: email, Password: oldPassword}); err == nil {
		t.Fatal("旧密码改密后仍可登录")
	}
	if _, err = auth.Login(ctx, auth.LoginInput{Email: email, Password: newPassword}); err != nil {
		t.Fatalf("新密码登录失败: %v", err)
	}

	// 登出后会话失效。
	if err = auth.Logout(ctx, out.Token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err = auth.Me(ctx, out.Token); gerror.Code(err).Code() != consts.CodeUnauthorized.Code() {
		t.Fatalf("登出后应 401,得到 %v", err)
	}
}

// disableCaptcha 临时关闭验证码参数,返回恢复函数。
func disableCaptcha(t *testing.T, ctx context.Context) func() {
	t.Helper()
	cols := dao.SysPara.Columns()
	value, err := dao.SysPara.Ctx(ctx).Where(cols.ParaKey, captcha.ParaKey).Value(cols.ParaValue)
	if err != nil {
		t.Fatalf("读取参数: %v", err)
	}
	had := !value.IsNil()
	old := value.String()
	if had {
		if _, err = dao.SysPara.Ctx(ctx).Where(cols.ParaKey, captcha.ParaKey).Data(do.SysPara{
			ParaValue: "false",
			ParaType:  2,
			Status:    1,
		}).Update(); err != nil {
			t.Fatalf("关闭验证码: %v", err)
		}
	} else if _, err = dao.SysPara.Ctx(ctx).Data(do.SysPara{
		Id:        ids.New(),
		ParaKey:   captcha.ParaKey,
		ParaValue: "false",
		ParaType:  2,
		ParaGroup: "login",
		Status:    1,
		Editable:  1,
		Remark:    "测试临时参数",
	}).Insert(); err != nil {
		t.Fatalf("创建验证码参数: %v", err)
	}
	return func() {
		if had {
			_, _ = dao.SysPara.Ctx(gctx.New()).Where(cols.ParaKey, captcha.ParaKey).Data(do.SysPara{ParaValue: old}).Update()
			return
		}
		_, _ = dao.SysPara.Ctx(gctx.New()).Where(cols.ParaKey, captcha.ParaKey).Unscoped().Delete()
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
