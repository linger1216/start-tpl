package task_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	tasksvc "stacktpl/server/internal/service/task"
)

func actionWorkflowPayload() map[string]any {
	return map[string]any{
		"name": "动作测试流程", "initial": "open",
		"statuses": []map[string]any{
			{"value": "open", "label": "进行中"},
			{"value": "done", "label": "完成", "terminal": true},
			{"value": "closed", "label": "已关", "terminal": true},
			{"value": "archived", "label": "已归档", "terminal": true},
		},
		"edges": []map[string]any{
			{"from": "open", "to": "done", "who": []string{"creator", "executor"}, "via": "action"},
			{"from": "open", "to": "closed", "who": []string{"creator"}, "via": "action"},
			{"from": "done", "to": "closed", "who": []string{"creator"}, "via": "direct"},
			{"from": "closed", "to": "open", "who": []string{"creator"}, "via": "direct"},
			{"from": "open", "to": "archived", "who": []string{"creator"}, "via": "direct"},
		},
	}
}

func insertActionTestTask(
	t *testing.T, ctx context.Context, creator, executor string,
) string {
	t.Helper()
	taskID := ids.New()
	insertTaskRow(t, ctx, taskID, "动作测试任务", "", creator, executor, "open",
		marshalTaskPayload(t, map[string]any{"workflow": actionWorkflowPayload()}), nil, nil)
	cleanupTaskRows(t, ctx, taskID)
	return taskID
}

func insertActionTestMember(t *testing.T, ctx context.Context, taskID, userID string) {
	t.Helper()
	if _, err := dao.TcMember.Ctx(ctx).Data(do.TcMember{
		Id: ids.New(), TaskId: taskID, UserId: userID, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建任务成员: %v", err)
	}
}

func loadActionRow(t *testing.T, ctx context.Context, actionID string) entity.TcAction {
	t.Helper()
	record, err := dao.TcAction.Ctx(ctx).
		Where(dao.TcAction.Columns().Id, actionID).WhereNull(dao.TcAction.Columns().DeletedAt).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取动作 %s: %v", actionID, err)
	}
	var row entity.TcAction
	if err = record.Struct(&row); err != nil {
		t.Fatalf("解析动作: %v", err)
	}
	return row
}

func loadActionComment(t *testing.T, ctx context.Context, commentID string) entity.TcComment {
	t.Helper()
	record, err := dao.TcComment.Ctx(ctx).
		Where(dao.TcComment.Columns().Id, commentID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取评论 %s: %v", commentID, err)
	}
	var row entity.TcComment
	if err = record.Struct(&row); err != nil {
		t.Fatalf("解析评论: %v", err)
	}
	return row
}

func loadActionReminderStatuses(t *testing.T, ctx context.Context, actionID string) []string {
	t.Helper()
	cols := dao.TcTaskReminder.Columns()
	values, err := dao.TcTaskReminder.Ctx(ctx).
		Where(cols.ActionId, actionID).Array(cols.ReminderStatus)
	if err != nil {
		t.Fatalf("读取动作提醒: %v", err)
	}
	statuses := make([]string, 0, len(values))
	for _, value := range values {
		statuses = append(statuses, value.String())
	}
	return statuses
}

func actionIDOfAssignee(t *testing.T, ctx context.Context, taskID, assigneeID string) string {
	t.Helper()
	cols := dao.TcAction.Columns()
	value, err := dao.TcAction.Ctx(ctx).
		Where(cols.TaskId, taskID).Where(cols.AssigneeId, assigneeID).WhereNull(cols.DeletedAt).
		OrderDesc(cols.CreatedAt).Value(cols.Id)
	if err != nil || value.IsEmpty() {
		t.Fatalf("读取处理人 %s 的动作: %v", assigneeID, err)
	}
	return value.String()
}

