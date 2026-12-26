package task

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/xlsx"
	tasksvc "stacktpl/server/internal/service/task"
	workflowsvc "stacktpl/server/internal/service/workflow"
)

// TestTaskReminderConfigMappersConvertChannels 验证提醒配置入参与出参映射保留字段并把 nil 渠道转为空数组。
func TestTaskReminderConfigMappersConvertChannels(t *testing.T) {
	if got := toTaskReminderConfigInput(nil); got != nil {
		t.Fatalf("nil 输入应返回 nil: %+v", got)
	}
	after := 45
	input := &v1.TaskReminderConfig{
		Executor: v1.TaskExecutorReminder{Cadence: "daily", Time: "09:30", DaysBefore: 2, Channels: []string{"in_app", "sms"}},
		Node:     v1.TaskNodeReminder{AfterMinutes: &after, Channels: []string{"email"}},
	}
	got := toTaskReminderConfigInput(input)
	if got == nil || got.Executor.Cadence != "daily" || got.Executor.Time != "09:30" || got.Executor.DaysBefore != 2 ||
		len(got.Executor.Channels) != 2 || got.Executor.Channels[0] != "in_app" || got.Executor.Channels[1] != "sms" ||
		got.Node.AfterMinutes == nil || *got.Node.AfterMinutes != 45 || len(got.Node.Channels) != 1 || got.Node.Channels[0] != "email" {
		t.Fatalf("提醒配置入参映射不正确: %+v", got)
	}

	out := toTaskReminderConfig(tasksvc.ReminderConfig{
		Executor: tasksvc.ExecutorReminderRule{Cadence: "off", Time: "09:00", DaysBefore: 3},
		Node:     tasksvc.NodeReminderRule{AfterMinutes: &after},
	})
	if out.Executor.Channels == nil || len(out.Executor.Channels) != 0 || out.Node.Channels == nil || len(out.Node.Channels) != 0 {
		t.Fatalf("nil 渠道应输出非 nil 空数组: %+v", out)
	}
	if out.Executor.Cadence != "off" || out.Executor.Time != "09:00" || out.Executor.DaysBefore != 3 ||
		out.Node.AfterMinutes == nil || *out.Node.AfterMinutes != 45 {
		t.Fatalf("提醒配置出参映射不正确: %+v", out)
	}
	withChannels := toTaskReminderConfig(tasksvc.ReminderConfig{
		Executor: tasksvc.ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{"in_app"}},
		Node:     tasksvc.NodeReminderRule{Channels: []string{"sms", "email"}},
	})
	if len(withChannels.Executor.Channels) != 1 || withChannels.Executor.Channels[0] != "in_app" ||
		len(withChannels.Node.Channels) != 2 || withChannels.Node.Channels[1] != "email" {
		t.Fatalf("非空渠道映射不正确: %+v", withChannels)
	}
}

