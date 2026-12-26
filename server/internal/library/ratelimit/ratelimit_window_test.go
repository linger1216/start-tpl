package ratelimit_test

import (
	"context"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ratelimit"
	"stacktpl/server/internal/model/do"
)

// 限流窗口过期后应重新放行，下一次自增会把窗口重置为计数 1。
func TestLoginRateLimitWindowResets(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过限流窗口集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	key := ratelimit.LoginKey("window-" + randomHex())
	t.Cleanup(func() {
		_, _ = dao.SysRateLimit.Ctx(context.Background()).Where(dao.SysRateLimit.Columns().Key, key).Delete()
	})
	if _, err = dao.SysRateLimit.Ctx(ctx).Data(do.SysRateLimit{
		Key:       key,
		Count:     ratelimit.LoginLimit,
		ExpiresAt: gtime.New(time.Now().Add(-time.Minute)),
	}).Insert(); err != nil {
		t.Fatalf("插入过期限流窗口: %v", err)
	}
	if allowed, err := ratelimit.IsWithinLimit(ctx, key, ratelimit.LoginLimit); err != nil || !allowed {
		t.Fatalf("过期窗口应重新允许: allowed=%v err=%v", allowed, err)
	}
	if err = ratelimit.Increment(ctx, key); err != nil {
		t.Fatalf("过期窗口自增: %v", err)
	}
	cols := dao.SysRateLimit.Columns()
	count, err := dao.SysRateLimit.Ctx(ctx).Where(cols.Key, key).Value(cols.Count)
	if err != nil || count.Int() != 1 {
		t.Fatalf("过期窗口自增后计数应为 1: count=%v err=%v", count, err)
	}
}
