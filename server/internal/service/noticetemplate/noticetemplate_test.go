package noticetemplate_test

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	svc "stacktpl/server/internal/service/noticetemplate"
)

func TestNoticeTemplateCRUD(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL，跳过通知模板集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := context.Background()
	code := "test_tpl_" + strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_notice_template WHERE code LIKE ?", code+"%")
	})
	created, err := svc.Create(ctx, "tester", svc.Input{
		Code: code, Name: "测试模板", Title: "测试标题", Body: "正文", Path: "/notices", Level: "info", Status: 1,
	})
	if err != nil || created.Id == "" {
		t.Fatalf("创建模板: %+v %v", created, err)
	}
	updated, err := svc.Update(ctx, created.Id, "tester", svc.Input{
		Code: code, Name: "测试模板改", Title: "新标题", Body: "新正文", Path: "/settings/users", Level: "warn", Status: 1,
	})
	if err != nil || updated.Title != "新标题" || updated.Level != "warn" {
		t.Fatalf("更新模板: %+v %v", updated, err)
	}
	rows, err := svc.List(ctx, code, nil)
	if err != nil || len(rows) != 1 {
		t.Fatalf("列表: %d %v", len(rows), err)
	}
	if err = svc.Remove(ctx, created.Id); err != nil {
		t.Fatalf("删除模板: %v", err)
	}
	if _, err = svc.Get(ctx, created.Id); err == nil {
		t.Fatal("删除后不应还能读到")
	}
	_ = gctx.New()
}

func TestNoticeTemplateValidationAndErrors(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL，跳过通知模板集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := context.Background()
	base := svc.Input{Code: "test_tpl_ok", Name: "名称", Title: "标题", Level: "info", Status: 1}
	cases := []svc.Input{
		{Code: "1bad", Name: "n", Title: "t", Level: "info"},
		{Code: "good_code", Name: " ", Title: "t", Level: "info"},
		{Code: "good_code", Name: "n", Title: " ", Level: "info"},
		{Code: "good_code", Name: "n", Title: "t", Path: "no-slash", Level: "info"},
		{Code: "good_code", Name: "n", Title: "t", Level: "bad"},
	}
	for i, input := range cases {
		if _, err = svc.Create(ctx, "tester", input); err == nil {
			t.Fatalf("非法输入 #%d 应报错: %+v", i, input)
		}
	}
	// status 非 0/1 归一成启用；干净数据正常创建。
	first, err := svc.Create(ctx, "tester", svc.Input{
		Code: "test_tpl_a_" + uniqueCode(), Name: "模板A", Title: "标题A", Level: "info", Status: 2,
	})
	if err != nil || first.Status != 1 {
		t.Fatalf("创建模板: %+v %v", first, err)
	}
	second, err := svc.Create(ctx, "tester", svc.Input{
		Code: "test_tpl_b_" + uniqueCode(), Name: "模板B", Title: "标题B", Level: "success",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_notice_template WHERE id IN (?, ?)", first.Id, second.Id)
	})
	// 重复 code 冲突
	if _, err = svc.Create(ctx, "tester", svc.Input{Code: first.Code, Name: "重复", Title: "标题", Level: "info"}); err == nil {
		t.Fatal("重复编码应报错")
	}
	if _, err = svc.Update(ctx, second.Id, "tester", svc.Input{Code: first.Code, Name: "撞码", Title: "标题", Level: "info"}); err == nil {
		t.Fatal("更新为重复编码应报错")
	}
	if _, err = svc.Update(ctx, "missing", "tester", base); err == nil {
		t.Fatal("更新不存在模板应报错")
	}
	if err = svc.Remove(ctx, "missing"); err == nil {
		t.Fatal("删除不存在模板应报错")
	}
	if _, err = svc.Get(ctx, "missing"); err == nil {
		t.Fatal("读取不存在模板应报错")
	}
	status := 1
	rows, err := svc.List(ctx, "模板", &status)
	if err != nil || len(rows) == 0 {
		t.Fatalf("按关键字+状态筛选: %d %v", len(rows), err)
	}
	// 软删后可复用同一编码（唯一键包含 deleted_at）
	if err = svc.Remove(ctx, first.Id); err != nil {
		t.Fatal(err)
	}
	reused, err := svc.Create(ctx, "tester", svc.Input{Code: first.Code, Name: "重建", Title: "标题", Level: "info", Status: 1})
	if err != nil {
		t.Fatalf("软删后复用编码: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_notice_template WHERE code = ?", first.Code)
	})
	if reused.Id == "" {
		t.Fatal("重建模板 id 为空")
	}
}

func uniqueCode() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

func TestNoticeTemplateErrorPropagation(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL，跳过通知模板集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = svc.List(ctx, "", nil); err == nil {
		t.Fatal("取消 context 的 List 应报错")
	}
	if _, err = svc.Get(ctx, "id"); err == nil {
		t.Fatal("取消 context 的 Get 应报错")
	}
	if _, err = svc.Create(ctx, "tester", svc.Input{Code: "good", Name: "n", Title: "t", Level: "info"}); err == nil {
		t.Fatal("取消 context 的 Create 应报错")
	}
	if _, err = svc.Update(ctx, "id", "tester", svc.Input{Code: "bad path", Name: "n", Title: "t", Level: "info"}); err == nil {
		t.Fatal("非法输入更新应报错")
	}
	if err = svc.Remove(ctx, "id"); err == nil {
		t.Fatal("取消 context 的 Remove 应报错")
	}
	_ = gctx.New()
}
