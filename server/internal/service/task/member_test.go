package task_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	tasksvc "stacktpl/server/internal/service/task"
)

func insertTaskMember(t *testing.T, ctx context.Context, taskID, userID string) {
	t.Helper()
	now := gtime.Now()
	if _, err := dao.TcMember.Ctx(ctx).Data(do.TcMember{
		Id: ids.New(), TaskId: taskID, UserId: userID,
		CreatedAt: now, UpdatedAt: now, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("创建任务成员: %v", err)
	}
}

func taskBadRequest(err error) bool {
	return err != nil && gerror.Code(err).Code() == consts.CodeBadRequest.Code()
}

func TestCreateTaskWithMembers(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "建任务成员创建者")
	executor := insertTaskUser(t, ctx, "建任务成员执行人")
	participant := insertTaskUser(t, ctx, "建任务成员参与者")
	workflowID := insertWorkflow(t, ctx, workflowPayload())

	taskID, err := tasksvc.Create(ctx, creator, "建任务成员创建者", tasksvc.CreateInput{
		Name: "带成员任务", WorkflowId: workflowID,
		Members: []tasksvc.MemberInput{
			{UserId: executor, Role: "executor"},
			{UserId: participant, Role: "participant"},
		},
	})
	if err != nil {
		t.Fatalf("创建带成员任务: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)

	row := loadTaskEntity(t, ctx, taskID)
	if row.ExecutorId != executor {
		t.Fatalf("执行人应为 %s: %+v", executor, row.ExecutorId)
	}
	memberCols := dao.TcMember.Columns()
	memberCount, err := dao.TcMember.Ctx(ctx).
		Where(memberCols.TaskId, taskID).
		WhereNull(memberCols.DeletedAt).
		Count()
	if err != nil || memberCount != 1 {
		t.Fatalf("参与者应仅 1 条: %d %v", memberCount, err)
	}
	memberRecord, err := dao.TcMember.Ctx(ctx).
		Where(memberCols.TaskId, taskID).
		WhereNull(memberCols.DeletedAt).
		Fields(memberCols.UserId).
		One()
	if err != nil || memberRecord.IsEmpty() || memberRecord[memberCols.UserId].String() != participant {
		t.Fatalf("参与者应为 %s: %+v %v", participant, memberRecord, err)
	}

	logRecord, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "task.create").
		One()
	if err != nil || logRecord.IsEmpty() {
		t.Fatalf("读取创建日志: %v", err)
	}
	var detail struct {
		Members []struct {
			UserId string `json:"userId"`
			Role   string `json:"role"`
		} `json:"members"`
	}
	if err = json.Unmarshal([]byte(logRecord[dao.TcLog.Columns().Detail].String()), &detail); err != nil {
		t.Fatalf("解析创建日志: %v", err)
	}
	if len(detail.Members) != 2 || detail.Members[0].UserId != executor ||
		detail.Members[0].Role != "executor" || detail.Members[1].UserId != participant ||
		detail.Members[1].Role != "participant" {
		t.Fatalf("创建日志成员不正确: %+v", detail.Members)
	}
}

func TestCreateTaskMemberValidation(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "成员校验创建者")
	other := insertTaskUser(t, ctx, "成员校验用户")
	workflowID := insertWorkflow(t, ctx, workflowPayload())

	if _, err := tasksvc.Create(ctx, creator, "成员校验创建者", tasksvc.CreateInput{
		Name: "重复成员", WorkflowId: workflowID,
		Members: []tasksvc.MemberInput{
			{UserId: other, Role: "participant"}, {UserId: other, Role: "executor"},
		},
	}); !taskBadRequest(err) {
		t.Fatalf("重复成员应返回 400: %v", err)
	}
	if _, err := tasksvc.Create(ctx, creator, "成员校验创建者", tasksvc.CreateInput{
		Name: "用户不存在", WorkflowId: workflowID,
		Members: []tasksvc.MemberInput{{UserId: ids.New(), Role: "participant"}},
	}); err == nil || gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("用户不存在应返回 404: %v", err)
	}

	// 创建人出现在成员列表里按旧实现忽略,单任务照常创建。
	taskID, err := tasksvc.Create(ctx, creator, "成员校验创建者", tasksvc.CreateInput{
		Name: "创建人成员被忽略", WorkflowId: workflowID,
		Members: []tasksvc.MemberInput{{UserId: creator, Role: "executor"}},
	})
	if err != nil {
		t.Fatalf("创建人成员应被忽略: %v", err)
	}
	cleanupTaskRows(t, ctx, taskID)
	row := loadTaskEntity(t, ctx, taskID)
	if row.ExecutorId != "" || row.ParentId != "" {
		t.Fatalf("创建人成员不应落执行人: %+v", row)
	}
}

