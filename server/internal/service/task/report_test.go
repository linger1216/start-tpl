package task_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/reportspec"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
	tasksvc "stacktpl/server/internal/service/task"
)

func reportSchemaJSON(t *testing.T, id, kind string, fields []map[string]any, extra map[string]any) json.RawMessage {
	t.Helper()
	value := map[string]any{"id": id, "kind": kind, "fields": fields}
	for key, item := range extra {
		value[key] = item
	}
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("序列化填报结构: %v", err)
	}
	return body
}

func insertReportTemplate(
	t *testing.T, ctx context.Context, name, creator string, shared bool, schema json.RawMessage,
) string {
	t.Helper()
	id, err := tasksvc.CreateReportTemplate(ctx, creator, tasksvc.ReportTemplateInput{
		Name: name, Payload: schema, Shared: shared,
	})
	if err != nil {
		t.Fatalf("创建填报模板: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.TcReportTemplate.Ctx(ctx).
			Where(dao.TcReportTemplate.Columns().Id, id).Unscoped().Delete()
	})
	return id
}

func grantReportAdmin(t *testing.T, ctx context.Context, userID string) {
	t.Helper()
	roleCols := dao.SysRole.Columns()
	adminRoleID, err := dao.SysRole.Ctx(ctx).Where(roleCols.Name, "系统管理员").Value(roleCols.Id)
	if err != nil || adminRoleID.IsNil() {
		t.Skip("未配置系统管理员角色")
	}
	ruleID := ids.New()
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ruleID, Ptype: "g", V0: "user:" + userID, V1: "role:" + adminRoleID.String(), V2: "",
	}).Insert(); err != nil {
		t.Fatalf("授予管理员角色: %v", err)
	}
	permission.InvalidateCache()
	t.Cleanup(func() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).
			Where(dao.SysCasbinRule.Columns().Id, ruleID).Unscoped().Delete()
		permission.InvalidateCache()
	})
}

func insertReportBoundTask(
	t *testing.T, ctx context.Context, id, name, parentID, creatorID, executorID string,
	schema map[string]any, reportID string, parentParticipates bool,
) {
	t.Helper()
	binding := map[string]any{"reportId": reportID, "schema": schema}
	if parentParticipates {
		binding["parentParticipates"] = true
	}
	payload := marshalTaskPayload(t, map[string]any{
		"workflow": workflowPayload(),
		"report":   binding,
	})
	insertTaskRow(t, ctx, id, name, parentID, creatorID, executorID, "open", payload, nil, nil)
}

func insertReportDraftRow(t *testing.T, ctx context.Context, taskID, draft string) {
	t.Helper()
	now := gtime.Now()
	if _, err := dao.TcTaskReport.Ctx(ctx).Data(do.TcTaskReport{
		Id: ids.New(), TaskId: taskID, Draft: draft, Revision: 0, Status: 1,
		CreatedAt: now, UpdatedAt: now,
	}).Insert(); err != nil {
		t.Fatalf("写入填报草稿: %v", err)
	}
}

func loadReportEntity(t *testing.T, ctx context.Context, taskID string) entity.TcTaskReport {
	t.Helper()
	record, err := dao.TcTaskReport.Ctx(ctx).
		Where(dao.TcTaskReport.Columns().TaskId, taskID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取填报行: %v", err)
	}
	var row entity.TcTaskReport
	if err = record.Struct(&row); err != nil {
		t.Fatalf("解析填报行: %v", err)
	}
	return row
}

func reportDraftRegions(t *testing.T, raw string) []string {
	t.Helper()
	var rows []map[string]any
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		t.Fatalf("解析草稿: %s %v", raw, err)
	}
	regions := make([]string, 0, len(rows))
	for _, row := range rows {
		if region, ok := row["region"].(string); ok {
			regions = append(regions, region)
		}
	}
	return regions
}

func reportTemplateRowsByID(rows []tasksvc.ReportTemplateRow) map[string]*tasksvc.ReportTemplateRow {
	out := make(map[string]*tasksvc.ReportTemplateRow, len(rows))
	for index := range rows {
		out[rows[index].Id] = &rows[index]
	}
	return out
}

