package task_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	tasksvc "stacktpl/server/internal/service/task"
)

func taskTestContext(t *testing.T) context.Context {
	t.Helper()
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过任务读取测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	return gctx.New()
}

func insertTaskUser(t *testing.T, ctx context.Context, name string) string {
	t.Helper()
	id := ids.New()
	if _, err := dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: id, Name: name, Email: id + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("创建用户: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, id).Unscoped().Delete()
	})
	return id
}

func insertTaskFile(t *testing.T, ctx context.Context, name string, fileStatus int) string {
	t.Helper()
	id := ids.New()
	if _, err := dao.SysFile.Ctx(ctx).Data(do.SysFile{
		Id: id, Bucket: "app-private", ObjectKey: "2026/12/" + id + ".txt",
		OriginName: name, Ext: "txt", ContentType: "text/plain", Size: 12,
		FileStatus: fileStatus, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建文件: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, id).Unscoped().Delete()
	})
	return id
}

func marshalTaskPayload(t *testing.T, value map[string]any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("序列化 payload: %v", err)
	}
	return string(data)
}

func insertTaskRow(
	t *testing.T, ctx context.Context, id, name, parentID, creatorID, executorID,
	status, payload string, priority *int, closedAt *gtime.Time,
) {
	t.Helper()
	data := do.TcTask{
		Id: id, Name: name, FlowStatus: status, CreatorId: creatorID, ExecutorId: executorID,
		ParentId: parentID, Payload: payload, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}
	if executorID == "" {
		data.ExecutorId = nil
	}
	if parentID == "" {
		data.ParentId = nil
	}
	if priority != nil {
		data.Priority = *priority
	}
	if closedAt != nil {
		data.ClosedAt = closedAt
	}
	if _, err := dao.TcTask.Ctx(ctx).Data(data).Insert(); err != nil {
		t.Fatalf("创建任务: %v", err)
	}
}

