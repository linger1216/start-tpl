package task_test

import (
	"context"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/workday"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	tasksvc "stacktpl/server/internal/service/task"
)

type alwaysWorkingCalendar struct{}

func (alwaysWorkingCalendar) IsWorkingDay(time.Time) bool { return true }

func (alwaysWorkingCalendar) Covers(time.Time, time.Time) bool { return true }

func forceWorkingDays(t *testing.T) {
	t.Helper()
	original := workday.DefaultCalendar
	workday.DefaultCalendar = alwaysWorkingCalendar{}
	t.Cleanup(func() { workday.DefaultCalendar = original })
}

func cleanupTaskReminders(t *testing.T, ctx context.Context, taskIDs ...string) {
	t.Helper()
	t.Cleanup(func() {
		reminderCols := dao.TcTaskReminder.Columns()
		notificationCols := dao.SysNotification.Columns()
		deliveryCols := dao.SysNotificationDelivery.Columns()
		reminderIDs := []string{}
		records, _ := dao.TcTaskReminder.Ctx(ctx).
			WhereIn(reminderCols.TaskId, taskIDs).
			Fields(reminderCols.Id).
			All()
		for _, record := range records {
			reminderIDs = append(reminderIDs, record[reminderCols.Id].String())
		}
		notificationIDs := []string{}
		byTask, _ := dao.SysNotification.Ctx(ctx).
			Where(notificationCols.SourceType, "task_reminder").
			WhereIn(notificationCols.SourceId, taskIDs).
			Fields(notificationCols.Id).
			All()
		for _, record := range byTask {
			notificationIDs = append(notificationIDs, record[notificationCols.Id].String())
		}
		if len(reminderIDs) > 0 {
			byReminder, _ := dao.SysNotification.Ctx(ctx).
				Where(notificationCols.SourceType, "task_scheduled_reminder").
				WhereIn(notificationCols.SourceId, reminderIDs).
				Fields(notificationCols.Id).
				All()
			for _, record := range byReminder {
				notificationIDs = append(notificationIDs, record[notificationCols.Id].String())
			}
		}
		if len(notificationIDs) > 0 {
			_, _ = dao.SysNotificationDelivery.Ctx(ctx).
				WhereIn(deliveryCols.NotificationId, notificationIDs).
				Unscoped().Delete()
			_, _ = dao.SysNotification.Ctx(ctx).
				WhereIn(notificationCols.Id, notificationIDs).
				Unscoped().Delete()
		}
		_, _ = dao.TcTaskReminder.Ctx(ctx).
			WhereIn(reminderCols.TaskId, taskIDs).
			Unscoped().Delete()
	})
}

func reminderConfigForTest() *tasksvc.ReminderConfig {
	return &tasksvc.ReminderConfig{
		Executor: tasksvc.ExecutorReminderRule{
			Cadence: "daily", Time: "09:00", DaysBefore: 3, Channels: []string{"in_app"},
		},
		Node: tasksvc.NodeReminderRule{
			AfterMinutes: intPointerForTest(60), Channels: []string{"in_app"},
		},
	}
}

func intPointerForTest(value int) *int { return &value }

func reminderRowsOfTask(t *testing.T, ctx context.Context, taskID string) []entity.TcTaskReminder {
	t.Helper()
	cols := dao.TcTaskReminder.Columns()
	records, err := dao.TcTaskReminder.Ctx(ctx).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		All()
	if err != nil {
		t.Fatalf("读取提醒: %v", err)
	}
	rows := make([]entity.TcTaskReminder, 0, len(records))
	for _, record := range records {
		var row entity.TcTaskReminder
		if err = record.Struct(&row); err != nil {
			t.Fatalf("解析提醒: %v", err)
		}
		rows = append(rows, row)
	}
	return rows
}

func countReminderStatus(rows []entity.TcTaskReminder, status string) int {
	count := 0
	for _, row := range rows {
		if row.ReminderStatus == status {
			count++
		}
	}
	return count
}

