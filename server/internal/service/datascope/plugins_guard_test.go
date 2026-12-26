package datascope

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
)

// TestUpdatePluginRejectsBuiltinBeforeLookup 校验更新内置插件在查库前直接返回 403
func TestUpdatePluginRejectsBuiltinBeforeLookup(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过内置插件守卫测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	builtins := BuiltinPlugins()
	if len(builtins) == 0 {
		t.Fatal("缺少内置插件定义")
	}
	err = UpdatePlugin(context.Background(), builtins[0].Key, nil, nil, nil, nil, "u1")
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("更新内置插件应 403,得到 %v", err)
	}
}
