package ratelimit_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ratelimit"
)

func TestLoginRateLimit(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过限流测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	key := ratelimit.LoginKey("test-" + randomHex())
	t.Cleanup(func() {
		_, _ = dao.SysRateLimit.Ctx(context.Background()).Where(dao.SysRateLimit.Columns().Key, key).Delete()
	})

	if allowed, err := ratelimit.IsWithinLimit(ctx, key, 2); err != nil || !allowed {
		t.Fatalf("初始应允许: %v %v", allowed, err)
	}
	for i := 0; i < 2; i++ {
		if err = ratelimit.Increment(ctx, key); err != nil {
			t.Fatalf("Increment: %v", err)
		}
	}
	if allowed, err := ratelimit.IsWithinLimit(ctx, key, 2); err != nil || allowed {
		t.Fatalf("达到阈值后应拒绝: %v %v", allowed, err)
	}
	if allowed, err := ratelimit.IsWithinLimit(ctx, "", 0); err != nil || !allowed {
		t.Fatalf("空 key 应恒允许: %v %v", allowed, err)
	}
}

func randomHex() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
