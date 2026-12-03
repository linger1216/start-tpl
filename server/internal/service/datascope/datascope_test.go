package datascope_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	datascopesvc "stacktpl/server/internal/service/datascope"
)

func TestPolicyPluginEngine(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过数据权限集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	userID := ids.New()
	pluginKey := "test_scope_" + suffix
	userCols := dao.SysUser.Columns()
	gridCols := dao.DemoGrid.Columns()
	gridRecord, err := dao.DemoGrid.Ctx(ctx).WhereNull(gridCols.DeletedAt).One()
	if err != nil || gridRecord.IsEmpty() {
		t.Skip("没有可用业务数据,跳过数据权限集成测试")
	}
	deptID := gridRecord[gridCols.Id].String()
	t.Cleanup(func() {
		policyCols := dao.SysDataPolicy.Columns()
		_, _ = dao.SysDataPolicy.Ctx(ctx).Where(policyCols.Subject, "user:"+userID).Unscoped().Delete()
		pluginCols := dao.SysDataPlugin.Columns()
		_, _ = dao.SysDataPlugin.Ctx(ctx).WhereLike(pluginCols.PluginKey, "test_scope_"+suffix+"%").Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(userCols.Id, userID).Unscoped().Delete()
	})
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "数据权限测试用户", Email: "scope-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("创建测试用户: %v", err)
	}

	if condition, err := datascopesvc.ConditionFor(ctx, userID, "sys_role"); err != nil || condition != nil {
		t.Fatalf("无规则资源不应过滤: %+v %v", condition, err)
	}
	if err = datascopesvc.CreatePlugin(ctx, pluginKey, "测试部门值域", []datascopesvc.Output{{Key: "dept_id", Value: deptID}}, "", 1, userID); err != nil {
		t.Fatalf("创建插件: %v", err)
	}
	if err = datascopesvc.CreatePlugin(ctx, "self", "冲突", []datascopesvc.Output{{Key: "value", Value: "x"}}, "", 1, userID); err == nil {
		t.Fatal("内置插件标识应拒绝")
	}

	if _, err = datascopesvc.CreatePolicy(ctx, "user:"+userID, "demo_grid",
		ptr("id"), ptr("value"), ptr("fixed"), nil, ptrInt(datascopesvc.PolicyLive), userID); err == nil {
		t.Fatal("保留插件 fixed 应拒绝配置")
	}
	policyID, err := datascopesvc.CreatePolicy(ctx, "user:"+userID, "demo_grid",
		ptr("id"), ptr("dept_id"), ptr(pluginKey), ptr("测试规则"), ptrInt(datascopesvc.PolicyLive), userID)
	if err != nil {
		t.Fatalf("创建规则: %v", err)
	}
	condition, err := datascopesvc.ConditionFor(ctx, userID, "demo_grid")
	if err != nil {
		t.Fatalf("编译条件: %v", err)
	}
	if condition == nil || len(condition.Clauses) != 1 || condition.Clauses[0].Column != "id" ||
		len(condition.Clauses[0].Values) != 1 || condition.Clauses[0].Values[0] != deptID {
		t.Fatalf("条件不正确: %+v", condition)
	}

	grids, err := dao.DemoGrid.Ctx(ctx).WhereNull(dao.DemoGrid.Columns().DeletedAt).Limit(2).All()
	if err == nil && len(grids) == 2 {
		orCondition := &datascopesvc.Condition{Clauses: []datascopesvc.Clause{
			{Column: "id", Values: []string{grids[0][dao.DemoGrid.Columns().Id].String()}},
			{Column: "id", Values: []string{grids[1][dao.DemoGrid.Columns().Id].String()}},
		}}
		count, countErr := orCondition.Apply(g.DB().Model("demo_grid")).Count()
		if countErr != nil || count != 2 {
			t.Fatalf("ORM OR 条件不正确: count=%d err=%v", count, countErr)
		}
	}

	preview, err := datascopesvc.Preview(ctx, userID, "demo_grid", policyID, 5, true)
	if err != nil {
		t.Fatalf("预览: %v", err)
	}
	if preview.Total == 0 || preview.Visible == 0 {
		t.Fatalf("预览行数不正确: total=%d visible=%d", preview.Total, preview.Visible)
	}

	summary, err := datascopesvc.Preview(ctx, userID, "demo_grid", policyID, 5, false)
	if err != nil || summary.Visible == 0 || len(summary.Rows) != 0 || len(preview.Rows) == 0 {
		t.Fatalf("样张开关未生效: %v", err)
	}
	if blocked, err := datascopesvc.Preview(ctx, userID, "sys_role", "", 1, false); err == nil && (blocked.Warning == "" || blocked.SQL != nil) {
		t.Fatal("系统表不应参与预览")
	}
	found := false
	for _, rule := range preview.Rules {
		if rule.ID == policyID {
			found = true
			if rule.Effect != "filter" {
				t.Fatalf("预览规则账不正确: %+v", rule)
			}
		}
	}
	if !found {
		t.Fatalf("预览缺少当前规则: %+v", preview.Rules)
	}

	status, demoted, err := datascopesvc.UpdatePolicy(ctx, policyID, datascopesvc.PolicyUpdate{Column: ptr("name")}, userID)
	if err != nil || !demoted || status != datascopesvc.PolicyEnabled {
		t.Fatalf("改形态应退回启用: status=%d demoted=%v err=%v", status, demoted, err)
	}
	if condition, err = datascopesvc.ConditionFor(ctx, userID, "demo_grid"); err != nil || condition != nil {
		t.Fatalf("未上线规则不应生效: %+v %v", condition, err)
	}
	if _, _, err = datascopesvc.UpdatePolicy(ctx, policyID, datascopesvc.PolicyUpdate{Status: ptrInt(datascopesvc.PolicyLive)}, userID); err != nil {
		t.Fatalf("上线规则: %v", err)
	}

	if _, err = datascopesvc.RemovePlugins(ctx, []string{pluginKey}, false, userID); err == nil {
		t.Fatal("被上线规则引用的插件应拒绝删除")
	}
	if _, err = datascopesvc.RemovePlugins(ctx, []string{pluginKey}, true, userID); err != nil {
		t.Fatalf("强制删除插件: %v", err)
	}
	if condition, err = datascopesvc.ConditionFor(ctx, userID, "demo_grid"); err != nil || condition == nil || !condition.Empty {
		t.Fatalf("插件失效后应失败关闭: %+v %v", condition, err)
	}
}

func ptr(value string) *string { return &value }
func ptrInt(value int) *int    { return &value }

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
