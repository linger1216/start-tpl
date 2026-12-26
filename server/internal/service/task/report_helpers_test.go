package task

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/reportspec"
	"stacktpl/server/internal/model/entity"
)

// TestComposedReportRowsIncludesParentAndChildOwnership 验证父级汇总视图中本级与子任务行的归属和状态。
func TestComposedReportRowsIncludesParentAndChildOwnership(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "sheet", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{{Id: "name", Label: "名称", Type: reportspec.TypeText}},
	}
	ownDraft := []map[string]any{{"name": "本级"}}
	executorName := "李四"
	children := []ReportChild{
		{
			TaskId: "child-1", Name: "子任务一", ExecutorName: &executorName, Submitted: true,
			Payload: json.RawMessage(`{"__records":[{"name":"行一"},{"name":"行二"}],"__sources":[{"owner":"exec-2","ownerName":"王五"},{}]}`),
		},
		{
			TaskId: "child-2", Name: "子任务二", Submitted: false,
			Payload: json.RawMessage(`{"__records":[{"name":"行三"}]}`),
		},
	}
	rows, err := composedReportRows(schema, ownDraft, children, true, true)
	if err != nil {
		t.Fatalf("汇总不应报错: %v", err)
	}
	if len(rows) != 4 {
		t.Fatalf("汇总行数 = %d, want 4: %+v", len(rows), rows)
	}
	parent := rows[0]
	if parent.Owner != nil || parent.OwnerName != "本任务" || parent.Status != "parent" || parent.Row["name"] != "本级" {
		t.Fatalf("本级行不正确: %+v", parent)
	}
	first := rows[1]
	if first.Owner == nil || *first.Owner != "exec-2" || first.OwnerName != "王五" || first.Status != "submitted" || first.Row["name"] != "行一" {
		t.Fatalf("子任务行归属覆盖不正确: %+v", first)
	}
	second := rows[2]
	if second.Owner == nil || *second.Owner != "child-1" || second.OwnerName != "李四" || second.Status != "submitted" || second.Row["name"] != "行二" {
		t.Fatalf("子任务默认归属不正确: %+v", second)
	}
	third := rows[3]
	if third.Owner == nil || *third.Owner != "child-2" || third.OwnerName != "子任务二" || third.Status != "pending" || third.Row["name"] != "行三" {
		t.Fatalf("未提交子任务行状态不正确: %+v", third)
	}

	withoutParent, err := composedReportRows(schema, ownDraft, children, false, true)
	if err != nil || len(withoutParent) != 3 || withoutParent[0].Status != "submitted" {
		t.Fatalf("父任务不参与时不应包含本级行: %+v %v", withoutParent, err)
	}
	noChildren, err := composedReportRows(schema, ownDraft, nil, false, false)
	if err != nil || len(noChildren) != 1 || noChildren[0].Status != "parent" {
		t.Fatalf("无子任务时应返回本级行: %+v %v", noChildren, err)
	}
}

// TestComposedReportRowsEnforcesSizeLimits 验证父级汇总超过行数或序列化字节上限时返回 400。
func TestComposedReportRowsEnforcesSizeLimits(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "sheet", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{{Id: "name", Label: "名称", Type: reportspec.TypeText}},
	}
	manyRows := make([]any, 0, reportspec.MAX_REPORT_ROWS+1)
	for index := 0; index <= reportspec.MAX_REPORT_ROWS; index++ {
		manyRows = append(manyRows, map[string]any{"name": "x"})
	}
	payload, err := json.Marshal(map[string]any{"__records": manyRows})
	if err != nil {
		t.Fatalf("构造大量记录: %v", err)
	}
	_, err = composedReportRows(schema, nil, []ReportChild{{TaskId: "c1", Name: "子", Payload: payload, Submitted: true}}, false, true)
	if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "超过上限") {
		t.Fatalf("超过行数上限应报 400: %v", err)
	}

	huge := strings.Repeat("a", reportspec.MAX_REPORT_BYTES+100)
	_, err = composedReportRows(
		schema,
		[]map[string]any{{"name": huge}},
		[]ReportChild{{TaskId: "c1", Name: "子", Payload: json.RawMessage(`{"__records":[]}`), Submitted: true}},
		true, true,
	)
	if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "超过上限") {
		t.Fatalf("超过字节上限应报 400: %v", err)
	}
}

