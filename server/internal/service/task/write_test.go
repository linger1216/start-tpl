package task_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
	tasksvc "stacktpl/server/internal/service/task"
)

func insertWorkflow(t *testing.T, ctx context.Context, payload map[string]any) string {
	t.Helper()
	id := ids.New()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("序列化流程模板: %v", err)
	}
	if _, err = dao.TcWorkflow.Ctx(ctx).Data(do.TcWorkflow{
		Id: id, Payload: string(body), Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建流程模板: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.TcWorkflow.Ctx(ctx).Where(dao.TcWorkflow.Columns().Id, id).Unscoped().Delete()
	})
	return id
}

func insertOwnedTaskFile(t *testing.T, ctx context.Context, name, uploaderID string) string {
	t.Helper()
	id := insertTaskFile(t, ctx, name, 1)
	if _, err := dao.SysFile.Ctx(ctx).Data(do.SysFile{CreatedBy: uploaderID}).Where(dao.SysFile.Columns().Id, id).Update(); err != nil {
		t.Fatalf("设置文件上传人: %v", err)
	}
	return id
}

func intPointer(value int) *int {
	return &value
}

func loadTaskEntity(t *testing.T, ctx context.Context, id string) entity.TcTask {
	t.Helper()
	record, err := dao.TcTask.Ctx(ctx).
		Where(dao.TcTask.Columns().Id, id).Unscoped().One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取任务 %s: %v", id, err)
	}
	var row entity.TcTask
	if err = record.Struct(&row); err != nil {
		t.Fatalf("解析任务: %v", err)
	}
	return row
}

func TestCreateTaskSnapshotAndClosedAt(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "建任务用户")
	fileID := insertOwnedTaskFile(t, ctx, "快照附件.txt", creator)
	workflowID := insertWorkflow(t, ctx, map[string]any{
		"name": "终态起始流程", "initial": "done",
		"statuses": []map[string]any{
			{"value": "done", "label": "完成", "terminal": true},
		},
		"edges": []any{},
	})

	taskID, err := tasksvc.Create(ctx, creator, "建任务用户", tasksvc.CreateInput{
		Name: "  创建快照任务  ", Description: "说明", WorkflowId: workflowID,
		Payload: &tasksvc.ContentInput{
			Links:       []tasksvc.LinkBlock{{Kind: "link", URL: "https://example.com/a"}},
			Attachments: []string{fileID},
		},
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)

	row := loadTaskEntity(t, ctx, taskID)
	if row.Name != "创建快照任务" || row.FlowStatus != "done" || row.CreatorId != creator {
		t.Fatalf("任务本体不正确: %+v", row)
	}
	if row.ClosedAt == nil {
		t.Fatal("终态初始状态应写 closed_at")
	}
	var payload struct {
		Workflow struct {
			Name    string `json:"name"`
			Initial string `json:"initial"`
		} `json:"workflow"`
		Links       []map[string]any `json:"links"`
		Attachments []string         `json:"attachments"`
	}
	if err = json.Unmarshal([]byte(row.Payload), &payload); err != nil {
		t.Fatalf("解析 payload: %v", err)
	}
	if payload.Workflow.Name != "终态起始流程" || payload.Workflow.Initial != "done" {
		t.Fatalf("流程快照不正确: %+v", payload.Workflow)
	}
	if len(payload.Links) != 1 || len(payload.Attachments) != 1 || payload.Attachments[0] != fileID {
		t.Fatalf("内容区不正确: %+v", payload)
	}

	logCount, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "task.create").
		Count()
	if err != nil || logCount != 1 {
		t.Fatalf("创建日志应恰好 1 条: %d %v", logCount, err)
	}
	logRecord, err := dao.TcLog.Ctx(ctx).Where(dao.TcLog.Columns().TaskId, taskID).One()
	if err != nil || logRecord.IsEmpty() {
		t.Fatalf("读取创建日志: %v", err)
	}
	if logRecord[dao.TcLog.Columns().ToStatus].String() != "done" ||
		logRecord[dao.TcLog.Columns().ActorId].String() != creator {
		t.Fatalf("创建日志内容不正确: %+v", logRecord)
	}

	refCount, err := dao.TcAttachmentRef.Ctx(ctx).
		Where(dao.TcAttachmentRef.Columns().SourceType, "task").
		Where(dao.TcAttachmentRef.Columns().SourceId, taskID).
		WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
		Count()
	if err != nil || refCount != 1 {
		t.Fatalf("附件引用应写 1 条: %d %v", refCount, err)
	}
}

func TestCreateTaskNonTerminalAndNotFound(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "普通建任务用户")
	workflowID := insertWorkflow(t, ctx, map[string]any{
		"name": "进行中流程", "initial": "open",
		"statuses": []map[string]any{
			{"value": "open", "label": "进行中"},
		},
		"edges": []any{},
	})

	taskID, err := tasksvc.Create(ctx, creator, "普通建任务用户", tasksvc.CreateInput{
		Name: "进行中任务", WorkflowId: workflowID,
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	if row := loadTaskEntity(t, ctx, taskID); row.ClosedAt != nil {
		t.Fatalf("非终态初始状态不应写 closed_at: %+v", row.ClosedAt)
	}

	if _, err = tasksvc.Create(ctx, creator, "普通建任务用户", tasksvc.CreateInput{
		Name: "模板缺失", WorkflowId: "missing-workflow",
	}); err == nil || gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("模板不存在应返回 404: %v", err)
	}
}

func TestUpdateTaskPermissionAndFields(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "修改任务创建者")
	outsider := insertTaskUser(t, ctx, "修改任务局外人")
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{
		"workflow": workflowPayload(),
		"links":    []map[string]any{{"kind": "link", "url": "https://example.com/old"}},
	})
	insertTaskRow(t, ctx, taskID, "旧任务名", "", creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, taskID)

	if _, err := tasksvc.UpdateWithSync(ctx, outsider, "修改任务局外人", taskID, tasksvc.UpdateInput{Name: "越权修改"}); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建者修改应 403: %v", err)
	}

	description := "新说明"
	priority := 1
	if _, err := tasksvc.UpdateWithSync(ctx, creator, "修改任务创建者", taskID, tasksvc.UpdateInput{
		Name: "新任务名", Description: &description, ClearDueAt: true, Priority: &priority,
		Payload: &tasksvc.ContentInput{
			Links: []tasksvc.LinkBlock{{Kind: "link", URL: "https://example.com/new"}},
		},
	}); err != nil {
		t.Fatalf("创建者修改: %v", err)
	}
	row := loadTaskEntity(t, ctx, taskID)
	if row.Name != "新任务名" || row.Description != "新说明" || row.Priority != 1 || row.UpdatedBy != creator {
		t.Fatalf("修改结果不正确: %+v", row)
	}
	if row.DueAt != nil {
		t.Fatalf("清空截止时间应写 NULL: %+v", row.DueAt)
	}
	if !containsTaskLink(row.Payload, "https://example.com/new") {
		t.Fatalf("内容区未更新: %s", row.Payload)
	}
	if containsTaskLink(row.Payload, "https://example.com/old") {
		t.Fatalf("旧链接应被替换: %s", row.Payload)
	}
	logCount, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "task.update").
		Count()
	if err != nil || logCount != 1 {
		t.Fatalf("修改日志应 1 条: %d %v", logCount, err)
	}
}