func TestReportTemplateVisibilityAndManage(t *testing.T) {
	ctx := taskTestContext(t)
	owner := insertTaskUser(t, ctx, "模板创建人")
	other := insertTaskUser(t, ctx, "模板他人")
	admin := insertTaskUser(t, ctx, "模板管理员")
	grantReportAdmin(t, ctx, admin)

	objectSchema := reportSchemaJSON(t, "templateObject", "OBJECT", []map[string]any{
		{"id": "name", "label": "姓名", "type": "text", "required": true},
	}, nil)
	sharedID := insertReportTemplate(t, ctx, "共享模板", owner, true, objectSchema)
	privateID := insertReportTemplate(t, ctx, "私有模板", owner, false, objectSchema)

	ownerRows, err := tasksvc.ListReportTemplates(ctx, owner)
	if err != nil {
		t.Fatalf("创建人列表: %v", err)
	}
	ownerByID := reportTemplateRowsByID(ownerRows)
	if ownerByID[sharedID] == nil || ownerByID[privateID] == nil ||
		!ownerByID[sharedID].CanManage || !ownerByID[privateID].CanManage {
		t.Fatalf("创建人应看到并可管理自己的模板: %+v", ownerRows)
	}
	otherRows, err := tasksvc.ListReportTemplates(ctx, other)
	if err != nil {
		t.Fatalf("他人列表: %v", err)
	}
	otherByID := reportTemplateRowsByID(otherRows)
	if otherByID[sharedID] == nil || otherByID[privateID] != nil || otherByID[sharedID].CanManage {
		t.Fatalf("他人只应看到共享模板: %+v", otherRows)
	}
	adminRows, err := tasksvc.ListReportTemplates(ctx, admin)
	if err != nil {
		t.Fatalf("管理员列表: %v", err)
	}
	adminByID := reportTemplateRowsByID(adminRows)
	if adminByID[sharedID] == nil || adminByID[privateID] == nil ||
		!adminByID[sharedID].CanManage || !adminByID[privateID].CanManage {
		t.Fatalf("管理员应看到并可管理全部模板: %+v", adminRows)
	}

	if err = tasksvc.UpdateReportTemplate(ctx, other, privateID, tasksvc.ReportTemplateUpdateInput{
		Payload: objectSchema,
	}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建人修改应 403: %v", err)
	}
	name := "共享模板改名"
	shared := false
	if err = tasksvc.UpdateReportTemplate(ctx, owner, sharedID, tasksvc.ReportTemplateUpdateInput{
		Name: &name, Payload: objectSchema, Shared: &shared,
	}); err != nil {
		t.Fatalf("创建人修改模板: %v", err)
	}
	updated, err := dao.TcReportTemplate.Ctx(ctx).
		Where(dao.TcReportTemplate.Columns().Id, sharedID).One()
	if err != nil || updated[dao.TcReportTemplate.Columns().Name].String() != name ||
		updated[dao.TcReportTemplate.Columns().Shared].Int() != 0 {
		t.Fatalf("模板修改结果不正确: %+v %v", updated, err)
	}
	if err = tasksvc.RemoveReportTemplate(ctx, other, privateID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建人删除应 403: %v", err)
	}
	if err = tasksvc.RemoveReportTemplate(ctx, owner, privateID); err != nil {
		t.Fatalf("创建人删除模板: %v", err)
	}
	deleted, err := dao.TcReportTemplate.Ctx(ctx).Unscoped().
		Where(dao.TcReportTemplate.Columns().Id, privateID).One()
	if err != nil || deleted[dao.TcReportTemplate.Columns().DeletedAt].IsNil() {
		t.Fatalf("模板应软删: %+v %v", deleted, err)
	}
}

func TestReportTemplateUpdateKeepsRulesAndItemConditions(t *testing.T) {
	ctx := taskTestContext(t)
	owner := insertTaskUser(t, ctx, "模板高级属性创建人")
	schema := reportSchemaJSON(t, "advancedSchema", "TABLE", []map[string]any{
		{
			"id": "items", "label": "明细", "type": "array",
			"itemFields": []map[string]any{
				{
					"id": "kind", "label": "类别", "type": "text", "readOnly": true,
					"requiredWhen": map[string]any{"field": "amount", "equals": 1},
				},
				{"id": "amount", "label": "数量", "type": "integer"},
			},
		},
		{"id": "start", "label": "起始", "type": "text"},
		{"id": "end", "label": "结束", "type": "text"},
	}, map[string]any{
		"rules": []map[string]any{
			{"left": "start", "op": "lte", "right": "end", "message": "起始不能晚于结束"},
		},
	})
	templateID := insertReportTemplate(t, ctx, "高级属性模板", owner, false, schema)
	if err := tasksvc.UpdateReportTemplate(ctx, owner, templateID, tasksvc.ReportTemplateUpdateInput{
		Payload: schema,
	}); err != nil {
		t.Fatalf("保存模板: %v", err)
	}
	record, err := dao.TcReportTemplate.Ctx(ctx).
		Where(dao.TcReportTemplate.Columns().Id, templateID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取模板: %v", err)
	}
	var stored struct {
		Rules []struct {
			Message string `json:"message"`
		} `json:"rules"`
		Fields []struct {
			ItemFields []struct {
				ReadOnly     bool `json:"readOnly"`
				RequiredWhen *struct {
					Field  string `json:"field"`
					Equals int    `json:"equals"`
				} `json:"requiredWhen"`
			} `json:"itemFields"`
		} `json:"fields"`
	}
	if err = json.Unmarshal([]byte(record[dao.TcReportTemplate.Columns().Payload].String()), &stored); err != nil {
		t.Fatalf("解析模板: %v", err)
	}
	if len(stored.Rules) != 1 || stored.Rules[0].Message != "起始不能晚于结束" {
		t.Fatalf("模板规则丢失: %+v", stored.Rules)
	}
	if len(stored.Fields) == 0 || len(stored.Fields[0].ItemFields) == 0 {
		t.Fatalf("元素字段丢失: %+v", stored.Fields)
	}
	item := stored.Fields[0].ItemFields[0]
	if !item.ReadOnly || item.RequiredWhen == nil ||
		item.RequiredWhen.Field != "amount" || item.RequiredWhen.Equals != 1 {
		t.Fatalf("元素字段 requiredWhen/readOnly 丢失: %+v", item)
	}
}