// TestComposedReportValueRoundTripsSources 验证组合快照写入 __records/__sources 后可还原行归属。
func TestComposedReportValueRoundTripsSources(t *testing.T) {
	owner := "exec-2"
	rows := []ReportComposedRow{
		{Row: map[string]any{"name": "本级"}, OwnerName: "本任务"},
		{Row: map[string]any{"name": "子行"}, Owner: &owner, OwnerName: "王五"},
	}
	value := composedReportValueOf(rows, "task-1", "父任务")
	records, ok := value["__records"].([]any)
	if !ok || len(records) != 2 {
		t.Fatalf("__records 不正确: %#v", value)
	}
	sources := reportSourcesOf(value)
	if len(sources) != 2 || sources[0]["owner"] != "task-1" || sources[0]["ownerName"] != "父任务" ||
		sources[1]["owner"] != "exec-2" || sources[1]["ownerName"] != "王五" {
		t.Fatalf("__sources 解析不正确: %#v", sources)
	}
	if reportSourcesOf("bad") != nil || reportSourcesOf(map[string]any{"__sources": "bad"}) != nil {
		t.Fatal("畸形来源结构应返回 nil")
	}
	filtered := reportSourcesOf(map[string]any{"__sources": []any{
		map[string]any{"owner": "u1"}, "bad", map[string]any{"ownerName": "李四"},
	}})
	if len(filtered) != 2 || filtered[0]["owner"] != "u1" || filtered[1]["ownerName"] != "李四" {
		t.Fatalf("来源解析应过滤非对象项: %#v", filtered)
	}
}

// TestReportExcelSourcesOfFiltersSubmitted 验证 Excel 汇总来源按本级参与开关与子任务提交状态筛选。
func TestReportExcelSourcesOfFiltersSubmitted(t *testing.T) {
	executorName := "李四"
	children := []ReportChild{
		{
			TaskId: "c1", Name: "子一", ExecutorName: &executorName, Submitted: true,
			Payload: json.RawMessage(`{"fileIds":["f1"," f2 ","f1"]}`),
		},
		{
			TaskId: "c2", Name: "子二", Submitted: false,
			Draft: json.RawMessage(`{"fileId":"draft-1"}`),
		},
		{TaskId: "c3", Name: "子三", Submitted: false},
	}
	noChildren := reportExcelSourcesOf("task-1", map[string]any{"fileId": "own"}, nil, false, false)
	if len(noChildren) != 1 || noChildren[0].TaskId != "task-1" || noChildren[0].FileId != "own" ||
		noChildren[0].OwnerName != "本任务" || !noChildren[0].Submitted {
		t.Fatalf("无子任务来源不正确: %+v", noChildren)
	}
	if empty := reportExcelSourcesOf("task-1", map[string]any{"fileId": ""}, nil, false, false); len(empty) != 0 {
		t.Fatalf("无文件时来源应为空: %+v", empty)
	}

	withoutParent := reportExcelSourcesOf("task-1", map[string]any{"fileId": "own"}, children, false, true)
	if len(withoutParent) != 3 {
		t.Fatalf("父任务不参与时来源只应有子任务 3 条: %+v", withoutParent)
	}
	if withoutParent[0].TaskId != "c1" || withoutParent[0].OwnerName != "李四" || withoutParent[0].FileId != "f1" || !withoutParent[0].Submitted ||
		withoutParent[1].FileId != "f2" || !withoutParent[1].Submitted ||
		withoutParent[2].TaskId != "c2" || withoutParent[2].FileId != "draft-1" || withoutParent[2].Submitted {
		t.Fatalf("子任务来源筛选不正确: %+v", withoutParent)
	}

	withParent := reportExcelSourcesOf("task-1", map[string]any{"fileId": "own"}, children, true, true)
	if len(withParent) != 4 || withParent[0].TaskId != "task-1" || withParent[0].FileId != "own" {
		t.Fatalf("父任务参与时应把本级文件置前: %+v", withParent)
	}
}

// TestReportExcelSnapshotCollectsSubmittedFileIDs 验证 Excel 提交快照只收已提交来源并保序去重。
func TestReportExcelSnapshotCollectsSubmittedFileIDs(t *testing.T) {
	children := []ReportChild{
		{TaskId: "c1", Name: "子一", Submitted: true, Payload: json.RawMessage(`{"fileIds":["f1","f1","f2"]}`)},
		{TaskId: "c2", Name: "子二", Submitted: false, Draft: json.RawMessage(`{"fileId":"draft-1"}`)},
	}
	snapshot := reportExcelSnapshotOf("task-1", map[string]any{"fileId": "own"}, children, true, true)
	fileIDs, ok := snapshot["fileIds"].([]string)
	if snapshot["kind"] != "EXCEL_SNAPSHOT" || !ok || len(fileIDs) != 3 ||
		fileIDs[0] != "own" || fileIDs[1] != "f1" || fileIDs[2] != "f2" {
		t.Fatalf("Excel 快照不正确: %#v", snapshot)
	}
}