func childActionIDOf(t *testing.T, ctx context.Context, taskID, rootID, assigneeID string) string {
	t.Helper()
	cols := dao.TcAction.Columns()
	value, err := dao.TcAction.Ctx(ctx).
		Where(cols.TaskId, taskID).Where(cols.RootActionId, rootID).
		Where(cols.AssigneeId, assigneeID).WhereNull(cols.DeletedAt).Value(cols.Id)
	if err != nil || value.IsEmpty() {
		t.Fatalf("读取链 %s 中处理人 %s 的动作: %v", rootID, assigneeID, err)
	}
	return value.String()
}

func actionLogCount(t *testing.T, ctx context.Context, taskID, event string) int {
	t.Helper()
	count, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, event).Count()
	if err != nil {
		t.Fatalf("读取日志: %v", err)
	}
	return count
}

func latestActionLog(t *testing.T, ctx context.Context, taskID, event string) entity.TcLog {
	t.Helper()
	record, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, event).
		OrderDesc(dao.TcLog.Columns().CreatedAt).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取 %s 日志: %v", event, err)
	}
	var row entity.TcLog
	if err = record.Struct(&row); err != nil {
		t.Fatalf("解析日志: %v", err)
	}
	return row
}

func TestTaskTransitDirectAndClosedAt(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "直改创建者")
	executor := insertTaskUser(t, ctx, "直改执行者")
	taskID := insertActionTestTask(t, ctx, creator, executor)

	if err := tasksvc.Transit(ctx, executor, "直改执行者", taskID, "archived"); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("who 不命中应 403: %v", err)
	}
	if err := tasksvc.Transit(ctx, creator, "直改创建者", taskID, "ghost"); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "状态图里没有状态") {
		t.Fatalf("不存在的状态应 400: %v", err)
	}
	if err := tasksvc.Transit(ctx, creator, "直改创建者", taskID, "closed"); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() || !strings.Contains(err.Error(), "直接转移") {
		t.Fatalf("没有直接边应 400: %v", err)
	}
	if err := tasksvc.Transit(ctx, creator, "直改创建者", taskID, "archived"); err != nil {
		t.Fatalf("直接改状态: %v", err)
	}
	row := loadTaskEntity(t, ctx, taskID)
	if row.FlowStatus != "archived" || row.ClosedAt == nil {
		t.Fatalf("进入终态应写 closed_at: %+v", row)
	}
	log := latestActionLog(t, ctx, taskID, "task.transit")
	if log.FromStatus != "open" || log.ToStatus != "archived" || log.ActorId != creator {
		t.Fatalf("task.transit 日志不正确: %+v", log)
	}
	if err := tasksvc.Transit(ctx, creator, "直改创建者", taskID, "archived"); err == nil ||
		!strings.Contains(err.Error(), "已经是这个状态") {
		t.Fatalf("重复改到同一状态应 400: %v", err)
	}

	// 离开终态时清空 closed_at。
	reopenID := ids.New()
	closedAt := gtime.Now()
	insertTaskRow(t, ctx, reopenID, "重开任务", "", creator, executor, "done",
		marshalTaskPayload(t, map[string]any{"workflow": actionWorkflowPayload()}), nil, closedAt)
	cleanupTaskRows(t, ctx, reopenID)
	if err := tasksvc.Transit(ctx, creator, "直改创建者", reopenID, "closed"); err != nil {
		t.Fatalf("终态之间转移: %v", err)
	}
	if loadTaskEntity(t, ctx, reopenID).ClosedAt == nil {
		t.Fatal("终态之间转移不应清空 closed_at")
	}
	if err := tasksvc.Transit(ctx, creator, "直改创建者", reopenID, "open"); err != nil {
		t.Fatalf("离开终态: %v", err)
	}
	if loadTaskEntity(t, ctx, reopenID).ClosedAt != nil {
		t.Fatal("离开终态应清空 closed_at")
	}
}

