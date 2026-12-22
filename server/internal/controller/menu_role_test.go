package controller_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	menuctl "stacktpl/server/internal/controller/menu"
	rolectl "stacktpl/server/internal/controller/role"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/middleware"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/service/permission"
)

func TestMenuAndRoleControllers(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过菜单/角色控制器集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	adminUserID := ids.New()
	viewerUserID := ids.New()
	grantUserID := ids.New()
	viewerRoleID := ids.New()
	grantRoleID := ids.New()
	tempMenuIDs := make([]string, 0, 16)
	trackMenu := func(id string) string {
		if id != "" {
			tempMenuIDs = append(tempMenuIDs, id)
		}
		return id
	}

	menuCols := dao.SysMenu.Columns()
	pageMenuIDValue, err := dao.SysMenu.Ctx(ctx).
		Where(menuCols.Path, "/settings/menus").
		WhereNull(menuCols.DeletedAt).
		Value(menuCols.Id)
	if err != nil || pageMenuIDValue.IsNil() {
		t.Fatalf("读取菜单管理菜单: %v", err)
	}
	pageMenuID := pageMenuIDValue.String()
	buttonIDs := map[string]string{}
	for _, code := range []string{"sys:menu:add", "sys:menu:edit", "sys:menu:remove", "sys:menu:sort"} {
		value, err := dao.SysMenu.Ctx(ctx).
			Where(menuCols.Perm, code).
			Where(menuCols.Type, 3).
			WhereNull(menuCols.DeletedAt).
			Value(menuCols.Id)
		if err != nil || value.IsNil() {
			t.Fatalf("读取按钮权限 %s: %v", code, err)
		}
		buttonIDs[code] = value.String()
	}
	adminRoleIDValue, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Name, "系统管理员").
		WhereNull(dao.SysRole.Columns().DeletedAt).
		Value(dao.SysRole.Columns().Id)
	if err != nil || adminRoleIDValue.IsNil() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	adminRoleID := adminRoleIDValue.String()

	for _, user := range []do.SysUser{
		{Id: adminUserID, Name: "菜单控制器管理员" + suffix, Email: "menu-admin-" + ids.New() + "@example.com", Status: 1},
		{Id: viewerUserID, Name: "菜单只读用户" + suffix, Email: "menu-viewer-" + ids.New() + "@example.com", Status: 1},
		{Id: grantUserID, Name: "菜单授权用户" + suffix, Email: "menu-grant-" + ids.New() + "@example.com", Status: 1},
	} {
		if _, err = dao.SysUser.Ctx(ctx).Data(user).Insert(); err != nil {
			t.Fatalf("插入用户: %v", err)
		}
	}
	for _, role := range []do.SysRole{
		{Id: viewerRoleID, Name: "菜单只读角色" + suffix, Sort: 95, Status: 1},
		{Id: grantRoleID, Name: "菜单授权角色" + suffix, Sort: 96, Status: 1},
	} {
		if _, err = dao.SysRole.Ctx(ctx).Data(role).Insert(); err != nil {
			t.Fatalf("插入角色: %v", err)
		}
	}
	ruleRows := []do.SysCasbinRule{
		{Id: ids.New(), Ptype: "g", V0: "user:" + adminUserID, V1: "role:" + adminRoleID, V2: ""},
		{Id: ids.New(), Ptype: "g", V0: "user:" + viewerUserID, V1: "role:" + viewerRoleID, V2: ""},
		{Id: ids.New(), Ptype: "g", V0: "user:" + grantUserID, V1: "role:" + grantRoleID, V2: ""},
	}
	for _, row := range ruleRows {
		if _, err = dao.SysCasbinRule.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("插入角色关系: %v", err)
		}
	}
	adminToken, _, err := session.CreateSession(ctx, adminUserID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建管理员会话: %v", err)
	}
	viewerToken, _, err := session.CreateSession(ctx, viewerUserID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建只读用户会话: %v", err)
	}
	grantToken, _, err := session.CreateSession(ctx, grantUserID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建授权用户会话: %v", err)
	}
	t.Cleanup(func() {
		ruleCols := dao.SysCasbinRule.Columns()
		subjects := []string{
			"user:" + adminUserID, "user:" + viewerUserID, "user:" + grantUserID,
			"role:" + viewerRoleID, "role:" + grantRoleID,
		}
		_, _ = dao.SysCasbinRule.Ctx(ctx).WhereIn(ruleCols.V0, subjects).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).WhereIn(ruleCols.V1, subjects).Unscoped().Delete()
		for _, menuID := range tempMenuIDs {
			_, _ = dao.SysCasbinRule.Ctx(ctx).Where(ruleCols.V1, "menu:"+menuID).Unscoped().Delete()
		}
		_, _ = dao.SysSession.Ctx(ctx).WhereIn(dao.SysSession.Columns().UserId, []string{adminUserID, viewerUserID, grantUserID}).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).WhereIn(dao.SysUser.Columns().Id, []string{adminUserID, viewerUserID, grantUserID}).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).WhereIn(dao.SysRole.Columns().Id, []string{viewerRoleID, grantRoleID}).Unscoped().Delete()
		for _, menuID := range tempMenuIDs {
			_, _ = dao.SysMenu.Ctx(ctx).Where(menuCols.Id, menuID).Unscoped().Delete()
		}
		permission.InvalidateCache()
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := g.Server(fmt.Sprintf("menu-role-controller-test-%d", port))
	s.SetAddr("127.0.0.1")
	s.SetPort(port)
	s.SetDumpRouterMap(false)
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response)
		group.Bind(menuctl.New(), rolectl.New())
	})
	if err = s.Start(); err != nil {
		t.Fatalf("启动测试服务: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })

	base := fmt.Sprintf("http://127.0.0.1:%d/api/v1", port)
	callAs := func(token, method, path string, body any) (int, map[string]any) {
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
			t.Fatalf("请求 %s %s: %v", method, path, err)
		}
		defer response.Body.Close()
		var payload map[string]any
		_ = json.NewDecoder(response.Body).Decode(&payload)
		return response.StatusCode, payload
	}
	dataMap := func(payload map[string]any) map[string]any {
		data, _ := payload["data"].(map[string]any)
		return data
	}
	requireStatus := func(label string, want int, status int, payload map[string]any) {
		t.Helper()
		if status != want {
			t.Fatalf("%s: 期望状态 %d,实际 %d %v", label, want, status, payload)
		}
	}

	// 管理员 /menus/mine 不再包含旧模板遗留的框架能力与 /demo/grid
	status, payload := callAs(adminToken, http.MethodGet, "/menus/mine", nil)
	requireStatus("管理员菜单", http.StatusOK, status, payload)
	mineRows, _ := dataMap(payload)["rows"].([]any)
	foundImportParse := false
	for _, raw := range mineRows {
		row, _ := raw.(map[string]any)
		name, _ := row["name"].(string)
		path, _ := row["path"].(string)
		if name == "框架能力" || path == "#group/框架能力" || path == "/demo/grid" || strings.HasPrefix(path, "/demo/grid#d#") {
			t.Fatalf("管理员 /menus/mine 不应包含旧模板菜单: %v", row)
		}
		if path == "/demo/import-parse" {
			foundImportParse = true
		}
	}
	if !foundImportParse {
		t.Fatalf("管理员 /menus/mine 应保留 /demo/import-parse: %v", mineRows)
	}

	// 管理员创建/更新/重排/删除菜单
	status, payload = callAs(adminToken, http.MethodPost, "/menus", map[string]any{
		"name": "管理员父菜单" + suffix, "path": "/admin-menu-parent-" + suffix, "visible": true, "type": 2,
	})
	requireStatus("管理员创建父菜单", http.StatusOK, status, payload)
	adminParentID := trackMenu(fmt.Sprint(dataMap(payload)["id"]))
	if adminParentID == "" || adminParentID == "<nil>" {
		t.Fatalf("创建父菜单未返回 id: %v", payload)
	}
	status, payload = callAs(adminToken, http.MethodPost, "/menus", map[string]any{
		"parentId": adminParentID, "name": "管理员子菜单A" + suffix, "path": "/admin-menu-child-a-" + suffix, "visible": true, "type": 2,
	})
	requireStatus("管理员创建子菜单A", http.StatusOK, status, payload)
	adminChildA := trackMenu(fmt.Sprint(dataMap(payload)["id"]))
	status, payload = callAs(adminToken, http.MethodPost, "/menus", map[string]any{
		"parentId": adminParentID, "name": "管理员子菜单B" + suffix, "path": "/admin-menu-child-b-" + suffix, "visible": true, "type": 2,
	})
	requireStatus("管理员创建子菜单B", http.StatusOK, status, payload)
	adminChildB := trackMenu(fmt.Sprint(dataMap(payload)["id"]))
	status, payload = callAs(adminToken, http.MethodPut, "/menus/"+adminParentID, map[string]any{
		"name": "管理员父菜单改" + suffix, "path": "/admin-menu-parent-" + suffix, "visible": true, "type": 2, "perm": "",
	})
	requireStatus("管理员更新父菜单", http.StatusOK, status, payload)
	status, payload = callAs(adminToken, http.MethodPut, "/menus/order", map[string]any{
		"parentId": adminParentID, "orderedIds": []string{adminChildB, adminChildA},
	})
	requireStatus("管理员重排子菜单", http.StatusOK, status, payload)
	if dataMap(payload)["updated"] != float64(2) {
		t.Fatalf("重排数量不正确: %v", payload)
	}
	status, payload = callAs(adminToken, http.MethodDelete, "/menus/"+adminChildB, nil)
	requireStatus("管理员删除子菜单B", http.StatusOK, status, payload)
	status, payload = callAs(adminToken, http.MethodDelete, "/menus/"+adminChildA, nil)
	requireStatus("管理员删除子菜单A", http.StatusOK, status, payload)
	status, payload = callAs(adminToken, http.MethodDelete, "/menus/"+adminParentID, nil)
	requireStatus("管理员删除父菜单", http.StatusOK, status, payload)

	// 仅页面权限的用户:可 GET /menus,写操作全部 403
	status, payload = callAs(adminToken, http.MethodPut, "/roles/"+viewerRoleID+"/menus", map[string]any{
		"menuIds": []string{pageMenuID},
	})
	requireStatus("授权页面菜单", http.StatusOK, status, payload)
	status, payload = callAs(viewerToken, http.MethodGet, "/menus", nil)
	requireStatus("只读用户 GET /menus", http.StatusOK, status, payload)
	status, payload = callAs(viewerToken, http.MethodPost, "/menus", map[string]any{
		"name": "越权新增" + suffix, "path": "/viewer-forbidden-" + suffix, "visible": true, "type": 2,
	})
	requireStatus("只读用户 POST /menus 应 403", http.StatusForbidden, status, payload)
	status, payload = callAs(viewerToken, http.MethodPut, "/menus/"+pageMenuID, map[string]any{
		"name": "越权修改" + suffix, "path": "/settings/menus", "visible": true, "type": 2,
	})
	requireStatus("只读用户 PUT /menus 应 403", http.StatusForbidden, status, payload)
	status, payload = callAs(viewerToken, http.MethodDelete, "/menus/"+pageMenuID, nil)
	requireStatus("只读用户 DELETE /menus 应 403", http.StatusForbidden, status, payload)
	status, payload = callAs(viewerToken, http.MethodPut, "/menus/order", map[string]any{
		"parentId": adminParentID, "orderedIds": []string{adminChildA, adminChildB},
	})
	requireStatus("只读用户 PUT /menus/order 应 403", http.StatusForbidden, status, payload)

	// 授予按钮权限后对应操作成功
	status, payload = callAs(adminToken, http.MethodPut, "/roles/"+viewerRoleID+"/menus", map[string]any{
		"menuIds": []string{pageMenuID, buttonIDs["sys:menu:add"]},
	})
	requireStatus("授予新增按钮权限", http.StatusOK, status, payload)
	status, payload = callAs(viewerToken, http.MethodPost, "/menus", map[string]any{
		"name": "按钮新增父菜单" + suffix, "path": "/viewer-parent-" + suffix, "visible": true, "type": 2,
	})
	requireStatus("授予 add 后新增成功", http.StatusOK, status, payload)
	viewerParentID := trackMenu(fmt.Sprint(dataMap(payload)["id"]))
	// 未授予 edit/sort/remove 时仍拒绝
	status, payload = callAs(viewerToken, http.MethodPut, "/menus/"+viewerParentID, map[string]any{
		"name": "按钮修改父菜单" + suffix, "path": "/viewer-parent-" + suffix, "visible": true, "type": 2,
	})
	requireStatus("未授予 edit 仍 403", http.StatusForbidden, status, payload)
	status, payload = callAs(viewerToken, http.MethodDelete, "/menus/"+viewerParentID, nil)
	requireStatus("未授予 remove 仍 403", http.StatusForbidden, status, payload)

	status, payload = callAs(adminToken, http.MethodPut, "/roles/"+viewerRoleID+"/menus", map[string]any{
		"menuIds": []string{pageMenuID, buttonIDs["sys:menu:add"], buttonIDs["sys:menu:edit"], buttonIDs["sys:menu:remove"], buttonIDs["sys:menu:sort"]},
	})
	requireStatus("授予全部菜单按钮权限", http.StatusOK, status, payload)
	status, payload = callAs(viewerToken, http.MethodPost, "/menus", map[string]any{
		"parentId": viewerParentID, "name": "按钮子菜单1" + suffix, "path": "/viewer-child-1-" + suffix, "visible": true, "type": 2,
	})
	requireStatus("新增子菜单1", http.StatusOK, status, payload)
	viewerChild1 := trackMenu(fmt.Sprint(dataMap(payload)["id"]))
	status, payload = callAs(viewerToken, http.MethodPost, "/menus", map[string]any{
		"parentId": viewerParentID, "name": "按钮子菜单2" + suffix, "path": "/viewer-child-2-" + suffix, "visible": true, "type": 2,
	})
	requireStatus("新增子菜单2", http.StatusOK, status, payload)
	viewerChild2 := trackMenu(fmt.Sprint(dataMap(payload)["id"]))
	status, payload = callAs(viewerToken, http.MethodPut, "/menus/order", map[string]any{
		"parentId": viewerParentID, "orderedIds": []string{viewerChild2, viewerChild1},
	})
	requireStatus("授予 sort 后重排成功", http.StatusOK, status, payload)
	status, payload = callAs(viewerToken, http.MethodPut, "/menus/"+viewerChild1, map[string]any{
		"name": "按钮子菜单1改" + suffix, "path": "/viewer-child-1-" + suffix, "visible": true, "type": 2,
		"perm": "test:viewer:edit",
	})
	requireStatus("授予 edit 后修改成功", http.StatusOK, status, payload)
	status, payload = callAs(viewerToken, http.MethodDelete, "/menus/"+viewerChild2, nil)
	requireStatus("授予 remove 后删除子菜单成功", http.StatusOK, status, payload)
	status, payload = callAs(viewerToken, http.MethodDelete, "/menus/"+viewerChild1, nil)
	requireStatus("删除子菜单1成功", http.StatusOK, status, payload)
	status, payload = callAs(viewerToken, http.MethodDelete, "/menus/"+viewerParentID, nil)
	requireStatus("删除父菜单成功", http.StatusOK, status, payload)

	// 角色菜单授权 PUT /roles/{id}/menus 写入 p 规则并使新用户 /menus/mine 立即可见(缓存失效)
	status, payload = callAs(grantToken, http.MethodGet, "/menus/mine", nil)
	requireStatus("授权前 grantUser 菜单", http.StatusOK, status, payload)
	if rows, _ := dataMap(payload)["rows"].([]any); len(rows) != 0 {
		t.Fatalf("授权前不应看到菜单: %v", payload)
	}
	status, payload = callAs(adminToken, http.MethodPost, "/menus", map[string]any{
		"name": "授权即时可见菜单" + suffix, "path": "/grant-visible-" + suffix, "visible": true, "type": 2,
		"perm": "test:grantvisible:p" + suffix,
	})
	requireStatus("创建授权菜单", http.StatusOK, status, payload)
	grantMenuID := trackMenu(fmt.Sprint(dataMap(payload)["id"]))
	status, payload = callAs(adminToken, http.MethodPut, "/roles/"+grantRoleID+"/menus", map[string]any{
		"menuIds": []string{grantMenuID},
	})
	requireStatus("PUT 角色菜单授权", http.StatusOK, status, payload)
	if dataMap(payload)["count"] != float64(1) {
		t.Fatalf("角色授权数量不正确: %v", payload)
	}
	policyCols := dao.SysCasbinRule.Columns()
	policyCount, err := dao.SysCasbinRule.Ctx(ctx).
		Where(policyCols.Ptype, "p").
		Where(policyCols.V0, "role:"+grantRoleID).
		Where(policyCols.V1, "menu:"+grantMenuID).
		Count()
	if err != nil || policyCount != 1 {
		t.Fatalf("角色菜单授权应写入 p 规则: count=%d err=%v", policyCount, err)
	}
	status, payload = callAs(grantToken, http.MethodGet, "/menus/mine", nil)
	requireStatus("授权后 grantUser 菜单", http.StatusOK, status, payload)
	grantRows, _ := dataMap(payload)["rows"].([]any)
	grantVisible := false
	for _, raw := range grantRows {
		row, _ := raw.(map[string]any)
		if row["id"] == grantMenuID {
			grantVisible = true
		}
	}
	if !grantVisible {
		t.Fatalf("授权后 /menus/mine 应立即可见新菜单: %v", payload)
	}
	grantPerms, _ := dataMap(payload)["perms"].([]any)
	hasGrantPerm := false
	for _, raw := range grantPerms {
		if raw == "test:grantvisible:p"+suffix {
			hasGrantPerm = true
		}
	}
	if !hasGrantPerm {
		t.Fatalf("授权后 /menus/mine 应包含菜单权限码: %v", payload)
	}

	// 角色菜单授权拒绝未知/已删菜单 id
	status, payload = callAs(adminToken, http.MethodPut, "/roles/"+grantRoleID+"/menus", map[string]any{
		"menuIds": []string{ids.New()},
	})
	requireStatus("授权未知菜单应 400", http.StatusBadRequest, status, payload)

	// 管理员角色只读/保护:改名、停用、删除、改菜单授权都拒绝
	adminRoleName := "系统管理员"
	status, payload = callAs(adminToken, http.MethodPut, "/roles/"+adminRoleID, map[string]any{
		"name": adminRoleName + "改", "sort": 0, "status": 1,
	})
	requireStatus("管理员角色改名应 400", http.StatusBadRequest, status, payload)
	status, payload = callAs(adminToken, http.MethodPut, "/roles/"+adminRoleID, map[string]any{
		"name": adminRoleName, "sort": 0, "status": 0,
	})
	requireStatus("管理员角色停用应 400", http.StatusBadRequest, status, payload)
	status, payload = callAs(adminToken, http.MethodDelete, "/roles?ids="+adminRoleID, nil)
	requireStatus("删除管理员角色应 400", http.StatusBadRequest, status, payload)
	status, payload = callAs(adminToken, http.MethodPut, "/roles/"+adminRoleID+"/menus", map[string]any{
		"menuIds": []string{grantMenuID},
	})
	requireStatus("修改管理员角色菜单授权应 400", http.StatusBadRequest, status, payload)

}