func TestAttachTaskIdempotentAndConflict(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "附件维护创建者")
	outsider := insertTaskUser(t, ctx, "附件维护局外人")
	fileA := insertOwnedTaskFile(t, ctx, "附件甲.txt", creator)
	fileB := insertOwnedTaskFile(t, ctx, "附件乙.txt", creator)
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{
		"workflow":    workflowPayload(),
		"links":       []map[string]any{{"kind": "link", "url": "https://example.com/keep"}},
		"attachments": []string{fileA},
	})
	insertTaskRow(t, ctx, taskID, "附件任务", "", creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, taskID)

	if _, err := tasksvc.AttachWithSync(ctx, outsider, "附件维护局外人", taskID, tasksvc.AttachInput{
		Attachments: []string{fileA, fileB}, HasExpected: true, Expected: []string{fileA},
	}); err == nil || gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建者维护附件应 403: %v", err)
	}

	if _, err := tasksvc.AttachWithSync(ctx, creator, "附件维护创建者", taskID, tasksvc.AttachInput{
		Attachments: []string{fileA, fileB}, HasExpected: true, Expected: []string{fileA},
	}); err != nil {
		t.Fatalf("首次维护附件: %v", err)
	}
	if _, err := tasksvc.AttachWithSync(ctx, creator, "附件维护创建者", taskID, tasksvc.AttachInput{
		Attachments: []string{fileA, fileB}, HasExpected: true, Expected: []string{fileA, fileB},
	}); err != nil {
		t.Fatalf("幂等维护附件: %v", err)
	}
	refCount, err := dao.TcAttachmentRef.Ctx(ctx).
		Where(dao.TcAttachmentRef.Columns().SourceType, "task").
		Where(dao.TcAttachmentRef.Columns().SourceId, taskID).
		WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
		Count()
	if err != nil || refCount != 2 {
		t.Fatalf("附件引用应幂等为 2 条: %d %v", refCount, err)
	}
	logCount, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "task.update").
		Count()
	if err != nil || logCount != 1 {
		t.Fatalf("附件未变化时不应重复写日志: %d %v", logCount, err)
	}
	row := loadTaskEntity(t, ctx, taskID)
	if !containsTaskLink(row.Payload, "https://example.com/keep") {
		t.Fatalf("维护附件应保留链接: %s", row.Payload)
	}

	if _, err := tasksvc.AttachWithSync(ctx, creator, "附件维护创建者", taskID, tasksvc.AttachInput{
		Attachments: []string{fileA}, HasExpected: true, Expected: []string{fileA},
	}); err == nil || gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("预期附件不一致应 409: %v", err)
	}

	if _, err := tasksvc.AttachWithSync(ctx, creator, "附件维护创建者", taskID, tasksvc.AttachInput{
		Attachments: []string{fileA}, HasExpected: true, Expected: []string{fileA, fileB},
	}); err != nil {
		t.Fatalf("移除附件: %v", err)
	}
	refCount, err = dao.TcAttachmentRef.Ctx(ctx).
		Where(dao.TcAttachmentRef.Columns().SourceType, "task").
		Where(dao.TcAttachmentRef.Columns().SourceId, taskID).
		WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
		Count()
	if err != nil || refCount != 1 {
		t.Fatalf("移除附件后引用应为 1 条: %d %v", refCount, err)
	}
}

func TestRemoveTaskSubtreeAndReferences(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "删除任务创建者")
	parentExecutor := insertTaskUser(t, ctx, "父任务执行人")
	outsider := insertTaskUser(t, ctx, "删除任务局外人")
	fileID := insertOwnedTaskFile(t, ctx, "删除任务附件.txt", creator)

	parentID, childID, grandID := ids.New(), ids.New(), ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	childPayload := marshalTaskPayload(t, map[string]any{
		"workflow": workflowPayload(), "attachments": []string{fileID},
	})
	insertTaskRow(t, ctx, parentID, "删除父任务", "", creator, parentExecutor, "open", payload, nil, nil)
	insertTaskRow(t, ctx, childID, "删除子任务", parentID, creator, "", "open", childPayload, nil, nil)
	insertTaskRow(t, ctx, grandID, "删除孙任务", childID, creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID, childID, grandID)

	if _, err := tasksvc.AttachWithSync(ctx, creator, "删除任务创建者", childID, tasksvc.AttachInput{
		Attachments: []string{fileID},
	}); err != nil {
		t.Fatalf("为子任务写引用: %v", err)
	}
	commentID := ids.New()
	if _, err := dao.TcComment.Ctx(ctx).Data(do.TcComment{
		Id: commentID, TaskId: childID, AuthorId: creator, Content: "删除任务评论",
		Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建子任务评论: %v", err)
	}
	for _, id := range []string{childID, grandID} {
		if _, err := dao.TcTaskReport.Ctx(ctx).Data(do.TcTaskReport{
			Id: ids.New(), TaskId: id, Draft: `[]`, Revision: 0, Status: 1,
			CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
		}).Insert(); err != nil {
			t.Fatalf("创建任务 %s 填报行: %v", id, err)
		}
	}
	refRows := []struct {
		taskID     string
		sourceType string
		sourceID   string
	}{
		{childID, "comment", commentID},
		{childID, "report_draft", childID},
		{childID, "report_synced", childID},
		{grandID, "report_synced", grandID},
	}
	for _, row := range refRows {
		insertTaskAttachmentRef(t, ctx, row.taskID, row.sourceType, row.sourceID, fileID)
	}

	count, err := tasksvc.Remove(ctx, parentExecutor, "父任务执行人", childID)
	if err != nil || count != 2 {
		t.Fatalf("父任务执行人应可删子任务及后代: %d %v", count, err)
	}
	for _, id := range []string{childID, grandID} {
		if row := loadTaskEntity(t, ctx, id); row.DeletedAt == nil {
			t.Fatalf("任务 %s 应被软删: %+v", id, row.DeletedAt)
		}
	}
	if row := loadTaskEntity(t, ctx, parentID); row.DeletedAt != nil {
		t.Fatalf("父任务不应被连带删除: %+v", row.DeletedAt)
	}
	refCount, err := dao.TcAttachmentRef.Ctx(ctx).
		WhereIn(dao.TcAttachmentRef.Columns().TaskId, []string{childID, grandID}).
		WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
		Count()
	if err != nil || refCount != 0 {
		t.Fatalf("删除任务树后 task/comment/report 引用都应清理: %d %v", refCount, err)
	}
	keptRefs, err := dao.TcAttachmentRef.Ctx(ctx).Unscoped().
		WhereIn(dao.TcAttachmentRef.Columns().TaskId, []string{childID, grandID}).
		Count()
	if err != nil || keptRefs != len(refRows)+1 {
		t.Fatalf("附件引用应软删保留: %d %v", keptRefs, err)
	}
	for _, row := range refRows {
		active, countErr := dao.TcAttachmentRef.Ctx(ctx).
			Where(dao.TcAttachmentRef.Columns().TaskId, row.taskID).
			Where(dao.TcAttachmentRef.Columns().SourceType, row.sourceType).
			Where(dao.TcAttachmentRef.Columns().SourceId, row.sourceID).
			WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
			Count()
		if countErr != nil || active != 0 {
			t.Fatalf("%s 引用 %s 未清理: %d %v", row.sourceType, row.sourceID, active, countErr)
		}
	}
	removeLogs, err := dao.TcLog.Ctx(ctx).
		WhereIn(dao.TcLog.Columns().TaskId, []string{childID, grandID}).
		Where(dao.TcLog.Columns().Event, "task.remove").
		Count()
	if err != nil || removeLogs != 2 {
		t.Fatalf("后代应各写一条删除日志: %d %v", removeLogs, err)
	}

	if _, err = tasksvc.Remove(ctx, outsider, "删除任务局外人", parentID); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非相关方删除应 403: %v", err)
	}
	if count, err = tasksvc.Remove(ctx, creator, "删除任务创建者", parentID); err != nil || count != 1 {
		t.Fatalf("创建者删除父任务: %d %v", count, err)
	}
}