func cleanupTaskRows(t *testing.T, ctx context.Context, taskIDs ...string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = dao.TcAction.Ctx(ctx).WhereIn(dao.TcAction.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcLog.Ctx(ctx).WhereIn(dao.TcLog.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcComment.Ctx(ctx).WhereIn(dao.TcComment.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcTaskReport.Ctx(ctx).WhereIn(dao.TcTaskReport.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcMember.Ctx(ctx).WhereIn(dao.TcMember.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcAttachmentRef.Ctx(ctx).WhereIn(dao.TcAttachmentRef.Columns().TaskId, taskIDs).Unscoped().Delete()
		_, _ = dao.TcTask.Ctx(ctx).WhereIn(dao.TcTask.Columns().Id, taskIDs).Unscoped().Delete()
	})
}

func workflowPayload() map[string]any {
	return map[string]any{
		"name": "测试流程", "initial": "open",
		"statuses": []map[string]any{
			{"value": "open", "label": "进行中"},
			{"value": "done", "label": "完成", "terminal": true},
			{"value": "review", "label": "待审"},
		},
		"edges": []map[string]any{
			{"from": "open", "to": "done", "who": []string{"creator"}, "via": "direct"},
			{"from": "open", "to": "review", "who": []string{"participant"}, "via": "action"},
		},
	}
}

func TestTaskDetail(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "任务创建者")
	executor := insertTaskUser(t, ctx, "任务执行者")
	member := insertTaskUser(t, ctx, "任务参与者")
	outsider := insertTaskUser(t, ctx, "任务局外人")
	parentFile := insertTaskFile(t, ctx, "父任务附件.txt", 1)
	childFile := insertTaskFile(t, ctx, "子任务附件.txt", 1)

	parentID, childID, grandID := ids.New(), ids.New(), ids.New()
	priorityOne, priorityTwo, priorityZero := 1, 2, 0
	parentPayload := marshalTaskPayload(t, map[string]any{
		"workflow":    workflowPayload(),
		"links":       []map[string]any{{"kind": "link", "url": "https://example.com/parent"}},
		"attachments": []string{parentFile},
		"reminders": map[string]any{
			"executor": map[string]any{"cadence": "daily", "time": "09:30", "daysBefore": 2, "channels": []string{"in_app"}},
			"node":     map[string]any{"afterMinutes": 30, "channels": []string{"in_app"}},
		},
	})
	childPayload := marshalTaskPayload(t, map[string]any{
		"workflow":    workflowPayload(),
		"links":       []map[string]any{{"kind": "link", "url": "https://example.com/child"}},
		"attachments": []string{childFile},
	})
	grandPayload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, parentID, "父任务", "", creator, "", "open", parentPayload, &priorityOne, nil)
	closed := gtime.Now()
	insertTaskRow(t, ctx, childID, "子任务", parentID, creator, executor, "done", childPayload, &priorityTwo, closed)
	insertTaskRow(t, ctx, grandID, "孙任务", childID, creator, "", "open", grandPayload, &priorityZero, nil)
	cleanupTaskRows(t, ctx, parentID, childID, grandID)

	if _, err := dao.TcMember.Ctx(ctx).Data(do.TcMember{
		Id: ids.New(), TaskId: parentID, UserId: member, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建成员: %v", err)
	}
	actionID := ids.New()
	if _, err := dao.TcAction.Ctx(ctx).Data(do.TcAction{
		Id: actionID, TaskId: parentID, RootActionId: actionID, IsLocking: 0,
		FromStatus: "open", ToStatus: "review", Sequence: 1, CreatorId: creator,
		AssigneeId: member, ActionStatus: "active", Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建动作: %v", err)
	}
	if _, err := dao.TcLog.Ctx(ctx).Data(do.TcLog{
		Id: ids.New(), TaskId: parentID, Event: "task.create", ToStatus: "open",
		ActorId: creator, ActorName: "任务创建者", Status: 1, CreatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建日志: %v", err)
	}
	// 已软删的日志不应出现在 reached 中。
	if _, err := dao.TcLog.Ctx(ctx).Data(do.TcLog{
		Id: ids.New(), TaskId: parentID, Event: "task.transit", ToStatus: "review",
		ActorId: creator, ActorName: "任务创建者", Status: 1, DeletedAt: gtime.Now(), CreatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建已删日志: %v", err)
	}

	detail, err := tasksvc.GetTaskDetail(ctx, creator, parentID)
	if err != nil {
		t.Fatalf("任务详情: %v", err)
	}
	if detail.Task.Name != "父任务" || detail.Task.StatusLabel != "进行中" ||
		detail.Task.Priority == nil || *detail.Task.Priority != 1 {
		t.Fatalf("任务本体不正确: %+v", detail.Task)
	}
	if len(detail.Task.Workflow.Statuses) != 3 || len(detail.Task.Workflow.Edges) != 2 {
		t.Fatalf("流程快照不正确: %+v", detail.Task.Workflow)
	}
	if detail.Task.ReminderConfig.Executor.Cadence != "daily" ||
		detail.Task.ReminderConfig.Executor.Time != "09:30" {
		t.Fatalf("提醒配置不正确: %+v", detail.Task.ReminderConfig)
	}
	if len(detail.Links) != 2 || len(detail.Own.Links) != 1 {
		t.Fatalf("链接并集不正确: %+v own=%+v", detail.Links, detail.Own.Links)
	}
	if len(detail.Attachments) != 2 || len(detail.Own.Attachments) != 1 ||
		len(detail.Own.AttachmentIds) != 1 {
		t.Fatalf("附件并集不正确: %+v own=%+v", detail.Attachments, detail.Own)
	}
	if len(detail.Children) != 1 || detail.ChildrenCount != 1 || detail.Children[0].ChildCount != 1 {
		t.Fatalf("子任务不正确: %+v count=%d", detail.Children, detail.ChildrenCount)
	}
	if detail.Children[0].ExecutorName == nil || *detail.Children[0].ExecutorName != "任务执行者" ||
		!detail.Children[0].Terminal {
		t.Fatalf("子任务字段不正确: %+v", detail.Children[0])
	}
	if len(detail.Members) != 1 || detail.Members[0].UserId != member {
		t.Fatalf("成员不正确: %+v", detail.Members)
	}
	if len(detail.Actions) != 1 || detail.Actions[0].Status != "active" ||
		detail.Actions[0].IsLocking || detail.Actions[0].AssigneeId != member {
		t.Fatalf("动作不正确: %+v", detail.Actions)
	}
	if len(detail.Reached) != 1 || detail.Reached[0].Status != "open" || detail.Reached[0].At == nil {
		t.Fatalf("到达记录不正确: %+v", detail.Reached)
	}
	permissions := detail.Permissions
	if permissions.IsAdmin || permissions.Locked || !permissions.IsParticipant ||
		!permissions.CanManage || !permissions.CanRemoveChildren || permissions.CanTransfer ||
		permissions.CanDispatch || !permissions.CanInitiateConsult {
		t.Fatalf("创建者权限不正确: %+v", permissions)
	}
	if len(permissions.Transitions) != 1 || permissions.Transitions[0] != "done" ||
		len(permissions.ActionTargets) != 0 {
		t.Fatalf("创建者转移不正确: %+v", permissions)
	}
	if detail.MeId != creator {
		t.Fatalf("meId 不正确: %s", detail.MeId)
	}

	asMember, err := tasksvc.GetTaskDetail(ctx, member, parentID)
	if err != nil {
		t.Fatalf("参与者任务详情: %v", err)
	}
	if len(asMember.Permissions.Transitions) != 0 ||
		len(asMember.Permissions.ActionTargets) != 1 ||
		asMember.Permissions.ActionTargets[0] != "review" ||
		asMember.Permissions.CanManage {
		t.Fatalf("参与者权限不正确: %+v", asMember.Permissions)
	}

	childAsParentMember, err := tasksvc.GetTaskDetail(ctx, member, childID)
	if err != nil {
		t.Fatalf("父任务参与者应可读子任务: %v", err)
	}
	if childAsParentMember.Task.ParentId == nil || *childAsParentMember.Task.ParentId != parentID ||
		childAsParentMember.Permissions.IsParticipant {
		t.Fatalf("子任务详情不正确: %+v", childAsParentMember)
	}

	if _, err = tasksvc.GetTaskDetail(ctx, outsider, parentID); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人应被拒绝: %v", err)
	}
	if _, err = tasksvc.GetTaskDetail(ctx, outsider, childID); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人读子任务应被拒绝: %v", err)
	}
}

// TestTaskReadDirectParentOnly 锁定可见性只认直接父任务:
// 直接父任务的创建人/参与者可读子任务,祖父任务相关方不可读孙任务。
func TestTaskReadDirectParentOnly(t *testing.T) {
	ctx := taskTestContext(t)
	rootCreator := insertTaskUser(t, ctx, "父链根创建者")
	rootMember := insertTaskUser(t, ctx, "父链根参与者")
	childCreator := insertTaskUser(t, ctx, "父链子创建者")
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	rootID, childID, grandID := ids.New(), ids.New(), ids.New()
	insertTaskRow(t, ctx, rootID, "父链根任务", "", rootCreator, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, childID, "父链子任务", rootID, childCreator, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, grandID, "父链孙任务", childID, childCreator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, rootID, childID, grandID)
	if _, err := dao.TcMember.Ctx(ctx).Data(do.TcMember{
		Id: ids.New(), TaskId: rootID, UserId: rootMember, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建根任务参与者: %v", err)
	}

	if _, err := tasksvc.GetTaskDetail(ctx, rootCreator, childID); err != nil {
		t.Fatalf("直接父任务创建者应可读子任务: %v", err)
	}
	if _, err := tasksvc.GetTaskDetail(ctx, rootMember, childID); err != nil {
		t.Fatalf("直接父任务参与者应可读子任务: %v", err)
	}
	for name, userID := range map[string]string{
		"祖父任务创建者": rootCreator,
		"祖父任务参与者": rootMember,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := tasksvc.GetTaskDetail(ctx, userID, grandID); err == nil ||
				gerror.Code(err).Code() != consts.CodeForbidden.Code() {
				t.Fatalf("祖父任务相关方不应可读孙任务: %v", err)
			}
		})
	}
}

func TestTaskChildrenList(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "子任务创建者")
	executorA := insertTaskUser(t, ctx, "张执行")
	executorB := insertTaskUser(t, ctx, "李执行")
	outsider := insertTaskUser(t, ctx, "子任务局外人")
	parentID, childA, childB := ids.New(), ids.New(), ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, parentID, "子任务父任务", "", creator, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, childA, "子任务甲", parentID, creator, executorA, "open", payload, nil, nil)
	insertTaskRow(t, ctx, childB, "子任务乙", parentID, creator, executorB, "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID, childA, childB)

	all, err := tasksvc.ListTaskChildren(ctx, creator, parentID, tasksvc.ChildrenFilter{})
	if err != nil {
		t.Fatalf("子任务列表: %v", err)
	}
	if all.Total != 2 || len(all.Items) != 2 || all.Page != 1 || all.PageSize != 20 {
		t.Fatalf("子任务列表不正确: %+v", all)
	}
	if all.Items[0].Id != childA && all.Items[0].Id != childB {
		t.Fatalf("子任务排序不正确: %+v", all.Items)
	}
	seen := map[string]bool{}
	for _, item := range all.Items {
		seen[item.Id] = true
	}
	if !seen[childA] || !seen[childB] {
		t.Fatalf("子任务列表缺少子任务: %+v", all.Items)
	}

	byName, err := tasksvc.ListTaskChildren(ctx, creator, parentID, tasksvc.ChildrenFilter{Keyword: "乙"})
	if err != nil || byName.Total != 1 || byName.Items[0].Id != childB {
		t.Fatalf("按任务名搜索不正确: %+v %v", byName, err)
	}
	byExecutor, err := tasksvc.ListTaskChildren(ctx, creator, parentID, tasksvc.ChildrenFilter{Keyword: "张执行"})
	if err != nil || byExecutor.Total != 1 || byExecutor.Items[0].Id != childA {
		t.Fatalf("按执行人搜索不正确: %+v %v", byExecutor, err)
	}
	byBlank, err := tasksvc.ListTaskChildren(ctx, creator, parentID, tasksvc.ChildrenFilter{Keyword: "   "})
	if err != nil || byBlank.Total != 2 {
		t.Fatalf("空白关键字应视为未筛选: %+v %v", byBlank, err)
	}
	paged, err := tasksvc.ListTaskChildren(ctx, creator, parentID, tasksvc.ChildrenFilter{Page: 1, PageSize: 1})
	if err != nil || paged.Total != 2 || len(paged.Items) != 1 || paged.PageSize != 1 {
		t.Fatalf("子任务分页不正确: %+v %v", paged, err)
	}
	if _, err = tasksvc.ListTaskChildren(ctx, outsider, parentID, tasksvc.ChildrenFilter{}); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人子任务列表应被拒绝: %v", err)
	}
}