// TestExcelFileIDsExtractSingleAndArray 验证 Excel 单文件与多文件句柄提取、去空白、去重与优先级。
func TestExcelFileIDsExtractSingleAndArray(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  []string
	}{
		{"非对象", "bad", nil},
		{"单文件优先", map[string]any{"fileId": " f1 ", "fileIds": []any{"f2"}}, []string{"f1"}},
		{"数组去空白去重", map[string]any{"fileIds": []any{"f2", " f2 ", "", 3, "f3"}}, []string{"f2", "f3"}},
		{"字符串切片", map[string]any{"fileIds": []string{"a", " a ", "b"}}, []string{"a", "b"}},
		{"空文件", map[string]any{"fileId": "  ", "fileIds": []any{}}, []string{}},
	}
	for _, item := range cases {
		got := excelFileIDsOf(item.value)
		if len(got) != len(item.want) {
			t.Fatalf("%s: got %#v, want %#v", item.name, got, item.want)
		}
		for index := range got {
			if got[index] != item.want[index] {
				t.Fatalf("%s: got %#v, want %#v", item.name, got, item.want)
			}
		}
	}
	if excelFileIDOf("bad") != "" || excelFileIDOf(map[string]any{"fileId": 1}) != "" ||
		excelFileIDOf(map[string]any{}) != "" || excelFileIDOf(map[string]any{"fileId": "f1"}) != "f1" {
		t.Fatal("单文件 Excel 句柄提取不正确")
	}
}

// TestReportFamilyFileIDsDedupesOrder 验证填报族文件 ID 汇总覆盖字段附件、子任务、Excel 模板与本级文件。
func TestReportFamilyFileIDsDedupesOrder(t *testing.T) {
	table := &reportspec.Schema{
		Id: "sheet", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{{Id: "files", Label: "附件", Type: reportspec.TypeAttachment}},
	}
	ids := reportFamilyFileIDs(
		table,
		[]map[string]any{{"files": []string{"f1", "f2"}}},
		[]ReportChild{{TaskId: "c1", Payload: json.RawMessage(`{"__records":[{"files":["f2","f3"]}]}`)}},
		[]ReportExcelSource{{FileId: "f4"}, {FileId: "f2"}, {FileId: ""}},
	)
	if len(ids) != 4 || ids[0] != "f1" || ids[1] != "f2" || ids[2] != "f3" || ids[3] != "f4" {
		t.Fatalf("表格文件汇总不正确: %#v", ids)
	}

	excel := &reportspec.Schema{
		Id: "sheet_excel", Kind: reportspec.KindExcel,
		Excel: &reportspec.Excel{TemplateFileId: "tpl", SheetName: "Sheet1", DataStartRow: 2},
	}
	excelIDs := reportFamilyFileIDs(excel, map[string]any{"fileId": " own "}, nil, []ReportExcelSource{{FileId: "src"}})
	if len(excelIDs) != 3 || excelIDs[0] != "tpl" || excelIDs[1] != "own" || excelIDs[2] != "src" {
		t.Fatalf("Excel 文件汇总不正确: %#v", excelIDs)
	}
}

// TestReportDraftRowsValidatesShape 验证填报草稿按模板类型归一为行数组并拒绝畸形顶层结构。
func TestReportDraftRowsValidatesShape(t *testing.T) {
	table := &reportspec.Schema{Id: "sheet", Kind: reportspec.KindTable}
	rows, err := reportDraftRows(table, []any{map[string]any{"a": 1}})
	if err != nil || len(rows) != 1 || rows[0]["a"] != 1 {
		t.Fatalf("表格行解析不正确: %+v %v", rows, err)
	}
	if rows, err := reportDraftRows(table, []any{}); err != nil || len(rows) != 0 {
		t.Fatalf("空表格草稿应合法: %+v %v", rows, err)
	}
	if _, err := reportDraftRows(table, []map[string]any{{"a": 1}}); err == nil || !strings.Contains(err.Error(), "填报格式无效") {
		t.Fatalf("非 []any 表格草稿应拒绝: %v", err)
	}
	if _, err := reportDraftRows(table, []any{"bad"}); err == nil || !strings.Contains(err.Error(), "填报格式无效") {
		t.Fatalf("表格行非对象应拒绝: %v", err)
	}
	if _, err := reportDraftRows(table, "bad"); err == nil || !strings.Contains(err.Error(), "填报格式无效") {
		t.Fatalf("表格非数组应拒绝: %v", err)
	}
	many := make([]any, 0, reportspec.MAX_REPORT_ROWS+1)
	for index := 0; index <= reportspec.MAX_REPORT_ROWS; index++ {
		many = append(many, map[string]any{})
	}
	if _, err := reportDraftRows(table, many); err == nil || !strings.Contains(err.Error(), "填报格式无效") {
		t.Fatalf("表格超过行数上限应拒绝: %v", err)
	}

	object := &reportspec.Schema{Id: "form", Kind: reportspec.KindObject}
	objRows, err := reportDraftRows(object, map[string]any{"a": 1})
	if err != nil || len(objRows) != 1 || objRows[0]["a"] != 1 {
		t.Fatalf("对象行解析不正确: %+v %v", objRows, err)
	}
	if _, err := reportDraftRows(object, []any{map[string]any{"a": 1}}); err == nil || !strings.Contains(err.Error(), "填报格式无效") {
		t.Fatalf("对象应为映射而非数组: %v", err)
	}
}