func TestCreateTaskFanoutMembers(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "fanout 创建者")
	executorA := insertTaskUser(t, ctx, "fanout 执行人甲")
	executorB := insertTaskUser(t, ctx, "fanout 执行人乙")
	participant := insertTaskUser(t, ctx, "fanout 参与者")
	workflowID := insertWorkflow(t, ctx, workflowPayload())
	fileID := insertOwnedTaskFile(t, ctx, "fanout 附件.txt", creator)
	due := gtime.New(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	priority := 1

	parentID, err := tasksvc.Create(ctx, creator, "fanout 创建者", tasksvc.CreateInput{
		Name: "多执行人任务", Description: " 任务说明 ", DueAt: due, Priority: &priority,
		WorkflowId: workflowID,
		Members: []tasksvc.MemberInput{
			{UserId: creator, Role: "participant"},
			{UserId: executorA, Role: "executor"},
			{UserId: executorB, Role: "executor"},
			{UserId: participant, Role: "participant"},
		},
		Payload: &tasksvc.ContentInput{
			Links:       []tasksvc.LinkBlock{{Kind: "link", URL: "https://example.com/fanout"}},
			Attachments: []string{fileID},
		},
	})
	if err != nil {
		t.Fatalf("创建多执行人任务: %v", err)
	}
	cleanupTaskRows(t, ctx, parentID)

	taskCols := dao.TcTask.Columns()
	records, err := dao.TcTask.Ctx(ctx).
		Where(taskCols.ParentId, parentID).WhereNull(taskCols.DeletedAt).
		OrderAsc(taskCols.Id).All()
	if err != nil {
		t.Fatalf("读取子任务: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("多执行人应生成 2 个子任务: %d", len(records))
	}
	childIDs := make([]string, 0, len(records))
	for _, record := range records {
		childIDs = append(childIDs, record[taskCols.Id].String())
	}
	cleanupTaskRows(t, ctx, childIDs...)

	parent := loadTaskEntity(t, ctx, parentID)
	if parent.ParentId != "" || parent.ExecutorId != creator || parent.CreatorId != creator {
		t.Fatalf("父任务归属不正确: %+v", parent)
	}
	if parent.Name != "多执行人任务" || parent.Description != "任务说明" ||
		parent.Priority != priority || parent.DueAt == nil || !parent.DueAt.Time.Equal(due.Time) {
		t.Fatalf("父任务字段复制不正确: %+v", parent)
	}
	if parent.FlowStatus != "open" || parent.ClosedAt != nil {
		t.Fatalf("父任务状态不正确: %+v", parent)
	}

	parentMembers := taskMemberIDs(t, ctx, parentID)
	if len(parentMembers) != 1 || parentMembers[0] != participant {
		t.Fatalf("父任务参与者应只有非执行人: %+v", parentMembers)
	}

	childExecutors := map[string]bool{}
	for _, record := range records {
		var child entity.TcTask
		if err = record.Struct(&child); err != nil {
			t.Fatalf("解析子任务: %v", err)
		}
		childExecutors[child.ExecutorId] = true
		if child.ParentId != parentID || child.CreatorId != creator {
			t.Fatalf("子任务归属不正确: %+v", child)
		}
		if child.Name != parent.Name || child.Description != parent.Description ||
			child.Priority != parent.Priority || child.DueAt == nil || !child.DueAt.Time.Equal(due.Time) {
			t.Fatalf("子任务字段复制不正确: %+v", child)
		}
		if child.FlowStatus != "open" || child.ClosedAt != nil {
			t.Fatalf("子任务状态不正确: %+v", child)
		}
		urls, attachments := taskContentSnapshot(t, child.Payload)
		if !slices.Equal(urls, []string{"https://example.com/fanout"}) ||
			!slices.Equal(attachments, []string{fileID}) {
			t.Fatalf("子任务内容未复制: urls=%+v attachments=%+v", urls, attachments)
		}
		if members := taskMemberIDs(t, ctx, child.Id); len(members) != 0 {
			t.Fatalf("子任务不应写参与者: %+v", members)
		}
	}
	if !childExecutors[executorA] || !childExecutors[executorB] || len(childExecutors) != 2 {
		t.Fatalf("子任务执行人不正确: %+v", childExecutors)
	}

	for _, taskID := range append([]string{parentID}, childIDs...) {
		count, err := dao.TcLog.Ctx(ctx).
			Where(dao.TcLog.Columns().TaskId, taskID).
			Where(dao.TcLog.Columns().Event, "task.create").
			Count()
		if err != nil || count != 1 {
			t.Fatalf("任务 %s 的创建日志应恰好 1 条: %d %v", taskID, count, err)
		}
		refCount, err := dao.TcAttachmentRef.Ctx(ctx).
			Where(dao.TcAttachmentRef.Columns().SourceType, "task").
			Where(dao.TcAttachmentRef.Columns().SourceId, taskID).
			WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
			Count()
		if err != nil || refCount != 1 {
			t.Fatalf("任务 %s 的附件引用应 1 条: %d %v", taskID, refCount, err)
		}
	}

	childDetail := loadTaskCreateDetail(t, ctx, childIDs[0])
	if childDetail.ParentId != parentID {
		t.Fatalf("子任务创建日志应记录 parentId: %+v", childDetail)
	}
}

func taskMemberIDs(t *testing.T, ctx context.Context, taskID string) []string {
	t.Helper()
	cols := dao.TcMember.Columns()
	records, err := dao.TcMember.Ctx(ctx).
		Where(cols.TaskId, taskID).WhereNull(cols.DeletedAt).
		OrderAsc(cols.Id).Fields(cols.UserId).All()
	if err != nil {
		t.Fatalf("读取任务成员: %v", err)
	}
	idsValue := make([]string, 0, len(records))
	for _, record := range records {
		idsValue = append(idsValue, record[cols.UserId].String())
	}
	return idsValue
}

func loadTaskCreateDetail(t *testing.T, ctx context.Context, taskID string) struct {
	ParentId      string          `json:"parentId"`
	Mode          string          `json:"mode"`
	AllocatedRows int             `json:"allocatedRows"`
	Filter        json.RawMessage `json:"filter"`
} {
	t.Helper()
	record, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "task.create").
		One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取任务 %s 的创建日志: %v", taskID, err)
	}
	var detail struct {
		ParentId      string          `json:"parentId"`
		Mode          string          `json:"mode"`
		AllocatedRows int             `json:"allocatedRows"`
		Filter        json.RawMessage `json:"filter"`
	}
	if err = json.Unmarshal([]byte(record[dao.TcLog.Columns().Detail].String()), &detail); err != nil {
		t.Fatalf("解析创建日志: %v", err)
	}
	return detail
}

func TestDispatchTask(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "下发创建者")
	executor := insertTaskUser(t, ctx, "下发执行人")
	outsider := insertTaskUser(t, ctx, "下发局外人")
	targetA := insertTaskUser(t, ctx, "下发对象甲")
	targetB := insertTaskUser(t, ctx, "下发对象乙")
	fileID := insertOwnedTaskFile(t, ctx, "下发附件.txt", creator)
	due := gtime.New(time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC))
	priority := 2

	parentID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{
		"workflow":    workflowPayload(),
		"links":       []map[string]any{{"kind": "link", "url": "https://example.com/dispatch"}},
		"attachments": []string{fileID},
	})
	insertTaskRow(t, ctx, parentID, "下发父任务", "", creator, executor, "open", payload, &priority, nil)
	setTaskDescriptionAndDue(t, ctx, parentID, "父任务说明", due)
	cleanupTaskRows(t, ctx, parentID)
	before := loadTaskEntity(t, ctx, parentID)

	if _, err := tasksvc.Dispatch(ctx, outsider, "下发局外人", parentID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{{UserId: targetA}},
	}); err == nil || gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非执行人下发应 403: %v", err)
	}

	childIDs, err := tasksvc.Dispatch(ctx, executor, "下发执行人", parentID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{
			{UserId: targetA},
			{UserId: targetB, Filter: json.RawMessage(`[{"field":"region","value":"east"}]`)},
		},
	})
	if err != nil {
		t.Fatalf("下发任务: %v", err)
	}
	if len(childIDs) != 2 {
		t.Fatalf("应返回 2 个子任务: %+v", childIDs)
	}
	cleanupTaskRows(t, ctx, childIDs...)

	after := loadTaskEntity(t, ctx, parentID)
	if after.ExecutorId != before.ExecutorId || after.FlowStatus != before.FlowStatus ||
		after.Description != before.Description || !sameTestTaskTime(after.DueAt, before.DueAt) ||
		after.Priority != before.Priority || after.ClosedAt != nil {
		t.Fatalf("下发不应改变父任务: before=%+v after=%+v", before, after)
	}

	taskCols := dao.TcTask.Columns()
	for index, childID := range childIDs {
		child := loadTaskEntity(t, ctx, childID)
		expectedExecutor := []string{targetA, targetB}[index]
		if child.ParentId != parentID || child.CreatorId != executor || child.ExecutorId != expectedExecutor {
			t.Fatalf("子任务归属不正确: %+v", child)
		}
		if child.Name != before.Name || child.Description != before.Description ||
			child.Priority != before.Priority || !sameTestTaskTime(child.DueAt, before.DueAt) {
			t.Fatalf("子任务应复制父任务字段: %+v", child)
		}
		if child.FlowStatus != before.FlowStatus || child.ClosedAt != nil {
			t.Fatalf("子任务状态不正确: %+v", child)
		}
		urls, attachments := taskContentSnapshot(t, child.Payload)
		if !slices.Equal(urls, []string{"https://example.com/dispatch"}) ||
			!slices.Equal(attachments, []string{fileID}) {
			t.Fatalf("子任务内容未复制: urls=%+v attachments=%+v", urls, attachments)
		}
		detail := loadTaskCreateDetail(t, ctx, childID)
		if detail.ParentId != parentID {
			t.Fatalf("子任务创建日志应记录 parentId: %+v", detail)
		}
		logCount, err := dao.TcLog.Ctx(ctx).
			Where(dao.TcLog.Columns().TaskId, childID).
			Where(dao.TcLog.Columns().Event, "task.create").
			Count()
		if err != nil || logCount != 1 {
			t.Fatalf("子任务创建日志应 1 条: %d %v", logCount, err)
		}
		refCount, err := dao.TcAttachmentRef.Ctx(ctx).
			Where(dao.TcAttachmentRef.Columns().SourceType, "task").
			Where(dao.TcAttachmentRef.Columns().SourceId, childID).
			WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
			Count()
		if err != nil || refCount != 1 {
			t.Fatalf("子任务附件引用应 1 条: %d %v", refCount, err)
		}
		if members := taskMemberIDs(t, ctx, childID); len(members) != 0 {
			t.Fatalf("下发子任务不应写参与者: %+v", members)
		}
	}

	if _, err = tasksvc.Dispatch(ctx, executor, "下发执行人", parentID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{{UserId: targetA}, {UserId: targetA}},
	}); !taskBadRequest(err) {
		t.Fatalf("重复下发对象应 400: %v", err)
	}
	manyTargets := make([]tasksvc.DispatchTarget, 0, 101)
	for index := 0; index < 101; index++ {
		manyTargets = append(manyTargets, tasksvc.DispatchTarget{UserId: ids.New()})
	}
	if _, err = tasksvc.Dispatch(ctx, executor, "下发执行人", parentID, tasksvc.DispatchInput{
		Targets: manyTargets,
	}); !taskBadRequest(err) {
		t.Fatalf("超过 100 个下发对象应 400: %v", err)
	}
	if _, err = tasksvc.Dispatch(ctx, executor, "下发执行人", parentID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{{UserId: ids.New()}},
	}); err == nil || gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("下发对象不存在应 404: %v", err)
	}

	if _, err = dao.TcTask.Ctx(ctx).Where(taskCols.Id, parentID).
		Data(gdb.Map{taskCols.ClosedAt: gtime.Now()}).Update(); err != nil {
		t.Fatalf("设置父任务终态: %v", err)
	}
	if _, err = tasksvc.Dispatch(ctx, executor, "下发执行人", parentID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{{UserId: targetA}},
	}); !taskBadRequest(err) {
		t.Fatalf("终态任务下发应 400: %v", err)
	}
	if _, err = dao.TcTask.Ctx(ctx).Where(taskCols.Id, parentID).
		Data(gdb.Map{taskCols.ClosedAt: gdb.Raw("NULL")}).Update(); err != nil {
		t.Fatalf("恢复父任务未终态: %v", err)
	}

	reportSchema := map[string]any{
		"id": "dispatchReport", "kind": "TABLE",
		"fields": []map[string]any{{"id": "region", "label": "区域", "type": "text"}},
		"rules":  []any{},
	}
	reportPayload := marshalTaskPayload(t, map[string]any{
		"workflow":    workflowPayload(),
		"links":       []map[string]any{{"kind": "link", "url": "https://example.com/dispatch"}},
		"attachments": []string{fileID},
		"report":      map[string]any{"reportId": ids.New(), "schema": reportSchema},
	})
	if _, err = dao.TcTask.Ctx(ctx).Where(taskCols.Id, parentID).
		Data(gdb.Map{taskCols.Payload: reportPayload}).Update(); err != nil {
		t.Fatalf("设置父任务填报绑定: %v", err)
	}
	reportRowID := ids.New()
	if _, err = dao.TcTaskReport.Ctx(ctx).Data(do.TcTaskReport{
		Id: reportRowID, TaskId: parentID,
		Draft: `[{"region":"east"},{"region":"west"}]`, Revision: 0, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("设置父任务填报草稿: %v", err)
	}
	reportChildIDs, err := tasksvc.Dispatch(ctx, executor, "下发执行人", parentID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{{UserId: targetA, Filter: json.RawMessage(`[{"field":"region","value":"east"}]`)}},
	})
	if err != nil {
		t.Fatalf("填报绑定任务下发: %v", err)
	}
	cleanupTaskRows(t, ctx, reportChildIDs...)
	childReport, err := dao.TcTaskReport.Ctx(ctx).
		Where(dao.TcTaskReport.Columns().TaskId, reportChildIDs[0]).One()
	if err != nil || childReport.IsEmpty() {
		t.Fatalf("下发子任务缺少填报草稿: %v", err)
	}
	if !strings.Contains(childReport[dao.TcTaskReport.Columns().Draft].String(), `"east"`) ||
		strings.Contains(childReport[dao.TcTaskReport.Columns().Draft].String(), `"west"`) {
		t.Fatalf("下发布草稿未按 filter 切行: %s", childReport[dao.TcTaskReport.Columns().Draft].String())
	}
}

