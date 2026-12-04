package controller_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	taskctl "stacktpl/server/internal/controller/task"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/middleware"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/service/permission"
)

func TestTaskDispatchExpectedRevisionController(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过任务下发版本接口测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	creatorID := ids.New()
	targetID := ids.New()
	workflowID := ids.New()
	templateID := ids.New()

	for _, row := range []struct {
		id   string
		name string
	}{
		{creatorID, "下发版本控制器用户"},
		{targetID, "下发版本控制器对象"},
	} {
		if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
			Id: row.id, Name: row.name, Email: "task-dispatch-" + row.id + "@example.com", Status: 1,
		}).Insert(); err != nil {
			t.Fatalf("插入用户: %v", err)
		}
	}
	roleCols := dao.SysRole.Columns()
	adminRoleID, err := dao.SysRole.Ctx(ctx).Where(roleCols.Name, "系统管理员").Value(roleCols.Id)
	if err != nil {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if !adminRoleID.IsNil() {
		if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
			Id: ids.New(), Ptype: "g", V0: "user:" + creatorID, V1: "role:" + adminRoleID.String(), V2: "",
		}).Insert(); err != nil {
			t.Fatalf("授予管理员角色: %v", err)
		}
	}
	permission.InvalidateCache()

	if _, err = dao.TcWorkflow.Ctx(ctx).Data(do.TcWorkflow{
		Id: workflowID,
		Payload: `{"name":"下发版本流程","initial":"open",` +
			`"statuses":[{"value":"open","label":"进行中"}],"edges":[]}`,
		Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入流程模板: %v", err)
	}
	if _, err = dao.TcReportTemplate.Ctx(ctx).Data(do.TcReportTemplate{
		Id: templateID, Name: "下发版本模板", CreatorId: creatorID,
		Payload: `{"id":"dispatchRevision","kind":"TABLE",` +
			`"fields":[{"id":"region","label":"区域","type":"text"}],"rules":[]}`,
		Shared: 1, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入填报模板: %v", err)
	}

	token, _, err := session.CreateSession(ctx, creatorID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建会话: %v", err)
	}
	t.Cleanup(func() {
		taskCols := dao.TcTask.Columns()
		taskIDs, _ := dao.TcTask.Ctx(ctx).Where(taskCols.CreatorId, creatorID).Array(taskCols.Id)
		if len(taskIDs) > 0 {
			values := make([]string, 0, len(taskIDs))
			for _, id := range taskIDs {
				values = append(values, id.String())
			}
			_, _ = dao.TcLog.Ctx(ctx).WhereIn(dao.TcLog.Columns().TaskId, values).Unscoped().Delete()
			_, _ = dao.TcComment.Ctx(ctx).WhereIn(dao.TcComment.Columns().TaskId, values).Unscoped().Delete()
			_, _ = dao.TcTaskReport.Ctx(ctx).WhereIn(dao.TcTaskReport.Columns().TaskId, values).Unscoped().Delete()
			_, _ = dao.TcMember.Ctx(ctx).WhereIn(dao.TcMember.Columns().TaskId, values).Unscoped().Delete()
			_, _ = dao.TcAttachmentRef.Ctx(ctx).WhereIn(dao.TcAttachmentRef.Columns().TaskId, values).Unscoped().Delete()
			_, _ = dao.TcTask.Ctx(ctx).WhereIn(taskCols.Id, values).Unscoped().Delete()
		}
		_, _ = dao.TcReportTemplate.Ctx(ctx).
			Where(dao.TcReportTemplate.Columns().Id, templateID).Unscoped().Delete()
		_, _ = dao.TcWorkflow.Ctx(ctx).Where(dao.TcWorkflow.Columns().Id, workflowID).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V0, "user:"+creatorID).Unscoped().Delete()
		_, _ = dao.SysSession.Ctx(ctx).
			WhereIn(dao.SysSession.Columns().UserId, []string{creatorID, targetID}).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).
			WhereIn(dao.SysUser.Columns().Id, []string{creatorID, targetID}).Unscoped().Delete()
		permission.InvalidateCache()
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("task-dispatch-controller-test-%d", port))
	s.SetAddr("127.0.0.1")
	s.SetPort(port)
	s.SetDumpRouterMap(false)
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response)
		group.Bind(taskctl.New())
	})
	if err = s.Start(); err != nil {
		t.Fatalf("启动测试服务: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })

	base := fmt.Sprintf("http://127.0.0.1:%d/api/v1", port)
	call := func(method, path string, body any) (int, map[string]any) {
		t.Helper()
		var reader *bytes.Reader
		if body != nil {
			data, _ := json.Marshal(body)
			reader = bytes.NewReader(data)
		} else {
			reader = bytes.NewReader(nil)
		}
		req, err := http.NewRequest(method, base+path, reader)
		if err != nil {
			t.Fatalf("构造请求: %v", err)
		}
		req.Header.Set("X-Access-Token", token)
		req.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("请求 %s: %v", path, err)
		}
		defer response.Body.Close()
		var result map[string]any
		_ = json.NewDecoder(response.Body).Decode(&result)
		return response.StatusCode, result
	}

	status, result := call(http.MethodPost, "/tasks", map[string]any{
		"name": "下发版本任务", "workflowId": workflowID, "executorId": creatorID,
		"report": map[string]any{
			"reportId": templateID,
			"rows":     []map[string]any{{"region": "east"}, {"region": "west"}},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("创建填报任务: %d %v", status, result)
	}
	data, _ := result["data"].(map[string]any)
	taskID, _ := data["id"].(string)
	if taskID == "" {
		t.Fatalf("创建任务未返回 id: %v", result)
	}
	dispatchBody := func(expectedRevision any) map[string]any {
		body := map[string]any{
			"targets": []map[string]any{{
				"userId": targetID, "mode": "manual", "rowIndexes": []int{0},
			}},
		}
		if expectedRevision != nil {
			body["expectedRevision"] = expectedRevision
		}
		return body
	}

	if status, result = call(
		http.MethodPost, "/tasks/"+taskID+"/dispatch", dispatchBody(nil),
	); status != http.StatusBadRequest {
		t.Fatalf("手动下发缺少 expectedRevision 应 400: %d %v", status, result)
	}
	if status, result = call(
		http.MethodPost, "/tasks/"+taskID+"/dispatch", dispatchBody(0),
	); status != http.StatusOK {
		t.Fatalf("expectedRevision=0 应下发成功: %d %v", status, result)
	}
	if status, result = call(http.MethodPut, "/tasks/"+taskID+"/report/draft", map[string]any{
		"revision": 0, "draft": []map[string]any{{"region": "east"}},
	}); status != http.StatusOK {
		t.Fatalf("保存草稿: %d %v", status, result)
	}
	if status, result = call(
		http.MethodPost, "/tasks/"+taskID+"/dispatch", dispatchBody(0),
	); status != http.StatusConflict {
		t.Fatalf("草稿版本变化后手动下发应 409: %d %v", status, result)
	}
}
