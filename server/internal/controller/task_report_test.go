package controller_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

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

func TestTaskReportControllers(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过任务填报接口测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	outsiderID := ids.New()
	workflowID := ids.New()

	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "填报控制器用户", Email: "task-report-" + userID + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: outsiderID, Name: "填报控制器局外人", Email: "task-report-" + outsiderID + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入局外人: %v", err)
	}
	roleCols := dao.SysRole.Columns()
	adminRoleID, err := dao.SysRole.Ctx(ctx).Where(roleCols.Name, "系统管理员").Value(roleCols.Id)
	if err != nil {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if !adminRoleID.IsNil() {
		if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
			Id: ids.New(), Ptype: "g", V0: "user:" + userID, V1: "role:" + adminRoleID.String(), V2: "",
		}).Insert(); err != nil {
			t.Fatalf("授予管理员角色: %v", err)
		}
	}
	permission.InvalidateCache()
	payload := `{"name":"填报控制器流程","initial":"open","statuses":[{"value":"open","label":"进行中"}],"edges":[]}`
	if _, err = dao.TcWorkflow.Ctx(ctx).Data(do.TcWorkflow{
		Id: workflowID, Payload: payload, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入流程模板: %v", err)
	}
	token, _, err := session.CreateSession(ctx, userID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建会话: %v", err)
	}
	outsiderToken, _, err := session.CreateSession(ctx, outsiderID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建局外人会话: %v", err)
	}
	t.Cleanup(func() {
		taskCols := dao.TcTask.Columns()
		taskIDs, _ := dao.TcTask.Ctx(ctx).Where(taskCols.CreatorId, userID).Array(taskCols.Id)
		if len(taskIDs) > 0 {
			values := make([]string, 0, len(taskIDs))
			for _, id := range taskIDs {
				values = append(values, id.String())
			}
			_, _ = dao.TcLog.Ctx(ctx).WhereIn(dao.TcLog.Columns().TaskId, values).Unscoped().Delete()
			_, _ = dao.TcTaskReport.Ctx(ctx).WhereIn(dao.TcTaskReport.Columns().TaskId, values).Unscoped().Delete()
			_, _ = dao.TcAttachmentRef.Ctx(ctx).WhereIn(dao.TcAttachmentRef.Columns().TaskId, values).Unscoped().Delete()
			_, _ = dao.TcTask.Ctx(ctx).WhereIn(taskCols.Id, values).Unscoped().Delete()
		}
		_, _ = dao.TcReportTemplate.Ctx(ctx).
			Where(dao.TcReportTemplate.Columns().CreatorId, userID).Unscoped().Delete()
		_, _ = dao.TcWorkflow.Ctx(ctx).Where(dao.TcWorkflow.Columns().Id, workflowID).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V0, "user:"+userID).Unscoped().Delete()
		_, _ = dao.SysSession.Ctx(ctx).WhereIn(dao.SysSession.Columns().UserId, []string{userID, outsiderID}).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).WhereIn(dao.SysUser.Columns().Id, []string{userID, outsiderID}).Unscoped().Delete()
		permission.InvalidateCache()
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("task-report-controller-test-%d", port))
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
	call := func(token, method, path string, body any) (int, map[string]any) {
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

	schema := map[string]any{
		"id": "controllerReport", "kind": "TABLE",
		"fields": []map[string]any{{"id": "region", "label": "区域", "type": "text"}},
		"rules":  []any{},
	}
	status, result := call(token, http.MethodPost, "/task-report-templates", map[string]any{
		"name": "控制器模板", "payload": schema, "shared": true,
	})
	if status != http.StatusOK {
		t.Fatalf("创建模板: %d %v", status, result)
	}
	templateData, _ := result["data"].(map[string]any)
	templateID, _ := templateData["id"].(string)
	if templateID == "" {
		t.Fatalf("模板未返回 id: %v", result)
	}

	status, result = call(token, http.MethodGet, "/task-report-templates", nil)
	if status != http.StatusOK {
		t.Fatalf("模板列表: %d %v", status, result)
	}
	listData, _ := result["data"].(map[string]any)
	items, _ := listData["rows"].([]any)
	found := false
	for _, item := range items {
		row, _ := item.(map[string]any)
		if row["id"] != templateID {
			continue
		}
		found = true
		createdAt, _ := row["createdAt"].(string)
		if _, err = time.Parse(time.RFC3339, createdAt); err != nil {
			t.Fatalf("createdAt 不是 RFC3339: %v", row["createdAt"])
		}
		if row["canManage"] != true || row["shared"] != true {
			t.Fatalf("模板列表投影不正确: %+v", row)
		}
		payload, ok := row["payload"].(map[string]any)
		if !ok || payload["kind"] != "TABLE" {
			t.Fatalf("模板 payload 不是原始 JSON 对象: %+v", row["payload"])
		}
	}
	if !found {
		t.Fatalf("模板列表缺少新建模板: %+v", items)
	}

	status, result = call(outsiderToken, http.MethodGet, "/task-report-templates", nil)
	if status != http.StatusOK {
		t.Fatalf("局外人模板列表: %d %v", status, result)
	}

	status, result = call(token, http.MethodPost, "/tasks", map[string]any{
		"name": "无填报控制器任务", "workflowId": workflowID,
	})
	if status != http.StatusOK {
		t.Fatalf("创建无填报任务: %d %v", status, result)
	}
	plainData, _ := result["data"].(map[string]any)
	plainID, _ := plainData["id"].(string)
	status, result = call(token, http.MethodGet, "/tasks/"+plainID+"/report", nil)
	if status != http.StatusOK || result["data"] != nil {
		t.Fatalf("无填报任务应返回 null data: %d %v", status, result)
	}

	status, result = call(token, http.MethodPost, "/tasks", map[string]any{
		"name": "控制器填报任务", "workflowId": workflowID,
		"report": map[string]any{
			"reportId": templateID,
			"filter":   []map[string]any{{"field": "region", "value": "east"}},
			"rows":     []map[string]any{{"region": "east"}, {"region": "west"}},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("创建带填报任务: %d %v", status, result)
	}
	createData, _ := result["data"].(map[string]any)
	taskID, _ := createData["id"].(string)
	if taskID == "" {
		t.Fatalf("任务未返回 id: %v", result)
	}

	status, result = call(token, http.MethodGet, "/tasks/"+taskID+"/report", nil)
	if status != http.StatusOK {
		t.Fatalf("读取填报: %d %v", status, result)
	}
	reportData, _ := result["data"].(map[string]any)
	reportRow, _ := reportData["report"].(map[string]any)
	templateRef, _ := reportData["template"].(map[string]any)
	filtered, _ := json.Marshal(reportRow["draft"])
	if reportRow["revision"] != float64(0) || !bytes.Contains(filtered, []byte("east")) ||
		bytes.Contains(filtered, []byte("west")) {
		t.Fatalf("填报草稿不正确: %+v", reportData)
	}
	if templateRef["id"] != templateID || reportData["canEdit"] != true {
		t.Fatalf("填报模板引用不正确: %+v", reportData)
	}
	reportCreatedAt, _ := reportRow["createdAt"].(string)
	if _, err = time.Parse(time.RFC3339, reportCreatedAt); err != nil {
		t.Fatalf("填报 createdAt 不是 RFC3339: %v", reportRow["createdAt"])
	}
	if status, result = call(outsiderToken, http.MethodGet, "/tasks/"+taskID+"/report", nil); status != http.StatusForbidden {
		t.Fatalf("局外人读取填报应 403: %d %v", status, result)
	}

	status, result = call(token, http.MethodPut, "/tasks/"+taskID+"/report/draft", map[string]any{
		"revision": 0, "draft": []map[string]any{{"region": "east"}, {"region": "north"}},
	})
	if status != http.StatusOK {
		t.Fatalf("保存填报草稿: %d %v", status, result)
	}
	saveData, _ := result["data"].(map[string]any)
	if saveData["revision"] != float64(1) {
		t.Fatalf("草稿 revision 不正确: %+v", saveData)
	}

	status, result = call(token, http.MethodPost, "/tasks/"+taskID+"/report/export", map[string]any{
		"templateOnly": false,
	})
	if status != http.StatusOK {
		t.Fatalf("导出任务填报: %d %v", status, result)
	}
	exportData, _ := result["data"].(map[string]any)
	fileBase64, _ := exportData["fileBase64"].(string)
	if fileBase64 == "" || exportData["fileName"] == "" {
		t.Fatalf("导出结果缺少文件: %+v", exportData)
	}
	status, result = call(token, http.MethodPost, "/tasks/"+taskID+"/report/excel/preview", map[string]any{
		"fileBase64": fileBase64,
	})
	if status != http.StatusOK {
		t.Fatalf("预览任务填报: %d %v", status, result)
	}
	previewData, _ := result["data"].(map[string]any)
	previewRows, _ := previewData["value"].([]any)
	if len(previewRows) != 2 {
		t.Fatalf("预览行数不正确: %+v", previewData)
	}

	status, result = call(token, http.MethodPost, "/task-report-templates/"+templateID+"/export", nil)
	if status != http.StatusOK {
		t.Fatalf("导出填报模板: %d %v", status, result)
	}
	templateExport, _ := result["data"].(map[string]any)
	if templateExport["fileBase64"] == "" || templateExport["fileName"] == "" {
		t.Fatalf("模板导出结果缺少文件: %+v", templateExport)
	}

	if status, result = call(outsiderToken, http.MethodPost, "/tasks/"+taskID+"/report/export", map[string]any{
		"templateOnly": false,
	}); status != http.StatusForbidden {
		t.Fatalf("局外人导出应 403: %d %v", status, result)
	}
	if status, result = call(outsiderToken, http.MethodPost, "/tasks/"+taskID+"/report/excel/preview", map[string]any{
		"fileBase64": fileBase64,
	}); status != http.StatusForbidden {
		t.Fatalf("局外人预览应 403: %d %v", status, result)
	}

	status, result = call(token, http.MethodDelete, "/task-report-templates/"+templateID, nil)
	if status != http.StatusOK {
		t.Fatalf("删除模板: %d %v", status, result)
	}
	status, result = call(token, http.MethodGet, "/task-report-templates", nil)
	if status != http.StatusOK {
		t.Fatalf("删除后模板列表: %d %v", status, result)
	}
	listData, _ = result["data"].(map[string]any)
	items, _ = listData["rows"].([]any)
	for _, item := range items {
		row, _ := item.(map[string]any)
		if row["id"] == templateID {
			t.Fatalf("软删模板不应出现在列表: %+v", row)
		}
	}
}