func insertDispatchReportParent(
	t *testing.T, ctx context.Context, creator, executor string,
	schema map[string]any, draft string,
) string {
	t.Helper()
	parentID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{
		"workflow": workflowPayload(),
		"report":   map[string]any{"reportId": ids.New(), "schema": schema},
	})
	insertTaskRow(t, ctx, parentID, "下发填报父任务", "", creator, executor, "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID)
	if draft != "" {
		if _, err := dao.TcTaskReport.Ctx(ctx).Data(do.TcTaskReport{
			Id: ids.New(), TaskId: parentID, Draft: draft, Revision: 0, Status: 1,
			CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
		}).Insert(); err != nil {
			t.Fatalf("设置父任务填报草稿: %v", err)
		}
	}
	return parentID
}

func tableDispatchSchema(id string) map[string]any {
	return map[string]any{
		"id": id, "kind": "TABLE",
		"fields": []map[string]any{{"id": "region", "label": "区域", "type": "text"}},
		"rules":  []any{},
	}
}

func loadTaskReportDraftRows(t *testing.T, ctx context.Context, taskID string) []map[string]any {
	t.Helper()
	record, err := dao.TcTaskReport.Ctx(ctx).
		Where(dao.TcTaskReport.Columns().TaskId, taskID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取任务 %s 的填报草稿: %v", taskID, err)
	}
	var rows []map[string]any
	if err = json.Unmarshal([]byte(record[dao.TcTaskReport.Columns().Draft].String()), &rows); err != nil {
		t.Fatalf("解析任务 %s 的填报草稿: %v", taskID, err)
	}
	return rows
}

func loadTaskReportBindingFilter(t *testing.T, payload string) string {
	t.Helper()
	var value struct {
		Report struct {
			Filter json.RawMessage `json:"filter"`
		} `json:"report"`
	}
	if err := json.Unmarshal([]byte(payload), &value); err != nil {
		t.Fatalf("解析任务 payload: %v", err)
	}
	return strings.TrimSpace(string(value.Report.Filter))
}

func TestDispatchTaskManualRows(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "手动下发创建者")
	executor := insertTaskUser(t, ctx, "手动下发执行人")
	targetA := insertTaskUser(t, ctx, "手动下发对象甲")
	targetB := insertTaskUser(t, ctx, "手动下发对象乙")

	parentID := insertDispatchReportParent(
		t, ctx, creator, executor, tableDispatchSchema("manualDispatch"),
		`[{"region":"east"},{"region":"west"},{"region":"north"}]`,
	)

	childIDs, err := tasksvc.Dispatch(ctx, executor, "手动下发执行人", parentID, tasksvc.DispatchInput{
		ExpectedRevision: intPointer(0),
		Targets: []tasksvc.DispatchTarget{
			{UserId: targetA, Mode: "manual", RowIndexes: []int{0, 2}},
			{UserId: targetB, Mode: "manual", RowIndexes: []int{1}},
		},
	})
	if err != nil {
		t.Fatalf("手动下发: %v", err)
	}
	cleanupTaskRows(t, ctx, childIDs...)
	if len(childIDs) != 2 {
		t.Fatalf("应创建 2 个子任务: %+v", childIDs)
	}

	expected := [][]string{
		{"east", "north"},
		{"west"},
	}
	for index, childID := range childIDs {
		rows := loadTaskReportDraftRows(t, ctx, childID)
		if len(rows) != len(expected[index]) {
			t.Fatalf("第 %d 个子任务草稿行数不正确: %+v", index, rows)
		}
		for rowIndex, region := range expected[index] {
			if rows[rowIndex]["region"] != region {
				t.Fatalf("第 %d 个子任务第 %d 行不正确: %+v", index, rowIndex, rows[rowIndex])
			}
		}
		child := loadTaskEntity(t, ctx, childID)
		if filter := loadTaskReportBindingFilter(t, child.Payload); filter != "" && filter != "null" {
			t.Fatalf("手动下发 binding.filter 应为空: %s", filter)
		}
		detail := loadTaskCreateDetail(t, ctx, childID)
		if detail.Mode != "manual" || detail.AllocatedRows != len(expected[index]) {
			t.Fatalf("手动下发日志不正确: %+v", detail)
		}
		if filter := strings.TrimSpace(string(detail.Filter)); filter != "" && filter != "null" {
			t.Fatalf("手动下发日志 filter 应为空: %s", filter)
		}
	}
}