// TestTaskWorkflowMappersConvertStatusesAndEdges 验证流程模板输入输出映射覆盖状态、边与 nil who 归一。
func TestTaskWorkflowMappersConvertStatusesAndEdges(t *testing.T) {
	input := toWorkflowInput(
		" 审批 ",
		[]v1.TaskWorkflowStatus{{Value: "todo", Label: "待办"}, {Value: "done", Label: "完成", Terminal: true}},
		"todo",
		[]v1.TaskWorkflowEdge{{From: "todo", To: "done", Who: []string{"creator", "executor"}, Via: "action"}},
	)
	if input.Name != " 审批 " || len(input.Statuses) != 2 || input.Statuses[1].Terminal != true ||
		input.Initial != "todo" || len(input.Edges) != 1 || input.Edges[0].Via != "action" ||
		len(input.Edges[0].Who) != 2 || input.Edges[0].Who[1] != "executor" {
		t.Fatalf("流程模板入参映射不正确: %+v", input)
	}
	payload := toTaskWorkflow(tasksvc.Workflow{
		Name:     "流程",
		Statuses: []workflowsvc.Status{{Value: "todo", Label: "待办", Terminal: false}},
		Initial:  "todo",
		Edges:    []workflowsvc.Edge{{From: "todo", To: "todo", Who: nil, Via: "direct"}},
	})
	if payload.Name != "流程" || len(payload.Statuses) != 1 || payload.Statuses[0].Value != "todo" || payload.Initial != "todo" {
		t.Fatalf("流程 payload 映射不正确: %+v", payload)
	}
	if payload.Edges == nil || len(payload.Edges) != 1 || payload.Edges[0].Who == nil || len(payload.Edges[0].Who) != 0 {
		t.Fatalf("nil who 应输出非 nil 空数组: %+v", payload.Edges)
	}
	created := gtime.New(time.Date(2026, 12, 4, 8, 30, 0, 0, time.UTC))
	item := toTaskWorkflowItem(workflowsvc.Row{
		Id: "wf-1", Name: "模板", Builtin: true, CreatedAt: created, UpdatedAt: created,
		Payload: workflowsvc.Payload{Name: "流程", Initial: "todo", Statuses: []workflowsvc.Status{{Value: "todo", Label: "待办"}}},
	})
	if item.Id != "wf-1" || item.Name != "模板" || !item.Builtin || item.Payload.Initial != "todo" ||
		item.CreatedAt == nil || *item.CreatedAt != "2026-12-04T08:30:00Z" || item.UpdatedAt == nil {
		t.Fatalf("流程模板行映射不正确: %+v", item)
	}
}

// TestTaskFileURLMapperMapsMetadata 验证文件地址结果到统一响应 DTO 的字段映射。
func TestTaskFileURLMapperMapsMetadata(t *testing.T) {
	contentType, ext := "application/vnd.ms-excel", "xlsx"
	got := toTaskFileURL(&tasksvc.FileURLResult{
		URL: "https://example.com/signed", OriginName: "模板.xlsx", ContentType: &contentType, Size: 1024, Ext: &ext,
	})
	if got.URL != "https://example.com/signed" || got.OriginName != "模板.xlsx" ||
		got.ContentType == nil || *got.ContentType != contentType || got.Size != 1024 ||
		got.Ext == nil || *got.Ext != ext {
		t.Fatalf("文件地址映射不正确: %+v", got)
	}
}