func TestReportTemplateRejectsDuplicateLabels(t *testing.T) {
	ctx := taskTestContext(t)
	owner := insertTaskUser(t, ctx, "重复字段名创建人")
	duplicate := reportSchemaJSON(t, "duplicateLabel", "OBJECT", []map[string]any{
		{"id": "name", "label": "姓名", "type": "text"},
		{"id": "alias", "label": " 姓名 ", "type": "text"},
	}, nil)
	if _, err := tasksvc.CreateReportTemplate(ctx, owner, tasksvc.ReportTemplateInput{
		Name: "重复字段名", Payload: duplicate,
	}); !taskBadRequest(err) {
		t.Fatalf("重复字段名创建应 400: %v", err)
	}
	valid := reportSchemaJSON(t, "validLabel", "OBJECT", []map[string]any{
		{"id": "name", "label": "姓名", "type": "text"},
		{"id": "age", "label": "年龄", "type": "integer"},
	}, nil)
	templateID := insertReportTemplate(t, ctx, "合法字段名", owner, false, valid)
	if err := tasksvc.UpdateReportTemplate(ctx, owner, templateID, tasksvc.ReportTemplateUpdateInput{
		Payload: duplicate,
	}); !taskBadRequest(err) {
		t.Fatalf("重复字段名修改应 400: %v", err)
	}
	stored, err := dao.TcReportTemplate.Ctx(ctx).
		Where(dao.TcReportTemplate.Columns().Id, templateID).One()
	if err != nil {
		t.Fatalf("读取模板: %v", err)
	}
	payload := stored[dao.TcReportTemplate.Columns().Payload].String()
	if !strings.Contains(payload, `"validLabel"`) || strings.Contains(payload, "duplicateLabel") {
		t.Fatalf("校验失败的模板不应落库: %+v", stored)
	}
}

func TestReportTemplateExcelFileConfirmation(t *testing.T) {
	ctx := taskTestContext(t)
	owner := insertTaskUser(t, ctx, "Excel 模板创建人")
	other := insertTaskUser(t, ctx, "Excel 模板他人")
	readyFile := insertOwnedExcelFile(t, ctx, "模板.xlsx", owner, excelWorkbookBytes(t, "Sheet1", [][]any{
		{"姓名", "数量"}, {"张三", 1},
	}))
	pendingFile := insertTaskFile(t, ctx, "未确认.xlsx", 0)
	otherFile := insertOwnedExcelFile(t, ctx, "他人.xlsx", other, excelWorkbookBytes(t, "Sheet1", [][]any{
		{"姓名"}, {"李四"},
	}))
	wrongSheetFile := insertOwnedExcelFile(t, ctx, "错表.xlsx", owner, excelWorkbookBytes(t, "其他", [][]any{
		{"姓名"}, {"张三"},
	}))
	brokenFile := insertOwnedExcelFile(t, ctx, "损坏.xlsx", owner, []byte("not an xlsx"))
	excelSchema := func(fileID string) json.RawMessage {
		return reportSchemaJSON(t, "excelTemplate", "EXCEL", []map[string]any{}, map[string]any{
			"excel": map[string]any{"templateFileId": fileID, "sheetName": "Sheet1", "dataStartRow": 2},
		})
	}
	templateID, err := tasksvc.CreateReportTemplate(ctx, owner, tasksvc.ReportTemplateInput{
		Name: "Excel 模板", Payload: excelSchema(readyFile),
	})
	if err != nil {
		t.Fatalf("已确认文件应可保存: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.TcReportTemplate.Ctx(ctx).
			Where(dao.TcReportTemplate.Columns().Id, templateID).Unscoped().Delete()
	})
	if _, err := tasksvc.CreateReportTemplate(ctx, owner, tasksvc.ReportTemplateInput{
		Name: "未确认", Payload: excelSchema(pendingFile),
	}); !taskBadRequest(err) {
		t.Fatalf("未确认文件应 400: %v", err)
	}
	if _, err := tasksvc.CreateReportTemplate(ctx, owner, tasksvc.ReportTemplateInput{
		Name: "他人文件", Payload: excelSchema(otherFile),
	}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("他人文件应 403: %v", err)
	}
	if _, err := tasksvc.CreateReportTemplate(ctx, owner, tasksvc.ReportTemplateInput{
		Name: "错表", Payload: excelSchema(wrongSheetFile),
	}); !taskBadRequest(err) || !strings.Contains(err.Error(), "找不到") {
		t.Fatalf("目标工作表不存在应 400: %v", err)
	}
	if _, err := tasksvc.CreateReportTemplate(ctx, owner, tasksvc.ReportTemplateInput{
		Name: "损坏", Payload: excelSchema(brokenFile),
	}); !taskBadRequest(err) {
		t.Fatalf("损坏文件应 400: %v", err)
	}
	if err := tasksvc.UpdateReportTemplate(ctx, owner, templateID, tasksvc.ReportTemplateUpdateInput{
		Payload: excelSchema(wrongSheetFile),
	}); !taskBadRequest(err) {
		t.Fatalf("修改到错表应 400: %v", err)
	}
	if err := tasksvc.UpdateReportTemplate(ctx, owner, templateID, tasksvc.ReportTemplateUpdateInput{
		Payload: excelSchema(readyFile),
	}); err != nil {
		t.Fatalf("修改到有效模板: %v", err)
	}
}