func TestDispatchTaskManualValidation(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "手动校验创建者")
	executor := insertTaskUser(t, ctx, "手动校验执行人")
	targetA := insertTaskUser(t, ctx, "手动校验对象甲")
	targetB := insertTaskUser(t, ctx, "手动校验对象乙")

	parentID := insertDispatchReportParent(
		t, ctx, creator, executor, tableDispatchSchema("manualValidation"),
		`[{"region":"east"},{"region":"west"}]`,
	)
	cases := []struct {
		name    string
		targets []tasksvc.DispatchTarget
	}{
		{
			name:    "越界",
			targets: []tasksvc.DispatchTarget{{UserId: targetA, Mode: "manual", RowIndexes: []int{0, 5}}},
		},
		{
			name:    "目标内重复",
			targets: []tasksvc.DispatchTarget{{UserId: targetA, Mode: "manual", RowIndexes: []int{0, 0}}},
		},
		{
			name: "跨目标重复",
			targets: []tasksvc.DispatchTarget{
				{UserId: targetA, Mode: "manual", RowIndexes: []int{0}},
				{UserId: targetB, Mode: "manual", RowIndexes: []int{0}},
			},
		},
		{
			name: "筛选与手动混用",
			targets: []tasksvc.DispatchTarget{{
				UserId: targetA, Mode: "manual", RowIndexes: []int{0},
				Filter: json.RawMessage(`[{"field":"region","value":"east"}]`),
			}},
		},
		{
			name:    "手动未选行",
			targets: []tasksvc.DispatchTarget{{UserId: targetA, Mode: "manual"}},
		},
	}
	for _, item := range cases {
		if _, err := tasksvc.Dispatch(ctx, executor, "手动校验执行人", parentID, tasksvc.DispatchInput{
			ExpectedRevision: intPointer(0),
			Targets:          item.targets,
		}); !taskBadRequest(err) {
			t.Fatalf("%s 应返回 400: %v", item.name, err)
		}
	}

	objectParentID := insertDispatchReportParent(
		t, ctx, creator, executor,
		map[string]any{
			"id": "objectDispatch", "kind": "OBJECT",
			"fields": []map[string]any{{"id": "region", "label": "区域", "type": "text"}},
			"rules":  []any{},
		},
		`{"region":"east"}`,
	)
	if _, err := tasksvc.Dispatch(ctx, executor, "手动校验执行人", objectParentID, tasksvc.DispatchInput{
		ExpectedRevision: intPointer(0),
		Targets:          []tasksvc.DispatchTarget{{UserId: targetA, Mode: "manual", RowIndexes: []int{0}}},
	}); !taskBadRequest(err) {
		t.Fatalf("非表格填报手动分配应返回 400: %v", err)
	}
}

func TestDispatchTaskManualRequiresExpectedRevision(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "手动版本创建者")
	executor := insertTaskUser(t, ctx, "手动版本执行人")
	target := insertTaskUser(t, ctx, "手动版本对象")

	parentID := insertDispatchReportParent(
		t, ctx, creator, executor, tableDispatchSchema("manualRevisionRequired"),
		`[{"region":"east"}]`,
	)
	if _, err := tasksvc.Dispatch(ctx, executor, "手动版本执行人", parentID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{{UserId: target, Mode: "manual", RowIndexes: []int{0}}},
	}); !taskBadRequest(err) {
		t.Fatalf("手动分配缺少 expectedRevision 应返回 400: %v", err)
	}
}

func TestDispatchTaskManualRevisionConflict(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "手动冲突创建者")
	executor := insertTaskUser(t, ctx, "手动冲突执行人")
	target := insertTaskUser(t, ctx, "手动冲突对象")

	parentID := insertDispatchReportParent(
		t, ctx, creator, executor, tableDispatchSchema("manualRevisionConflict"),
		`[{"region":"east"},{"region":"west"}]`,
	)
	reportCols := dao.TcTaskReport.Columns()
	if _, err := dao.TcTaskReport.Ctx(ctx).
		Where(reportCols.TaskId, parentID).
		Data(gdb.Map{reportCols.Revision: 1, reportCols.UpdatedAt: gtime.Now()}).Update(); err != nil {
		t.Fatalf("推进父任务草稿版本: %v", err)
	}

	if _, err := tasksvc.Dispatch(ctx, executor, "手动冲突执行人", parentID, tasksvc.DispatchInput{
		ExpectedRevision: intPointer(0),
		Targets:          []tasksvc.DispatchTarget{{UserId: target, Mode: "manual", RowIndexes: []int{0}}},
	}); err == nil || gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("草稿版本变化后手动分配应返回 409: %v", err)
	}

	childIDs, err := tasksvc.Dispatch(ctx, executor, "手动冲突执行人", parentID, tasksvc.DispatchInput{
		ExpectedRevision: intPointer(1),
		Targets:          []tasksvc.DispatchTarget{{UserId: target, Mode: "manual", RowIndexes: []int{0}}},
	})
	if err != nil {
		t.Fatalf("expectedRevision 匹配时应下发成功: %v", err)
	}
	cleanupTaskRows(t, ctx, childIDs...)
}

func TestUpdateTaskClearPriority(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "清空优先级创建者")
	parentID, childID, grandID := ids.New(), ids.New(), ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	priority := 2
	insertTaskRow(t, ctx, parentID, "清空优先级父任务", "", creator, "", "open", payload, &priority, nil)
	insertTaskRow(t, ctx, childID, "清空优先级父任务", parentID, creator, "", "open", payload, &priority, nil)
	insertTaskRow(t, ctx, grandID, "清空优先级父任务", childID, creator, "", "open", payload, &priority, nil)
	cleanupTaskRows(t, ctx, parentID, childID, grandID)

	if _, err := tasksvc.UpdateWithSync(ctx, creator, "清空优先级创建者", parentID, tasksvc.UpdateInput{
		Name: "清空优先级父任务", Priority: &priority, ClearPriority: true,
	}); !taskBadRequest(err) {
		t.Fatalf("同时设置优先级与清空应返回 400: %v", err)
	}

	synced, err := tasksvc.UpdateWithSync(ctx, creator, "清空优先级创建者", parentID, tasksvc.UpdateInput{
		Name: "清空优先级父任务", ClearPriority: true,
	})
	if err != nil {
		t.Fatalf("清空优先级: %v", err)
	}
	if synced != 2 {
		t.Fatalf("应同步 2 条下级任务: %d", synced)
	}
	for _, taskID := range []string{parentID, childID, grandID} {
		record, readErr := dao.TcTask.Ctx(ctx).
			Where(dao.TcTask.Columns().Id, taskID).
			Fields(dao.TcTask.Columns().Priority).One()
		if readErr != nil || record.IsEmpty() {
			t.Fatalf("读取任务 %s 优先级: %v", taskID, readErr)
		}
		if !record[dao.TcTask.Columns().Priority].IsNil() {
			t.Fatalf("任务 %s 优先级应清空: %+v", taskID, record[dao.TcTask.Columns().Priority])
		}
	}
	fields := loadTaskUpdateFieldKeys(t, ctx, parentID)
	if !containsTaskString(fields, "priority") {
		t.Fatalf("清空优先级应记录日志字段: %+v", fields)
	}
}

func TestUpdateAndAttachWithSyncCountsChildren(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "同步计数创建者")
	fileID := insertOwnedTaskFile(t, ctx, "同步计数附件.txt", creator)
	parentID, childID, grandID := ids.New(), ids.New(), ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, parentID, "同步计数父任务", "", creator, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, childID, "同步计数父任务", parentID, creator, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, grandID, "同步计数父任务", childID, creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID, childID, grandID)

	synced, err := tasksvc.UpdateWithSync(ctx, creator, "同步计数创建者", parentID, tasksvc.UpdateInput{
		Name: "同步计数父任务改名",
	})
	if err != nil || synced != 2 {
		t.Fatalf("改名应同步 2 条下级任务: %d %v", synced, err)
	}

	synced, err = tasksvc.AttachWithSync(ctx, creator, "同步计数创建者", parentID, tasksvc.AttachInput{
		Attachments: []string{fileID},
	})
	if err != nil || synced != 2 {
		t.Fatalf("附件应同步 2 条下级任务: %d %v", synced, err)
	}
	for _, taskID := range []string{childID, grandID} {
		content := loadTaskEntity(t, ctx, taskID)
		_, attachments := taskContentSnapshot(t, content.Payload)
		if !slices.Equal(attachments, []string{fileID}) {
			t.Fatalf("任务 %s 附件未同步: %+v", taskID, attachments)
		}
	}
}

func sameTestTaskTime(left, right *gtime.Time) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Time.Equal(right.Time)
}

func TestDispatchTaskAdminBypass(t *testing.T) {
	ctx := taskTestContext(t)
	roleCols := dao.SysRole.Columns()
	adminRoleID, err := dao.SysRole.Ctx(ctx).Where(roleCols.Name, "系统管理员").Value(roleCols.Id)
	if err != nil || adminRoleID.IsNil() {
		t.Skip("未配置系统管理员角色")
	}
	creator := insertTaskUser(t, ctx, "管理员下发创建者")
	executor := insertTaskUser(t, ctx, "管理员下发执行人")
	admin := insertTaskUser(t, ctx, "管理员下发操作人")
	target := insertTaskUser(t, ctx, "管理员下发对象")

	ruleID := ids.New()
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ruleID, Ptype: "g", V0: "user:" + admin, V1: "role:" + adminRoleID.String(), V2: "",
	}).Insert(); err != nil {
		t.Fatalf("授予管理员角色: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().Id, ruleID).Unscoped().Delete()
		permission.InvalidateCache()
	})

	parentID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, parentID, "管理员下发父任务", "", creator, executor, "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID)

	childIDs, err := tasksvc.Dispatch(ctx, admin, "管理员下发操作人", parentID, tasksvc.DispatchInput{
		Targets: []tasksvc.DispatchTarget{{UserId: target}},
	})
	if err != nil {
		t.Fatalf("管理员应可下发: %v", err)
	}
	cleanupTaskRows(t, ctx, childIDs...)
	if len(childIDs) != 1 {
		t.Fatalf("管理员下发应创建 1 个子任务: %+v", childIDs)
	}
	if child := loadTaskEntity(t, ctx, childIDs[0]); child.ExecutorId != target || child.ParentId != parentID {
		t.Fatalf("管理员下发的子任务不正确: %+v", child)
	}
}