func TestActionApprovalApproveAndLock(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "审批创建者")
	executor := insertTaskUser(t, ctx, "审批执行者")
	taskID := insertActionTestTask(t, ctx, creator, executor)

	actionID, err := tasksvc.CreateAction(ctx, creator, "审批创建者", taskID, tasksvc.CreateActionInput{
		ToStatus: "done", AssigneeId: executor,
	})
	if err != nil {
		t.Fatalf("发起审批: %v", err)
	}
	action := loadActionRow(t, ctx, actionID)
	if action.ActionStatus != "active" || action.IsLocking != 1 ||
		action.FromStatus != "open" || action.ToStatus != "done" ||
		action.RootActionId != actionID || action.Sequence != 0 || action.ActivatedAt == nil {
		t.Fatalf("审批动作字段不正确: %+v", action)
	}
	detail, err := tasksvc.GetTaskDetail(ctx, creator, taskID)
	if err != nil {
		t.Fatalf("任务详情: %v", err)
	}
	if !detail.Permissions.Locked || detail.Task.Status != "open" {
		t.Fatalf("审批期间任务应保持 open 且被锁定: %+v", detail.Permissions)
	}
	if err = tasksvc.Transit(ctx, creator, "审批创建者", taskID, "archived"); err == nil ||
		!strings.Contains(err.Error(), "锁定") {
		t.Fatalf("锁定期直改应被拒绝: %v", err)
	}
	if _, err = tasksvc.RespondAction(ctx, creator, "审批创建者", taskID, actionID, true, ""); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非指派人答复应 403: %v", err)
	}
	if _, err = tasksvc.RespondAction(ctx, executor, "审批执行者", taskID, actionID, true, ""); err != nil {
		t.Fatalf("通过审批: %v", err)
	}
	if action = loadActionRow(t, ctx, actionID); action.ActionStatus != "done" {
		t.Fatalf("通过后动作应为 done: %+v", action)
	}
	row := loadTaskEntity(t, ctx, taskID)
	if row.FlowStatus != "done" || row.ClosedAt == nil {
		t.Fatalf("通过后应落到 done 并写 closed_at: %+v", row)
	}
	log := latestActionLog(t, ctx, taskID, "action.respond")
	if log.FromStatus != "open" || log.ToStatus != "done" || log.TargetId != actionID {
		t.Fatalf("action.respond 日志不正确: %+v", log)
	}
	if _, err = tasksvc.RespondAction(ctx, executor, "审批执行者", taskID, actionID, false, "重复"); err == nil ||
		!strings.Contains(err.Error(), "已经答复过") {
		t.Fatalf("重复答复应 400: %v", err)
	}
}

func TestActionApprovalReject(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "驳回创建者")
	executor := insertTaskUser(t, ctx, "驳回执行者")
	taskID := insertActionTestTask(t, ctx, creator, executor)

	actionID, err := tasksvc.CreateAction(ctx, creator, "驳回创建者", taskID, tasksvc.CreateActionInput{
		ToStatus: "done", AssigneeId: executor,
	})
	if err != nil {
		t.Fatalf("发起审批: %v", err)
	}
	if _, err = tasksvc.RespondAction(ctx, executor, "驳回执行者", taskID, actionID, false, "   "); err == nil ||
		!strings.Contains(err.Error(), "驳回要填写原因") {
		t.Fatalf("驳回未填原因应 400: %v", err)
	}
	commentID, err := tasksvc.RespondAction(ctx, executor, "驳回执行者", taskID, actionID, false, "证据不足")
	if err != nil {
		t.Fatalf("驳回审批: %v", err)
	}
	if commentID == "" {
		t.Fatal("驳回原因应落成评论")
	}
	comment := loadActionComment(t, ctx, commentID)
	if comment.Content != "驳回原因:证据不足" || comment.AuthorId != executor || comment.TaskId != taskID {
		t.Fatalf("驳回评论不正确: %+v", comment)
	}
	if action := loadActionRow(t, ctx, actionID); action.ActionStatus != "rejected" {
		t.Fatalf("驳回后动作应为 rejected: %+v", action)
	}
	row := loadTaskEntity(t, ctx, taskID)
	if row.FlowStatus != "open" || row.ClosedAt != nil {
		t.Fatalf("驳回应退回原状态且不写 closed_at: %+v", row)
	}
	log := latestActionLog(t, ctx, taskID, "action.respond")
	if log.FromStatus != "" || log.ToStatus != "" || !strings.Contains(log.Detail, "证据不足") {
		t.Fatalf("驳回日志不正确: %+v", log)
	}
}

