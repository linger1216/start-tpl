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

func TestTaskWriteControllers(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过任务写接口测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	outsiderID := ids.New()
	workflowID := ids.New()
	fileID := ids.New()

	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "任务写控制器用户", Email: "task-write-" + userID + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: outsiderID, Name: "任务写局外人", Email: "task-write-" + outsiderID + "@example.com", Status: 1,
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
	payload := `{"name":"控制器流程","initial":"open","statuses":[{"value":"open","label":"进行中"}],"edges":[]}`
	if _, err = dao.TcWorkflow.Ctx(ctx).Data(do.TcWorkflow{
		Id: workflowID, Payload: payload, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入流程模板: %v", err)
	}
	if _, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{
		Id: fileID, Bucket: "app-private", ObjectKey: "2026/12/" + fileID + ".txt",
		OriginName: "控制器附件.txt", Ext: "txt", ContentType: "text/plain", Size: 12,
		FileStatus: 1, Status: 1, CreatedBy: userID, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入文件: %v", err)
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
			idsValue := make([]string, 0, len(taskIDs))
			for _, id := range taskIDs {
				idsValue = append(idsValue, id.String())
			}
			_, _ = dao.TcLog.Ctx(ctx).WhereIn(dao.TcLog.Columns().TaskId, idsValue).Unscoped().Delete()
			_, _ = dao.TcAttachmentRef.Ctx(ctx).WhereIn(dao.TcAttachmentRef.Columns().TaskId, idsValue).Unscoped().Delete()
			_, _ = dao.TcTask.Ctx(ctx).WhereIn(taskCols.Id, idsValue).Unscoped().Delete()
		}
		_, _ = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, fileID).Unscoped().Delete()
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
	s := ghttp.GetServer(fmt.Sprintf("task-write-controller-test-%d", port))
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

	status, result := call(token, http.MethodPost, "/tasks", map[string]any{
		"name": "控制器创建任务", "workflowId": workflowID,
		"payload": map[string]any{"links": []map[string]any{{"kind": "link", "url": "https://example.com/ctl"}}},
	})
	if status != http.StatusOK {
		t.Fatalf("创建任务: %d %v", status, result)
	}
	data, _ := result["data"].(map[string]any)
	taskID, _ := data["id"].(string)
	if taskID == "" {
		t.Fatalf("创建任务未返回 id: %v", result)
	}
	record, err := dao.TcTask.Ctx(ctx).Where(dao.TcTask.Columns().Id, taskID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取创建任务: %v", err)
	}
	if record[dao.TcTask.Columns().FlowStatus].String() != "open" ||
		record[dao.TcTask.Columns().ClosedAt].String() != "" {
		t.Fatalf("创建任务状态不正确: %+v", record)
	}

	if status, result = call(token, http.MethodPut, "/tasks/"+taskID, map[string]any{
		"name": "控制器改名", "dueAt": "2026-12-04", "priority": 1,
	}); status != http.StatusOK {
		t.Fatalf("修改任务: %d %v", status, result)
	}
	record, err = dao.TcTask.Ctx(ctx).Where(dao.TcTask.Columns().Id, taskID).One()
	if err != nil || record[dao.TcTask.Columns().Name].String() != "控制器改名" ||
		record[dao.TcTask.Columns().DueAt].IsNil() {
		t.Fatalf("修改任务结果不正确: %+v %v", record, err)
	}

	if status, result = call(outsiderToken, http.MethodPut, "/tasks/"+taskID, map[string]any{
		"name": "越权改名",
	}); status != http.StatusForbidden {
		t.Fatalf("非相关方修改应 403: %d %v", status, result)
	}

	if status, result = call(token, http.MethodPost, "/tasks/"+taskID+"/attachments", map[string]any{
		"attachments": []string{fileID}, "expectedAttachments": []string{},
	}); status != http.StatusOK {
		t.Fatalf("维护附件: %d %v", status, result)
	}
	if status, result = call(token, http.MethodPost, "/tasks/"+taskID+"/attachments", map[string]any{
		"attachments": []string{fileID}, "expectedAttachments": []string{fileID},
	}); status != http.StatusOK {
		t.Fatalf("幂等维护附件: %d %v", status, result)
	}
	refCount, err := dao.TcAttachmentRef.Ctx(ctx).
		Where(dao.TcAttachmentRef.Columns().SourceType, "task").
		Where(dao.TcAttachmentRef.Columns().SourceId, taskID).
		WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
		Count()
	if err != nil || refCount != 1 {
		t.Fatalf("附件引用应幂等为 1 条: %d %v", refCount, err)
	}

	if status, result = call(token, http.MethodPost, "/tasks", map[string]any{
		"name": "模板缺失", "workflowId": "missing-workflow",
	}); status != http.StatusNotFound {
		t.Fatalf("模板不存在应 404: %d %v", status, result)
	}

	if status, result = call(token, http.MethodDelete, "/tasks/"+taskID, nil); status != http.StatusOK {
		t.Fatalf("删除任务: %d %v", status, result)
	}
	record, err = dao.TcTask.Ctx(ctx).Where(dao.TcTask.Columns().Id, taskID).One()
	if err != nil || !record.IsEmpty() {
		t.Fatalf("删除后任务不应再可见: %+v %v", record, err)
	}
	deleted, err := dao.TcTask.Ctx(ctx).Unscoped().Where(dao.TcTask.Columns().Id, taskID).One()
	if err != nil || deleted.IsEmpty() || deleted[dao.TcTask.Columns().DeletedAt].IsNil() {
		t.Fatalf("任务应软删: %+v %v", deleted, err)
	}
	refCount, err = dao.TcAttachmentRef.Ctx(ctx).
		Where(dao.TcAttachmentRef.Columns().TaskId, taskID).
		WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
		Count()
	if err != nil || refCount != 0 {
		t.Fatalf("删除后附件引用应清理: %d %v", refCount, err)
	}
}