func containsTaskLink(payload, target string) bool {
	var value struct {
		Links []map[string]any `json:"links"`
	}
	if json.Unmarshal([]byte(payload), &value) != nil {
		return false
	}
	for _, link := range value.Links {
		if url, _ := link["url"].(string); url == target {
			return true
		}
	}
	return false
}

func setTaskDescriptionAndDue(
	t *testing.T, ctx context.Context, id, description string, dueAt *gtime.Time,
) {
	t.Helper()
	cols := dao.TcTask.Columns()
	data := gdb.Map{cols.Description: description}
	if dueAt == nil {
		data[cols.DueAt] = gdb.Raw("NULL")
	} else {
		data[cols.DueAt] = dueAt
	}
	if _, err := dao.TcTask.Ctx(ctx).Where(cols.Id, id).Data(data).Update(); err != nil {
		t.Fatalf("设置任务 %s 说明与截止时间: %v", id, err)
	}
}

func taskContentSnapshot(t *testing.T, payload string) ([]string, []string) {
	t.Helper()
	var value struct {
		Links       []map[string]any `json:"links"`
		Attachments []string         `json:"attachments"`
	}
	if err := json.Unmarshal([]byte(payload), &value); err != nil {
		t.Fatalf("解析任务 payload: %v", err)
	}
	urls := make([]string, 0, len(value.Links))
	for _, link := range value.Links {
		urls = append(urls, link["url"].(string))
	}
	return urls, value.Attachments
}

func loadTaskUpdateDetail(t *testing.T, ctx context.Context, taskID string) (string, []string) {
	t.Helper()
	record, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "task.update").
		One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取任务 %s 的同步日志: %v", taskID, err)
	}
	var detail struct {
		ParentTaskId       string   `json:"parentTaskId"`
		SynchronizedFields []string `json:"synchronizedFields"`
	}
	if err = json.Unmarshal([]byte(record[dao.TcLog.Columns().Detail].String()), &detail); err != nil {
		t.Fatalf("解析同步日志: %v", err)
	}
	return detail.ParentTaskId, detail.SynchronizedFields
}

func containsTaskString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func loadTaskUpdateFieldKeys(t *testing.T, ctx context.Context, taskID string) []string {
	t.Helper()
	record, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "task.update").
		One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取任务 %s 的修改日志: %v", taskID, err)
	}
	var detail struct {
		Fields []struct {
			Key string `json:"key"`
		} `json:"fields"`
	}
	if err = json.Unmarshal([]byte(record[dao.TcLog.Columns().Detail].String()), &detail); err != nil {
		t.Fatalf("解析修改日志: %v", err)
	}
	keys := make([]string, 0, len(detail.Fields))
	for _, field := range detail.Fields {
		keys = append(keys, field.Key)
	}
	return keys
}

func TestUpdateTaskExpectedPayload(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "并发校验创建者")
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{
		"workflow": workflowPayload(),
		"links":    []map[string]any{{"kind": "link", "url": "https://example.com/old"}},
	})
	insertTaskRow(t, ctx, taskID, "并发任务", "", creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, taskID)

	oldExpected := &tasksvc.ContentInput{
		Links: []tasksvc.LinkBlock{{Kind: "link", URL: "https://example.com/old"}},
	}
	newContent := &tasksvc.ContentInput{
		Links: []tasksvc.LinkBlock{{Kind: "link", URL: "https://example.com/new"}},
	}
	if _, err := tasksvc.UpdateWithSync(ctx, creator, "并发校验创建者", taskID, tasksvc.UpdateInput{
		Name: "并发任务改名", Payload: newContent, ExpectedPayload: oldExpected,
	}); err != nil {
		t.Fatalf("预期内容一致时应允许修改: %v", err)
	}

	if _, err := tasksvc.UpdateWithSync(ctx, creator, "并发校验创建者", taskID, tasksvc.UpdateInput{
		Name: "并发任务再次改名", ExpectedPayload: oldExpected,
	}); err == nil || gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("预期内容不一致应返回 409: %v", err)
	}

	if _, err := tasksvc.UpdateWithSync(ctx, creator, "并发校验创建者", taskID, tasksvc.UpdateInput{
		Name: "并发任务再次改名", ExpectedPayload: newContent,
	}); err != nil {
		t.Fatalf("预期内容恢复一致后应允许修改: %v", err)
	}
	row := loadTaskEntity(t, ctx, taskID)
	if row.Name != "并发任务再次改名" {
		t.Fatalf("修改结果不正确: %+v", row)
	}
}

func TestUpdateTaskSyncsChildren(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "同步任务创建者")
	fileParent := insertOwnedTaskFile(t, ctx, "父附件.txt", creator)
	fileChild := insertOwnedTaskFile(t, ctx, "子附件.txt", creator)
	fileNew := insertOwnedTaskFile(t, ctx, "父新附件.txt", creator)

	parentID, childID, modifiedChildID, grandID := ids.New(), ids.New(), ids.New(), ids.New()
	marshal := func(links []string, attachments []string) string {
		value := map[string]any{"workflow": workflowPayload()}
		items := make([]map[string]any, 0, len(links))
		for _, url := range links {
			items = append(items, map[string]any{"kind": "link", "url": url})
		}
		value["links"] = items
		if len(attachments) > 0 {
			value["attachments"] = attachments
		}
		return marshalTaskPayload(t, value)
	}
	parentPayload := marshal([]string{"https://example.com/parent-old"}, []string{fileParent})
	childPayload := marshal(
		[]string{"https://example.com/parent-old", "https://example.com/child-own"},
		[]string{fileParent, fileChild},
	)
	modifiedChildPayload := marshal(
		[]string{"https://example.com/parent-old", "https://example.com/modified-own"}, nil,
	)
	grandPayload := marshal(
		[]string{"https://example.com/parent-old", "https://example.com/child-own"},
		[]string{fileParent},
	)
	priorityOld, priorityModified := 1, 2
	dueOld := gtime.New(time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC))
	dueModified := gtime.New(time.Date(2026, 2, 5, 9, 0, 0, 0, time.UTC))
	dueNew := gtime.New(time.Date(2026, 3, 5, 9, 0, 0, 0, time.UTC))

	insertTaskRow(t, ctx, parentID, "父任务", "", creator, "", "open", parentPayload, &priorityOld, nil)
	insertTaskRow(t, ctx, childID, "父任务", parentID, creator, "", "open", childPayload, &priorityOld, nil)
	insertTaskRow(t, ctx, modifiedChildID, "子任务自有名", parentID, creator, "", "open", modifiedChildPayload, &priorityModified, nil)
	insertTaskRow(t, ctx, grandID, "父任务", childID, creator, "", "open", grandPayload, &priorityOld, nil)
	cleanupTaskRows(t, ctx, parentID, childID, modifiedChildID, grandID)
	setTaskDescriptionAndDue(t, ctx, parentID, "父说明", dueOld)
	setTaskDescriptionAndDue(t, ctx, childID, "父说明", dueOld)
	setTaskDescriptionAndDue(t, ctx, modifiedChildID, "子任务自有说明", dueModified)
	setTaskDescriptionAndDue(t, ctx, grandID, "父说明", dueOld)

	description := "父新说明"
	priorityNew := 0
	if _, err := tasksvc.UpdateWithSync(ctx, creator, "同步任务创建者", parentID, tasksvc.UpdateInput{
		Name: "父任务改名", Description: &description, DueAt: dueNew, Priority: &priorityNew,
		Payload: &tasksvc.ContentInput{
			Links:       []tasksvc.LinkBlock{{Kind: "link", URL: "https://example.com/parent-new"}},
			Attachments: []string{fileParent, fileNew},
		},
	}); err != nil {
		t.Fatalf("修改父任务: %v", err)
	}

	child := loadTaskEntity(t, ctx, childID)
	if child.Name != "父任务改名" || child.Description != "父新说明" ||
		child.DueAt == nil || !child.DueAt.Time.Equal(dueNew.Time) || child.Priority != 0 {
		t.Fatalf("未单独修改的子任务应跟随父任务: %+v", child)
	}
	childLinks, childAttachments := taskContentSnapshot(t, child.Payload)
	if !slices.Equal(childLinks, []string{"https://example.com/parent-new", "https://example.com/child-own"}) {
		t.Fatalf("子任务链接应继承合并: %+v", childLinks)
	}
	if !slices.Equal(childAttachments, []string{fileParent, fileNew, fileChild}) {
		t.Fatalf("子任务附件应继承合并: %+v", childAttachments)
	}

	grand := loadTaskEntity(t, ctx, grandID)
	if grand.Name != "父任务改名" || grand.Description != "父新说明" ||
		grand.DueAt == nil || !grand.DueAt.Time.Equal(dueNew.Time) || grand.Priority != 0 {
		t.Fatalf("孙任务应递归跟随: %+v", grand)
	}
	grandLinks, grandAttachments := taskContentSnapshot(t, grand.Payload)
	if !slices.Equal(grandLinks, []string{"https://example.com/parent-new", "https://example.com/child-own"}) {
		t.Fatalf("孙任务链接应递归继承: %+v", grandLinks)
	}
	if !slices.Equal(grandAttachments, []string{fileParent, fileNew, fileChild}) {
		t.Fatalf("孙任务附件应递归继承: %+v", grandAttachments)
	}

	modified := loadTaskEntity(t, ctx, modifiedChildID)
	if modified.Name != "子任务自有名" || modified.Description != "子任务自有说明" ||
		modified.DueAt == nil || !modified.DueAt.Time.Equal(dueModified.Time) || modified.Priority != 2 {
		t.Fatalf("已单独修改的子任务不应被覆盖: %+v", modified)
	}
	// 内容区按旧 merge 语义继承:新父值 + 子任务自有值,子任务本地新增不丢失。
	modifiedLinks, modifiedAttachments := taskContentSnapshot(t, modified.Payload)
	if !slices.Equal(modifiedLinks, []string{
		"https://example.com/parent-new", "https://example.com/modified-own",
	}) {
		t.Fatalf("已单独修改的子任务链接应按 merge 语义继承: %+v", modifiedLinks)
	}
	if !slices.Equal(modifiedAttachments, []string{fileParent, fileNew}) {
		t.Fatalf("已单独修改的子任务附件应按 merge 语义继承: %+v", modifiedAttachments)
	}

	parentIDFromLog, fields := loadTaskUpdateDetail(t, ctx, childID)
	if parentIDFromLog != parentID || !containsTaskString(fields, "name") ||
		!containsTaskString(fields, "description") || !containsTaskString(fields, "dueAt") ||
		!containsTaskString(fields, "priority") || !containsTaskString(fields, "payload") {
		t.Fatalf("子任务同步日志不正确: parent=%s fields=%+v", parentIDFromLog, fields)
	}
	if _, fields = loadTaskUpdateDetail(t, ctx, grandID); !containsTaskString(fields, "name") {
		t.Fatalf("孙任务同步日志应包含 name: %+v", fields)
	}

	refCount, err := dao.TcAttachmentRef.Ctx(ctx).
		Where(dao.TcAttachmentRef.Columns().TaskId, childID).
		WhereNull(dao.TcAttachmentRef.Columns().DeletedAt).
		Count()
	if err != nil || refCount != 3 {
		t.Fatalf("子任务附件引用应同步为 3 条: %d %v", refCount, err)
	}
}