func TestTaskCreateDefaults(t *testing.T) {
	defaults := tasksvc.GetTaskCreateDefaults()
	if defaults.Priority != 2 || defaults.DueAt == nil {
		t.Fatalf("默认值不正确: %+v", defaults)
	}
	now := time.Now()
	due := time.Date(defaults.DueAt.Year(), time.Month(defaults.DueAt.Month()), defaults.DueAt.Day(), 0, 0, 0, 0, now.Location())
	if due.Weekday() == time.Saturday || due.Weekday() == time.Sunday {
		t.Fatalf("默认截止日不应落在周末: %s", due.Weekday())
	}
	cursor := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	workdays := 0
	for cursor.Before(due) {
		cursor = cursor.AddDate(0, 0, 1)
		if cursor.Weekday() != time.Saturday && cursor.Weekday() != time.Sunday {
			workdays++
		}
	}
	if workdays != 3 {
		t.Fatalf("默认截止日应为 3 个工作日之后,实际 %d: %s", workdays, due)
	}
}

func TestTaskClosedAtTerminal(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "终态创建者")
	executor := insertTaskUser(t, ctx, "终态执行者")
	keyword := "终态_" + ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	doneNoCloseID, openClosedID := ids.New(), ids.New()
	insertTaskRow(t, ctx, doneNoCloseID, keyword+"-未关", "", creator, executor, "done", payload, nil, nil)
	closedAt := gtime.Now()
	insertTaskRow(t, ctx, openClosedID, keyword+"-已关", "", creator, executor, "open", payload, nil, closedAt)
	cleanupTaskRows(t, ctx, doneNoCloseID, openClosedID)

	past := gtime.Now().Add(-time.Hour)
	for _, taskID := range []string{doneNoCloseID, openClosedID} {
		if _, err := dao.TcTask.Ctx(ctx).Where(dao.TcTask.Columns().Id, taskID).
			Data(do.TcTask{DueAt: past}).Update(); err != nil {
			t.Fatalf("设置期限: %v", err)
		}
	}

	list, err := tasksvc.List(ctx, creator, tasksvc.ListFilter{Keyword: keyword})
	if err != nil {
		t.Fatalf("终态列表: %v", err)
	}
	if list.Total != 2 || list.Stats.Overdue != 1 {
		t.Fatalf("期限统计应按 closed_at 过滤: %+v", list.Stats)
	}
	for _, item := range list.Items {
		switch item.Id {
		case doneNoCloseID:
			if item.Terminal {
				t.Fatalf("状态终态但 closed_at 为空不应标记 terminal: %+v", item)
			}
		case openClosedID:
			if !item.Terminal {
				t.Fatalf("closed_at 非空应标记 terminal: %+v", item)
			}
		}
	}

	closedDetail, err := tasksvc.GetTaskDetail(ctx, executor, openClosedID)
	if err != nil {
		t.Fatalf("已关任务详情: %v", err)
	}
	if !closedDetail.Task.Terminal || closedDetail.Permissions.CanInitiateConsult ||
		closedDetail.Permissions.CanDispatch {
		t.Fatalf("已关任务权限应按 closed_at 收敛: %+v %+v", closedDetail.Task, closedDetail.Permissions)
	}

	openDetail, err := tasksvc.GetTaskDetail(ctx, executor, doneNoCloseID)
	if err != nil {
		t.Fatalf("未关任务详情: %v", err)
	}
	if openDetail.Task.Terminal || !openDetail.Permissions.CanInitiateConsult ||
		!openDetail.Permissions.CanDispatch {
		t.Fatalf("未关任务不应因状态定义 terminal 而收敛: %+v %+v", openDetail.Task, openDetail.Permissions)
	}
}

