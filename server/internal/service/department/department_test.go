package department_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	deptsvc "stacktpl/server/internal/service/department"
)

func TestDepartmentCRUD(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过部门集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)

	parent, err := deptsvc.Create(ctx, deptsvc.CreateInput{Name: "测试部门" + suffix})
	if err != nil {
		t.Fatalf("创建部门: %v", err)
	}
	child, err := deptsvc.Create(ctx, deptsvc.CreateInput{ParentID: &parent.Id, Name: "测试子部门" + suffix})
	if err != nil {
		t.Fatalf("创建子部门: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysDept.Columns()
		_, _ = dao.SysDept.Ctx(ctx).Where(cols.Id, child.Id).Unscoped().Delete()
		_, _ = dao.SysDept.Ctx(ctx).Where(cols.Id, parent.Id).Unscoped().Delete()
	})

	// 同级重名
	if _, err = deptsvc.Create(ctx, deptsvc.CreateInput{Name: parent.Name}); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("同级重名应 409,得到 %v", err)
	}
	// 不能挂到自己下面
	if _, err = deptsvc.Update(ctx, deptsvc.UpdateInput{
		ID:       parent.Id,
		ParentID: &parent.Id,
		Name:     parent.Name,
		Status:   true,
	}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("挂到自己应 400,得到 %v", err)
	}
	// 有子部门时拒绝删除
	if err = deptsvc.Remove(ctx, parent.Id, ""); gerror.Code(err).Code() != consts.CodePreconditionFailed.Code() {
		t.Fatalf("有子部门应 412,得到 %v", err)
	}
	if _, err = deptsvc.Reorder(ctx, &parent.Id, []string{child.Id}); err != nil {
		t.Fatalf("重排: %v", err)
	}
	if err = deptsvc.Remove(ctx, child.Id, ""); err != nil {
		t.Fatalf("删除子部门: %v", err)
	}
	if err = deptsvc.Remove(ctx, parent.Id, ""); err != nil {
		t.Fatalf("删除部门: %v", err)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