// TestUpdateTaskReminderOnlyDoesNotResurrectGrandchildContent 覆盖「父任务只改提醒」的场景：
// 提醒应递归传播到孙任务，但内容合并不能顺带执行，否则孙任务已删除的继承附件会被复活。
func TestUpdateTaskReminderOnlyDoesNotResurrectGrandchildContent(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "提醒同步创建者")
	fileParent := insertOwnedTaskFile(t, ctx, "提醒同步附件.txt", creator)

	oldReminder := *reminderConfigForTest()
	newReminder := oldReminder
	newReminder.Executor.Time = "10:30"
	marshal := func(attachments []string) string {
		return marshalTaskPayload(t, map[string]any{
			"workflow":    workflowPayload(),
			"attachments": attachments,
			"reminders":   oldReminder,
		})
	}
	parentID, childID, grandID := ids.New(), ids.New(), ids.New()
	insertTaskRow(t, ctx, parentID, "提醒同步任务", "", creator, "", "open", marshal([]string{fileParent}), nil, nil)
	insertTaskRow(t, ctx, childID, "提醒同步任务", parentID, creator, "", "open", marshal([]string{fileParent}), nil, nil)
	// 孙任务已删除从父任务继承的附件。
	insertTaskRow(t, ctx, grandID, "提醒同步任务", childID, creator, "", "open", marshal(nil), nil, nil)
	cleanupTaskRows(t, ctx, parentID, childID, grandID)
	cleanupTaskReminders(t, ctx, parentID, childID, grandID)

	if _, err := tasksvc.UpdateWithSync(ctx, creator, "提醒同步创建者", parentID, tasksvc.UpdateInput{
		Name: "提醒同步任务", ReminderConfig: &newReminder,
	}); err != nil {
		t.Fatalf("只改提醒: %v", err)
	}

	remindersOf := func(entity entity.TcTask) tasksvc.ReminderConfig {
		var value struct {
			Reminders tasksvc.ReminderConfig `json:"reminders"`
		}
		if err := json.Unmarshal([]byte(entity.Payload), &value); err != nil {
			t.Fatalf("解析提醒配置: %v", err)
		}
		return value.Reminders
	}
	child := loadTaskEntity(t, ctx, childID)
	if got := remindersOf(child); got.Executor.Time != newReminder.Executor.Time {
		t.Fatalf("子任务提醒应跟随父任务: %+v", got)
	}
	_, childAttachments := taskContentSnapshot(t, child.Payload)
	if !slices.Equal(childAttachments, []string{fileParent}) {
		t.Fatalf("子任务自有内容不应被改动: %+v", childAttachments)
	}

	grand := loadTaskEntity(t, ctx, grandID)
	if got := remindersOf(grand); got.Executor.Time != newReminder.Executor.Time {
		t.Fatalf("孙任务提醒应递归跟随: %+v", got)
	}
	_, grandAttachments := taskContentSnapshot(t, grand.Payload)
	if len(grandAttachments) != 0 {
		t.Fatalf("只改提醒不应复活孙任务已删除的附件: %+v", grandAttachments)
	}
}

// TestUpdateTaskNameOnlyDoesNotSyncReminders 覆盖「只改名称」的场景：
// 表单仍回传原提醒配置时，不应把未变化的配置写回子任务、记日志或重排提醒。
func TestUpdateTaskNameOnlyDoesNotSyncReminders(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "改名提醒创建者")
	oldReminder := *reminderConfigForTest()
	payload := marshalTaskPayload(t, map[string]any{
		"workflow": workflowPayload(), "reminders": oldReminder,
	})
	parentID, childID := ids.New(), ids.New()
	insertTaskRow(t, ctx, parentID, "改名提醒任务", "", creator, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, childID, "改名提醒任务", parentID, creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID, childID)
	cleanupTaskReminders(t, ctx, parentID, childID)

	synced, err := tasksvc.UpdateWithSync(ctx, creator, "改名提醒创建者", parentID, tasksvc.UpdateInput{
		Name: "改名提醒任务-新", ReminderConfig: &oldReminder,
	})
	if err != nil {
		t.Fatalf("只改名称: %v", err)
	}
	if synced != 1 {
		t.Fatalf("只改名称应只同步 1 条子任务: %d", synced)
	}
	_, fields := loadTaskUpdateDetail(t, ctx, childID)
	if containsTaskString(fields, "reminderConfig") || containsTaskString(fields, "payload") {
		t.Fatalf("提醒配置未变化不应同步: %+v", fields)
	}
	if child := loadTaskEntity(t, ctx, childID); child.Name != "改名提醒任务-新" {
		t.Fatalf("子任务名称应同步: %+v", child)
	}
}

// TestUpdateTaskReminderOnlySyncsReminders 覆盖「只改提醒」的场景：
// 提醒配置应传播给子任务，内容区不应被顺带标记为同步。
func TestUpdateTaskReminderOnlySyncsReminders(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "提醒变更创建者")
	oldReminder := *reminderConfigForTest()
	newReminder := oldReminder
	newReminder.Executor.Time = "10:30"
	payload := marshalTaskPayload(t, map[string]any{
		"workflow": workflowPayload(), "reminders": oldReminder,
	})
	parentID, childID := ids.New(), ids.New()
	insertTaskRow(t, ctx, parentID, "提醒变更任务", "", creator, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, childID, "提醒变更任务", parentID, creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID, childID)
	cleanupTaskReminders(t, ctx, parentID, childID)

	synced, err := tasksvc.UpdateWithSync(ctx, creator, "提醒变更创建者", parentID, tasksvc.UpdateInput{
		Name: "提醒变更任务", ReminderConfig: &newReminder,
	})
	if err != nil {
		t.Fatalf("只改提醒: %v", err)
	}
	if synced != 1 {
		t.Fatalf("只改提醒应同步 1 条子任务: %d", synced)
	}
	_, fields := loadTaskUpdateDetail(t, ctx, childID)
	if !containsTaskString(fields, "reminderConfig") || containsTaskString(fields, "payload") {
		t.Fatalf("子任务同步字段不正确: %+v", fields)
	}
	child := loadTaskEntity(t, ctx, childID)
	var stored struct {
		Reminders tasksvc.ReminderConfig `json:"reminders"`
	}
	if err = json.Unmarshal([]byte(child.Payload), &stored); err != nil ||
		stored.Reminders.Executor.Time != newReminder.Executor.Time {
		t.Fatalf("子任务提醒应跟随父任务: %+v %v", stored.Reminders, err)
	}
}

