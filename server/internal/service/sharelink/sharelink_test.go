package sharelink_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	sharesvc "stacktpl/server/internal/service/sharelink"
)

func TestShareLinkCRUD(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过外链集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	remark := "测试外链" + suffix
	expiry := "2030-01-02"

	row, err := sharesvc.Create(ctx, remark, []string{"/settings", "/notices"}, &expiry, "")
	if err != nil {
		t.Fatalf("创建外链: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysShareLink.Ctx(ctx).Where(dao.SysShareLink.Columns().Id, row.Id).Unscoped().Delete()
	})
	if row.Token == "" || row.Remark != remark || len(row.AllowedPaths) != 2 || row.Status != 1 || row.ExpiresAt == nil {
		t.Fatalf("创建结果不完整: %+v", row)
	}

	if _, err = sharesvc.Create(ctx, "坏路径", []string{"settings"}, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非 / 开头应 400,得到 %v", err)
	}
	if _, err = sharesvc.Create(ctx, "空路径", nil, nil, ""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空路径应 400,得到 %v", err)
	}

	list, err := sharesvc.List(ctx)
	if err != nil {
		t.Fatalf("列表: %v", err)
	}
	found := false
	for _, item := range list {
		if item.Id == row.Id {
			found = true
		}
	}
	if !found {
		t.Fatal("列表应包含新建外链")
	}

	if err = sharesvc.Update(ctx, row.Id, "改名"+remark, []string{"/settings"}, nil, ""); err != nil {
		t.Fatalf("更新: %v", err)
	}
	record, err := dao.SysShareLink.Ctx(ctx).Where(dao.SysShareLink.Columns().Id, row.Id).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取更新结果: %v", err)
	}
	if record[dao.SysShareLink.Columns().Remark].String() != "改名"+remark || !record[dao.SysShareLink.Columns().ExpiresAt].IsNil() {
		t.Fatalf("更新未生效或过期时间未清空: %+v", record.Map())
	}
	if err = sharesvc.Update(ctx, "missing", "x", []string{"/"}, nil, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("更新不存在应 404,得到 %v", err)
	}

	if err = sharesvc.Toggle(ctx, row.Id, false); err != nil {
		t.Fatalf("停用: %v", err)
	}
	record, _ = dao.SysShareLink.Ctx(ctx).Where(dao.SysShareLink.Columns().Id, row.Id).One()
	if record[dao.SysShareLink.Columns().Status].Int() != 0 {
		t.Fatalf("状态应为 0: %v", record.Map())
	}
	if err = sharesvc.Toggle(ctx, "missing", true); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("启停不存在应 404,得到 %v", err)
	}

	if err = sharesvc.Remove(ctx, row.Id); err != nil {
		t.Fatalf("删除: %v", err)
	}
	list, err = sharesvc.List(ctx)
	if err != nil {
		t.Fatalf("删除后列表: %v", err)
	}
	for _, item := range list {
		if item.Id == row.Id {
			t.Fatal("删除后仍出现在列表")
		}
	}
	if err = sharesvc.Remove(ctx, row.Id); err != nil {
		t.Fatalf("重复删除应幂等: %v", err)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
