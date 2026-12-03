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
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/auth"
	"stacktpl/server/internal/service/permission"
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
	// 测试不发真实邮件,走 console 驱动。
	t.Setenv("SMTP_HOST", "")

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
		_, _ = dao.SysVerification.Ctx(ctx).Where(dao.SysVerification.Columns().UserId, userID).Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V0, "user:"+userID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})

	// 连续 5 次错误 → 第 6 次返回 429。
	for i := 0; i < 5; i++ {
		_, _, _, err = auth.Login(ctx, email, "wrong-password", "", 0, 0, "", "", "")
		if gerror.Code(err).Code() != consts.CodeUnauthorized.Code() {
			t.Fatalf("第 %d 次错误密码应返回 401,得到 %v", i+1, err)
		}
	}
	_, _, _, err = auth.Login(ctx, email, "wrong-password", "", 0, 0, "", "", "")
	if gerror.Code(err).Code() != consts.CodeTooManyRequests.Code() {
		t.Fatalf("第 6 次应被锁定,得到 %v", err)
	}

	// 清掉锁定,用正确密码登录。
	_, _ = dao.SysAccountLockout.Ctx(ctx).Where(dao.SysAccountLockout.Columns().Email, email).Unscoped().Delete()
	token, _, _, err := auth.Login(ctx, email, oldPassword, "", 0, 0, "", "", "")
	if err != nil {
		t.Fatalf("正确密码登录失败: %v", err)
	}
	identity, err := auth.CurrentIdentity(ctx, token)
	if err != nil {
		t.Fatalf("CurrentIdentity: %v", err)
	}
	if identity.Email != email {
		t.Fatalf("CurrentIdentity 返回邮箱不符: %s", identity.Email)
	}

	// 登录设备:能列出当前会话并吊销另一台。
	otherToken, _, err := session.CreateSession(ctx, identity.ID, "10.0.0.2", "device-test")
	if err != nil {
		t.Fatalf("Issue 第二会话: %v", err)
	}
	devices, err := session.ListDevices(ctx, identity.ID, token)
	if err != nil || len(devices) != 2 {
		t.Fatalf("会话列表应有 2 条: %+v %v", devices, err)
	}
	var otherID string
	for _, device := range devices {
		if !device.Current {
			otherID = device.ID
		}
	}
	if otherID == "" {
		t.Fatal("未找到另一台设备")
	}
	if current, err := session.RevokeDevice(ctx, identity.ID, otherID, token); err != nil || current {
		t.Fatalf("吊销其它设备应非当前: %v %v", current, err)
	}
	if devices, err = session.ListDevices(ctx, identity.ID, token); err != nil || len(devices) != 1 {
		t.Fatalf("吊销后应剩 1 条: %+v %v", devices, err)
	}
	if _, err = session.ResolveIdentity(ctx, otherToken); err != nil {
		t.Fatalf("Resolve 已吊销会话: %v", err)
	}

	// 个人资料:只能改自己的显示名,空名拒绝。
	if err = auth.UpdateProfile(ctx, token, "  新名字  "); err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if identity, err = auth.CurrentIdentity(ctx, token); err != nil || identity.Name != "新名字" {
		t.Fatalf("改名未生效: %v %v", identity, err)
	}
	if err = auth.UpdateProfile(ctx, token, "   "); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空姓名应 400,得到 %v", err)
	}

	// 权限链路:无权用户拿不到菜单;根路径始终可看。
	if _, perms, err := permission.VisibleMenusAndPermissions(ctx, identity.ID); err != nil {
		t.Fatalf("MenusFor: %v", err)
	} else if perms != nil && len(perms) != 0 {
		t.Fatalf("新用户不应有权限码,得到 %v", perms)
	}
	if allowed, _, err := permission.CanViewPath(ctx, identity.ID, "/"); err != nil || !allowed {
		t.Fatalf("根路径应可访问: allowed=%v err=%v", allowed, err)
	}
	if allowed, err := permission.HasAnyPermission(ctx, identity.ID, "sys:user:edit"); err != nil || allowed {
		t.Fatalf("普通用户不应有权限码: allowed=%v err=%v", allowed, err)
	}

	// 管理员姓名不可自行修改。
	adminRoleID, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Name, "系统管理员").
		WhereNull(dao.SysRole.Columns().DeletedAt).
		Value(dao.SysRole.Columns().Id)
	if err != nil || adminRoleID.IsNil() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: randomHex(16), Ptype: "g", V0: "user:" + userID, V1: "role:" + adminRoleID.String(), V2: "",
	}).Insert(); err != nil {
		t.Fatalf("授予管理员角色: %v", err)
	}
	permission.InvalidateCache()
	if err = auth.UpdateProfile(ctx, token, "管理员改名"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("管理员改名应 403,得到 %v", err)
	}
	// 管理员权限通过 Casbin 通配策略生效。
	if allowed, err := permission.HasAnyPermission(ctx, identity.ID, "sys:user:edit"); err != nil || !allowed {
		t.Fatalf("管理员应命中通配权限: allowed=%v err=%v", allowed, err)
	}
	if _, perms, err := permission.VisibleMenusAndPermissions(ctx, identity.ID); err != nil || len(perms) == 0 {
		t.Fatalf("管理员应看到全部权限码: %d %v", len(perms), err)
	}
	permission.InvalidateCache()

	// 改密后旧密码失效、新密码可用。
	if err = auth.ChangePassword(ctx, token, oldPassword, newPassword); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if _, _, _, err = auth.Login(ctx, email, oldPassword, "", 0, 0, "", "", ""); err == nil {
		t.Fatal("旧密码改密后仍可登录")
	}
	if _, _, _, err = auth.Login(ctx, email, newPassword, "", 0, 0, "", "", ""); err != nil {
		t.Fatalf("新密码登录失败: %v", err)
	}

	// 邮箱验证:令牌一次性。
	verifyToken, err := auth.SendEmailVerification(ctx, token)
	if err != nil {
		t.Fatalf("发送验证邮件: %v", err)
	}
	_, confirmed, err := auth.VerifyEmail(ctx, verifyToken)
	if err != nil || confirmed != email {
		t.Fatalf("邮箱验证失败: %q %v", confirmed, err)
	}
	if _, _, err = auth.VerifyEmail(ctx, verifyToken); err == nil {
		t.Fatal("验证令牌应只能消费一次")
	}
	var verifiedUser entity.SysUser
	if err = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Scan(&verifiedUser); err != nil || verifiedUser.EmailVerified != 1 {
		t.Fatalf("邮箱验证状态未落库: %+v %v", verifiedUser, err)
	}

	// 换邮箱:确认后登录标识同步。
	newEmail := fmt.Sprintf("auth-test-new-%s@example.com", randomHex(4))
	if _, err = auth.RequestEmailChange(ctx, token, newEmail, "wrong-password"); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("换绑未校验当前密码,得到 %v", err)
	}
	changeToken, err := auth.RequestEmailChange(ctx, token, newEmail, newPassword)
	if err != nil {
		t.Fatalf("申请换邮箱: %v", err)
	}
	if _, confirmed, err = auth.VerifyEmail(ctx, changeToken); err != nil || confirmed != newEmail {
		t.Fatalf("换邮箱失败: %q %v", confirmed, err)
	}
	if _, _, _, err = auth.Login(ctx, email, newPassword, "", 0, 0, "", "", ""); err == nil {
		t.Fatal("旧邮箱不应还能登录")
	}
	if _, _, _, err = auth.Login(ctx, newEmail, newPassword, "", 0, 0, "", "", ""); err != nil {
		t.Fatalf("新邮箱登录失败: %v", err)
	}

	// 登出后会话失效。
	if err = auth.Logout(ctx, token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err = auth.CurrentIdentity(ctx, token); gerror.Code(err).Code() != consts.CodeUnauthorized.Code() {
		t.Fatalf("登出后应 401,得到 %v", err)
	}

	// 忘记密码:未知邮箱静默成功;令牌一次性且改完密码可登录。
	if token, err := auth.RequestPasswordReset(ctx, "nobody@example.com"); err != nil || token != "" {
		t.Fatalf("未知邮箱不应暴露: %q %v", token, err)
	}
	resetToken, err := auth.RequestPasswordReset(ctx, newEmail)
	if err != nil || resetToken == "" {
		t.Fatalf("申请重置密码: %q %v", resetToken, err)
	}
	const resetPassword = "ResetPassw0rd!789"
	results := make(chan error, 8)
	start := make(chan struct{})
	for i := 0; i < cap(results); i++ {
		go func() {
			<-start
			_, _, err := auth.ResetPasswordByToken(ctx, resetToken, resetPassword)
			results <- err
		}()
	}
	close(start)
	successes := 0
	for i := 0; i < cap(results); i++ {
		if <-results == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("并发重置令牌应仅成功一次,得到 %d", successes)
	}

	if _, _, _, err = auth.Login(ctx, newEmail, newPassword, "", 0, 0, "", "", ""); err == nil {
		t.Fatal("旧密码重置后仍可登录")
	}
	disabledToken, _, _, err := auth.Login(ctx, newEmail, resetPassword, "", 0, 0, "", "", "")
	if err != nil {
		t.Fatalf("重置后新密码登录失败: %v", err)
	}
	// 停用账号后旧会话立即失效。
	if _, err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, userID).
		Data(do.SysUser{Status: 0}).
		Update(); err != nil {
		t.Fatalf("停用用户: %v", err)
	}
	if identity, err := session.ResolveIdentity(ctx, disabledToken); err != nil || identity != nil {
		t.Fatalf("停用账号的会话应失效: %+v %v", identity, err)
	}
	if _, err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, userID).
		Data(do.SysUser{Status: 1}).
		Update(); err != nil {
		t.Fatalf("恢复用户: %v", err)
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
		}).Update(); err != nil {
			t.Fatalf("关闭验证码: %v", err)
		}
	} else if _, err = dao.SysPara.Ctx(ctx).Data(do.SysPara{
		Id:          ids.New(),
		ParaKey:     captcha.ParaKey,
		ParaValue:   "false",
		ParaType:    5,
		ParaOptions: `{"source":"dict","code":"common_bool"}`,
		ParaGroup:   "login",
		Status:      1,
		Editable:    1,
		Remark:      "测试临时参数",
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