func TestCreateTaskSchedulesExecutorReminders(t *testing.T) {
	forceWorkingDays(t)
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "提醒创建者")
	executor := insertTaskUser(t, ctx, "提醒执行者")
	workflowID := insertWorkflow(t, ctx, map[string]any{
		"name": "提醒流程", "initial": "open",
		"statuses": []map[string]any{{"value": "open", "label": "进行中"}},
		"edges":    []any{},
	})
	dueAt := gtime.New(time.Now().AddDate(0, 0, 10))
	taskID, err := tasksvc.Create(ctx, creator, "提醒创建者", tasksvc.CreateInput{
		Name: "带提醒任务", WorkflowId: workflowID, ExecutorId: executor,
		DueAt: dueAt, ReminderConfig: reminderConfigForTest(),
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	cleanupTaskReminders(t, ctx, taskID)

	rows := reminderRowsOfTask(t, ctx, taskID)
	if len(rows) == 0 || countReminderStatus(rows, "pending") != len(rows) {
		t.Fatalf("创建后应排 pending 提醒: %+v", rows)
	}
	for _, row := range rows {
		if row.Kind != "executor" || row.RecipientId != executor || row.ReminderStatus != "pending" {
			t.Fatalf("执行人提醒不正确: %+v", row)
		}
		if row.EventKey == "" || row.Channels == "" {
			t.Fatalf("提醒缺少 event_key / channels: %+v", row)
		}
	}
}

func TestUpdateDueAtReschedulesExecutorReminders(t *testing.T) {
	forceWorkingDays(t)
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "重排创建者")
	executor := insertTaskUser(t, ctx, "重排执行者")
	workflowID := insertWorkflow(t, ctx, map[string]any{
		"name": "重排流程", "initial": "open",
		"statuses": []map[string]any{{"value": "open", "label": "进行中"}},
		"edges":    []any{},
	})
	firstDue := gtime.New(time.Now().AddDate(0, 0, 10))
	taskID, err := tasksvc.Create(ctx, creator, "重排创建者", tasksvc.CreateInput{
		Name: "重排任务", WorkflowId: workflowID, ExecutorId: executor,
		DueAt: firstDue, ReminderConfig: reminderConfigForTest(),
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	cleanupTaskReminders(t, ctx, taskID)

	secondDue := gtime.New(time.Now().AddDate(0, 0, 20))
	if _, err = tasksvc.UpdateWithSync(ctx, creator, "重排创建者", taskID, tasksvc.UpdateInput{
		Name: "重排任务", DueAt: secondDue,
	}); err != nil {
		t.Fatalf("修改截止时间: %v", err)
	}
	rows := reminderRowsOfTask(t, ctx, taskID)
	if countReminderStatus(rows, "cancelled") == 0 {
		t.Fatalf("旧排期应被取消: %+v", rows)
	}
	if countReminderStatus(rows, "pending") == 0 {
		t.Fatalf("新截止时间应产生新排期: %+v", rows)
	}
	for _, row := range rows {
		if row.ReminderStatus == "pending" && row.ScheduledAt != nil &&
			row.ScheduledAt.Before(secondDue.AddDate(0, 0, -4)) {
			t.Fatalf("pending 排期应基于新截止时间: %+v", row)
		}
	}
}

func TestTerminalTransitionCancelsAndReopenRestoresReminders(t *testing.T) {
	forceWorkingDays(t)
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "终态提醒创建者")
	executor := insertTaskUser(t, ctx, "终态提醒执行者")
	workflowID := insertWorkflow(t, ctx, map[string]any{
		"name": "终态提醒流程", "initial": "open",
		"statuses": []map[string]any{
			{"value": "open", "label": "进行中"},
			{"value": "done", "label": "完成", "terminal": true},
		},
		"edges": []map[string]any{
			{"from": "open", "to": "done", "who": []string{"creator"}, "via": "direct"},
			{"from": "done", "to": "open", "who": []string{"creator"}, "via": "direct"},
		},
	})
	taskID, err := tasksvc.Create(ctx, creator, "终态提醒创建者", tasksvc.CreateInput{
		Name: "终态提醒任务", WorkflowId: workflowID, ExecutorId: executor,
		DueAt: gtime.New(time.Now().AddDate(0, 0, 10)), ReminderConfig: reminderConfigForTest(),
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	cleanupTaskReminders(t, ctx, taskID)
	if countReminderStatus(reminderRowsOfTask(t, ctx, taskID), "pending") == 0 {
		t.Fatal("创建后应有 pending 排期")
	}

	if err = tasksvc.Transit(ctx, creator, "终态提醒创建者", taskID, "done"); err != nil {
		t.Fatalf("进入终态: %v", err)
	}
	rows := reminderRowsOfTask(t, ctx, taskID)
	if countReminderStatus(rows, "pending") != 0 {
		t.Fatalf("进入终态应取消全部 pending: %+v", rows)
	}

	if err = tasksvc.Transit(ctx, creator, "终态提醒创建者", taskID, "open"); err != nil {
		t.Fatalf("离开终态: %v", err)
	}
	rows = reminderRowsOfTask(t, ctx, taskID)
	if countReminderStatus(rows, "pending") == 0 {
		t.Fatalf("离开终态应恢复排期: %+v", rows)
	}
}

func TestActionSchedulesAndCancelsNodeReminder(t *testing.T) {
	forceWorkingDays(t)
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "动作提醒创建者")
	executor := insertTaskUser(t, ctx, "动作提醒执行者")
	taskID := insertActionTestTask(t, ctx, creator, executor)
	cleanupTaskReminders(t, ctx, taskID)

	actionID, err := tasksvc.CreateAction(ctx, creator, "动作提醒创建者", taskID, tasksvc.CreateActionInput{
		ToStatus: "done", AssigneeId: executor,
	})
	if err != nil {
		t.Fatalf("发起审批: %v", err)
	}
	rows := reminderRowsOfTask(t, ctx, taskID)
	nodePending := 0
	for _, row := range rows {
		if row.Kind == "node" && row.ActionId == actionID && row.ReminderStatus == "pending" {
			nodePending++
		}
	}
	if nodePending != 1 {
		t.Fatalf("动作激活应排 1 条节点提醒: %+v", rows)
	}

	if _, err = tasksvc.RespondAction(ctx, executor, "动作提醒执行者", taskID, actionID, true, ""); err != nil {
		t.Fatalf("通过审批: %v", err)
	}
	rows = reminderRowsOfTask(t, ctx, taskID)
	for _, row := range rows {
		if row.ActionId == actionID && row.ReminderStatus == "pending" {
			t.Fatalf("动作完成后应取消节点提醒: %+v", row)
		}
	}
}

func TestProcessDueRemindersIdempotent(t *testing.T) {
	forceWorkingDays(t)
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "worker 创建者")
	executor := insertTaskUser(t, ctx, "worker 执行者")
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, taskID, "worker 任务", "", creator, executor, "open", payload, nil, nil)
	if _, err := dao.TcTask.Ctx(ctx).
		Where(dao.TcTask.Columns().Id, taskID).
		Data(do.TcTask{DueAt: gtime.New(time.Now().AddDate(0, 0, 5))}).
		Update(); err != nil {
		t.Fatalf("设置截止时间: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	cleanupTaskReminders(t, ctx, taskID)

	reminderID := ids.New()
	scheduledAt := gtime.New(time.Now().Add(-time.Minute))
	if _, err := dao.TcTaskReminder.Ctx(ctx).Data(do.TcTaskReminder{
		Id: reminderID, TaskId: taskID, RecipientId: executor, Kind: "executor",
		OffsetMinutes: 30, Channels: `["in_app"]`, ScheduledAt: scheduledAt,
		ReminderStatus: "pending", EventKey: reminderID, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入到期提醒: %v", err)
	}
	if err := tasksvc.ProcessDueReminders(ctx); err != nil {
		t.Fatalf("处理到期提醒: %v", err)
	}
	cols := dao.TcTaskReminder.Columns()
	record, err := dao.TcTaskReminder.Ctx(ctx).Where(cols.Id, reminderID).One()
	if err != nil || record.IsEmpty() || record[cols.ReminderStatus].String() != "sent" {
		t.Fatalf("提醒应标记 sent: %v %v", record, err)
	}
	countNotifications := func() int {
		count, err := dao.SysNotification.Ctx(ctx).
			Where(dao.SysNotification.Columns().SourceType, "task_scheduled_reminder").
			Where(dao.SysNotification.Columns().SourceId, reminderID).
			Count()
		if err != nil {
			t.Fatalf("读取通知: %v", err)
		}
		return count
	}
	if count := countNotifications(); count != 1 {
		t.Fatalf("应恰好投递 1 条通知: %d", count)
	}
	if err = tasksvc.ProcessDueReminders(ctx); err != nil {
		t.Fatalf("重复处理: %v", err)
	}
	if count := countNotifications(); count != 1 {
		t.Fatalf("重复处理不应重复投递: %d", count)
	}
}

func TestTerminalTransitionCancelsPendingReminderDelivery(t *testing.T) {
	forceWorkingDays(t)
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "取消投递创建者")
	executor := insertTaskUser(t, ctx, "取消投递执行者")
	workflowID := insertWorkflow(t, ctx, map[string]any{
		"name": "取消投递流程", "initial": "open",
		"statuses": []map[string]any{
			{"value": "open", "label": "进行中"},
			{"value": "done", "label": "完成", "terminal": true},
		},
		"edges": []map[string]any{
			{"from": "open", "to": "done", "who": []string{"creator"}, "via": "direct"},
		},
	})
	config := &tasksvc.ReminderConfig{
		Executor: tasksvc.ExecutorReminderRule{
			Cadence: "daily", Time: "09:00", DaysBefore: 3, Channels: []string{"email"},
		},
		Node: tasksvc.NodeReminderRule{AfterMinutes: nil, Channels: []string{}},
	}
	taskID, err := tasksvc.Create(ctx, creator, "取消投递创建者", tasksvc.CreateInput{
		Name: "取消投递任务", WorkflowId: workflowID, ExecutorId: executor,
		DueAt: gtime.New(time.Now().AddDate(0, 0, 10)), ReminderConfig: config,
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	cleanupTaskReminders(t, ctx, taskID)

	rows := reminderRowsOfTask(t, ctx, taskID)
	if len(rows) == 0 {
		t.Fatal("应有待发提醒")
	}
	notificationID, deliveryID := ids.New(), ids.New()
	now := gtime.Now()
	if _, err = dao.SysNotification.Ctx(ctx).Data(do.SysNotification{
		Id: notificationID, Type: "task.deadline", SourceType: "task_scheduled_reminder",
		SourceId: rows[0].Id, Title: "待取消投递", Content: "", Path: "",
		Level: "warn", DedupeKey: notificationID, CreatedAt: now,
	}).Insert(); err != nil {
		t.Fatalf("插入通知: %v", err)
	}
	if _, err = dao.SysNotificationDelivery.Ctx(ctx).Data(do.SysNotificationDelivery{
		Id: deliveryID, NotificationId: notificationID, RecipientId: executor,
		Channel: "email", Target: "cancel@example.com", Status: "pending",
		NextAttemptAt: now, CreatedAt: now, UpdatedAt: now,
	}).Insert(); err != nil {
		t.Fatalf("插入投递: %v", err)
	}

	if err = tasksvc.Transit(ctx, creator, "取消投递创建者", taskID, "done"); err != nil {
		t.Fatalf("进入终态: %v", err)
	}
	deliveryCols := dao.SysNotificationDelivery.Columns()
	record, err := dao.SysNotificationDelivery.Ctx(ctx).Where(deliveryCols.Id, deliveryID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取投递: %v", err)
	}
	if record[deliveryCols.Status].String() != "cancelled" {
		t.Fatalf("终态应取消未投递通知: %v", record)
	}
	if !record[deliveryCols.NextAttemptAt].IsNil() {
		t.Fatalf("取消后 next_attempt_at 应为 NULL: %v", record)
	}
}

func TestReminderPreviewHistoryManualAndPermission(t *testing.T) {
	forceWorkingDays(t)
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "手动提醒创建者")
	executor := insertTaskUser(t, ctx, "手动提醒执行者")
	outsider := insertTaskUser(t, ctx, "手动提醒局外人")
	workflowID := insertWorkflow(t, ctx, map[string]any{
		"name": "手动提醒流程", "initial": "open",
		"statuses": []map[string]any{{"value": "open", "label": "进行中"}},
		"edges":    []any{},
	})
	taskID, err := tasksvc.Create(ctx, creator, "手动提醒创建者", tasksvc.CreateInput{
		Name: "手动提醒任务", WorkflowId: workflowID, ExecutorId: executor,
		DueAt: gtime.New(time.Now().AddDate(0, 0, 10)), ReminderConfig: reminderConfigForTest(),
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	cleanupTaskReminders(t, ctx, taskID)

	if _, err = tasksvc.GetTaskReminderPreview(ctx, outsider, taskID); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人预览应 403: %v", err)
	}
	if _, err = tasksvc.GetTaskReminderHistory(ctx, outsider, taskID); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人看历史应 403: %v", err)
	}
	preview, err := tasksvc.GetTaskReminderPreview(ctx, executor, taskID)
	if err != nil {
		t.Fatalf("执行人预览: %v", err)
	}
	if preview.Total == 0 || len(preview.Items) == 0 || preview.Last == nil {
		t.Fatalf("预览应有未来排期: %+v", preview)
	}

	first, err := tasksvc.SendManualReminder(ctx, creator, taskID, tasksvc.ManualReminderInput{
		RecipientIds: []string{executor}, Channels: []string{"in_app"}, RequestId: "req-1",
	})
	if err != nil {
		t.Fatalf("手动提醒: %v", err)
	}
	if len(first.Results) != 1 || first.Results[0].Status != "sent" || first.Results[0].NotificationId == nil {
		t.Fatalf("首次手动提醒结果不正确: %+v", first)
	}
	repeated, err := tasksvc.SendManualReminder(ctx, creator, taskID, tasksvc.ManualReminderInput{
		RecipientIds: []string{executor}, Channels: []string{"in_app"}, RequestId: "req-1",
	})
	if err != nil || len(repeated.Results) != 1 || repeated.Results[0].Status != "reused" {
		t.Fatalf("同 requestId 应复用: %+v %v", repeated, err)
	}
	cooldown, err := tasksvc.SendManualReminder(ctx, creator, taskID, tasksvc.ManualReminderInput{
		RecipientIds: []string{executor}, Channels: []string{"in_app"}, RequestId: "req-2",
	})
	if err != nil || len(cooldown.Results) != 1 || cooldown.Results[0].Status != "cooldown" {
		t.Fatalf("冷却期内应跳过: %+v %v", cooldown, err)
	}
	if _, err = tasksvc.SendManualReminder(ctx, outsider, taskID, tasksvc.ManualReminderInput{
		RecipientIds: []string{executor}, Channels: []string{"in_app"}, RequestId: "req-3",
	}); err == nil || gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人手动提醒应 403: %v", err)
	}

	history, err := tasksvc.GetTaskReminderHistory(ctx, creator, taskID)
	if err != nil {
		t.Fatalf("提醒历史: %v", err)
	}
	if len(history.Records) == 0 {
		t.Fatalf("历史应包含手动提醒投递: %+v", history)
	}
	found := false
	for _, record := range history.Records {
		if record.RecipientId == executor && record.Status == "sent" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("历史缺少执行人投递记录: %+v", history.Records)
	}
}

func TestManualReminderRejectsUnrelatedRecipient(t *testing.T) {
	forceWorkingDays(t)
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "无关提醒创建者")
	executor := insertTaskUser(t, ctx, "无关提醒执行者")
	outsider := insertTaskUser(t, ctx, "无关提醒收件人")
	workflowID := insertWorkflow(t, ctx, map[string]any{
		"name": "无关提醒流程", "initial": "open",
		"statuses": []map[string]any{{"value": "open", "label": "进行中"}},
		"edges":    []any{},
	})
	taskID, err := tasksvc.Create(ctx, creator, "无关提醒创建者", tasksvc.CreateInput{
		Name: "无关提醒任务", WorkflowId: workflowID, ExecutorId: executor,
	})
	if err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	cleanupTaskReminders(t, ctx, taskID)

	if _, err = tasksvc.SendManualReminder(ctx, creator, taskID, tasksvc.ManualReminderInput{
		RecipientIds: []string{outsider}, Channels: []string{"in_app"}, RequestId: "req-x",
	}); err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非任务相关人应 400: %v", err)
	}
}