// TestTaskLinksRejectProtocolRelativeURL 覆盖 `//host/path` 协议相对地址：
// 写入时丢弃，读取历史数据时也不放行。
func TestTaskLinksRejectProtocolRelativeURL(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "链接安全创建者")
	workflowID := insertWorkflow(t, ctx, workflowPayload())
	taskID, err := tasksvc.Create(ctx, creator, "链接安全创建者", tasksvc.CreateInput{
		Name: "链接安全任务", WorkflowId: workflowID,
		Payload: &tasksvc.ContentInput{Links: []tasksvc.LinkBlock{
			{Kind: "link", URL: "/tasks/1"},
			{Kind: "link", URL: "//evil.example.com/x"},
			{Kind: "link", URL: "https://example.com/ok"},
		}},
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	links, _ := taskContentSnapshot(t, loadTaskEntity(t, ctx, taskID).Payload)
	if want := []string{"/tasks/1", "https://example.com/ok"}; !slices.Equal(links, want) {
		t.Fatalf("协议相对链接应被丢弃: %+v", links)
	}

	legacyID := ids.New()
	insertTaskRow(t, ctx, legacyID, "历史链接任务", "", creator, "", "open",
		marshalTaskPayload(t, map[string]any{
			"workflow": workflowPayload(),
			"links": []map[string]any{
				{"kind": "link", "url": "//evil.example.com/x"},
				{"kind": "link", "url": "/tasks/2"},
			},
		}), nil, nil)
	cleanupTaskRows(t, ctx, legacyID)
	detail, err := tasksvc.GetTaskDetail(ctx, creator, legacyID)
	if err != nil {
		t.Fatalf("读取任务详情: %v", err)
	}
	if len(detail.Links) != 1 || detail.Links[0].URL != "/tasks/2" {
		t.Fatalf("历史协议相对链接不应放行: %+v", detail.Links)
	}
}

func TestRemoveTaskCancelsLiveActionsAndPendingReminders(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "删除取消动作创建者")
	parentID, childID := ids.New(), ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, parentID, "删除父任务", "", creator, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, childID, "删除子任务", parentID, creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID, childID)
	t.Cleanup(func() {
		_, _ = dao.TcTaskReminder.Ctx(ctx).
			WhereIn(dao.TcTaskReminder.Columns().TaskId, []string{parentID, childID}).
			Unscoped().Delete()
	})

	now := gtime.Now()
	actionActive, actionQueued, actionApproved := ids.New(), ids.New(), ids.New()
	for _, item := range []struct {
		id     string
		status string
	}{
		{actionActive, "active"},
		{actionQueued, "queued"},
		{actionApproved, "approved"},
	} {
		if _, err := dao.TcAction.Ctx(ctx).Data(do.TcAction{
			Id: item.id, TaskId: childID, RootActionId: item.id, IsLocking: 0,
			Sequence: 1, CreatorId: creator, AssigneeId: creator,
			ActionStatus: item.status, Status: 1, CreatedAt: now, UpdatedAt: gtime.NewFromTime(time.Unix(1, 0)),
		}).Insert(); err != nil {
			t.Fatalf("创建动作: %v", err)
		}
	}
	reminderPending, reminderSent := ids.New(), ids.New()
	for _, item := range []struct {
		id     string
		status string
	}{
		{reminderPending, "pending"},
		{reminderSent, "sent"},
	} {
		if _, err := dao.TcTaskReminder.Ctx(ctx).Data(do.TcTaskReminder{
			Id: item.id, TaskId: childID, RecipientId: creator, Kind: "executor",
			OffsetMinutes: 30, Channels: `["in_app"]`, ScheduledAt: now,
			ReminderStatus: item.status, EventKey: item.id, Status: 1,
			CreatedAt: now, UpdatedAt: gtime.NewFromTime(time.Unix(1, 0)),
		}).Insert(); err != nil {
			t.Fatalf("创建提醒: %v", err)
		}
	}

	count, err := tasksvc.Remove(ctx, creator, "删除取消动作创建者", parentID)
	if err != nil || count != 2 {
		t.Fatalf("删除任务子树: %d %v", count, err)
	}

	actionStatuses := map[string]string{}
	actionRecords, err := dao.TcAction.Ctx(ctx).
		WhereIn(dao.TcAction.Columns().Id, []string{actionActive, actionQueued, actionApproved}).
		All()
	if err != nil {
		t.Fatalf("读取动作: %v", err)
	}
	for _, record := range actionRecords {
		actionStatuses[record[dao.TcAction.Columns().Id].String()] =
			record[dao.TcAction.Columns().ActionStatus].String()
	}
	if actionStatuses[actionActive] != "cancelled" || actionStatuses[actionQueued] != "cancelled" ||
		actionStatuses[actionApproved] != "approved" {
		t.Fatalf("动作状态不正确: %+v", actionStatuses)
	}

	reminderRecords, err := dao.TcTaskReminder.Ctx(ctx).
		WhereIn(dao.TcTaskReminder.Columns().Id, []string{reminderPending, reminderSent}).
		All()
	if err != nil {
		t.Fatalf("读取提醒: %v", err)
	}
	for _, record := range reminderRecords {
		id := record[dao.TcTaskReminder.Columns().Id].String()
		status := record[dao.TcTaskReminder.Columns().ReminderStatus].String()
		updatedAt := record[dao.TcTaskReminder.Columns().UpdatedAt].GTime()
		switch id {
		case reminderPending:
			if status != "cancelled" {
				t.Fatalf("待发提醒应取消: %s", status)
			}
			if updatedAt == nil || !updatedAt.After(gtime.NewFromTime(time.Unix(2, 0))) {
				t.Fatalf("待发提醒应刷新 updated_at: %+v", updatedAt)
			}
		case reminderSent:
			if status != "sent" || updatedAt == nil || !updatedAt.Before(gtime.NewFromTime(time.Unix(2, 0))) {
				t.Fatalf("已发提醒不应变化: status=%s updatedAt=%+v", status, updatedAt)
			}
		}
	}
}

func TestTaskWritePermissionSeedIdempotent(t *testing.T) {
	ctx := taskTestContext(t)
	migrationPath := filepath.Join("..", "..", "..", "migrations", "mysql", "0022_task_write_permissions.sql")
	body, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("读取权限 seed: %v", err)
	}
	path := "#perm/sys:tc_task:add"
	cols := dao.SysMenu.Columns()
	existing, err := dao.SysMenu.Ctx(ctx).Where(cols.Path, path).Count()
	if err != nil {
		t.Fatalf("读取既有菜单: %v", err)
	}
	lines := make([]string, 0)
	for _, line := range strings.Split(string(body), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		lines = append(lines, line)
	}
	cleaned := strings.Join(lines, "\n")
	for round := 0; round < 2; round++ {
		for _, statement := range strings.Split(cleaned, ";") {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if _, err = g.DB().Exec(ctx, statement); err != nil {
				t.Fatalf("执行权限 seed 第 %d 轮: %v", round+1, err)
			}
		}
	}
	count, err := dao.SysMenu.Ctx(ctx).Where(cols.Path, path).Count()
	if err != nil || count != 1 {
		t.Fatalf("权限 seed 重跑后应只有 1 条: %d %v", count, err)
	}
	if existing == 0 {
		t.Cleanup(func() {
			_, _ = dao.SysMenu.Ctx(ctx).WhereIn(cols.Path, []string{
				"#perm/sys:tc_task:add",
				"#perm/sys:tc_task:edit",
				"#perm/sys:tc_task:remove",
			}).Unscoped().Delete()
		})
	}
}

func TestDispatchTableMultipleTargetsRequireFilters(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "多目标筛选创建者")
	executor := insertTaskUser(t, ctx, "多目标筛选执行人")
	targetA := insertTaskUser(t, ctx, "多目标筛选甲")
	targetB := insertTaskUser(t, ctx, "多目标筛选乙")
	parentID := insertDispatchReportParent(
		t, ctx, creator, executor, tableDispatchSchema("multiTargetFilter"),
		`[{"region":"east"},{"region":"west"}]`,
	)
	if _, err := tasksvc.Dispatch(ctx, executor, "多目标筛选执行人", parentID, tasksvc.DispatchInput{
		ExpectedRevision: intPointer(0),
		Targets: []tasksvc.DispatchTarget{
			{UserId: targetA, Mode: "filter"},
			{UserId: targetB, Mode: "filter"},
		},
	}); !taskBadRequest(err) {
		t.Fatalf("表格多目标未设置筛选应返回 400: %v", err)
	}
}