// TestValidateSubmittedReportValueChecksSchema 验证提交前复核按对象与表格语义校验必填与未知字段。
func TestValidateSubmittedReportValueChecksSchema(t *testing.T) {
	if err := validateSubmittedReportValue(nil, "bad"); err != nil {
		t.Fatalf("nil 结构应放行: %v", err)
	}
	if err := validateSubmittedReportValue(&reportspec.Schema{Id: "excel", Kind: reportspec.KindExcel}, "bad"); err != nil {
		t.Fatalf("Excel 结构应放行: %v", err)
	}
	object := &reportspec.Schema{
		Id: "form", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{{Id: "name", Label: "名称", Type: reportspec.TypeText, Required: true}},
	}
	if err := validateSubmittedReportValue(object, map[string]any{"name": "x"}); err != nil {
		t.Fatalf("合法对象应放行: %v", err)
	}
	if err := validateSubmittedReportValue(object, map[string]any{}); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "此项必填") {
		t.Fatalf("缺必填应报 400: %v", err)
	}
	if err := validateSubmittedReportValue(object, map[string]any{"name": "x", "extra": 1}); err == nil || !strings.Contains(err.Error(), "未知字段") {
		t.Fatalf("未知字段应报 400: %v", err)
	}
	table := &reportspec.Schema{
		Id: "sheet", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{{Id: "name", Label: "名称", Type: reportspec.TypeText, Required: true}},
	}
	if err := validateSubmittedReportValue(table, []any{}); err != nil {
		t.Fatalf("表格空数组清空应放行: %v", err)
	}
	if err := validateSubmittedReportValue(table, []any{map[string]any{"name": "x"}}); err != nil {
		t.Fatalf("合法表格应放行: %v", err)
	}
	if err := validateSubmittedReportValue(table, []any{map[string]any{}}); err == nil || !strings.Contains(err.Error(), "此项必填") {
		t.Fatalf("表格行缺必填应报 400: %v", err)
	}
}

// TestAssertReadOnlyReportFieldsChecksDefaults 验证只读字段必须等于默认值（缺失默认值按 null），错误文案取标签或 ID。
func TestAssertReadOnlyReportFieldsChecksDefaults(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "form", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{
			{Id: "kind", Label: "类型", Type: reportspec.TypeText, ReadOnly: true, DefaultValue: json.RawMessage(`"fixed"`)},
			{Id: "count", Label: "数量", Type: reportspec.TypeInteger, ReadOnly: true, DefaultValue: json.RawMessage(`1`)},
			{Id: "empty", Label: "空值", Type: reportspec.TypeText, ReadOnly: true},
			{Id: "noLabel", Type: reportspec.TypeText, ReadOnly: true, DefaultValue: json.RawMessage(`"v"`)},
		},
	}
	if err := assertReadOnlyReportFields(schema, []map[string]any{{
		"kind": "fixed", "count": float64(1), "noLabel": "v",
	}}); err != nil {
		t.Fatalf("只读字段等于默认值应放行: %v", err)
	}
	cases := []struct {
		name string
		row  map[string]any
		want string
	}{
		{"修改标签字段", map[string]any{"kind": "changed", "count": float64(1), "noLabel": "v"}, "只读字段不可修改:类型"},
		{"缺省字段被改为空", map[string]any{"kind": "fixed", "count": float64(1), "empty": "x", "noLabel": "v"}, "只读字段不可修改:空值"},
		{"缺标签时回退 ID", map[string]any{"kind": "fixed", "count": float64(1), "noLabel": "changed"}, "只读字段不可修改:noLabel"},
	}
	for _, item := range cases {
		err := assertReadOnlyReportFields(schema, []map[string]any{item.row})
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.want)
		}
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("%s: 错误码应为 40000: %v", item.name, gerror.Code(err).Code())
		}
	}
}

// TestCanEditReportAllowsCreatorAndExecutor 验证填报编辑权只授予任务创建人与当前执行人。
func TestCanEditReportAllowsCreatorAndExecutor(t *testing.T) {
	if canEditReport(nil, "u1") {
		t.Fatal("nil 任务不可编辑")
	}
	record := &taskRecord{Entity: entity.TcTask{Id: "task-1", CreatorId: "u1", ExecutorId: "u2"}}
	if !canEditReport(record, "u1") || !canEditReport(record, "u2") || canEditReport(record, "u3") {
		t.Fatal("只有创建人或执行人可编辑填报")
	}
	member := &taskRecord{Entity: entity.TcTask{Id: "task-2", CreatorId: "u1"}}
	if canEditReport(member, "u2") {
		t.Fatal("未指派执行人的任务只有创建人可编辑")
	}
}