// TestTaskDetailMappersConvertCollections 验证任务详情各集合 DTO 映射保留字段、时间与空数组语义。
func TestTaskDetailMappersConvertCollections(t *testing.T) {
	name := "张三"
	created := gtime.New(time.Date(2026, 12, 4, 8, 30, 0, 0, time.UTC))
	links := toTaskLinks([]tasksvc.LinkBlock{{Kind: "link", URL: "/a"}})
	if len(links) != 1 || links[0].Kind != "link" || links[0].URL != "/a" {
		t.Fatalf("链接映射不正确: %+v", links)
	}
	if empty := toTaskLinks(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("nil 链接应转为空切片: %#v", empty)
	}
	attachments := toTaskAttachments([]tasksvc.DetailAttachment{{Id: "f1", Name: "文件", Size: 12}})
	if len(attachments) != 1 || attachments[0].Id != "f1" || attachments[0].Name != "文件" || attachments[0].Size != 12 {
		t.Fatalf("附件映射不正确: %+v", attachments)
	}
	members := toTaskMembers([]tasksvc.MemberItem{{UserId: "u1", Name: &name}, {UserId: "u2"}})
	if len(members) != 2 || members[0].UserId != "u1" || members[0].Name == nil || *members[0].Name != "张三" || members[1].Name != nil {
		t.Fatalf("成员映射不正确: %+v", members)
	}
	from, to := "todo", "done"
	actionAssignee := "李四"
	actions := toTaskActions([]tasksvc.ActionItem{{
		Id: "a1", RootActionId: "r1", IsLocking: true, FromStatus: &from, ToStatus: &to,
		CreatorId: "u1", CreatorName: &name, AssigneeId: "u2", AssigneeName: &actionAssignee, Status: "active",
	}})
	if len(actions) != 1 || actions[0].Id != "a1" || actions[0].RootActionId != "r1" || !actions[0].IsLocking ||
		actions[0].FromStatus == nil || *actions[0].FromStatus != "todo" || actions[0].ToStatus == nil ||
		*actions[0].ToStatus != "done" || actions[0].AssigneeName == nil || *actions[0].AssigneeName != "李四" ||
		actions[0].Status != "active" {
		t.Fatalf("动作映射不正确: %+v", actions)
	}
	reached := toTaskReached([]tasksvc.ReachedItem{{Status: "todo", At: created}, {Status: "done"}})
	if len(reached) != 2 || reached[0].Status != "todo" || reached[0].At == nil || *reached[0].At != "2026-12-04T08:30:00Z" || reached[1].At != nil {
		t.Fatalf("到达记录映射不正确: %+v", reached)
	}
	permissions := toTaskPermissions(tasksvc.TaskPermissions{
		IsAdmin: true, Locked: true, Transitions: nil, ActionTargets: []string{"review"},
		IsParticipant: true, CanManage: true, CanTransfer: true,
	})
	if permissions.Transitions == nil || len(permissions.Transitions) != 0 || len(permissions.ActionTargets) != 1 ||
		permissions.ActionTargets[0] != "review" || !permissions.IsAdmin || !permissions.Locked ||
		!permissions.IsParticipant || !permissions.CanManage || !permissions.CanTransfer {
		t.Fatalf("权限映射不正确: %+v", permissions)
	}
	child := toTaskDetailChild(tasksvc.ChildItem{
		TaskCard: tasksvc.TaskCard{
			Id: "c1", Name: "子任务", Status: "todo", StatusLabel: "待办", CreatorId: "u1", CreatorName: &name,
			ExecutorName: &name, DueAt: created, CreatedAt: created, Priority: func() *int { value := 2; return &value }(),
			Terminal: true, ChildCount: 1,
		},
	})
	if child.Id != "c1" || child.Name != "子任务" || child.Status != "todo" || child.StatusLabel != "待办" ||
		child.CreatorName == nil || child.ExecutorName == nil || child.DueAt == nil || child.CreatedAt == nil ||
		child.Priority == nil || *child.Priority != 2 || !child.Terminal || child.ChildCount != 1 {
		t.Fatalf("详情子任务映射不正确: %+v", child)
	}
}

// TestTaskCommentAndLogMappers 验证评论与活动流 DTO 映射附件、摘要与时间。
func TestTaskCommentAndLogMappers(t *testing.T) {
	author := "张三"
	created := gtime.New(time.Date(2026, 12, 4, 8, 30, 0, 0, time.UTC))
	comments := toTaskComments([]tasksvc.CommentItem{{
		Id: "c1", TaskId: "task-1", AuthorId: "u1", AuthorName: &author, Content: "评论",
		Attachments: []tasksvc.DetailAttachment{{Id: "f1", Name: "附件", Size: 5}}, CreatedAt: created,
	}})
	if len(comments) != 1 || comments[0].Id != "c1" || comments[0].TaskId != "task-1" ||
		comments[0].AuthorName == nil || *comments[0].AuthorName != "张三" ||
		len(comments[0].Attachments) != 1 || comments[0].Attachments[0].Id != "f1" ||
		comments[0].CreatedAt == nil || *comments[0].CreatedAt != "2026-12-04T08:30:00Z" {
		t.Fatalf("评论映射不正确: %+v", comments)
	}
	if empty := toTaskComments(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("nil 评论应转为空切片: %#v", empty)
	}
	excerpt := "摘要"
	detail := json.RawMessage(`{"from":"todo"}`)
	logs := toTaskLogs([]tasksvc.LogItem{{
		Id: "log-1", Event: "task.update", TargetId: nil, ActorId: "u1", ActorName: &author,
		Detail: detail, Excerpt: &excerpt, CreatedAt: created,
	}})
	if len(logs) != 1 || logs[0].Id != "log-1" || logs[0].Event != "task.update" ||
		string(logs[0].Detail) != `{"from":"todo"}` || logs[0].Excerpt == nil || *logs[0].Excerpt != "摘要" ||
		logs[0].CreatedAt == nil || *logs[0].CreatedAt != "2026-12-04T08:30:00Z" {
		t.Fatalf("日志映射不正确: %+v", logs)
	}
}

