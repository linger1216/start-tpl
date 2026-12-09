package datasystem_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/config"
	datasystemctl "stacktpl/server/internal/controller/datasystem"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/middleware"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/service/permission"
)

func TestDataSystemExcelWorkflow(t *testing.T) {
	base, tokens := startDataSystemTest(t)
	admin, member := tokens[0], tokens[1]
	request := func(token, method, path string, input any, want int) map[string]any {
		t.Helper()
		var body io.Reader
		if input != nil {
			data, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			body = bytes.NewReader(data)
		}
		req, err := http.NewRequestWithContext(t.Context(), method, base+path, body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Access-Token", token)
		res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var envelope struct {
			Code    int            `json:"code"`
			Message string         `json:"message"`
			Data    map[string]any `json:"data"`
		}
		if err = json.NewDecoder(res.Body).Decode(&envelope); err != nil || res.StatusCode != want {
			t.Fatalf("%s %s: HTTP %d, code %d, %s, %v, decode %v (want %d)", method, path, res.StatusCode, envelope.Code, envelope.Message, envelope.Data, err, want)
		}
		return envelope.Data
	}
	create := func(path string, input map[string]any) string {
		t.Helper()
		result := request(admin, http.MethodPost, path, input, http.StatusOK)
		id, ok := result["id"].(string)
		if !ok || id == "" {
			t.Fatalf("%s missing ID: %#v", path, result)
		}
		t.Cleanup(func() {
			if err := deleteDataSystemTestRow(t, path, id); err != nil {
				t.Errorf("cleanup %s: %v", path, err)
			}
		})
		return id
	}

	suffix := ids.New()[:8]
	houseType, personType := "house-"+suffix, "person-"+suffix
	// 类型是档案的容器:先建类型,再建档案。
	create("/data-subject-types", map[string]any{"code": houseType, "name": "房屋", "fields": []any{}})
	create("/data-subject-types", map[string]any{"code": personType, "name": "人员", "fields": []any{}})
	attr := func(fieldType string, lookup, editable bool, value any) map[string]any {
		return map[string]any{"type": fieldType, "lookup": lookup, "editable": editable, "value": value}
	}
	house := map[string]any{
		"subjectName": "东庭 1 幢", "subjectType": houseType,
		"attrs": map[string]any{
			"房屋编码": attr("text", true, false, "H001"),
			"门牌号":  attr("text", false, true, "12号"),
		},
	}
	houseID := create("/data-subjects", house)
	list := request(admin, http.MethodGet, "/data-subjects?subjectType="+houseType+"&page=1&pageSize=10", nil, http.StatusOK)
	if list["total"] != float64(1) || list["rows"].([]any)[0].(map[string]any)["id"] != houseID {
		t.Fatalf("unexpected subject page: %#v", list)
	}
	personID := create("/data-subjects", map[string]any{
		"subjectName": "张三", "subjectType": personType,
		"attrs": map[string]any{"手机号": attr("text", true, false, "019988232211")},
	})

	fields := []map[string]any{
		{"key": "房屋编码", "label": "房屋编码"},
		{"key": "门牌号原文", "label": "现门牌"},
		{"key": "负责人", "label": "负责人"},
		{"key": "登记日期", "label": "登记日期"},
	}
	source := map[string]any{"name": "房屋台账-" + suffix, "sourceType": "excel", "share": 0,
		"config": map[string]any{"excel": map[string]any{"sheet": "房屋", "headerRow": 1, "dataStartRow": 2}, "fields": fields}}
	sourceID := create("/data-sources", source)

	// 算子写在代码注册表里,治理步骤直接引用稳定 ID。
	trimOp, splitOp, dateOp := "trim", "split_contact", "normalize_date"
	steps := []map[string]any{
		{"operatorId": trimOp, "inputs": map[string]string{"value": "房屋编码"}, "outputs": map[string]string{"value": "房屋编码"}},
		{"operatorId": trimOp, "inputs": map[string]string{"value": "门牌号原文"}, "outputs": map[string]string{"value": "标准门牌号"}},
		{"operatorId": splitOp, "inputs": map[string]string{"value": "负责人"},
			"outputs": map[string]string{"name": "负责人姓名", "phone": "负责人手机号"}},
		{"operatorId": dateOp, "inputs": map[string]string{"value": "登记日期"}, "outputs": map[string]string{"value": "登记日期"}},
	}
	output := map[string]any{"fields": []map[string]any{
		{"key": "房屋编码", "type": "text"}, {"key": "标准门牌号", "type": "text"},
		{"key": "负责人姓名", "type": "text"}, {"key": "负责人手机号", "type": "text"}, {"key": "登记日期", "type": "date"},
	}}
	// 步骤对象与 request 提交的 JSON 同形:只存算子引用与字段绑定。
	pipeline := map[string]any{"name": "房屋治理-" + suffix, "sourceId": sourceID, "steps": steps, "output": output, "share": 1}
	pipelineID := create("/data-pipelines", pipeline)
	pipelinePath := "/data-pipelines/" + pipelineID
	mapping := func(name, target, lookup, from string, writes map[string]any) map[string]any {
		return map[string]any{"name": name, "pipelineId": pipelineID, "targetSubjectType": target,
			"mapping": map[string]any{"matchStrategies": []map[string]any{
				{"key": "A", "match": map[string]string{lookup: from}},
			}, "fieldMap": writes}}
	}
	houseMapping := create("/data-mappings", mapping("按房屋匹配", houseType, "房屋编码", "房屋编码", map[string]any{
		"门牌号": map[string]any{"from": "标准门牌号", "writeMode": "update"}, "现场负责人": map[string]any{"from": "负责人姓名", "writeMode": "fill_empty"},
	}))
	personMapping := create("/data-mappings", mapping("按负责人匹配", personType, "手机号", "负责人手机号", map[string]any{
		"最后登记日期": map[string]any{"from": "登记日期"},
	}))

	sourcePath := "/data-sources/" + sourceID
	request(member, http.MethodGet, sourcePath, nil, http.StatusNotFound)
	request(member, http.MethodGet, pipelinePath, nil, http.StatusNotFound)
	source["share"] = 1
	request(admin, http.MethodPut, sourcePath, source, http.StatusOK)
	if result := request(member, http.MethodGet, sourcePath, nil, http.StatusOK); result["canManage"] != false {
		t.Fatalf("shared config should be read-only for a non-owner: %#v", result)
	}
	request(member, http.MethodPut, sourcePath, source, http.StatusForbidden)
	result := request(member, http.MethodGet, "/data-pipelines?sourceId="+sourceID+"&page=1&pageSize=10", nil, http.StatusOK)
	if result["total"] != float64(1) {
		t.Fatalf("shared pipeline is missing: %#v", result)
	}

	ownedPipeline := request(member, http.MethodPost, "/data-pipelines", pipeline, http.StatusOK)
	ownedID := ownedPipeline["id"].(string)
	t.Cleanup(func() { _ = deleteDataSystemTestRow(t, "/data-pipelines", ownedID) })
	source["share"] = 0
	request(admin, http.MethodPut, sourcePath, source, http.StatusOK)
	request(member, http.MethodGet, pipelinePath, nil, http.StatusNotFound)
	owned := request(member, http.MethodGet, "/data-pipelines/"+ownedID, nil, http.StatusOK)
	if owned["canManage"] != true {
		t.Fatalf("revoking source reuse must preserve ownership of a dependent pipeline: %#v", owned)
	}
	request(member, http.MethodDelete, "/data-pipelines?ids="+ownedID, nil, http.StatusOK)
	source["share"] = 1
	request(admin, http.MethodPut, sourcePath, source, http.StatusOK)

	upload := map[string]any{"fileName": "房屋台账.xlsx", "fileBase64": dataSystemWorkbook(t)}
	request(member, http.MethodPost, pipelinePath+"/import-previews", upload, http.StatusForbidden)
	source["status"] = 0
	request(admin, http.MethodPut, sourcePath, source, http.StatusConflict)
	source["status"] = 1
	source["config"].(map[string]any)["fields"] = fields[1:]
	request(admin, http.MethodPut, sourcePath, source, http.StatusConflict)
	source["config"].(map[string]any)["fields"] = fields

	archive := "/data-subjects/" + houseID
	history := archive + "/field-history?fieldKey=" + url.QueryEscape("门牌号")
	preview := request(admin, http.MethodPost, pipelinePath+"/import-previews", upload, http.StatusOK)
	if preview["canConfirm"] != true || len(preview["changes"].([]any)) != 3 {
		t.Fatalf("first preview: %#v", preview)
	}
	upload["digest"] = preview["digest"]
	house["attrs"].(map[string]any)["门牌号"] = attr("text", false, true, "12号人工修订")
	request(admin, http.MethodPut, archive, house, http.StatusOK)
	request(admin, http.MethodPost, pipelinePath+"/imports", upload, http.StatusConflict)

	preview = request(admin, http.MethodPost, pipelinePath+"/import-previews", upload, http.StatusOK)
	upload["digest"] = preview["digest"]
	pipeline["name"] = "更新后的房屋治理-" + suffix
	request(admin, http.MethodPut, pipelinePath, pipeline, http.StatusOK)
	request(admin, http.MethodPost, pipelinePath+"/imports", upload, http.StatusConflict)

	preview = request(admin, http.MethodPost, pipelinePath+"/import-previews", upload, http.StatusOK)
	upload["digest"] = preview["digest"]
	committed := request(admin, http.MethodPost, pipelinePath+"/imports", upload, http.StatusOK)
	if committed["updatedSubjects"] != float64(2) || committed["updatedFields"] != float64(3) {
		t.Fatalf("unexpected writes: %#v", committed)
	}
	person := request(admin, http.MethodGet, "/data-subjects/"+personID, nil, http.StatusOK)
	if got := person["attrs"].(map[string]any)["最后登记日期"].(map[string]any)["value"]; got != "2026-12-05 00:00:00" {
		t.Fatalf("governed date: %v", got)
	}
	result = request(admin, http.MethodGet, history+"&pageSize=1", nil, http.StatusOK)
	latest := result["rows"].([]any)[0].(map[string]any)
	origin := latest["source"].(map[string]any)
	if latest["before"] != "12号人工修订" || latest["value"] != "12号A" || latest["version"] != float64(3) ||
		origin["sourceId"] != sourceID || origin["fileName"] != "房屋台账.xlsx" || origin["inputHeaders"].([]any)[0] != "现门牌" ||
		latest["actorId"] == "" || latest["updatedAt"] == "" {
		t.Fatalf("history or lineage: %#v", latest)
	}

	preview = request(admin, http.MethodPost, pipelinePath+"/import-previews", upload, http.StatusOK)
	if preview["canConfirm"] != false || len(preview["changes"].([]any)) != 0 {
		t.Fatalf("same workbook should be a no-op: %#v", preview)
	}

	house["attrs"].(map[string]any)["门牌号"] = attr("text", false, true, nil)
	request(admin, http.MethodPut, archive, house, http.StatusOK)
	result = request(admin, http.MethodGet, history+"&page=1&pageSize=1", nil, http.StatusOK)
	entry := result["rows"].([]any)[0].(map[string]any)
	if value, present := entry["value"]; !present || value != nil || entry["before"] != "12号A" {
		t.Fatalf("missing explicit null history: %#v", entry)
	}
	result = request(admin, http.MethodGet, history+"&page=4&pageSize=1", nil, http.StatusOK)
	entry = result["rows"].([]any)[0].(map[string]any)
	if entry["beforePresent"] != false || entry["value"] != "12号" {
		t.Fatalf("incorrect initial field history: %#v", entry)
	}

	request(admin, http.MethodDelete, "/data-pipelines?ids="+pipelineID, nil, http.StatusConflict)
	disabledMapping := mapping("停用的房屋映射", houseType, "房屋编码", "房屋编码", map[string]any{"门牌号": map[string]any{"from": "标准门牌号"}})
	disabledMapping["status"] = 0
	disabledMappingID := create("/data-mappings", disabledMapping)
	request(admin, http.MethodDelete, "/data-mappings?ids="+houseMapping+","+personMapping, nil, http.StatusOK)
	request(admin, http.MethodDelete, "/data-pipelines?ids="+pipelineID, nil, http.StatusConflict)
	request(admin, http.MethodDelete, "/data-mappings?ids="+disabledMappingID, nil, http.StatusOK)
	request(admin, http.MethodDelete, "/data-pipelines?ids="+pipelineID, nil, http.StatusOK)
	request(admin, http.MethodDelete, "/data-sources?ids="+sourceID, nil, http.StatusOK)
	request(admin, http.MethodDelete, "/data-subjects?ids="+houseID, nil, http.StatusOK)
	request(admin, http.MethodGet, archive, nil, http.StatusNotFound)
	deleted, err := dao.DataSubject.Ctx(t.Context()).Unscoped().Where("id", houseID).Value("deleted_at")
	if err != nil || deleted.IsNil() {
		t.Fatalf("deleted subject must retain its database row and history: %v", err)
	}
}

func startDataSystemTest(t *testing.T) (string, []string) {
	t.Helper()
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	adminRoleID, err := dao.SysRole.Ctx(ctx).Where("name", "系统管理员").Value("id")
	if err != nil || adminRoleID.IsNil() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	roleID := ids.New()
	if _, err = dao.SysRole.Ctx(ctx).Data(do.SysRole{Id: roleID, Name: "数据测试-" + roleID}).Insert(); err != nil {
		t.Fatal(err)
	}
	userIDs := []string{ids.New(), ids.New()}
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = dao.SysSession.Ctx(ctx).WhereIn("user_id", userIDs).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).WhereIn("v0", []string{"role:" + roleID, "user:" + userIDs[0], "user:" + userIDs[1]}).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where("id", roleID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).WhereIn("id", userIDs).Unscoped().Delete()
		permission.InvalidateCache()
	})
	tokens := make([]string, len(userIDs))
	for i, role := range []string{adminRoleID.String(), roleID} {
		id := userIDs[i]
		if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{Id: id, Name: "数据系统测试", Email: "datasystem-" + id + "@example.com", Status: 1}).Insert(); err != nil {
			t.Fatal(err)
		}
		if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{Id: ids.New(), Ptype: "g", V0: "user:" + id, V1: "role:" + role, V2: ""}).Insert(); err != nil {
			t.Fatal(err)
		}
		tokens[i], _, err = session.CreateSession(ctx, id, "127.0.0.1", "datasystem-test")
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, menu := range []string{"ds-menu-source", "ds-menu-pipeline", "ds-menu-mapping", "ds-menu-subject", "ds-menu-source-edit", "ds-menu-pipeline-add", "ds-menu-pipeline-remove"} {
		if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{Id: ids.New(), Ptype: "p", V0: "role:" + roleID, V1: "menu:" + menu, V2: "access"}).Insert(); err != nil {
			t.Fatal(err)
		}
	}
	permission.InvalidateCache()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	server := ghttp.GetServer(fmt.Sprintf("data-system-test-%d", port))
	server.SetAddr("127.0.0.1")
	server.SetPort(port)
	server.SetDumpRouterMap(false)
	server.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Response)
		group.Bind(datasystemctl.New())
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	return fmt.Sprintf("http://127.0.0.1:%d/api/v1", port), tokens
}

func dataSystemWorkbook(t *testing.T) string {
	t.Helper()
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "房屋"); err != nil {
		t.Fatal(err)
	}
	for cell, values := range map[string][]any{
		"A1": {"房屋编码", "现门牌", "负责人", "登记日期", "导出时间"},
		"A2": {" H001 ", " 12号A ", "张三（019988232211）", "2026-12-05", "忽略"},
	} {
		if err := book.SetSheetRow("房屋", cell, &values); err != nil {
			t.Fatal(err)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buffer.Bytes())
}

func deleteDataSystemTestRow(t *testing.T, path, id string) error {
	t.Helper()
	model := map[string]func(context.Context) *gdb.Model{
		"/data-sources": dao.DataSource.Ctx, "/data-pipelines": dao.DataPipeline.Ctx,
		"/data-mappings": dao.DataMapping.Ctx, "/data-subjects": dao.DataSubject.Ctx,
		"/data-subject-types": dao.DataSubjectType.Ctx,
	}[path]
	if model == nil {
		return fmt.Errorf("未知的测试资源路径 %s", path)
	}
	_, err := model(context.Background()).Where("id", id).Unscoped().Delete()
	return err
}