// TestTaskListVisibility 校验列表可见性:局外人不可见、父任务成员可见子任务、管理员可见全部。
func TestTaskListVisibility(t *testing.T) {
	ctx := taskTestContext(t)
	owner := insertTaskUser(t, ctx, "可见性创建者")
	member := insertTaskUser(t, ctx, "可见性父成员")
	outsider := insertTaskUser(t, ctx, "可见性局外人")
	keyword := "可见性_" + ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	parentID, childID := ids.New(), ids.New()
	insertTaskRow(t, ctx, parentID, keyword+"-父", "", owner, "", "open", payload, nil, nil)
	insertTaskRow(t, ctx, childID, keyword+"-子", parentID, owner, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, parentID, childID)
	if _, err := dao.TcMember.Ctx(ctx).Data(do.TcMember{
		Id: ids.New(), TaskId: parentID, UserId: member, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建父任务成员: %v", err)
	}

	hidden, err := tasksvc.List(ctx, outsider, tasksvc.ListFilter{Keyword: keyword})
	if err != nil || hidden.Total != 0 {
		t.Fatalf("局外人不应看到任务: %+v %v", hidden, err)
	}

	viaParent, err := tasksvc.List(ctx, member, tasksvc.ListFilter{Keyword: keyword})
	if err != nil {
		t.Fatalf("父任务成员列表: %v", err)
	}
	seen := map[string]bool{}
	for _, item := range viaParent.Items {
		seen[item.Id] = true
	}
	if viaParent.Total != 2 || !seen[parentID] || !seen[childID] {
		t.Fatalf("父任务成员应看到子任务: %+v", viaParent)
	}

	byBlank, err := tasksvc.List(ctx, owner, tasksvc.ListFilter{Keyword: "   "})
	if err != nil || byBlank.Total != 2 {
		t.Fatalf("空白关键字应视为未筛选: %+v %v", byBlank, err)
	}

	adminRoleID, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Name, "系统管理员").
		WhereNull(dao.SysRole.Columns().DeletedAt).
		Value(dao.SysRole.Columns().Id)
	if err != nil {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if adminRoleID.IsEmpty() {
		t.Log("未找到系统管理员角色,跳过管理员可见性断言")
		return
	}
	admin := insertTaskUser(t, ctx, "可见性管理员")
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: ids.New(), Ptype: "g", V0: "user:" + admin, V1: "role:" + adminRoleID.String(), V2: "",
	}).Insert(); err != nil {
		t.Fatalf("授予管理员角色: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysCasbinRule.Ctx(ctx).
			Where(dao.SysCasbinRule.Columns().V0, "user:"+admin).Unscoped().Delete()
	})
	all, err := tasksvc.List(ctx, admin, tasksvc.ListFilter{Keyword: keyword})
	if err != nil || all.Total != 2 {
		t.Fatalf("管理员应看到全部任务: %+v %v", all, err)
	}
}

// TestTaskAttachmentURL 在 MinIO 可用时校验附件地址签发;不可用时跳过。