func TestAddAndRemoveTaskMembers(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "成员管理创建者")
	executor := insertTaskUser(t, ctx, "成员管理执行人")
	member := insertTaskUser(t, ctx, "成员管理参与者")
	outsider := insertTaskUser(t, ctx, "成员管理局外人")
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, taskID, "成员管理任务", "", creator, executor, "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, taskID)

	if err := tasksvc.AddMembers(ctx, outsider, "成员管理局外人", taskID, tasksvc.AddMembersInput{
		UserIds: []string{member},
	}); err == nil || gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非相关方添加成员应 403: %v", err)
	}
	if err := tasksvc.AddMembers(ctx, creator, "成员管理创建者", taskID, tasksvc.AddMembersInput{
		UserIds: []string{creator},
	}); !taskBadRequest(err) {
		t.Fatalf("添加创建人应 400: %v", err)
	}
	if err := tasksvc.AddMembers(ctx, creator, "成员管理创建者", taskID, tasksvc.AddMembersInput{
		UserIds: []string{executor},
	}); !taskBadRequest(err) {
		t.Fatalf("添加执行人应 400: %v", err)
	}
	if err := tasksvc.AddMembers(ctx, creator, "成员管理创建者", taskID, tasksvc.AddMembersInput{
		UserIds: []string{member},
	}); err != nil {
		t.Fatalf("添加成员: %v", err)
	}
	if err := tasksvc.AddMembers(ctx, creator, "成员管理创建者", taskID, tasksvc.AddMembersInput{
		UserIds: []string{member},
	}); !taskBadRequest(err) {
		t.Fatalf("重复添加成员应 400: %v", err)
	}

	actionID := ids.New()
	if _, err := dao.TcAction.Ctx(ctx).Data(do.TcAction{
		Id: actionID, TaskId: taskID, RootActionId: actionID, IsLocking: 0, Sequence: 0,
		CreatorId: creator, AssigneeId: member, ActionStatus: "active", Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建未完成动作: %v", err)
	}
	if err := tasksvc.RemoveMember(ctx, creator, "成员管理创建者", taskID, member); !taskBadRequest(err) {
		t.Fatalf("成员存在未完成动作时移除应 400: %v", err)
	}
	actionCols := dao.TcAction.Columns()
	if _, err := dao.TcAction.Ctx(ctx).Where(actionCols.Id, actionID).Data(do.TcAction{
		ActionStatus: "done",
	}).Update(); err != nil {
		t.Fatalf("结束动作: %v", err)
	}
	if err := tasksvc.RemoveMember(ctx, outsider, "成员管理局外人", taskID, member); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建者移除成员应 403: %v", err)
	}
	if err := tasksvc.RemoveMember(ctx, creator, "成员管理创建者", taskID, member); err != nil {
		t.Fatalf("移除成员: %v", err)
	}
	memberCols := dao.TcMember.Columns()
	count, err := dao.TcMember.Ctx(ctx).Unscoped().
		Where(memberCols.TaskId, taskID).
		Where(memberCols.UserId, member).
		Count()
	if err != nil || count != 0 {
		t.Fatalf("成员应硬删: %d %v", count, err)
	}
	logCount, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "member.remove").
		Count()
	if err != nil || logCount != 1 {
		t.Fatalf("移除日志应 1 条: %d %v", logCount, err)
	}
	if err = tasksvc.AddMembers(ctx, creator, "成员管理创建者", taskID, tasksvc.AddMembersInput{
		UserIds: []string{member},
	}); err != nil {
		t.Fatalf("硬删后应可重新添加: %v", err)
	}
}

func TestTransferTaskExecutor(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "转交创建者")
	executor := insertTaskUser(t, ctx, "转交执行人")
	member := insertTaskUser(t, ctx, "转交目标成员")
	outsider := insertTaskUser(t, ctx, "转交局外人")
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, taskID, "转交任务", "", creator, executor, "open", payload, nil, nil)
	insertTaskMember(t, ctx, taskID, member)
	cleanupTaskRows(t, ctx, taskID)

	if err := tasksvc.TransferExecutor(ctx, outsider, "转交局外人", taskID, member); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("局外人转交应 403: %v", err)
	}
	if err := tasksvc.TransferExecutor(ctx, creator, "转交创建者", taskID, member); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非执行者创建人转交应 403: %v", err)
	}
	if err := tasksvc.TransferExecutor(ctx, executor, "转交执行人", taskID, creator); !taskBadRequest(err) {
		t.Fatalf("转交给创建人应 400: %v", err)
	}
	if err := tasksvc.TransferExecutor(ctx, executor, "转交执行人", taskID, outsider); !taskBadRequest(err) {
		t.Fatalf("转交给非成员应 400: %v", err)
	}
	if err := tasksvc.TransferExecutor(ctx, executor, "转交执行人", taskID, executor); !taskBadRequest(err) {
		t.Fatalf("转交给自己应 400: %v", err)
	}
	if err := tasksvc.TransferExecutor(ctx, executor, "转交执行人", taskID, member); err != nil {
		t.Fatalf("转交执行人: %v", err)
	}

	row := loadTaskEntity(t, ctx, taskID)
	if row.ExecutorId != member {
		t.Fatalf("执行人应更新为 %s: %s", member, row.ExecutorId)
	}
	memberCols := dao.TcMember.Columns()
	targetCount, err := dao.TcMember.Ctx(ctx).Unscoped().
		Where(memberCols.TaskId, taskID).
		Where(memberCols.UserId, member).
		Count()
	if err != nil || targetCount != 0 {
		t.Fatalf("新执行人成员行应硬删: %d %v", targetCount, err)
	}
	fromCount, err := dao.TcMember.Ctx(ctx).
		Where(memberCols.TaskId, taskID).
		Where(memberCols.UserId, executor).
		WhereNull(memberCols.DeletedAt).
		Count()
	if err != nil || fromCount != 1 {
		t.Fatalf("原执行人应降为参与者: %d %v", fromCount, err)
	}
	logRecord, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "member.transfer").
		One()
	if err != nil || logRecord.IsEmpty() {
		t.Fatalf("读取转交日志: %v", err)
	}
	if logRecord[dao.TcLog.Columns().TargetId].String() != member {
		t.Fatalf("转交日志目标不正确: %+v", logRecord)
	}
	var detail struct {
		From string `json:"from"`
	}
	if err = json.Unmarshal([]byte(logRecord[dao.TcLog.Columns().Detail].String()), &detail); err != nil {
		t.Fatalf("解析转交日志: %v", err)
	}
	if detail.From != executor {
		t.Fatalf("转交日志来源不正确: %+v", detail)
	}
}