func TestSaveTaskReportDraftValidation(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "填报创建人")
	outsider := insertTaskUser(t, ctx, "填报局外人")
	fileID := insertOwnedTaskFile(t, ctx, "起草附件.txt", creator)
	otherFileID := insertOwnedTaskFile(t, ctx, "他人附件.txt", outsider)
	workflowID := insertWorkflow(t, ctx, workflowPayload())
	schema := reportSchemaJSON(t, "draftSchema", "OBJECT", []map[string]any{
		{"id": "name", "label": "姓名", "type": "text", "required": true},
		{"id": "fixed", "label": "固定值", "type": "text", "readOnly": true, "defaultValue": "fixed"},
		{"id": "files", "label": "附件", "type": "attachment"},
	}, nil)
	templateID := insertReportTemplate(t, ctx, "起草模板", creator, true, schema)
	taskID, err := tasksvc.Create(ctx, creator, "填报创建人", tasksvc.CreateInput{
		Name: "起草任务", WorkflowId: workflowID, ExecutorId: creator,
		Report: &tasksvc.ReportCreateInput{ReportId: templateID},
	})
	if err != nil {
		t.Fatalf("创建带填报任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	row := loadReportEntity(t, ctx, taskID)
	if row.Revision != 0 || !strings.Contains(row.Draft, `"fixed"`) {
		t.Fatalf("初始草稿不正确: %s", row.Draft)
	}

	validDraft := func(fileIDs []string) json.RawMessage {
		body, _ := json.Marshal(map[string]any{"name": "张三", "fixed": "fixed", "files": fileIDs})
		return body
	}
	revision, err := tasksvc.SaveTaskReportDraft(ctx, creator, taskID, tasksvc.ReportDraftInput{
		Revision: 0, Draft: validDraft([]string{fileID}),
	})
	if err != nil || revision != 1 {
		t.Fatalf("保存草稿: %d %v", revision, err)
	}
	if _, err = tasksvc.SaveTaskReportDraft(ctx, creator, taskID, tasksvc.ReportDraftInput{
		Revision: 0, Draft: validDraft([]string{fileID}),
	}); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("旧 revision 应 409: %v", err)
	}
	if _, err = tasksvc.SaveTaskReportDraft(ctx, creator, taskID, tasksvc.ReportDraftInput{
		Revision: 1,
		Draft:    json.RawMessage(`{"name":"张三","fixed":"changed","files":[]}`),
	}); !taskBadRequest(err) || !strings.Contains(err.Error(), "只读字段") {
		t.Fatalf("只读字段应 400: %v", err)
	}
	if _, err = tasksvc.SaveTaskReportDraft(ctx, creator, taskID, tasksvc.ReportDraftInput{
		Revision: 1, Draft: validDraft([]string{otherFileID}),
	}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("他人附件应 403: %v", err)
	}
	if _, err = tasksvc.SaveTaskReportDraft(ctx, creator, taskID, tasksvc.ReportDraftInput{
		Revision: 1, Draft: validDraft([]string{ids.New()}),
	}); !taskBadRequest(err) {
		t.Fatalf("不存在附件应 400: %v", err)
	}
	if _, err = tasksvc.SaveTaskReportDraft(ctx, outsider, taskID, tasksvc.ReportDraftInput{
		Revision: 1, Draft: validDraft(nil),
	}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非相关方保存应 403: %v", err)
	}
	if _, err = tasksvc.GetTaskReport(ctx, outsider, taskID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非相关方读取应 403: %v", err)
	}
}