func TestActionConsultReply(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "征询创建者")
	executor := insertTaskUser(t, ctx, "征询处理人")
	outsider := insertTaskUser(t, ctx, "征询局外人")
	taskID := insertActionTestTask(t, ctx, creator, executor)

	actionID, err := tasksvc.CreateAction(ctx, creator, "征询创建者", taskID, tasksvc.CreateActionInput{
		AssigneeId: executor,
	})
	if err != nil {
		t.Fatalf("发起征询: %v", err)
	}
	action := loadActionRow(t, ctx, actionID)
	if action.ActionStatus != "active" || action.IsLocking != 0 || action.ToStatus != "" {
		t.Fatalf("征询动作字段不正确: %+v", action)
	}
	if _, err = tasksvc.ReplyActionWithMedia(ctx, outsider, "征询局外人", taskID, actionID, "围观", nil, nil); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非被征询人回复应 403: %v", err)
	}
	if _, err = tasksvc.ReplyActionWithMedia(ctx, executor, "征询处理人", taskID, actionID, "   ", nil, nil); err == nil ||
		!strings.Contains(err.Error(), "回复内容不能为空") {
		t.Fatalf("空白回复应 400: %v", err)
	}
	commentID, err := tasksvc.ReplyActionWithMedia(ctx, executor, "征询处理人", taskID, actionID, "先补台账", nil, nil)
	if err != nil {
		t.Fatalf("回复征询: %v", err)
	}
	if commentID == "" {
		t.Fatal("征询答复应落成评论")
	}
	comment := loadActionComment(t, ctx, commentID)
	if comment.Content != "先补台账" || comment.AuthorId != executor || comment.TaskId != taskID {
		t.Fatalf("征询评论不正确: %+v", comment)
	}
	if action = loadActionRow(t, ctx, actionID); action.ActionStatus != "done" {
		t.Fatalf("回复后动作应为 done: %+v", action)
	}
	if row := loadTaskEntity(t, ctx, taskID); row.FlowStatus != "open" {
		t.Fatalf("回复征询不应改变任务状态: %+v", row)
	}
	log := latestActionLog(t, ctx, taskID, "action.reply")
	if !strings.Contains(log.Detail, "先补台账") || log.TargetId != commentID {
		t.Fatalf("action.reply 日志不正确: %+v", log)
	}
	if _, err = tasksvc.ReplyActionWithMedia(ctx, executor, "征询处理人", taskID, actionID, "再补一句", nil, nil); err == nil ||
		!strings.Contains(err.Error(), "已经回复过") {
		t.Fatalf("重复回复应 400: %v", err)
	}
}