// TestTaskWriteInputMappersConvertPayloads 验证下发对象、成员范围、内容区与填报绑定入参映射。
func TestTaskWriteInputMappersConvertPayloads(t *testing.T) {
	if toContentInput(nil) != nil {
		t.Fatal("nil 内容输入应返回 nil")
	}
	content := toContentInput(&v1.TaskContentInput{
		Links: []v1.TaskLinkBlock{{Kind: "link", URL: "/a"}}, Attachments: []string{"f1"},
	})
	if content == nil || len(content.Links) != 1 || content.Links[0].URL != "/a" || len(content.Attachments) != 1 || content.Attachments[0] != "f1" {
		t.Fatalf("内容区映射不正确: %+v", content)
	}
	if emptyContent := toContentInput(&v1.TaskContentInput{}); emptyContent == nil || emptyContent.Links == nil || len(emptyContent.Links) != 0 {
		t.Fatalf("空内容区链接应为空切片: %+v", emptyContent)
	}

	targets := toDispatchTargets([]v1.TaskDispatchTargetInput{
		{UserId: "u1", Mode: "manual", RowIndexes: []int{0}, Filter: map[string]any{"field": "a"}},
		{UserId: "u2"},
	})
	if len(targets) != 2 || targets[0].UserId != "u1" || targets[0].Mode != "manual" ||
		len(targets[0].RowIndexes) != 1 || !strings.Contains(string(targets[0].Filter), `"field":"a"`) || targets[1].Filter != nil {
		t.Fatalf("下发对象映射不正确: %+v", targets)
	}
	if emptyTargets := toDispatchTargets(nil); emptyTargets == nil || len(emptyTargets) != 0 {
		t.Fatalf("nil 下发对象应转为空切片: %#v", emptyTargets)
	}

	members := toTaskMemberInputs([]v1.TaskCreateMemberInput{
		{UserId: "u1", Role: "executor", Filter: []map[string]any{{"field": "region", "value": "east"}}},
		{UserId: "u2", Role: "participant"},
	})
	if len(members) != 2 || members[0].UserId != "u1" || members[0].Role != "executor" ||
		!strings.Contains(string(members[0].Filter), `"region"`) || members[1].Filter != nil {
		t.Fatalf("成员映射不正确: %+v", members)
	}
	if emptyMembers := toTaskMemberInputs(nil); emptyMembers == nil || len(emptyMembers) != 0 {
		t.Fatalf("nil 成员应转为空切片: %#v", emptyMembers)
	}

	if toReportCreateInput(nil) != nil {
		t.Fatal("nil 填报绑定应返回 nil")
	}
	report := toReportCreateInput(&v1.TaskReportBindingInput{
		ReportId: "rpt-1",
		Filter:   []v1.TaskReportFilterItem{{Field: "region", Value: "east"}},
		Rows:     json.RawMessage(`[{"region":"east"}]`),
	})
	if report == nil || report.ReportId != "rpt-1" || len(report.Filter) != 1 || report.Filter[0].Field != "region" ||
		report.Filter[0].Value != "east" || string(report.Rows) != `[{"region":"east"}]` {
		t.Fatalf("填报绑定映射不正确: %+v", report)
	}
	if emptyReport := toReportCreateInput(&v1.TaskReportBindingInput{ReportId: "rpt-2"}); emptyReport.Filter == nil || len(emptyReport.Filter) != 0 {
		t.Fatalf("空筛选应输出非 nil 切片: %+v", emptyReport)
	}
}

