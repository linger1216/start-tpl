package user_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/session"
	usersvc "stacktpl/server/internal/service/user"
)

func setupSessionDB(t *testing.T) (context.Context, string) {
	t.Helper()
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL，跳过用户会话集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := context.Background()
	userID := ids.New()
	email := "session-test-" + userID + "@example.com"
	if _, err = g.DB().Exec(ctx,
		"INSERT INTO sys_user (id, name, email, status, created_at, updated_at) VALUES (?, ?, ?, 1, NOW(), NOW())",
		userID, "会话测试", email); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_session WHERE user_id = ?", userID)
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_account_lockout WHERE email = ?", strings.ToLower(email))
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_user WHERE id = ?", userID)
	})
	return ctx, userID
}

func TestSessionRiskAndRevoke(t *testing.T) {
	ctx, userID := setupSessionDB(t)
	tokenA, _, err := session.CreateSessionWithTTL(ctx, userID, time.Hour, "10.0.0.1", "Chrome")
	if err != nil {
		t.Fatal(err)
	}
	tokenB, _, err := session.CreateSessionWithTTL(ctx, userID, time.Hour, "10.0.0.2", "Safari")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = session.CreateSessionWithTTL(ctx, userID, time.Hour, "", "access-token"); err != nil {
		t.Fatal(err)
	}
	if _, _, err = session.CreateSessionWithTTL(ctx, userID, time.Hour, "", "Edge"); err != nil {
		t.Fatal(err)
	}
	rows, err := usersvc.Sessions(ctx, userID)
	if err != nil || len(rows) != 4 {
		t.Fatalf("会话列表: %d %v", len(rows), err)
	}
	foundHigh := false
	for _, row := range rows {
		if row.RiskLevel == "high" {
			foundHigh = true
		}
		if len(row.RiskReasons) == 0 {
			t.Fatalf("多 IP/外链会话应有风险说明: %+v", row)
		}
	}
	if !foundHigh {
		t.Fatal("外链令牌会话应标记高风险")
	}
	// 单设备下线
	target := rows[0].Id
	ok, err := usersvc.RevokeSession(ctx, userID, target)
	if err != nil || !ok {
		t.Fatalf("下线单设备: %v %v", ok, err)
	}
	if ok, err = usersvc.RevokeSession(ctx, userID, "missing"); err != nil || ok {
		t.Fatalf("下线不存在设备: %v %v", ok, err)
	}
	// 全部强制下线
	removed, err := usersvc.RevokeAllSessions(ctx, userID)
	if err != nil || removed != 3 {
		t.Fatalf("强制下线全部: %d %v", removed, err)
	}
	if removed, err = usersvc.RevokeAllSessions(ctx, userID); err != nil || removed != 0 {
		t.Fatalf("无会话时全部下线: %d %v", removed, err)
	}
	_ = tokenA
	_ = tokenB
}

func TestLockoutMapAndUnlock(t *testing.T) {
	ctx, userID := setupSessionDB(t)
	user, err := usersvc.GetByID(ctx, userID, true)
	if err != nil {
		t.Fatal(err)
	}
	email := strings.ToLower(user.User.Email)
	if _, err = g.DB().Exec(ctx,
		`INSERT INTO sys_account_lockout (email, failed_attempts, locked_until, last_failed_at, last_failed_ip)
		 VALUES (?, 5, DATE_ADD(NOW(), INTERVAL 10 MINUTE), NOW(), '1.2.3.4')
		 ON DUPLICATE KEY UPDATE failed_attempts=5, locked_until=DATE_ADD(NOW(), INTERVAL 10 MINUTE)`, email); err != nil {
		t.Fatal(err)
	}
	lockouts, err := usersvc.LockoutMap(ctx, []string{email})
	if err != nil || len(lockouts) == 0 {
		t.Fatalf("锁定状态查询: %v %v", lockouts, err)
	}
	if _, err = usersvc.GetByID(ctx, userID, true); err != nil {
		t.Fatal(err)
	}
	ok, err := usersvc.Unlock(ctx, userID)
	if err != nil || !ok {
		t.Fatalf("解锁: %v %v", ok, err)
	}
	if ok, err = usersvc.Unlock(ctx, userID); err != nil || ok {
		t.Fatalf("重复解锁: %v %v", ok, err)
	}
	lockouts, err = usersvc.LockoutMap(ctx, []string{email})
	if err != nil || len(lockouts) != 0 {
		t.Fatalf("解锁后不应仍有锁定: %v %v", lockouts, err)
	}
	if _, err = usersvc.Unlock(ctx, "missing"); err == nil {
		t.Fatal("解锁不存在用户应报错")
	}
	empty, err := usersvc.LockoutMap(ctx, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("空邮箱查询应安全返回: %v %v", empty, err)
	}
	_ = gctx.New()
}

func TestSessionErrorPropagation(t *testing.T) {
	ctx, userID := setupSessionDB(t)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := usersvc.LockoutMap(canceled, []string{"a@example.com"}); err == nil {
		t.Fatal("取消 context 的 LockoutMap 应报错")
	}
	if _, err := usersvc.Unlock(canceled, userID); err == nil {
		t.Fatal("取消 context 的 Unlock 应报错")
	}
	if _, err := usersvc.Sessions(canceled, userID); err == nil {
		t.Fatal("取消 context 的 Sessions 应报错")
	}
	if _, err := usersvc.RevokeAllSessions(canceled, userID); err == nil {
		t.Fatal("取消 context 的 RevokeAllSessions 应报错")
	}
	if _, err := usersvc.RevokeSession(canceled, userID, "id"); err == nil {
		t.Fatal("取消 context 的 RevokeSession 应报错")
	}
}