func TestActionViewOnlyAssigneeCancelsRemindersAndIsIdempotent(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "查看创建者")
	executor := insertTaskUser(t, ctx, "查看处理人")
	outsider := insertTaskUser(t, ctx, "查看局外人")
	taskID := insertActionTestTask(t, ctx, creator, executor)

	actionID, err := tasksvc.CreateAction(ctx, creator, "查看创建者", taskID, tasksvc.CreateActionInput{
		AssigneeId: executor,
	})
	if err != nil {
		t.Fatalf("发起征询: %v", err)
	}
	statuses := loadActionReminderStatuses(t, ctx, actionID)
	if len(statuses) == 0 {
		t.Fatal("发起动作后应排节点提醒")
	}
	for _, status := range statuses {
		if status != "pending" {
			t.Fatalf("动作提醒应为 pending: %v", statuses)
		}
	}

	if err = tasksvc.ViewAction(ctx, outsider, taskID, actionID); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非处理人查看应 403: %v", err)
	}
	if err = tasksvc.ViewAction(ctx, creator, taskID, actionID); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("创建人查看应 403: %v", err)
	}
	if err = tasksvc.ViewAction(ctx, executor, taskID, actionID); err != nil {
		t.Fatalf("处理人查看动作: %v", err)
	}
	action := loadActionRow(t, ctx, actionID)
	if action.ViewedAt == nil {
		t.Fatal("查看后应写 viewed_at")
	}
	firstViewedAt := action.ViewedAt.Time
	for _, status := range loadActionReminderStatuses(t, ctx, actionID) {
		if status != "cancelled" {
			t.Fatalf("查看后节点提醒应取消: %v", status)
		}
	}

	if err = tasksvc.ViewAction(ctx, executor, taskID, actionID); err != nil {
		t.Fatalf("重复查看应幂等: %v", err)
	}
	if action = loadActionRow(t, ctx, actionID); !action.ViewedAt.Time.Equal(firstViewedAt) {
		t.Fatalf("重复查看不应改写首次查看时间: %v -> %v", firstViewedAt, action.ViewedAt)
	}

	if _, err = tasksvc.ReplyActionWithMedia(ctx, executor, "查看处理人", taskID, actionID, "已查看并回复", nil, nil); err != nil {
		t.Fatalf("回复征询: %v", err)
	}
	if err = tasksvc.ViewAction(ctx, executor, taskID, actionID); err == nil ||
		!strings.Contains(err.Error(), "不在待处理状态") {
		t.Fatalf("已结束动作查看应 400: %v", err)
	}
}

func TestActionSerialQueueActivation(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "串行创建者")
	firstUser := insertTaskUser(t, ctx, "串行第一人")
	secondUser := insertTaskUser(t, ctx, "串行第二人")
	taskID := insertActionTestTask(t, ctx, creator, firstUser)
	insertActionTestMember(t, ctx, taskID, secondUser)

	firstID, err := tasksvc.CreateAction(ctx, creator, "串行创建者", taskID, tasksvc.CreateActionInput{
		ToStatus: "done", AssigneeId: firstUser, NextAssigneeIds: []string{secondUser}, FlowMode: "serial",
	})
	if err != nil {
		t.Fatalf("发起串行审批: %v", err)
	}
	secondID := actionIDOfAssignee(t, ctx, taskID, secondUser)
	if second := loadActionRow(t, ctx, secondID); second.ActionStatus != "queued" || second.ActivatedAt != nil ||
		second.ParentActionId != firstID || second.Sequence != 1 {
		t.Fatalf("串行后续节点应排队: %+v", second)
	}
	if _, err = tasksvc.RespondAction(ctx, secondUser, "串行第二人", taskID, secondID, true, ""); err == nil ||
		!strings.Contains(err.Error(), "已经答复过") {
		t.Fatalf("未激活节点不能答复: %v", err)
	}
	if _, err = tasksvc.RespondAction(ctx, firstUser, "串行第一人", taskID, firstID, true, ""); err != nil {
		t.Fatalf("第一人通过: %v", err)
	}
	if second := loadActionRow(t, ctx, secondID); second.ActionStatus != "active" ||
		second.ActivatedAt == nil || second.ParentActionId != firstID {
		t.Fatalf("第一人通过后应激活第二人: %+v", second)
	}
	if row := loadTaskEntity(t, ctx, taskID); row.FlowStatus != "open" {
		t.Fatalf("串行链未结束不应推进任务: %+v", row)
	}
	if _, err = tasksvc.RespondAction(ctx, secondUser, "串行第二人", taskID, secondID, true, ""); err != nil {
		t.Fatalf("第二人通过: %v", err)
	}
	if row := loadTaskEntity(t, ctx, taskID); row.FlowStatus != "done" || row.ClosedAt == nil {
		t.Fatalf("串行全部通过后应推进: %+v", row)
	}
	if count := actionLogCount(t, ctx, taskID, "action.respond"); count != 2 {
		t.Fatalf("应写两条答复日志: %d", count)
	}
}

