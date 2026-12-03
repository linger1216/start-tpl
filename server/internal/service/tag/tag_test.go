package tag_test

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	tagsvc "stacktpl/server/internal/service/tag"
)

func TestTagTreeCRUDAndMove(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过标签集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)

	root, err := tagsvc.Create(ctx, nil, "维度A"+suffix, "a", "", "")
	if err != nil {
		t.Fatalf("创建维度: %v", err)
	}
	child, err := tagsvc.Create(ctx, &root.Id, "标签1"+suffix, "t1", "说明", "")
	if err != nil {
		t.Fatalf("创建标签: %v", err)
	}
	root2, err := tagsvc.Create(ctx, nil, "维度B"+suffix, "b", "", "")
	if err != nil {
		t.Fatalf("创建第二维度: %v", err)
	}
	all := []string{root.Id, child.Id, root2.Id}
	t.Cleanup(func() {
		tagCols := dao.SysTag.Columns()
		_, _ = dao.SysTagRelation.Ctx(ctx).WhereIn(dao.SysTagRelation.Columns().TagId, all).Unscoped().Delete()
		_, _ = dao.SysTag.Ctx(ctx).WhereIn(tagCols.Id, all).Unscoped().Delete()
	})

	if _, err = tagsvc.Create(ctx, &root.Id, "标签1"+suffix, "", "", ""); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("同级重名应 409,得到 %v", err)
	}
	if _, err = tagsvc.Create(ctx, ptr("missing0"), "坏父", "", "", ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("父节点不存在应 404,得到 %v", err)
	}
	rows, err := tagsvc.List(ctx)
	if err != nil || len(rows) < 3 {
		t.Fatalf("列表: %v %v", rows, err)
	}

	updated, err := tagsvc.Update(ctx, child.Id, "标签1改"+suffix, "t1x", "新说明", "")
	if err != nil || updated.Label != "标签1改"+suffix {
		t.Fatalf("更新标签: %+v %v", updated, err)
	}

	// 跨父移动:前端清单包含被移动节点
	if _, err = tagsvc.Move(ctx, child.Id, &root2.Id, []string{child.Id}, ""); err != nil {
		t.Fatalf("跨父移动: %v", err)
	}
	moved, _ := tagsvc.List(ctx)
	for _, row := range moved {
		if row.Id == child.Id && row.ParentId != root2.Id {
			t.Fatalf("移动后父节点不符: %+v", row)
		}
	}

	// 同父排序:清单可排除被拖动节点
	child2, err := tagsvc.Create(ctx, &root2.Id, "标签2"+suffix, "", "", "")
	if err != nil {
		t.Fatalf("创建第二标签: %v", err)
	}
	all = append(all, child2.Id)
	if _, err = tagsvc.Move(ctx, child2.Id, &root2.Id, []string{child.Id}, ""); err != nil {
		t.Fatalf("同父排序: %v", err)
	}

	if _, err = tagsvc.Create(ctx, &root.Id, "", "", "", ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空名称应 400,得到 %v", err)
	}
	if _, err = tagsvc.Create(ctx, &root.Id, strings.Repeat("名", 33), "", "", ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超长名称应 400,得到 %v", err)
	}
	if _, err = tagsvc.Update(ctx, "missing", "x", "", "", ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("更新不存在应 404,得到 %v", err)
	}
	if _, err = tagsvc.Update(ctx, child.Id, child2.Label, "", "", ""); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("同级重名应 409,得到 %v", err)
	}
	if _, err = tagsvc.Move(ctx, root2.Id, &root2.Id, []string{root2.Id}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("挂到自身应 400,得到 %v", err)
	}
	if _, err = tagsvc.Move(ctx, root2.Id, &child.Id, []string{child.Id}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("挂到后代应 400,得到 %v", err)
	}
	if _, err = tagsvc.Move(ctx, child.Id, ptr("missing"), []string{child.Id}, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("目标父不存在应 404,得到 %v", err)
	}
	if _, err = tagsvc.Move(ctx, child.Id, &root2.Id, []string{"extra"}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("不完整排序应 400,得到 %v", err)
	}
	if _, err = tagsvc.Move(ctx, child.Id, &root2.Id, []string{child.Id, "extra"}, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("外部节点排序应 400,得到 %v", err)
	}
	if _, _, err = tagsvc.Remove(ctx, "missing", ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("删除不存在应 404,得到 %v", err)
	}

	// 关联行随子树删除
	if _, err = dao.SysTagRelation.Ctx(ctx).Data(do.SysTagRelation{
		Id: ids.New(), TagId: child.Id, ObjId: "obj-" + suffix, ObjType: 1, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入标签关联: %v", err)
	}
	deleted, removedLinks, err := tagsvc.Remove(ctx, root2.Id, "")
	if err != nil || deleted != 3 || removedLinks != 1 {
		t.Fatalf("级联删除: deleted=%d links=%d err=%v", deleted, removedLinks, err)
	}
	if _, err = tagsvc.Update(ctx, child.Id, "x", "", "", ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("已删标签不可更新,得到 %v", err)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func ptr(value string) *string {
	return &value
}
