package controller_test

import (
	"bytes"
	"context"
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
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	authctl "stacktpl/server/internal/controller/auth"
	datascopectl "stacktpl/server/internal/controller/datascope"
	dictctl "stacktpl/server/internal/controller/dict"
	filectl "stacktpl/server/internal/controller/file"
	logctl "stacktpl/server/internal/controller/log"
	noticectl "stacktpl/server/internal/controller/notice"
	noticetemplatetpl "stacktpl/server/internal/controller/noticetemplate"
	paractl "stacktpl/server/internal/controller/para"
	schedulerctl "stacktpl/server/internal/controller/scheduler"
	tagctl "stacktpl/server/internal/controller/tag"
	taskctl "stacktpl/server/internal/controller/task"
	userctl "stacktpl/server/internal/controller/user"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/library/storage"
	"stacktpl/server/internal/middleware"
	"stacktpl/server/internal/model/do"
)

func TestSettingsControllers(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过控制器集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	roleID := ids.New()
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "控制器测试", Email: "controller-" + userID + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	if _, err = dao.SysRole.Ctx(ctx).Data(do.SysRole{
		Id: roleID, Name: "控制器角色" + userID, Sort: 98, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入角色: %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ids.New(), Ptype: "g", V0: "user:" + userID, V1: "role:" + roleID, V2: "",
	}).Insert(); err != nil {
		t.Fatalf("插入角色关系: %v", err)
	}
	// 管理员角色用于权限旁路
	roleCols := dao.SysRole.Columns()
	adminRoleID, err := dao.SysRole.Ctx(ctx).Where(roleCols.Name, "系统管理员").WhereNull(roleCols.DeletedAt).Value(roleCols.Id)
	if err != nil || adminRoleID.IsNil() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ids.New(), Ptype: "g", V0: "user:" + userID, V1: "role:" + adminRoleID.String(), V2: "",
	}).Insert(); err != nil {
		t.Fatalf("授予管理员角色: %v", err)
	}
	token, _, err := session.CreateSession(ctx, userID, "127.0.0.1", "test")
	if err != nil {
		t.Fatalf("创建会话: %v", err)
	}
	t.Cleanup(func() {
		policyCols := dao.SysDataPolicy.Columns()
		_, _ = dao.SysDataPolicy.Ctx(ctx).Where(policyCols.Subject, "user:"+userID).Unscoped().Delete()
		pluginCols := dao.SysDataPlugin.Columns()
		_, _ = dao.SysDataPlugin.Ctx(ctx).WhereLike(pluginCols.PluginKey, "ctl_scope_%").Unscoped().Delete()
		ruleCols := dao.SysCasbinRule.Columns()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(ruleCols.V0, "user:"+userID).Unscoped().Delete()
		deliveryCols := dao.SysNotificationDelivery.Columns()
		_, _ = dao.SysNotificationDelivery.Ctx(ctx).Where(deliveryCols.RecipientId, userID).Unscoped().Delete()
		notificationCols := dao.SysNotification.Columns()
		_, _ = dao.SysNotification.Ctx(ctx).Where(notificationCols.OperatorId, userID).Unscoped().Delete()
		fileCols := dao.SysFile.Columns()
		_, _ = dao.SysFile.Ctx(ctx).Where(fileCols.CreatedBy, userID).Unscoped().Delete()
		_, _ = dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, roleID).Unscoped().Delete()
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	s := ghttp.GetServer(fmt.Sprintf("settings-controller-test-%d", port))
	s.SetAddr("127.0.0.1")
	s.SetPort(port)
	s.SetDumpRouterMap(false)
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response)
		group.Bind(authctl.New(), dictctl.New(), paractl.New(), tagctl.New(), logctl.New(), datascopectl.New(), schedulerctl.New(), userctl.New(), filectl.New(), noticectl.New(), noticetemplatetpl.New(), taskctl.New())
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
		var payload map[string]any
		_ = json.NewDecoder(response.Body).Decode(&payload)
		return response.StatusCode, payload
	}

	for _, path := range []string{"/dicts", "/dicts/options", "/dicts/report-options", "/dicts/common_bool", "/params", "/tags", "/logs", "/data-scope/resources", "/data-scope/plugins", "/data-scope/policies", "/data-plugins", "/scheduler/jobs", "/files", "/files/all", "/notices", "/task-workflows", "/tasks", "/task-actions/badge"} {
		if status, payload := call(http.MethodGet, path, nil); status != http.StatusOK {
			t.Fatalf("GET %s: %d %v", path, status, payload)
		}
	}
	previewPath := "/tasks/reminder-rule/preview?cadence=daily&time=09:00&daysBefore=10&channels=in_app&dueAt=2030-01-01T18:00:00%2B08:00"
	if status, payload := call(http.MethodGet, previewPath, nil); status != http.StatusOK {
		t.Fatalf("提醒规则预览: %d %v", status, payload)
	}
	if status, _ := call(http.MethodGet, "/tasks/reminder-rule/preview?cadence=daily&time=09:00&daysBefore=10&dueAt=not-a-date", nil); status != http.StatusBadRequest {
		t.Fatalf("非法截止时间应 400,得到 %d", status)
	}
	if status, payload := call(http.MethodGet, "/users?page=1&pageSize=5", nil); status == http.StatusOK {
		data, _ := payload["data"].(map[string]any)
		if _, ok := data["rows"]; !ok {
			t.Fatalf("用户分页应返回 rows: %v", payload)
		}
		if data["page"] != float64(1) || data["pageSize"] != float64(5) {
			t.Fatalf("用户分页页码不正确: %v", data)
		}
	}
	if status, _ := call(http.MethodGet, "/data-scope/preview?resource=sys_role", nil); status != http.StatusNotFound {
		t.Fatalf("系统表预览应 404,得到 %d", status)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	jobID := ids.New()
	scheduleCols := dao.SysScheduledJob.Columns()
	executionCols := dao.SysJobExecution.Columns()
	t.Cleanup(func() {
		_, _ = dao.SysJobExecution.Ctx(ctx).Where(executionCols.JobId, jobID).Unscoped().Delete()
		_, _ = dao.SysScheduledJob.Ctx(ctx).Where(scheduleCols.Id, jobID).Unscoped().Delete()
	})
	if _, err = dao.SysScheduledJob.Ctx(ctx).Data(do.SysScheduledJob{
		Id: jobID, Name: "ctl-scheduler-" + suffix, Handler: "ctl.unknown", IntervalSeconds: 60,
		Status: 1, NextRunAt: gtime.Now(), TimeoutSeconds: 5, MaxAttempts: 2,
		RetryDelaySeconds: 1, Timezone: "UTC", CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入调度任务: %v", err)
	}
	dictCode := "ctl_dict_" + suffix
	if status, payload := call(http.MethodPost, "/dicts", map[string]any{
		"code": dictCode, "name": "控制器字典", "status": 1,
		"items": []map[string]string{{"label": "甲", "value": "a"}},
	}); status != http.StatusOK {
		t.Fatalf("创建字典: %d %v", status, payload)
	}
	if status, payload := call(http.MethodGet, "/dicts/"+dictCode, nil); status != http.StatusOK {
		t.Fatalf("按编码读取字典: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok || data["code"] != dictCode {
		t.Fatalf("按编码读取字典响应不正确: %v", payload)
	}
	if status, payload := call(http.MethodGet, "/dicts/options", nil); status != http.StatusOK {
		t.Fatalf("字典下拉选项: %d %v", status, payload)
	}
	if status, payload := call(http.MethodGet, "/dicts/report-options", nil); status != http.StatusOK {
		t.Fatalf("填报字典候选: %d %v", status, payload)
	}
	importDictCode := "ctl_dict_import_" + suffix
	if status, payload := call(http.MethodPost, "/dicts/import", map[string]any{
		"rows": []map[string]string{
			{"code": importDictCode, "name": "导入字典", "label": "一", "value": "1"},
			{"code": importDictCode, "label": "一重复", "value": "1"},
		},
	}); status != http.StatusOK {
		t.Fatalf("导入字典: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok || data["created"] != float64(1) {
		t.Fatalf("导入字典响应不正确: %v", payload)
	}
	if status, payload := call(http.MethodPut, "/dicts/"+dictCode, map[string]any{
		"name": "控制器字典改", "status": 0, "items": []map[string]string{{"label": "乙", "value": "b"}},
	}); status != http.StatusOK {
		t.Fatalf("更新字典: %d %v", status, payload)
	}
	if status, payload := call(http.MethodDelete, "/dicts?codes="+dictCode+","+importDictCode, nil); status != http.StatusOK {
		t.Fatalf("删除字典: %d %v", status, payload)
	}

	key := "ctl.para." + suffix
	if status, payload := call(http.MethodPost, "/params", map[string]any{
		"key": key, "value": "true", "type": 2, "group": "控制器",
	}); status != http.StatusOK {
		t.Fatalf("创建参数: %d %v", status, payload)
	}
	if status, payload := call(http.MethodGet, "/params/"+key, nil); status != http.StatusOK {
		t.Fatalf("按键读取参数: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok || data["value"] != "true" {
		t.Fatalf("按读取参数响应不正确: %v", payload)
	}
	importParaKey := "ctl.import.para." + suffix
	if status, payload := call(http.MethodPost, "/params/import", map[string]any{
		"rows": []map[string]string{{"key": importParaKey, "value": "3", "type": "整数", "group": "导入"}},
	}); status != http.StatusOK {
		t.Fatalf("导入参数: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok || data["created"] != float64(1) {
		t.Fatalf("导入参数响应不正确: %v", payload)
	}
	if status, payload := call(http.MethodPatch, "/params/"+key, map[string]any{
		"value": "false", "editable": 1,
	}); status != http.StatusOK {
		t.Fatalf("更新参数: %d %v", status, payload)
	}
	if status, payload := call(http.MethodDelete, "/params?keys="+key+","+importParaKey, nil); status != http.StatusOK {
		t.Fatalf("删除参数: %d %v", status, payload)
	}

	pluginKey := "ctl_scope_" + suffix
	if status, payload := call(http.MethodPost, "/data-plugins", map[string]any{
		"pluginKey": pluginKey, "label": "控制器值域",
		"outputValues": []map[string]string{{"key": "dept_id", "value": "missing"}}, "status": 1,
	}); status != http.StatusOK {
		t.Fatalf("创建值域插件: %d %v", status, payload)
	} else if status, payload := call(http.MethodGet, "/data-plugins/"+pluginKey+"/evaluation", nil); status != http.StatusOK {
		t.Fatalf("试跑值域插件: %d %v", status, payload)
	}
	ruleID := ""
	if status, payload := call(http.MethodPost, "/data-scope/policies", map[string]any{
		"subject": "user:" + userID, "resource": "sys_dept", "column": "id",
		"valueKey": "dept_id", "pluginKey": pluginKey, "status": 1,
	}); status != http.StatusOK {
		t.Fatalf("创建数据范围规则: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); ok {
		ruleID, _ = data["id"].(string)
	}
	if ruleID == "" {
		t.Fatal("创建数据范围规则未返回 id")
	}
	if status, payload := call(http.MethodPatch, "/data-scope/policies/"+ruleID, map[string]any{"remark": "控制器测试"}); status != http.StatusOK {
		t.Fatalf("修改数据范围规则: %d %v", status, payload)
	}
	if status, payload := call(http.MethodGet, "/data-scope/preview?resource=demo_grid&sampleLimit=5", nil); status != http.StatusOK {
		t.Fatalf("数据范围预览: %d %v", status, payload)
	}
	otherUser, _ := dao.SysUser.Ctx(ctx).WhereNot(dao.SysUser.Columns().Id, userID).Value(dao.SysUser.Columns().Id)
	if !otherUser.IsNil() {
		if status, payload := call(http.MethodGet, "/data-scope/preview?resource=demo_grid&userId="+otherUser.String()+"&sampleLimit=7", nil); status != http.StatusOK {
			t.Fatalf("换人预览: %d %v", status, payload)
		}
	}
	if status, payload := call(http.MethodDelete, "/data-scope/policies?ids="+ruleID, nil); status != http.StatusOK {
		t.Fatalf("删除数据范围规则: %d %v", status, payload)
	}
	if status, payload := call(http.MethodDelete, "/data-plugins?pluginKeys="+pluginKey+"&force=true", nil); status != http.StatusOK {
		t.Fatalf("删除值域插件: %d %v", status, payload)
	}
	if status, payload := call(http.MethodGet, "/scheduler/jobs/"+jobID+"/executions?limit=5", nil); status != http.StatusOK {
		t.Fatalf("调度执行记录: %d %v", status, payload)
	}
	if status, payload := call(http.MethodPut, "/scheduler/jobs/"+jobID+"/schedule", map[string]any{
		"mode": "interval", "intervalSeconds": 300, "timezone": "UTC",
	}); status != http.StatusOK {
		t.Fatalf("修改调度计划: %d %v", status, payload)
	}
	if status, payload := call(http.MethodPut, "/scheduler/jobs/"+jobID+"/enabled", map[string]any{"enabled": false}); status != http.StatusOK {
		t.Fatalf("停用调度: %d %v", status, payload)
	}
	if status, payload := call(http.MethodPost, "/scheduler/jobs/"+jobID+"/executions", nil); status != http.StatusPreconditionFailed {
		t.Fatalf("停用后触发应 412: %d %v", status, payload)
	}
	if status, payload := call(http.MethodPut, "/scheduler/jobs/"+jobID+"/enabled", map[string]any{"enabled": true}); status != http.StatusOK {
		t.Fatalf("启用调度: %d %v", status, payload)
	}
	if status, payload := call(http.MethodPost, "/scheduler/jobs/"+jobID+"/executions", nil); status != http.StatusAccepted {
		t.Fatalf("触发调度: %d %v", status, payload)
	}

	enumKey := "ctl.enum." + suffix
	if status, payload := call(http.MethodPost, "/params", map[string]any{
		"key": enumKey, "value": "a", "type": 5,
		"options": map[string]any{"source": "custom", "values": []map[string]string{{"label": "A", "value": "a"}}},
	}); status != http.StatusOK {
		t.Fatalf("创建下拉参数: %d %v", status, payload)
	}
	if status, payload := call(http.MethodPatch, "/params/"+enumKey, map[string]any{
		"value": "b", "options": map[string]any{"source": "custom", "values": []map[string]string{{"label": "A", "value": "a"}}},
	}); status != http.StatusBadRequest {
		t.Fatalf("枚举外值应 400: %d %v", status, payload)
	}
	if status, payload := call(http.MethodDelete, "/params?keys="+enumKey, nil); status != http.StatusOK {
		t.Fatalf("删除下拉参数: %d %v", status, payload)
	}

	rootID := ""
	childID := ""
	if status, payload := call(http.MethodPost, "/tags", map[string]any{"label": "控制器维度" + suffix}); status != http.StatusOK {
		t.Fatalf("创建维度: %d %v", status, payload)
	} else {
		rootID = payload["data"].(map[string]any)["id"].(string)
	}
	if status, payload := call(http.MethodPost, "/tags", map[string]any{"parentId": rootID, "label": "控制器标签" + suffix}); status != http.StatusOK {
		t.Fatalf("创建标签: %d %v", status, payload)
	} else {
		childID = payload["data"].(map[string]any)["id"].(string)
	}
	if status, payload := call(http.MethodPut, "/tags/"+childID, map[string]any{"label": "控制器标签改" + suffix, "value": "v2"}); status != http.StatusOK {
		t.Fatalf("修改标签: %d %v", status, payload)
	}
	if status, payload := call(http.MethodPut, "/tags/"+childID+"/move", map[string]any{
		"parentId": rootID, "orderedIds": []string{childID},
	}); status != http.StatusOK {
		t.Fatalf("移动标签: %d %v", status, payload)
	}
	if status, payload := call(http.MethodDelete, "/tags/"+rootID, nil); status != http.StatusOK {
		t.Fatalf("删除标签: %d %v", status, payload)
	}

	if status, payload := call(http.MethodGet, "/logs?keyword=none&page=1&pageSize=5", nil); status != http.StatusOK {
		t.Fatalf("审计日志筛选: %d %v", status, payload)
	}
	if status, _ := call(http.MethodGet, "/logs?status=2", nil); status != http.StatusBadRequest {
		t.Fatalf("审计日志非法状态应 400: %d", status)
	}

	tplCode := "ctl_tpl_" + suffix
	noticeTemplateID := ""
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_notice_template WHERE code LIKE ?", tplCode+"%")
	})
	if status, payload := call(http.MethodPost, "/notice-templates", map[string]any{
		"code": tplCode, "name": "控制器模板", "title": "通知标题", "body": "正文",
		"path": "/notices", "level": "info", "status": 1,
	}); status != http.StatusOK {
		t.Fatalf("创建通知模板: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok {
		t.Fatalf("创建通知模板响应不正确: %v", payload)
	} else {
		noticeTemplateID, _ = data["id"].(string)
	}
	if noticeTemplateID == "" {
		t.Fatal("创建通知模板未返回 id")
	}
	if status, payload := call(http.MethodPut, "/notice-templates/"+noticeTemplateID, map[string]any{
		"code": tplCode, "name": "控制器模板改", "title": "新标题", "level": "warn", "status": 1,
	}); status != http.StatusOK {
		t.Fatalf("编辑通知模板: %d %v", status, payload)
	}
	if status, payload := call(http.MethodGet, "/notice-templates?keyword="+tplCode+"&status=1", nil); status != http.StatusOK {
		t.Fatalf("通知模板列表: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok {
		t.Fatalf("通知模板列表响应不正确: %v", payload)
	} else if rows, ok := data["rows"].([]any); !ok || len(rows) != 1 {
		t.Fatalf("通知模板列表缺少行: %v", payload)
	}
	if status, _ := call(http.MethodPost, "/notice-templates", map[string]any{
		"code": "1bad", "name": "坏模板", "title": "标题", "level": "info",
	}); status != http.StatusBadRequest {
		t.Fatalf("非法通知模板编码应 400: %d", status)
	}
	if status, payload := call(http.MethodDelete, "/notice-templates/"+noticeTemplateID, nil); status != http.StatusOK {
		t.Fatalf("删除通知模板: %d %v", status, payload)
	}

	if storageClient, storageErr := storage.Get(); storageErr == nil {
		storageCfg := storageClient.Config()
		conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", storageCfg.Endpoint, storageCfg.Port), time.Second)
		if dialErr == nil {
			_ = conn.Close()
			body := []byte("controller upload")
			fileName := "controller-" + suffix + ".txt"
			if status, payload := call(http.MethodPost, "/files/presign", map[string]any{
				"name": fileName, "size": len(body), "kind": "private",
			}); status != http.StatusOK {
				t.Fatalf("文件 presign: %d %v", status, payload)
			} else if data, ok := payload["data"].(map[string]any); ok {
				uploadURL, _ := data["uploadUrl"].(string)
				bucket, _ := data["bucket"].(string)
				objectKey, _ := data["objectKey"].(string)
				req, _ := http.NewRequest(http.MethodPut, uploadURL, bytes.NewReader(body))
				req.Header.Set("Content-Type", "text/plain")
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatalf("文件直传: %v", err)
				}
				resp.Body.Close()
				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					t.Fatalf("文件直传状态: %d", resp.StatusCode)
				}
				if status, payload := call(http.MethodPost, "/files/confirm", map[string]any{
					"bucket": bucket, "objectKey": objectKey,
				}); status != http.StatusOK {
					t.Fatalf("文件 confirm: %d %v", status, payload)
				} else if row, ok := payload["data"].(map[string]any); ok {
					fileID, _ := row["id"].(string)
					if fileID == "" {
						t.Fatal("文件 confirm 未返回 id")
					}
					if status, payload := call(http.MethodGet, "/files/"+fileID+"/url", nil); status != http.StatusOK {
						t.Fatalf("文件 url: %d %v", status, payload)
					}
					if status, payload := call(http.MethodPatch, "/files/"+fileID, map[string]any{"name": "renamed-" + fileName}); status != http.StatusOK {
						t.Fatalf("文件重命名: %d %v", status, payload)
					}
					if status, payload := call(http.MethodDelete, "/files?ids="+fileID, nil); status != http.StatusOK {
						t.Fatalf("文件删除: %d %v", status, payload)
					}
				}
			}
		}
	}

	workflowName := "控制器流程 " + suffix
	if status, payload := call(http.MethodPost, "/task-workflows", map[string]any{
		"name": workflowName, "initial": "open",
		"statuses": []map[string]any{{"value": "open", "label": "进行中"}, {"value": "done", "label": "完成", "terminal": true}},
		"edges":    []map[string]any{{"from": "open", "to": "done", "who": []string{"creator"}, "via": "action"}},
	}); status != http.StatusOK {
		t.Fatalf("创建流程模板: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); ok {
		workflowID, _ := data["id"].(string)
		if workflowID == "" {
			t.Fatal("流程模板未返回 id")
		}
		if status, payload := call(http.MethodPut, "/task-workflows/"+workflowID, map[string]any{
			"name": workflowName + "改", "initial": "open",
			"statuses": []map[string]any{{"value": "open", "label": "进行中"}, {"value": "done", "label": "完成", "terminal": true}},
			"edges":    []map[string]any{{"from": "open", "to": "done", "who": []string{"creator"}, "via": "direct"}},
		}); status != http.StatusOK {
			t.Fatalf("修改流程模板: %d %v", status, payload)
		}
		if status, payload := call(http.MethodDelete, "/task-workflows/"+workflowID, nil); status != http.StatusOK {
			t.Fatalf("删除流程模板: %d %v", status, payload)
		}
	}
	if status, payload := call(http.MethodDelete, "/task-workflows/wf-default", nil); status != http.StatusBadRequest {
		t.Fatalf("默认流程模板应拒绝删除: %d %v", status, payload)
	}

	taskParentID, taskChildID, taskFileID := ids.New(), ids.New(), ids.New()
	if _, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{
		Id: taskFileID, Bucket: "app-private", ObjectKey: "2026/12/" + taskFileID + ".txt",
		OriginName: "控制器任务附件.txt", Ext: "txt", ContentType: "text/plain", Size: 6,
		FileStatus: 1, Status: 1, CreatedBy: userID, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入任务附件: %v", err)
	}
	taskPayload, err := json.Marshal(map[string]any{
		"workflow": map[string]any{
			"name": "控制器流程", "initial": "open",
			"statuses": []map[string]any{{"value": "open", "label": "进行中"}, {"value": "done", "label": "完成", "terminal": true}},
			"edges":    []map[string]any{{"from": "open", "to": "done", "who": []string{"creator"}, "via": "direct"}},
		},
		"attachments": []string{taskFileID},
	})
	if err != nil {
		t.Fatalf("序列化任务 payload: %v", err)
	}
	for _, row := range []do.TcTask{
		{Id: taskParentID, Name: "控制器父任务", FlowStatus: "open", CreatorId: userID, Payload: string(taskPayload), Priority: 1, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now()},
		{Id: taskChildID, Name: "控制器子任务", FlowStatus: "open", CreatorId: userID, ParentId: taskParentID, Payload: string(taskPayload), Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now()},
	} {
		if _, err = dao.TcTask.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("插入任务: %v", err)
		}
	}
	t.Cleanup(func() {
		taskIDs := []string{taskParentID, taskChildID}
		_, _ = dao.TcAction.Ctx(ctx).WhereIn(dao.TcAction.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcLog.Ctx(ctx).WhereIn(dao.TcLog.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcComment.Ctx(ctx).WhereIn(dao.TcComment.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcTaskReport.Ctx(ctx).WhereIn(dao.TcTaskReport.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcMember.Ctx(ctx).WhereIn(dao.TcMember.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcAttachmentRef.Ctx(ctx).WhereIn(dao.TcAttachmentRef.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcTask.Ctx(ctx).WhereIn(dao.TcTask.Columns().Id, taskIDs).Unscoped().Delete()
	})
	if status, payload := call(http.MethodGet, "/tasks/"+taskParentID, nil); status != http.StatusOK {
		t.Fatalf("任务详情: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok {
		t.Fatalf("任务详情缺少 data: %v", payload)
	} else if task, ok := data["task"].(map[string]any); !ok || task["id"] != taskParentID {
		t.Fatalf("任务详情本体不正确: %v", data)
	} else if children, ok := data["children"].([]any); !ok || len(children) != 1 {
		t.Fatalf("任务详情子任务不正确: %v", data)
	} else if permissions, ok := data["permissions"].(map[string]any); !ok || permissions["isAdmin"] != true {
		t.Fatalf("任务详情权限不正确: %v", data)
	}
	if status, payload := call(http.MethodGet, "/tasks/"+taskParentID+"/children?page=1&pageSize=10&keyword=子任务", nil); status != http.StatusOK {
		t.Fatalf("任务子任务列表: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok || data["total"] != float64(1) {
		t.Fatalf("任务子任务列表不正确: %v", payload)
	}
	if status, payload := call(http.MethodGet, "/tasks/defaults", nil); status != http.StatusOK {
		t.Fatalf("任务默认值: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok || data["priority"] != float64(2) || data["dueAt"] == nil {
		t.Fatalf("任务默认值不正确: %v", payload)
	}
	if status, payload := call(http.MethodGet, "/tasks/"+taskParentID+"/attachments/"+taskFileID+"/url", nil); status != http.StatusNotFound {
		t.Fatalf("没有附件引用行时不应放行: %d %v", status, payload)
	}
	if _, err = dao.TcAttachmentRef.Ctx(ctx).Data(do.TcAttachmentRef{
		Id: ids.New(), TaskId: taskParentID, SourceType: "task", SourceId: taskParentID,
		FileId: taskFileID, Sort: 0, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入任务附件引用: %v", err)
	}
	if status, payload := call(http.MethodGet, "/tasks/"+taskParentID+"/attachments/"+ids.New()+"/url", nil); status != http.StatusNotFound {
		t.Fatalf("非任务附件应 404: %d %v", status, payload)
	}
	if status, payload := call(http.MethodGet, "/tasks/"+taskParentID+"/attachments/"+taskFileID+"/url", nil); status == http.StatusNotFound {
		t.Fatalf("任务附件归属校验不应拒绝: %d %v", status, payload)
	}

	noticeTitle := "控制器通知 " + suffix
	if status, payload := call(http.MethodPost, "/notices", map[string]any{
		"userIds": []string{userID}, "title": noticeTitle, "body": "正文", "path": "/notices", "level": "info",
	}); status != http.StatusOK {
		t.Fatalf("发送通知: %d %v", status, payload)
	}
	noticeDeliveryID := ""
	if status, payload := call(http.MethodGet, "/notices?limit=10", nil); status != http.StatusOK {
		t.Fatalf("通知列表: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok || data["unread"].(float64) < 1 {
		t.Fatalf("通知列表应含未读: %v", payload)
	} else if items, ok := data["items"].([]any); !ok || len(items) == 0 {
		t.Fatalf("通知列表缺少条目: %v", payload)
	} else if item, ok := items[0].(map[string]any); ok {
		noticeDeliveryID, _ = item["id"].(string)
	}
	if noticeDeliveryID == "" {
		t.Fatal("通知列表没有投递 ID")
	}
	if status, payload := call(http.MethodPost, "/notices/read", map[string]any{"id": noticeDeliveryID}); status != http.StatusOK {
		t.Fatalf("标记通知已读: %d %v", status, payload)
	}
	if status, payload := call(http.MethodPost, "/notices/read-all", nil); status != http.StatusOK {
		t.Fatalf("全部已读: %d %v", status, payload)
	}
	if status, payload := call(http.MethodGet, "/notices/history?limit=10", nil); status != http.StatusOK {
		t.Fatalf("投递记录: %d %v", status, payload)
	} else if data, ok := payload["data"].(map[string]any); !ok {
		t.Fatalf("投递记录响应不正确: %v", payload)
	} else if rows, ok := data["rows"].([]any); !ok || len(rows) == 0 {
		t.Fatalf("投递记录缺少行: %v", payload)
	} else if row, ok := rows[0].(map[string]any); ok {
		if id, _ := row["id"].(string); id != "" {
			if status, payload := call(http.MethodGet, "/notices/history/"+id+"/attempts", nil); status != http.StatusOK {
				t.Fatalf("投递尝试记录: %d %v", status, payload)
			}
		}
	}

	streamCtx, streamCancel := context.WithTimeout(context.Background(), 3*time.Second)
	streamReq, _ := http.NewRequestWithContext(streamCtx, http.MethodGet, base+"/notices/stream", nil)
	streamReq.Header.Set("X-Access-Token", token)
	streamResp, streamErr := http.DefaultClient.Do(streamReq)
	if streamErr != nil {
		streamCancel()
		t.Fatalf("通知 SSE: %v", streamErr)
	}
	streamBuf := make([]byte, 32)
	n, _ := streamResp.Body.Read(streamBuf)
	streamResp.Body.Close()
	streamCancel()
	if streamResp.StatusCode != http.StatusOK || !strings.Contains(string(streamBuf[:n]), "connected") {
		t.Fatalf("通知 SSE 首帧不正确: %d %q", streamResp.StatusCode, string(streamBuf[:n]))
	}

	if status, payload := call(http.MethodDelete, "/auth/session", nil); status != http.StatusOK {
		t.Fatalf("退出登录: %d %v", status, payload)
	}

	// 清理可能残留的标签
	tagCols := dao.SysTag.Columns()
	_, _ = dao.SysTag.Ctx(ctx).WhereLike(tagCols.Label, "%"+suffix+"%").Unscoped().Delete()
	// 失败路径:未带 token 应 401
	req, _ := http.NewRequest(http.MethodGet, base+"/dicts", nil)
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("未登录请求: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("未登录应 401,得到 %d", response.StatusCode)
	}
}