func TestTaskReportComposeParticipationAndClear(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "汇总创建人")
	childExecutor := insertTaskUser(t, ctx, "汇总执行人")
	outsider := insertTaskUser(t, ctx, "汇总局外人")
	schema := map[string]any{
		"id": "composeSchema", "kind": "TABLE",
		"fields": []map[string]any{
			{"id": "region", "label": "区域", "type": "text"},
		},
		"rules": []any{},
	}
	parentID, childID := ids.New(), ids.New()
	insertReportBoundTask(t, ctx, parentID, "汇总父任务", "", creator, creator, schema, ids.New(), false)
	insertReportBoundTask(t, ctx, childID, "汇总子任务", parentID, creator, childExecutor, schema, ids.New(), false)
	cleanupTaskRows(t, ctx, parentID, childID)
	insertReportDraftRow(t, ctx, parentID, `[{"region":"parent"}]`)
	insertReportDraftRow(t, ctx, childID, `[{"region":"east"}]`)

	if _, err := tasksvc.SubmitTaskReportToParent(ctx, creator, "汇总创建人", parentID); !taskBadRequest(err) {
		t.Fatalf("没有父任务不能提交: %v", err)
	}
	result, err := tasksvc.SubmitTaskReportToParent(ctx, childExecutor, "汇总执行人", childID)
	if err != nil || result.Pushed != 1 {
		t.Fatalf("子任务提交: %+v %v", result, err)
	}
	childRow := loadReportEntity(t, ctx, childID)
	if !strings.Contains(childRow.Synced, `"east"`) {
		t.Fatalf("子任务 synced 不正确: %s", childRow.Synced)
	}
	logCount, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, childID).
		Where(dao.TcLog.Columns().Event, "report.submit").Count()
	if err != nil || logCount != 1 {
		t.Fatalf("提交日志不正确: %d %v", logCount, err)
	}

	data, err := tasksvc.GetTaskReport(ctx, creator, parentID)
	if err != nil {
		t.Fatalf("父任务填报: %v", err)
	}
	if data == nil || !data.HasChildren ||
		data.ParentParticipates || len(data.Composed) != 1 ||
		data.Composed[0].Row["region"] != "east" || data.Composed[0].Status != "submitted" {
		t.Fatalf("父任务组合不正确: %+v", data)
	}
	if data.CanSubmitToParent || len(data.AllocationRows) != 1 {
		t.Fatalf("父任务视图标记不正确: %+v", data)
	}

	enabled, err := tasksvc.SetTaskReportParentParticipation(ctx, creator, parentID, true)
	if err != nil || !enabled {
		t.Fatalf("开启本级参与: %v %v", enabled, err)
	}
	data, err = tasksvc.GetTaskReport(ctx, creator, parentID)
	if err != nil || len(data.Composed) != 2 || !data.ParentParticipates {
		t.Fatalf("参与汇总后的组合不正确: %+v %v", data, err)
	}
	if data.Composed[0].Owner != nil || data.Composed[0].OwnerName != "本任务" ||
		data.Composed[0].Status != "parent" || data.Composed[1].Row["region"] != "east" {
		t.Fatalf("组合来源不正确: %+v", data.Composed)
	}

	revision, participates, err := tasksvc.ClearTaskParentDraft(ctx, creator, parentID, 0)
	if err != nil || revision != 1 || participates {
		t.Fatalf("清空本级填报: %d %v %v", revision, participates, err)
	}
	parentRow := loadReportEntity(t, ctx, parentID)
	if parentRow.Draft != "[]" || parentRow.Revision != 1 {
		t.Fatalf("清空后的草稿不正确: %s rev=%d", parentRow.Draft, parentRow.Revision)
	}
	data, err = tasksvc.GetTaskReport(ctx, creator, parentID)
	if err != nil || data.ParentParticipates || len(data.Composed) != 1 {
		t.Fatalf("清空后组合不正确: %+v %v", data, err)
	}
	if _, err = tasksvc.GetTaskReport(ctx, outsider, parentID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非相关方查看应 403: %v", err)
	}
}