// TestUpdateTaskReportPayloadMergesKeys 验证在任务 payload 的 report 子对象上浅合并更新并保留其他键。
func TestUpdateTaskReportPayloadMergesKeys(t *testing.T) {
	raw := `{"workflow":{"initial":"todo"},"report":{"reportId":"r1","filter":[{"field":"a","value":1}],"schema":{"id":"s"}}}`
	updated, err := updateTaskReportPayload(raw, map[string]any{"parentParticipates": true, "note": "说明"})
	if err != nil {
		t.Fatalf("浅合并不应报错: %v", err)
	}
	fields, err := decodePayloadObject(updated)
	if err != nil {
		t.Fatalf("解析合并结果: %v", err)
	}
	if string(fields["workflow"]) != `{"initial":"todo"}` {
		t.Fatalf("workflow 应保留: %s", updated)
	}
	var report map[string]any
	if err := json.Unmarshal(fields["report"], &report); err != nil {
		t.Fatalf("解析 report: %v", err)
	}
	if report["reportId"] != "r1" || report["note"] != "说明" || report["parentParticipates"] != true {
		t.Fatalf("report 保留键或更新键不正确: %#v", report)
	}
	if _, ok := report["filter"]; !ok {
		t.Fatalf("report.filter 应保留: %#v", report)
	}
	if _, ok := report["schema"]; !ok {
		t.Fatalf("report.schema 应保留: %#v", report)
	}

	noReport, err := updateTaskReportPayload(`{"workflow":{}}`, map[string]any{"reportId": "r2"})
	if err != nil {
		t.Fatalf("无 report 时应创建: %v", err)
	}
	fields, _ = decodePayloadObject(noReport)
	if !strings.Contains(string(fields["report"]), `"reportId":"r2"`) {
		t.Fatalf("新建 report 不正确: %s", noReport)
	}
	nullReport, err := updateTaskReportPayload(`{"report":null}`, map[string]any{"reportId": "r3"})
	if err != nil || !strings.Contains(nullReport, `"reportId":"r3"`) {
		t.Fatalf("report 为 null 应创建: %s %v", nullReport, err)
	}

	if _, err := updateTaskReportPayload("{bad", map[string]any{"a": 1}); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("坏 payload 应报 400: %v", err)
	}
	if _, err := updateTaskReportPayload(`{"report":123}`, map[string]any{"a": 1}); err == nil ||
		!strings.Contains(err.Error(), "任务填报配置格式不正确") {
		t.Fatalf("report 非对象应报 400: %v", err)
	}
}

// TestBuildTaskPayloadWithReportPreservesWorkflow 验证初始 payload 组装保留合法 workflow 并写入内容区与填报绑定。
func TestBuildTaskPayloadWithReportPreservesWorkflow(t *testing.T) {
	workflowRaw := `{"name":"流程","statuses":[{"value":"todo"}],"initial":"todo"}`
	binding := &ReportBinding{
		ReportId: "rpt-1", Schema: json.RawMessage(`{"id":"form"}`),
		Filter: []reportspec.Filter{{Field: "region", Value: "east"}}, ParentParticipates: true,
	}
	payload, err := buildTaskPayloadWithReport(workflowRaw, ContentInput{
		Links: []LinkBlock{{Kind: "link", URL: "/a"}}, Attachments: []string{"f1"},
	}, binding)
	if err != nil {
		t.Fatalf("组装 payload 不应报错: %v", err)
	}
	fields, err := decodePayloadObject(payload)
	if err != nil {
		t.Fatalf("解析 payload: %v", err)
	}
	if string(fields["workflow"]) != workflowRaw || string(fields["links"]) != `[{"kind":"link","url":"/a"}]` ||
		string(fields["attachments"]) != `["f1"]` {
		t.Fatalf("workflow 或内容区不正确: %s", payload)
	}
	parsed := parsePayload(payload)
	if parsed.Report == nil || parsed.Report.ReportId != "rpt-1" || !parsed.Report.ParentParticipates ||
		len(parsed.Report.Filter) != 1 || parsed.Report.Filter[0].Field != "region" {
		t.Fatalf("填报绑定不正确: %+v", parsed.Report)
	}

	noBinding, err := buildTaskPayloadWithReport("", ContentInput{}, nil)
	if err != nil {
		t.Fatalf("空模板与空内容不应报错: %v", err)
	}
	fields, _ = decodePayloadObject(noBinding)
	if _, hasWorkflow := fields["workflow"]; hasWorkflow {
		t.Fatalf("空 workflow 不应写键: %s", noBinding)
	}
	if _, hasReport := fields["report"]; hasReport {
		t.Fatalf("nil binding 不应写 report: %s", noBinding)
	}
	if _, err := buildTaskPayloadWithReport("{bad", ContentInput{}, nil); err == nil ||
		!strings.Contains(err.Error(), "流程模板内容不正确") {
		t.Fatalf("非法 workflow 应报 400: %v", err)
	}
}

