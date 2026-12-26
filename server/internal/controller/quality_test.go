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

	"stacktpl/server/internal/config"
	qualityctl "stacktpl/server/internal/controller/quality"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/middleware"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/service/permission"
)

// TestQualityControllers 校验质量接口的登录、权限、目录、运行列表与运行详情集成链路
func TestQualityControllers(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过质量控制器集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	adminID := ids.New()
	outsiderID := ids.New()
	for _, user := range []struct{ id, name string }{
		{adminID, "质量管理员"},
		{outsiderID, "质量局外人"},
	} {
		if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
			Id: user.id, Name: user.name, Email: "quality-" + user.id + "@example.com", Status: 1,
		}).Insert(); err != nil {
			t.Fatalf("插入用户: %v", err)
		}
	}
	roleCols := dao.SysRole.Columns()
	adminRoleID, err := dao.SysRole.Ctx(ctx).
		Where(roleCols.Name, "系统管理员").
		WhereNull(roleCols.DeletedAt).
		Value(roleCols.Id)
	if err != nil || adminRoleID.IsNil() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ids.New(), Ptype: "g", V0: "user:" + adminID, V1: "role:" + adminRoleID.String(), V2: "",
	}).Insert(); err != nil {
		t.Fatalf("授予管理员角色: %v", err)
	}
	permission.InvalidateCache()

	adminToken, _, err := session.CreateSession(ctx, adminID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建管理员会话: %v", err)
	}
	outsiderToken, _, err := session.CreateSession(ctx, outsiderID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建局外人会话: %v", err)
	}
	t.Cleanup(func() {
		runCols := dao.QcRun.Columns()
		_, _ = dao.QcRun.Ctx(ctx).WhereIn(runCols.CreatedBy, []string{adminID, outsiderID}).Unscoped().Delete()
		ruleCols := dao.SysCasbinRule.Columns()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(ruleCols.V0, "user:"+adminID).Unscoped().Delete()
		_, _ = dao.SysSession.Ctx(ctx).WhereIn(dao.SysSession.Columns().UserId, []string{adminID, outsiderID}).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).WhereIn(dao.SysUser.Columns().Id, []string{adminID, outsiderID}).Unscoped().Delete()
		permission.InvalidateCache()
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("quality-controller-test-%d", port))
	s.SetAddr("127.0.0.1")
	s.SetPort(port)
	s.SetDumpRouterMap(false)
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response)
		group.Bind(qualityctl.New())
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
		if token != "" {
			req.Header.Set("X-Access-Token", token)
		}
		req.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("请求 %s: %v", path, err)
		}
		defer response.Body.Close()
		var payload map[string]any
		_ = json.NewDecoder(response.Body).Decode(&payload)
		return response.StatusCode, payload
	}

	if status, _ := call("", http.MethodGet, "/quality/catalog", nil); status != http.StatusUnauthorized {
		t.Fatalf("未登录访问应 401，实际 %d", status)
	}
	if status, _ := call(outsiderToken, http.MethodGet, "/quality/catalog", nil); status != http.StatusForbidden {
		t.Fatalf("无权限角色访问应 403，实际 %d", status)
	}
	if status, _ := call("", http.MethodPost, "/quality/runs", map[string]any{}); status != http.StatusUnauthorized {
		t.Fatalf("未登录发起质量测试应 401，实际 %d", status)
	}
	if status, _ := call(outsiderToken, http.MethodPost, "/quality/runs", map[string]any{
		"cases": []string{"ux-dialog"},
	}); status != http.StatusForbidden {
		t.Fatalf("无权限角色发起质量测试应 403，实际 %d", status)
	}

	status, payload := call(adminToken, http.MethodGet, "/quality/catalog", nil)
	if status != http.StatusOK {
		t.Fatalf("读取用例目录失败: %d %v", status, payload)
	}
	data, _ := payload["data"].(map[string]any)
	categories, _ := data["categories"].([]any)
	if len(categories) != 6 {
		t.Fatalf("应返回 6 类用例，实际 %d", len(categories))
	}
	if knowledgeTotal, _ := data["knowledgeTotal"].(float64); knowledgeTotal < 4 {
		t.Fatalf("修复经验数量偏少: %v", data["knowledgeTotal"])
	}
	inventoryTotal, _ := data["inventoryTotal"].(float64)
	inventory, _ := data["inventory"].([]any)
	if inventoryTotal < 500 || len(inventory) != int(inventoryTotal) {
		t.Fatalf("测试用例清单不完整: total=%v len=%d", data["inventoryTotal"], len(inventory))
	}
	categoryInventory := 0
	for _, raw := range categories {
		category, _ := raw.(map[string]any)
		count, _ := category["inventoryTotal"].(float64)
		categoryInventory += int(count)
	}
	if categoryInventory != int(inventoryTotal) {
		t.Fatalf("分类测试数量之和 %d 与总数 %d 不一致", categoryInventory, int(inventoryTotal))
	}

	status, payload = call(adminToken, http.MethodGet, "/quality/knowledge", nil)
	if status != http.StatusOK {
		t.Fatalf("读取修复经验失败: %d %v", status, payload)
	}
	knowledgeData, _ := payload["data"].(map[string]any)
	if rows, _ := knowledgeData["rows"].([]any); len(rows) < 4 {
		t.Fatalf("修复经验列表偏少: %v", knowledgeData["rows"])
	}

	status, payload = call(adminToken, http.MethodPost, "/quality/runs", map[string]any{
		"categories": []string{"not-exists"},
	})
	if status != http.StatusBadRequest {
		t.Fatalf("非法类别应 400，实际 %d %v", status, payload)
	}
	status, payload = call(adminToken, http.MethodPost, "/quality/runs", map[string]any{
		"cases": []string{"not-exists"},
	})
	if status != http.StatusBadRequest {
		t.Fatalf("非法用例应 400，实际 %d %v", status, payload)
	}
	if status, _ = call(adminToken, http.MethodGet, "/quality/runs/not-exists", nil); status != http.StatusNotFound {
		t.Fatalf("不存在的运行记录应 404，实际 %d", status)
	}

	status, payload = call(adminToken, http.MethodPost, "/quality/runs", map[string]any{
		"cases": []string{"ux-dialog"},
	})
	if status != http.StatusOK {
		t.Fatalf("发起质量测试失败: %d %v", status, payload)
	}
	created, _ := payload["data"].(map[string]any)
	runID, _ := created["id"].(string)
	if runID == "" {
		t.Fatalf("未返回运行 ID: %v", payload)
	}

	deadline := time.Now().Add(60 * time.Second)
	var detail map[string]any
	for time.Now().Before(deadline) {
		status, payload = call(adminToken, http.MethodGet, "/quality/runs/"+runID, nil)
		if status != http.StatusOK {
			t.Fatalf("读取运行详情失败: %d %v", status, payload)
		}
		detail, _ = payload["data"].(map[string]any)
		if detail["runStatus"] != "running" {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if detail["runStatus"] != "success" {
		t.Fatalf("运行应完成成功，实际 %v", detail)
	}
	if total, _ := detail["totalCount"].(float64); total != 1 {
		t.Fatalf("用例总数应为 1，实际 %v", detail["totalCount"])
	}
	if unverified, _ := detail["unverifiedCount"].(float64); unverified != 1 {
		t.Fatalf("未验证数应为 1，实际 %v", detail["unverifiedCount"])
	}
	if report, ok := detail["report"].(map[string]any); !ok || report["categories"] == nil {
		t.Fatalf("运行详情缺少报告: %v", detail)
	}
	if progressTotal, _ := detail["progressTotal"].(float64); progressTotal != 1 {
		t.Fatalf("progressTotal 应为 1，实际 %v", detail["progressTotal"])
	}
	if progressDone, _ := detail["progressDone"].(float64); progressDone != 1 {
		t.Fatalf("progressDone 应为 1，实际 %v", detail["progressDone"])
	}

	status, payload = call(adminToken, http.MethodGet, "/quality/runs?page=1&pageSize=20", nil)
	if status != http.StatusOK {
		t.Fatalf("读取运行记录失败: %d %v", status, payload)
	}
	runData, _ := payload["data"].(map[string]any)
	rows, _ := runData["rows"].([]any)
	found := false
	for _, row := range rows {
		if item, ok := row.(map[string]any); ok && item["id"] == runID {
			found = true
		}
	}
	if !found {
		t.Fatalf("运行记录列表未包含新建记录: %v", runData)
	}
	if status, payload = call(adminToken, http.MethodGet, "/quality/runs?page=-1", nil); status != http.StatusBadRequest {
		t.Fatalf("非法页码应 400，实际 %d %v", status, payload)
	}
}
