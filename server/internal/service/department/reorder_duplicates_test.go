package department_test

import (
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	deptsvc "stacktpl/server/internal/service/department"
)

// TestReorderDepartmentsRejectsDuplicateIDs 校验重排部门时重复 ID 列表被拒绝
func TestReorderDepartmentsRejectsDuplicateIDs(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过部门重排集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	parent, err := deptsvc.Create(ctx, "", nil, "重排父部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建父部门: %v", err)
	}
	childA, err := deptsvc.Create(ctx, "", &parent.Id, "重排子部门A"+suffix, nil)
	if err != nil {
		t.Fatalf("创建子部门A: %v", err)
	}
	childB, err := deptsvc.Create(ctx, "", &parent.Id, "重排子部门B"+suffix, nil)
	if err != nil {
		t.Fatalf("创建子部门B: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysDept.Columns()
		_, _ = dao.SysDept.Ctx(ctx).WhereIn(cols.Id, []string{childA.Id, childB.Id, parent.Id}).Unscoped().Delete()
	})
	if _, err = deptsvc.Reorder(ctx, &parent.Id, []string{childA.Id, childA.Id}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("重复 ID 重排应 400,得到 %v", err)
	}
}