// TestBuildDispatchTaskPayloadReplacesReport 验证下发子任务 payload 复制父级字段但独立替换 report 与内容区。
func TestBuildDispatchTaskPayloadReplacesReport(t *testing.T) {
	parent := `{"workflow":{"initial":"todo"},"reminders":{"x":1},"links":[{"kind":"link","url":"/p"}],"attachments":["fp"],"report":{"reportId":"parent","filter":[{"field":"a","value":1}]}}`
	binding := &ReportBinding{ReportId: "child", Schema: json.RawMessage(`{"id":"s"}`), Filter: []reportspec.Filter{{Field: "b", Value: 2}}}
	payload, err := buildDispatchTaskPayload(parent, ContentInput{
		Links: []LinkBlock{{Kind: "link", URL: "/c"}}, Attachments: []string{"fc"},
	}, binding)
	if err != nil {
		t.Fatalf("构造下发 payload 不应报错: %v", err)
	}
	fields, _ := decodePayloadObject(payload)
	if string(fields["workflow"]) != `{"initial":"todo"}` || string(fields["reminders"]) != `{"x":1}` ||
		string(fields["links"]) != `[{"kind":"link","url":"/c"}]` || string(fields["attachments"]) != `["fc"]` {
		t.Fatalf("父级字段复制或内容替换不正确: %s", payload)
	}
	parsed := parsePayload(payload)
	if parsed.Report == nil || parsed.Report.ReportId != "child" || len(parsed.Report.Filter) != 1 || parsed.Report.Filter[0].Field != "b" {
		t.Fatalf("子级 report 绑定不正确: %+v", parsed.Report)
	}

	noBinding, err := buildDispatchTaskPayload(`{"workflow":{},"report":{"reportId":"parent"}}`, ContentInput{}, nil)
	if err != nil {
		t.Fatalf("nil binding 不应报错: %v", err)
	}
	fields, _ = decodePayloadObject(noBinding)
	if _, hasReport := fields["report"]; hasReport {
		t.Fatalf("nil binding 时应删除父 report: %s", noBinding)
	}
	if _, err := buildDispatchTaskPayload("{bad", ContentInput{}, nil); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("坏父 payload 应报 400: %v", err)
	}
}

// TestReportCreationPlanDraftsAndFilters 验证填报分配计划按执行人筛选拆行并生成绑定与父级草稿。
func TestReportCreationPlanDraftsAndFilters(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "sheet", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{{Id: "region", Label: "区域", Type: reportspec.TypeText}},
	}
	plan := &reportCreation{
		template: &ReportTemplateRef{Id: "rpt-1", Schema: json.RawMessage(`{"id":"sheet"}`)},
		schema:   schema,
		masterRows: []map[string]any{
			{"region": "east"}, {"region": "west"}, {"region": "east"},
		},
		reportFilter: []reportspec.Filter{{Field: "region", Value: "west"}},
		executorFilter: map[string][]reportspec.Filter{
			"e1": {{Field: "region", Value: "east"}},
			"e2": {},
		},
	}
	if got := plan.filterOf("e1"); len(got) != 1 || got[0].Value != "east" {
		t.Fatalf("执行人 e1 应优先取成员范围: %+v", got)
	}
	if got := plan.filterOf("e2"); len(got) != 0 {
		t.Fatalf("执行人 e2 显式空范围不应回退: %+v", got)
	}
	if got := plan.filterOf("e3"); len(got) != 1 || got[0].Value != "west" {
		t.Fatalf("未配置成员范围的执行人应回退任务级范围: %+v", got)
	}
	if rows := plan.draftOf("e1").([]map[string]any); len(rows) != 2 || rows[0]["region"] != "east" {
		t.Fatalf("e1 草稿应按范围筛选: %+v", rows)
	}
	if rows := plan.draftOf("e2").([]map[string]any); len(rows) != 3 {
		t.Fatalf("空范围应匹配全部行: %+v", rows)
	}
	if rows := plan.parentDraft().([]map[string]any); len(rows) != 3 || rows[1]["region"] != "west" {
		t.Fatalf("父任务草稿应保留完整母版行: %+v", rows)
	}
	e1Binding := plan.bindingOf("e1")
	if e1Binding == nil || e1Binding.ReportId != "rpt-1" || len(e1Binding.Filter) != 1 || e1Binding.Filter[0].Value != "east" {
		t.Fatalf("子任务绑定不正确: %+v", e1Binding)
	}
	parentBinding := plan.parentBinding()
	if parentBinding == nil || parentBinding.ReportId != "rpt-1" || parentBinding.ParentParticipates || parentBinding.Filter != nil {
		t.Fatalf("父任务绑定不正确: %+v", parentBinding)
	}

	objectPlan := &reportCreation{
		schema: &reportspec.Schema{
			Id: "form", Kind: reportspec.KindObject,
			Fields: []reportspec.Field{{Id: "name", Type: reportspec.TypeText, DefaultValue: json.RawMessage(`"默认"`)}},
		},
	}
	if draft, ok := objectPlan.draftOf("e1").(map[string]any); !ok || draft["name"] != "默认" {
		t.Fatalf("对象草稿应取模板默认值: %#v", draft)
	}
	if draft, ok := objectPlan.parentDraft().(map[string]any); !ok || draft["name"] != "默认" {
		t.Fatalf("对象父草稿应取模板默认值: %#v", draft)
	}
	excelPlan := &reportCreation{schema: &reportspec.Schema{Id: "excel", Kind: reportspec.KindExcel}}
	if draft, ok := excelPlan.draftOf("e1").(map[string]any); !ok || draft["fileId"] != nil {
		t.Fatalf("Excel 草稿应为空文件句柄: %#v", draft)
	}

	var nilPlan *reportCreation
	if nilPlan.filterOf("e1") != nil || nilPlan.draftOf("e1") != nil || nilPlan.parentDraft() != nil ||
		nilPlan.bindingOf("e1") != nil || nilPlan.parentBinding() != nil || nilPlan.assertDisjointRows([]string{"e1", "e2"}) != nil {
		t.Fatal("nil 计划各访问器应安全返回 nil")
	}
}