func TestSubmitTaskReportComposesChildren(t *testing.T) {
	ctx := taskTestContext(t)
	grandCreator := insertTaskUser(t, ctx, "孙任务创建人")
	parentExecutor := insertTaskUser(t, ctx, "中任务执行人")
	childExecutor := insertTaskUser(t, ctx, "叶任务执行人")
	schema := map[string]any{
		"id": "nestedSchema", "kind": "TABLE",
		"fields": []map[string]any{
			{"id": "region", "label": "区域", "type": "text"},
		},
		"rules": []any{},
	}
	grandID, parentID, childID := ids.New(), ids.New(), ids.New()
	insertReportBoundTask(t, ctx, grandID, "孙任务", "", grandCreator, grandCreator, schema, ids.New(), false)
	insertReportBoundTask(t, ctx, parentID, "中任务", grandID, grandCreator, parentExecutor, schema, ids.New(), true)
	insertReportBoundTask(t, ctx, childID, "叶任务", parentID, parentExecutor, childExecutor, schema, ids.New(), false)
	cleanupTaskRows(t, ctx, grandID, parentID, childID)
	insertReportDraftRow(t, ctx, grandID, `[]`)
	insertReportDraftRow(t, ctx, parentID, `[{"region":"parent"}]`)
	insertReportDraftRow(t, ctx, childID, `[{"region":"leaf"}]`)

	if _, err := tasksvc.SubmitTaskReportToParent(ctx, childExecutor, "叶任务执行人", childID); err != nil {
		t.Fatalf("叶任务提交: %v", err)
	}
	result, err := tasksvc.SubmitTaskReportToParent(ctx, parentExecutor, "中任务执行人", parentID)
	if err != nil || result.Pushed != 2 {
		t.Fatalf("中任务提交: %+v %v", result, err)
	}
	parentRow := loadReportEntity(t, ctx, parentID)
	var synced struct {
		Kind    string           `json:"kind"`
		Records []map[string]any `json:"__records"`
		Sources []map[string]any `json:"__sources"`
	}
	if err = json.Unmarshal([]byte(parentRow.Synced), &synced); err != nil {
		t.Fatalf("解析父 synced: %v", err)
	}
	if len(synced.Records) != 2 || len(synced.Sources) != 2 {
		t.Fatalf("父提交未组合子任务: %s", parentRow.Synced)
	}
	data, err := tasksvc.GetTaskReport(ctx, grandCreator, grandID)
	if err != nil {
		t.Fatalf("孙任务填报: %v", err)
	}
	if len(data.Composed) != 2 || data.Composed[0].Row["region"] != "parent" ||
		data.Composed[1].Row["region"] != "leaf" {
		t.Fatalf("孙任务组合不正确: %+v", data.Composed)
	}
	if data.Composed[0].Owner == nil || *data.Composed[0].Owner != parentID ||
		data.Composed[1].Owner == nil || *data.Composed[1].Owner != childID {
		t.Fatalf("组合来源应来自 __sources: %+v", data.Composed)
	}
}