func TestActionParallelApproval(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "并行创建者")
	firstUser := insertTaskUser(t, ctx, "并行第一人")
	secondUser := insertTaskUser(t, ctx, "并行第二人")
	taskID := insertActionTestTask(t, ctx, creator, firstUser)
	insertActionTestMember(t, ctx, taskID, secondUser)

	firstID, err := tasksvc.CreateAction(ctx, creator, "并行创建者", taskID, tasksvc.CreateActionInput{
		ToStatus: "done", AssigneeId: firstUser, NextAssigneeIds: []string{secondUser}, FlowMode: "parallel",
	})
	if err != nil {
		t.Fatalf("发起并行审批: %v", err)
	}
	secondID := actionIDOfAssignee(t, ctx, taskID, secondUser)
	if second := loadActionRow(t, ctx, secondID); second.ActionStatus != "active" || second.ActivatedAt == nil {
		t.Fatalf("并行节点应立即激活: %+v", second)
	}
	if _, err = tasksvc.RespondAction(ctx, firstUser, "并行第一人", taskID, firstID, true, ""); err != nil {
		t.Fatalf("第一人通过: %v", err)
	}
	if row := loadTaskEntity(t, ctx, taskID); row.FlowStatus != "open" {
		t.Fatalf("并行分支未全部通过前不应推进: %+v", row)
	}
	if _, err = tasksvc.RespondAction(ctx, secondUser, "并行第二人", taskID, secondID, true, ""); err != nil {
		t.Fatalf("第二人通过: %v", err)
	}
	if row := loadTaskEntity(t, ctx, taskID); row.FlowStatus != "done" || row.ClosedAt == nil {
		t.Fatalf("并行全部通过后应推进一次: %+v", row)
	}
	if count := actionLogCount(t, ctx, taskID, "action.respond"); count != 2 {
		t.Fatalf("应写两条答复日志: %d", count)
	}
}

