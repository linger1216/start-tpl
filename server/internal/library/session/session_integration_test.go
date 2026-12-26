package session

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
)

// 过期会话不应被解析或列入设备；RevokeOtherSessions 保留当前令牌并可吊销其余全部。
func TestSessionExpiryAndRevokeOthers(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过会话过期与批量吊销集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "会话过期测试", Email: "session-expire-" + userID + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})

	expiredToken, _, err := CreateSessionWithTTL(ctx, userID, -time.Minute, "10.0.0.1", "expired")
	if err != nil {
		t.Fatalf("创建过期会话: %v", err)
	}
	if identity, err := ResolveIdentity(ctx, expiredToken); err != nil || identity != nil {
		t.Fatalf("过期会话不应解析出身份: %+v %v", identity, err)
	}
	currentToken, _, err := CreateSession(ctx, userID, "10.0.0.2", "current")
	if err != nil {
		t.Fatalf("创建当前会话: %v", err)
	}
	otherToken, _, err := CreateSessionWithTTL(ctx, userID, time.Hour, "10.0.0.3", "other")
	if err != nil {
		t.Fatalf("创建其它会话: %v", err)
	}
	if devices, err := ListDevices(ctx, userID, currentToken); err != nil || len(devices) != 2 {
		t.Fatalf("设备列表应排除过期会话: %d %v", len(devices), err)
	}
	if err = RevokeOtherSessions(ctx, userID, currentToken); err != nil {
		t.Fatalf("吊销其它会话: %v", err)
	}
	if identity, err := ResolveIdentity(ctx, otherToken); err != nil || identity != nil {
		t.Fatalf("其它会话应被吊销: %+v %v", identity, err)
	}
	if identity, err := ResolveIdentity(ctx, currentToken); err != nil || identity == nil || identity.ID != userID {
		t.Fatalf("当前会话应保留: %+v %v", identity, err)
	}
	if err = RevokeOtherSessions(ctx, userID, ""); err != nil {
		t.Fatalf("吊销全部会话: %v", err)
	}
	if identity, err := ResolveIdentity(ctx, currentToken); err != nil || identity != nil {
		t.Fatalf("keepToken 为空时应吊销全部会话: %+v %v", identity, err)
	}
}