func TestCreateTaskWithReportAndDispatch(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "报表创建人")
	executorA := insertTaskUser(t, ctx, "报表执行人甲")
	executorB := insertTaskUser(t, ctx, "报表执行人乙")
	executorC := insertTaskUser(t, ctx, "报表执行人丙")
	other := insertTaskUser(t, ctx, "报表模板他人")
	workflowID := insertWorkflow(t, ctx, workflowPayload())
	schema := reportSchemaJSON(t, "createSchema", "TABLE", []map[string]any{
		{"id": "region", "label": "区域", "type": "text"},
	}, nil)
	templateID := insertReportTemplate(t, ctx, "创建模板", creator, true, schema)
	privateID := insertReportTemplate(t, ctx, "私有创建模板", creator, false, schema)
	rows := json.RawMessage(`[{"region":"east"},{"region":"west"}]`)

	singleID, err := tasksvc.Create(ctx, creator, "报表创建人", tasksvc.CreateInput{
		Name: "单执行人报表任务", WorkflowId: workflowID, ExecutorId: executorA,
		Report: &tasksvc.ReportCreateInput{
			ReportId: templateID, Filter: []reportspec.Filter{{Field: "region", Value: "east"}}, Rows: rows,
		},
	})
	if err != nil {
		t.Fatalf("创建单执行人报表任务: %v", err)
	}
	cleanupTaskRows(t, ctx, singleID)
	singleRow := loadReportEntity(t, ctx, singleID)
	if regions := reportDraftRegions(t, singleRow.Draft); !slices.Equal(regions, []string{"east"}) {
		t.Fatalf("单任务草稿未按 filter 切行: %s", singleRow.Draft)
	}
	singleTask := loadTaskEntity(t, ctx, singleID)
	var singlePayload struct {
		Report struct {
			ReportId string              `json:"reportId"`
			Schema   map[string]any      `json:"schema"`
			Filter   []reportspec.Filter `json:"filter"`
		} `json:"report"`
	}
	if err = json.Unmarshal([]byte(singleTask.Payload), &singlePayload); err != nil ||
		singlePayload.Report.ReportId != templateID || singlePayload.Report.Schema["kind"] != "TABLE" ||
		len(singlePayload.Report.Filter) != 1 {
		t.Fatalf("单任务报表绑定不正确: %+v %v", singlePayload, err)
	}

	fanoutID, err := tasksvc.Create(ctx, creator, "报表创建人", tasksvc.CreateInput{
		Name: "多执行人报表任务", WorkflowId: workflowID,
		Members: []tasksvc.MemberInput{
			{UserId: executorA, Role: "executor", Filter: json.RawMessage(`[{"field":"region","value":"east"}]`)},
			{UserId: executorB, Role: "executor", Filter: json.RawMessage(`[{"field":"region","value":"west"}]`)},
		},
		Report: &tasksvc.ReportCreateInput{ReportId: templateID, Rows: rows},
	})
	if err != nil {
		t.Fatalf("创建多执行人报表任务: %v", err)
	}
	cleanupTaskRows(t, ctx, fanoutID)
	parentRow := loadReportEntity(t, ctx, fanoutID)
	if regions := reportDraftRegions(t, parentRow.Draft); !slices.Equal(regions, []string{"east", "west"}) {
		t.Fatalf("父任务母版草稿不正确: %s", parentRow.Draft)
	}
	childRecords, err := dao.TcTask.Ctx(ctx).
		Where(dao.TcTask.Columns().ParentId, fanoutID).OrderAsc(dao.TcTask.Columns().CreatedAt).All()
	if err != nil || len(childRecords) != 2 {
		t.Fatalf("fan-out 子任务数量: %d %v", len(childRecords), err)
	}
	childIDs := make([]string, 0, len(childRecords))
	executorRegions := map[string]string{executorA: "east", executorB: "west"}
	for _, record := range childRecords {
		childID := record[dao.TcTask.Columns().Id].String()
		childIDs = append(childIDs, childID)
		childRow := loadReportEntity(t, ctx, childID)
		want := executorRegions[record[dao.TcTask.Columns().ExecutorId].String()]
		if regions := reportDraftRegions(t, childRow.Draft); !slices.Equal(regions, []string{want}) {
			t.Fatalf("子任务草稿未按成员 filter 切行: got=%s want=%s", childRow.Draft, want)
		}
	}
	cleanupTaskRows(t, ctx, childIDs...)

	if _, err = tasksvc.Create(ctx, creator, "报表创建人", tasksvc.CreateInput{
		Name: "重复分派任务", WorkflowId: workflowID,
		Members: []tasksvc.MemberInput{
			{UserId: executorA, Role: "executor"},
			{UserId: executorB, Role: "executor"},
		},
		Report: &tasksvc.ReportCreateInput{ReportId: templateID, Rows: rows},
	}); !taskBadRequest(err) {
		t.Fatalf("重叠分派应 400: %v", err)
	}
	objectSchema := reportSchemaJSON(t, "objectCreate", "OBJECT", []map[string]any{
		{"id": "name", "label": "姓名", "type": "text"},
	}, nil)
	objectTemplateID := insertReportTemplate(t, ctx, "对象模板", creator, true, objectSchema)
	if _, err = tasksvc.Create(ctx, creator, "报表创建人", tasksvc.CreateInput{
		Name: "对象带行任务", WorkflowId: workflowID,
		Report: &tasksvc.ReportCreateInput{ReportId: objectTemplateID, Rows: rows},
	}); !taskBadRequest(err) {
		t.Fatalf("非表格模板带行应 400: %v", err)
	}
	if _, err = tasksvc.Create(ctx, other, "报表模板他人", tasksvc.CreateInput{
		Name: "私有模板任务", WorkflowId: workflowID,
		Report: &tasksvc.ReportCreateInput{ReportId: privateID},
	}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("私有模板他人使用应 403: %v", err)
	}

	dispatchIDs, err := tasksvc.Dispatch(ctx, creator, "报表创建人", fanoutID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{{
			UserId: executorC, Filter: json.RawMessage(`[{"field":"region","value":"west"}]`),
		}},
	})
	if err != nil || len(dispatchIDs) != 1 {
		t.Fatalf("报表任务下发: %v %v", dispatchIDs, err)
	}
	cleanupTaskRows(t, ctx, dispatchIDs...)
	dispatchRow := loadReportEntity(t, ctx, dispatchIDs[0])
	if regions := reportDraftRegions(t, dispatchRow.Draft); !slices.Equal(regions, []string{"west"}) {
		t.Fatalf("下发布草稿未按 filter 切行: %s", dispatchRow.Draft)
	}
	dispatchTask := loadTaskEntity(t, ctx, dispatchIDs[0])
	var dispatchPayload struct {
		Report struct {
			Filter []reportspec.Filter `json:"filter"`
		} `json:"report"`
	}
	if err = json.Unmarshal([]byte(dispatchTask.Payload), &dispatchPayload); err != nil ||
		len(dispatchPayload.Report.Filter) != 1 || dispatchPayload.Report.Filter[0].Value != "west" {
		t.Fatalf("下发布绑定缺少 filter: %s %v", dispatchTask.Payload, err)
	}
}