// TestReportCreationPlanRejectsOverlappingRows 验证多执行人表格分配时同一母版行命中多个范围会报 400。
func TestReportCreationPlanRejectsOverlappingRows(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "sheet", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{{Id: "region", Label: "区域", Type: reportspec.TypeText}},
	}
	plan := &reportCreation{
		schema:     schema,
		masterRows: []map[string]any{{"region": "east"}, {"region": "west"}},
		executorFilter: map[string][]reportspec.Filter{
			"e1": {{Field: "region", Value: "east"}},
			"e2": {},
		},
	}
	if err := plan.assertDisjointRows([]string{"e1"}); err != nil {
		t.Fatalf("单执行人不应校验重叠: %v", err)
	}
	err := plan.assertDisjointRows([]string{"e1", "e2"})
	if err == nil || !strings.Contains(err.Error(), "一条填报记录不能分派给多个子任务") ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("重叠分配应报 400: %v", err)
	}

	disjoint := &reportCreation{
		schema:     schema,
		masterRows: plan.masterRows,
		executorFilter: map[string][]reportspec.Filter{
			"e1": {{Field: "region", Value: "east"}},
			"e2": {{Field: "region", Value: "west"}},
		},
	}
	if err := disjoint.assertDisjointRows([]string{"e1", "e2"}); err != nil {
		t.Fatalf("互斥范围应放行: %v", err)
	}
	object := &reportCreation{schema: &reportspec.Schema{Id: "form", Kind: reportspec.KindObject}}
	if err := object.assertDisjointRows([]string{"e1", "e2"}); err != nil {
		t.Fatalf("非表格模板不做行重叠校验: %v", err)
	}
}

// TestParseReportFilterRawRejectsMalformed 验证成员级数据范围 JSON 解析对空值与坏格式的处理。
func TestParseReportFilterRawRejectsMalformed(t *testing.T) {
	for _, raw := range []json.RawMessage{nil, json.RawMessage("  "), json.RawMessage("null")} {
		if filters, err := parseReportFilterRaw(raw); err != nil || filters != nil {
			t.Fatalf("输入 %q 应返回 nil: %#v %v", raw, filters, err)
		}
	}
	if filters, err := parseReportFilterRaw(json.RawMessage(`[{"field":"region","value":"east"}]`)); err != nil ||
		len(filters) != 1 || filters[0].Field != "region" {
		t.Fatalf("合法范围解析不正确: %#v %v", filters, err)
	}
	if filters, err := parseReportFilterRaw(json.RawMessage(`[]`)); err != nil || filters == nil || len(filters) != 0 {
		t.Fatalf("空数组应解析为空切片: %#v %v", filters, err)
	}
	for _, raw := range []string{`{bad`, `"bad"`, `{}`} {
		_, err := parseReportFilterRaw(json.RawMessage(raw))
		if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "数据范围格式无效") {
			t.Fatalf("输入 %s 应报 400: %v", raw, err)
		}
	}
}

