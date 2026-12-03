package auth

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
)

func TestConcurrentLoginFailuresAreCounted(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	email := fmt.Sprintf("lockout-test-%d@example.com", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = dao.SysAccountLockout.Ctx(ctx).Where(dao.SysAccountLockout.Columns().Email, email).Unscoped().Delete()
	})
	const n = 20
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); <-start; errs <- recordLoginFailure(ctx, email, "") }()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	record, err := dao.SysAccountLockout.Ctx(ctx).Where(dao.SysAccountLockout.Columns().Email, email).One()
	if err != nil {
		t.Fatal(err)
	}
	if record[dao.SysAccountLockout.Columns().FailedAttempts].Int() != n || record[dao.SysAccountLockout.Columns().LockedUntil].IsNil() {
		t.Fatalf("并发失败计数或锁定错误: %v", record)
	}
}