// TestSplitReminderChannelsAndExcelPreviewMapper 验证逗号拆分提醒渠道与 Excel 预览结果到响应 DTO 的映射。
func TestSplitReminderChannelsAndExcelPreviewMapper(t *testing.T) {
	if got := splitReminderChannels(" email, sms,,in_app "); len(got) != 3 || got[0] != "email" || got[1] != "sms" || got[2] != "in_app" {
		t.Fatalf("渠道拆分不正确: %#v", got)
	}
	if empty := splitReminderChannels(" , "); empty == nil || len(empty) != 0 {
		t.Fatalf("空渠道应返回非 nil 空切片: %#v", empty)
	}

	row, excelRow := 1, 3
	result := &xlsx.PreviewResult{
		Value:  map[string]any{"name": "表格"},
		Issues: []xlsx.PreviewIssue{{Row: &row, Field: "name", Message: "必填", ExcelRow: &excelRow}},
		Excel:  &xlsx.ExcelMeta{SheetName: "Sheet1", RowCount: 10, SheetNames: []string{"Sheet1", "Sheet2"}},
	}
	issues, excel := previewExcelResponseOf(result)
	if len(issues) != 1 || issues[0].Row == nil || *issues[0].Row != 1 || issues[0].Field != "name" ||
		issues[0].Message != "必填" || issues[0].ExcelRow == nil || *issues[0].ExcelRow != 3 {
		t.Fatalf("预览问题映射不正确: %+v", issues)
	}
	if excel == nil || excel.SheetName != "Sheet1" || excel.RowCount != 10 ||
		len(excel.SheetNames) != 2 || excel.SheetNames[1] != "Sheet2" {
		t.Fatalf("预览元信息映射不正确: %+v", excel)
	}
	emptyIssues, emptyExcel := previewExcelResponseOf(&xlsx.PreviewResult{})
	if emptyIssues == nil || len(emptyIssues) != 0 || emptyExcel != nil {
		t.Fatalf("空预览结果应输出空问题切片与 nil 元信息: %+v %+v", emptyIssues, emptyExcel)
	}
}

// TestParseTaskPriorityFilterHandlesEmptySegments 验证优先级筛选跳过空段、去重并拒绝负值或超范围值。
func TestParseTaskPriorityFilterHandlesEmptySegments(t *testing.T) {
	priority, err := parseTaskPriorityFilter("0,,1, 0 ,")
	if err != nil || len(priority) != 2 || priority[0] != 0 || priority[1] != 1 {
		t.Fatalf("空段应跳过且去重: %#v %v", priority, err)
	}
	if got, err := parseTaskPriorityFilter(" 2 "); err != nil || len(got) != 1 || got[0] != 2 {
		t.Fatalf("单个优先级解析不正确: %#v %v", got, err)
	}
	for _, value := range []string{"-1", "3", "0,4", "a", "1,b"} {
		_, err := parseTaskPriorityFilter(value)
		if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("非法优先级 %q 应报 400: %v", value, err)
		}
	}
}

// TestTaskFileURLMapperPreservesNilMetadata 验证文件 URL 映射在缺少内容类型和扩展名时保持 nil。
func TestTaskFileURLMapperPreservesNilMetadata(t *testing.T) {
	got := toTaskFileURL(&tasksvc.FileURLResult{URL: "https://example.com/a", OriginName: "a.txt", Size: 10})
	if got.ContentType != nil || got.Ext != nil || got.URL != "https://example.com/a" || got.Size != 10 {
		t.Fatalf("nil 元数据应保持 nil: %+v", got)
	}
}