// TestParseExecutorReportFiltersSkipsNonExecutors 验证只提取非创建人执行人的有效数据范围并拒绝坏 JSON。
func TestParseExecutorReportFiltersSkipsNonExecutors(t *testing.T) {
	members := []MemberInput{
		{UserId: "u1", Role: memberRoleParticipant, Filter: json.RawMessage(`{bad`)},
		{UserId: "", Role: memberRoleExecutor, Filter: json.RawMessage(`{bad`)},
		{UserId: "creator", Role: memberRoleExecutor, Filter: json.RawMessage(`{bad`)},
		{UserId: " u3 ", Role: memberRoleExecutor, Filter: json.RawMessage(`[{"field":"region","value":"east"}]`)},
		{UserId: "u2", Role: memberRoleExecutor},
	}
	filters, err := parseExecutorReportFilters(members, "creator")
	if err != nil {
		t.Fatalf("跳过无效成员后不应报错: %v", err)
	}
	if len(filters) != 1 || len(filters["u3"]) != 1 || filters["u3"][0].Value != "east" {
		t.Fatalf("执行人范围提取不正确: %#v", filters)
	}
	if _, exists := filters["u2"]; exists {
		t.Fatalf("空范围不应落入 map: %#v", filters)
	}
	if _, err := parseExecutorReportFilters([]MemberInput{{
		UserId: "u4", Role: memberRoleExecutor, Filter: json.RawMessage(`{bad`),
	}}, "creator"); err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("执行人范围坏 JSON 应报 400: %v", err)
	}
}

// TestRawJSONValueAndBoolInt 验证 JSON 原文解码与布尔转 0/1 的边界行为。
func TestRawJSONValueAndBoolInt(t *testing.T) {
	for _, value := range []any{
		json.RawMessage(nil), json.RawMessage(`null`), json.RawMessage(`{bad`),
		"", "null", "{bad",
	} {
		if got := rawJSONValue(value); got != nil {
			t.Fatalf("输入 %#v 应解码为 nil: %#v", value, got)
		}
	}
	if got, ok := rawJSONValue(json.RawMessage(`{"a":1}`)).(map[string]any); !ok || got["a"] != float64(1) {
		t.Fatalf("RawMessage 对象解码不正确: %#v", got)
	}
	if got, ok := rawJSONValue(`{"a":1}`).(map[string]any); !ok || got["a"] != float64(1) {
		t.Fatalf("字符串对象解码不正确: %#v", got)
	}
	if got := rawJSONValue(`"1"`); got != "1" {
		t.Fatalf("字符串标量解码不正确: %#v", got)
	}
	mapValue := map[string]any{"a": 1}
	if got := rawJSONValue(mapValue); got == nil {
		t.Fatal("非字符串类型应原样返回")
	}
	if rawJSONValue(5) != 5 {
		t.Fatal("数字应原样返回")
	}
	if boolInt(true) != 1 || boolInt(false) != 0 {
		t.Fatal("布尔转整数不正确")
	}
}

// TestReportFileIDsOfExcelAndTable 验证填报值文件 ID 提取按 Excel 句柄或模板附件字段分流。
func TestReportFileIDsOfExcelAndTable(t *testing.T) {
	if got := reportFileIDsOf(nil, map[string]any{"fileId": "f1"}); got != nil {
		t.Fatalf("nil 结构应返回 nil: %#v", got)
	}
	excel := &reportspec.Schema{Id: "excel", Kind: reportspec.KindExcel}
	if got := reportFileIDsOf(excel, map[string]any{"fileIds": []any{"f1", "f2"}}); len(got) != 2 || got[0] != "f1" || got[1] != "f2" {
		t.Fatalf("Excel 多文件 ID 提取不正确: %#v", got)
	}
	if got := reportFileIDsOf(excel, map[string]any{"fileId": " f3 "}); len(got) != 1 || got[0] != "f3" {
		t.Fatalf("Excel 单文件 ID 应 trim: %#v", got)
	}
	object := &reportspec.Schema{
		Id: "form", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{{Id: "files", Label: "附件", Type: reportspec.TypeAttachment}},
	}
	if got := reportFileIDsOf(object, map[string]any{"files": []string{"f1", "f2"}, "other": []string{"x"}}); len(got) != 2 || got[0] != "f1" || got[1] != "f2" {
		t.Fatalf("对象附件 ID 提取不正确: %#v", got)
	}
	table := &reportspec.Schema{
		Id: "sheet", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{{Id: "files", Label: "附件", Type: reportspec.TypeAttachment}},
	}
	if got := reportFileIDsOf(table, []map[string]any{{"files": []any{"f4"}}, {"files": []any{"f4", "f5"}}}); len(got) != 2 || got[0] != "f4" || got[1] != "f5" {
		t.Fatalf("表格附件 ID 提取不正确: %#v", got)
	}
}
