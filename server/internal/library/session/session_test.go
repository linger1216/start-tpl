package session

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
)

func TestTokenFromRequestPriority(t *testing.T) {
	httpReq := httptest.NewRequest("GET", "/api/v1/users?token=from-query", nil)
	httpReq.Header.Set("X-Access-Token", "from-header")
	req := &ghttp.Request{Request: httpReq}

	if got := TokenFromRequest(req); got != "from-header" {
		t.Fatalf("header 应优先: %q", got)
	}
	httpReq.Header.Del("X-Access-Token")
	if got := TokenFromRequest(req); got != "from-query" {
		t.Fatalf("query 应生效: %q", got)
	}
}

func TestSessionLifecycle(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过会话集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "会话测试", Email: "session-" + userID + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})

	token, expires, err := CreateSession(ctx, userID, "127.0.0.1", "test")
	if err != nil || token == "" || expires == nil {
		t.Fatalf("创建会话: %q %v", token, err)
	}
	identity, err := ResolveIdentity(ctx, token)
	if err != nil || identity == nil || identity.ID != userID {
		t.Fatalf("解析会话: %+v %v", identity, err)
	}
	devices, err := ListDevices(ctx, userID, token)
	if err != nil || len(devices) != 1 || !devices[0].Current {
		t.Fatalf("设备列表: %+v %v", devices, err)
	}

	otherToken, _, err := CreateSessionWithTTL(ctx, userID, time.Hour, "127.0.0.2", "test")
	if err != nil {
		t.Fatalf("创建第二会话: %v", err)
	}
	devices, _ = ListDevices(ctx, userID, token)
	var otherID string
	for _, device := range devices {
		if !device.Current {
			otherID = device.ID
		}
	}
	if current, err := RevokeDevice(ctx, userID, otherID, token); err != nil || current {
		t.Fatalf("吊销设备: %v %v", current, err)
	}
	if identity, err := ResolveIdentity(ctx, otherToken); err != nil || identity != nil {
		t.Fatalf("吊销后应失效: %+v %v", identity, err)
	}

	accessToken, _, err := CreateSessionWithTTL(ctx, userID, time.Hour, "", "access-token")
	if err != nil {
		t.Fatalf("创建外链会话: %v", err)
	}
	if err = RevokeAccessTokens(ctx, userID); err != nil {
		t.Fatalf("吊销外链: %v", err)
	}
	if identity, err := ResolveIdentity(ctx, accessToken); err != nil || identity != nil {
		t.Fatalf("外链会话应失效: %+v %v", identity, err)
	}

	if err = RevokeSession(ctx, token); err != nil {
		t.Fatalf("吊销会话: %v", err)
	}
	if identity, err := ResolveIdentity(ctx, token); err != nil || identity != nil {
		t.Fatalf("吊销后应失效: %+v %v", identity, err)
	}
}