func TestExcelReportFlow(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "Excel 填报人")
	outsider := insertTaskUser(t, ctx, "Excel 局外人")
	fileID := insertOwnedExcelFile(t, ctx, "模板.xlsx", creator, excelWorkbookBytes(t, "Sheet1", [][]any{
		{"姓名", "数量"}, {"张三", 1},
	}))
	uploadFileID := insertOwnedExcelFile(t, ctx, "填报上传.xlsx", creator, excelWorkbookBytes(t, "Sheet1", [][]any{
		{"姓名", "数量"}, {"张三", 2},
	}))
	otherFileID := insertOwnedExcelFile(t, ctx, "他人填报.xlsx", outsider, excelWorkbookBytes(t, "Sheet1", [][]any{
		{"姓名", "数量"}, {"李四", 3},
	}))
	workflowID := insertWorkflow(t, ctx, workflowPayload())
	schema := reportSchemaJSON(t, "excelReport", "EXCEL", []map[string]any{}, map[string]any{
		"excel": map[string]any{"templateFileId": fileID, "sheetName": "Sheet1", "dataStartRow": 2},
	})
	templateID := insertReportTemplate(t, ctx, "Excel 填报模板", creator, true, schema)
	taskID, err := tasksvc.Create(ctx, creator, "Excel 填报人", tasksvc.CreateInput{
		Name: "Excel 填报任务", WorkflowId: workflowID, ExecutorId: creator,
		Report: &tasksvc.ReportCreateInput{ReportId: templateID},
	})
	if err != nil {
		t.Fatalf("创建 Excel 填报任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	row := loadReportEntity(t, ctx, taskID)
	var defaultExcelDraft map[string]any
	if err = json.Unmarshal([]byte(row.Draft), &defaultExcelDraft); err != nil ||
		defaultExcelDraft["fileId"] != nil {
		t.Fatalf("Excel 默认草稿不正确: %s %v", row.Draft, err)
	}
	data, err := tasksvc.GetTaskReport(ctx, creator, taskID)
	if err != nil {
		t.Fatalf("Excel 填报详情: %v", err)
	}
	if len(data.Files) != 1 || data.Files[0].Id != fileID || len(data.ExcelSources) != 0 {
		t.Fatalf("Excel 模板文件未返回: %+v", data)
	}
	revision, err := tasksvc.SaveTaskReportDraft(ctx, creator, taskID, tasksvc.ReportDraftInput{
		Revision: 0, Draft: json.RawMessage(`{"fileId":"` + uploadFileID + `"}`),
	})
	if err != nil || revision != 1 {
		t.Fatalf("保存 Excel 草稿: %d %v", revision, err)
	}
	if _, err = tasksvc.SaveTaskReportDraft(ctx, creator, taskID, tasksvc.ReportDraftInput{
		Revision: 1, Draft: json.RawMessage(`{"fileId":"` + otherFileID + `"}`),
	}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("Excel 他人文件应 403: %v", err)
	}
	data, err = tasksvc.GetTaskReport(ctx, creator, taskID)
	if err != nil || len(data.Files) != 2 || len(data.ExcelSources) != 1 ||
		data.ExcelSources[0].FileId != uploadFileID {
		t.Fatalf("Excel 来源文件未返回: %+v %v", data, err)
	}

	parentID := ids.New()
	insertTaskRow(t, ctx, parentID, "Excel 父任务", "", creator, creator, "open",
		marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()}), nil, nil)
	cleanupTaskRows(t, ctx, parentID)
	taskCols := dao.TcTask.Columns()
	if _, err = dao.TcTask.Ctx(ctx).Where(taskCols.Id, taskID).
		Data(map[string]any{taskCols.ParentId: parentID}).Update(); err != nil {
		t.Fatalf("挂到父任务: %v", err)
	}
	result, err := tasksvc.SubmitTaskReportToParent(ctx, creator, "Excel 填报人", taskID)
	if err != nil || result.Pushed != 1 {
		t.Fatalf("Excel 提交: %+v %v", result, err)
	}
	row = loadReportEntity(t, ctx, taskID)
	var snapshot struct {
		Kind    string   `json:"kind"`
		FileIds []string `json:"fileIds"`
	}
	if err = json.Unmarshal([]byte(row.Synced), &snapshot); err != nil ||
		snapshot.Kind != "EXCEL_SNAPSHOT" || len(snapshot.FileIds) != 1 || snapshot.FileIds[0] != uploadFileID {
		t.Fatalf("Excel synced 快照不正确: %s %v", row.Synced, err)
	}
}