func TestActionWithdraw(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "撤回创建者")
	firstUser := insertTaskUser(t, ctx, "撤回第一人")
	secondUser := insertTaskUser(t, ctx, "撤回第二人")
	outsider := insertTaskUser(t, ctx, "撤回局外人")
	taskID := insertActionTestTask(t, ctx, creator, firstUser)
	insertActionTestMember(t, ctx, taskID, secondUser)

	firstID, err := tasksvc.CreateAction(ctx, creator, "撤回创建者", taskID, tasksvc.CreateActionInput{
		ToStatus: "done", AssigneeId: firstUser, NextAssigneeIds: []string{secondUser}, FlowMode: "serial",
	})
	if err != nil {
		t.Fatalf("发起串行审批: %v", err)
	}
	secondID := actionIDOfAssignee(t, ctx, taskID, secondUser)
	if err = tasksvc.WithdrawAction(ctx, outsider, "撤回局外人", taskID, firstID); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非发起人撤回应 403: %v", err)
	}
	if err = tasksvc.WithdrawAction(ctx, creator, "撤回创建者", taskID, firstID); err != nil {
		t.Fatalf("发起人撤回: %v", err)
	}
	if action := loadActionRow(t, ctx, firstID); action.ActionStatus != "cancelled" {
		t.Fatalf("撤回后动作应为 cancelled: %+v", action)
	}
	if action := loadActionRow(t, ctx, secondID); action.ActionStatus != "cancelled" {
		t.Fatalf("审批撤回应取消后续节点: %+v", action)
	}
	detail, err := tasksvc.GetTaskDetail(ctx, creator, taskID)
	if err != nil {
		t.Fatalf("任务详情: %v", err)
	}
	if detail.Permissions.Locked {
		t.Fatalf("撤回后锁应释放: %+v", detail.Permissions)
	}
	if _, err = tasksvc.RespondAction(ctx, firstUser, "撤回第一人", taskID, firstID, true, ""); err == nil ||
		!strings.Contains(err.Error(), "已经答复过") {
		t.Fatalf("已撤回动作不能答复: %v", err)
	}
	if log := latestActionLog(t, ctx, taskID, "action.withdraw"); log.TargetId != firstID {
		t.Fatalf("action.withdraw 日志不正确: %+v", log)
	}

	// 征询撤回只取消自身及后续,不影响任务状态。
	consultID, err := tasksvc.CreateAction(ctx, creator, "撤回创建者", taskID, tasksvc.CreateActionInput{
		AssigneeId: firstUser, NextAssigneeIds: []string{secondUser}, FlowMode: "serial",
	})
	if err != nil {
		t.Fatalf("发起串行征询: %v", err)
	}
	consultSecondID := childActionIDOf(t, ctx, taskID, consultID, secondUser)
	if err = tasksvc.WithdrawAction(ctx, creator, "撤回创建者", taskID, consultID); err != nil {
		t.Fatalf("撤回征询: %v", err)
	}
	if action := loadActionRow(t, ctx, consultID); action.ActionStatus != "cancelled" {
		t.Fatalf("撤回征询后动作应为 cancelled: %+v", action)
	}
	if action := loadActionRow(t, ctx, consultSecondID); action.ActionStatus != "cancelled" {
		t.Fatalf("征询撤回应取消后续节点: %+v", action)
	}
	if row := loadTaskEntity(t, ctx, taskID); row.FlowStatus != "open" {
		t.Fatalf("撤回征询不应改变任务状态: %+v", row)
	}
}

func TestActionCreateValidation(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "校验创建者")
	executor := insertTaskUser(t, ctx, "校验执行者")
	outsider := insertTaskUser(t, ctx, "校验局外人")
	taskID := insertActionTestTask(t, ctx, creator, executor)

	if _, err := tasksvc.CreateAction(ctx, outsider, "校验局外人", taskID, tasksvc.CreateActionInput{
		AssigneeId: outsider,
	}); err == nil || gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人发起征询应 403: %v", err)
	}
	if _, err := tasksvc.CreateAction(ctx, executor, "校验执行者", taskID, tasksvc.CreateActionInput{
		ToStatus: "closed", AssigneeId: executor,
	}); err == nil || gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("who 不命中发起审批应 403: %v", err)
	}
	if _, err := tasksvc.CreateAction(ctx, creator, "校验创建者", taskID, tasksvc.CreateActionInput{
		AssigneeId: outsider,
	}); err == nil || !strings.Contains(err.Error(), "处理人必须是任务创建人或成员") {
		t.Fatalf("非成员处理人应 400: %v", err)
	}
	if _, err := tasksvc.CreateAction(ctx, creator, "校验创建者", taskID, tasksvc.CreateActionInput{
		AssigneeId: executor, NextAssigneeIds: []string{executor},
	}); err == nil || !strings.Contains(err.Error(), "处理人不能重复") {
		t.Fatalf("重复处理人应 400: %v", err)
	}

	if err := tasksvc.Transit(ctx, creator, "校验创建者", taskID, "archived"); err != nil {
		t.Fatalf("结束任务: %v", err)
	}
	if _, err := tasksvc.CreateAction(ctx, creator, "校验创建者", taskID, tasksvc.CreateActionInput{
		AssigneeId: executor,
	}); err == nil || !strings.Contains(err.Error(), "任务已结束") {
		t.Fatalf("终态发起征询应 400: %v", err)
	}
}
