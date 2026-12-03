package para_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	parasvc "stacktpl/server/internal/service/para"
)

func TestParaByKeyAndUpsert(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过参数集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	key := "test.para." + randomHex(4)
	t.Cleanup(func() {
		_, _ = dao.SysPara.Ctx(ctx).Where(dao.SysPara.Columns().ParaKey, key).Unscoped().Delete()
	})

	if value, err := parasvc.ByKey(ctx, key); err != nil || value != "" {
		t.Fatalf("不存在的键应返回空: %q %v", value, err)
	}
	if err = parasvc.Update(ctx, key, "first", ""); err != nil {
		t.Fatalf("插入参数: %v", err)
	}
	if value, err := parasvc.ByKey(ctx, key); err != nil || value != "first" {
		t.Fatalf("读取参数: %q %v", value, err)
	}
	if err = parasvc.Update(ctx, key, "second", ""); err != nil {
		t.Fatalf("更新参数: %v", err)
	}
	if value, err := parasvc.ByKey(ctx, key); err != nil || value != "second" {
		t.Fatalf("更新后读取: %q %v", value, err)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
