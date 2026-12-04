package workflow_test

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	workflowsvc "stacktpl/server/internal/service/workflow"
)

func TestWorkflowLifecycle(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过流程模板测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	actor := ids.New()
	input := workflowsvc.Input{
		Name: "测试流程", Initial: "open",
		Statuses: []workflowsvc.Status{{Value: "open", Label: "进行中"}, {Value: "done", Label: "完成", Terminal: true}},
		Edges:    []workflowsvc.Edge{{From: "open", To: "done", Who: []string{"creator", "executor"}, Via: "action"}},
	}
	id, err := workflowsvc.Create(ctx, input, actor)
	if err != nil {
		t.Fatalf("创建模板: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.TcWorkflow.Ctx(ctx).Where(dao.TcWorkflow.Columns().Id, id).Unscoped().Delete()
	})
	rows, err := workflowsvc.List(ctx)
	if err != nil {
		t.Fatalf("模板列表: %v", err)
	}
	found := false
	for _, row := range rows {
		if row.Id == id {
			found = true
			if row.Name != "测试流程" || len(row.Payload.Statuses) != 2 {
				t.Fatalf("模板内容不正确: %+v", row)
			}
		}
	}
	if !found {
		t.Fatal("模板列表缺少新建模板")
	}
	input.Name = "测试流程改"
	if err = workflowsvc.Update(ctx, id, input, actor); err != nil {
		t.Fatalf("修改模板: %v", err)
	}
	if err = workflowsvc.Remove(ctx, id, actor); err != nil {
		t.Fatalf("删除模板: %v", err)
	}
	if err = workflowsvc.Remove(ctx, workflowsvc.DefaultID, actor); err == nil {
		t.Fatal("默认模板不应允许删除")
	}
}

func TestWorkflowValidation(t *testing.T) {
	actor := ids.New()
	_, err := workflowsvc.Create(gctx.New(), workflowsvc.Input{
		Name: "坏模板", Initial: "missing",
		Statuses: []workflowsvc.Status{{Value: "open", Label: "进行中"}},
	}, actor)
	if err == nil {
		t.Fatal("初始态不在状态集合应拒绝")
	}
}

func TestWorkflowStatusValidation(t *testing.T) {
	base := workflowsvc.Status{Value: "open", Label: "进行中"}
	cases := []struct {
		name     string
		statuses []workflowsvc.Status
	}{
		{"空状态标识", []workflowsvc.Status{{Value: " ", Label: "空"}, base}},
		{"超长状态标识", []workflowsvc.Status{{Value: strings.Repeat("a", 33), Label: "超长"}, base}},
		{"重复状态标识", []workflowsvc.Status{base, {Value: "open", Label: "重复"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := workflowsvc.Create(gctx.New(), workflowsvc.Input{
				Name: "坏模板", Initial: "open", Statuses: tc.statuses,
			}, ids.New())
			if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
				t.Fatalf("%s 应返回 CodeBadRequest,实际:%v", tc.name, err)
			}
		})
	}
}
