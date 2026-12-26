package tag_test

import (
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	tagsvc "stacktpl/server/internal/service/tag"
)

// TestMoveTagRejectsDuplicateOrderedIDs 校验标签排序列表含重复节点时被拒绝
func TestMoveTagRejectsDuplicateOrderedIDs(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过标签排序集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	root, err := tagsvc.Create(ctx, nil, "排序维度"+suffix, "s"+suffix, "", "")
	if err != nil {
		t.Fatalf("创建维度: %v", err)
	}
	childA, err := tagsvc.Create(ctx, &root.Id, "标签A"+suffix, "a", "", "")
	if err != nil {
		t.Fatalf("创建标签A: %v", err)
	}
	childB, err := tagsvc.Create(ctx, &root.Id, "标签B"+suffix, "b", "", "")
	if err != nil {
		t.Fatalf("创建标签B: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysTag.Columns()
		_, _ = dao.SysTag.Ctx(ctx).WhereIn(cols.Id, []string{childA.Id, childB.Id, root.Id}).Unscoped().Delete()
	})
	if _, err = tagsvc.Move(ctx, childA.Id, &root.Id, []string{childA.Id, childA.Id}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("重复排序列表应 400,得到 %v", err)
	}
}
