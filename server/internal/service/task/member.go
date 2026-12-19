// Package task 的任务成员管理与执行人转交。
//
// 锁顺序：所有成员写操作先 lockTaskRecord（行锁 tc_task），再读写 tc_member；
// 不反向加锁，避免与状态推进/动作处理交叉死锁。
// 不变量：创建人永远在 tc_task.creator_id 而不在成员表；执行人也不在成员表；
// 参与者关系是可见性来源，移除成员前必须确认其没有未完成动作。
package task

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

const (
	memberRoleParticipant = "participant"
	memberRoleExecutor    = "executor"
)

// MemberInput 是创建任务时的成员入参。
type MemberInput struct {
	UserId string
	Role   string
	Filter json.RawMessage
}

// AddMembersInput 是添加成员入参。
type AddMembersInput struct {
	UserIds []string
}

// normalizeCreateMembers 校验创建任务成员:创建人不入成员、成员去重、执行人去重。
// 返回执行人列表(可能是多执行人 fan-out)与参与者列表。
// 执行人同时出现在 members 中时只保留执行人身份；同一人既当执行人又当参与者
// 视为参数冲突。所有错误都是 400，不查库。
func normalizeCreateMembers(members []MemberInput, executorField, creatorID string) ([]string, []string, error) {
	executors := make([]string, 0, len(members)+1)
	participants := make([]string, 0, len(members))
	seenExecutors := make(map[string]bool, len(members)+1)
	seenMembers := make(map[string]bool, len(members))
	if executorID := strings.TrimSpace(executorField); executorID != "" {
		executors = append(executors, executorID)
		seenExecutors[executorID] = true
	}
	for _, member := range members {
		userID := strings.TrimSpace(member.UserId)
		if userID == "" {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "任务成员不能为空")
		}
		// 创建人本来就是 tc_task.creator_id,按旧实现直接忽略。
		if userID == creatorID {
			continue
		}
		role := strings.TrimSpace(member.Role)
		if role != memberRoleParticipant && role != memberRoleExecutor {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "任务成员角色无效")
		}
		if seenMembers[userID] {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "任务成员不能重复")
		}
		seenMembers[userID] = true
		if role == memberRoleExecutor {
			if !seenExecutors[userID] {
				executors = append(executors, userID)
				seenExecutors[userID] = true
			}
		} else {
			participants = append(participants, userID)
		}
	}
	for _, participantID := range participants {
		if seenExecutors[participantID] {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "执行人不能同时作为参与者")
		}
	}
	return executors, participants, nil
}

// insertTaskMemberRows 在事务内批量写入成员；调用方已完成去重与存在性校验。
func insertTaskMemberRows(
	ctx context.Context, tx gdb.TX, taskID string, userIDs []string, actorID string, now *gtime.Time,
) error {
	cols := dao.TcMember.Columns()
	for _, userID := range uniqueStrings(userIDs) {
		existing, err := dao.TcMember.Ctx(ctx).TX(tx).Unscoped().
			Where(cols.TaskId, taskID).Where(cols.UserId, userID).
			Fields(cols.Id).One()
		if err != nil {
			return err
		}
		if !existing.IsEmpty() {
			// 旧版本可能软删过成员行；唯一键仍在，恢复原行而不是重复插入。
			if _, err = dao.TcMember.Ctx(ctx).TX(tx).Unscoped().
				Where(cols.Id, existing[cols.Id].String()).
				Data(gdb.Map{
					cols.DeletedAt: gdb.Raw("NULL"), cols.UpdatedBy: actorID,
					cols.UpdatedAt: now, cols.Status: 1,
				}).Update(); err != nil {
				return err
			}
			continue
		}
		if _, err = dao.TcMember.Ctx(ctx).TX(tx).Data(do.TcMember{
			Id: ids.New(), TaskId: taskID, UserId: userID,
			CreatedBy: actorID, UpdatedBy: actorID, Status: 1, CreatedAt: now, UpdatedAt: now,
		}).Insert(); err != nil {
			return err
		}
	}
	return nil
}

// isTaskReader 判定任务可读者:管理员旁路,创建人 / 执行人 / 未软删成员。
// tx 为 nil 时走非事务连接;非 nil 时与调用方共享事务快照。
func isTaskReader(ctx context.Context, tx gdb.TX, task entity.TcTask, userID string) (bool, error) {
	admin, err := IsAdmin(ctx, userID)
	if err != nil || admin {
		return admin, err
	}
	if allowed, err := isTaskParticipantTx(ctx, tx, task, userID); err != nil || allowed {
		return allowed, err
	}
	// 与 CanRead 一致：直接父任务的创建人/执行人/参与者可读子任务。
	if task.ParentId == "" {
		return false, nil
	}
	cols := dao.TcTask.Columns()
	query := dao.TcTask.Ctx(ctx)
	if tx != nil {
		query = query.TX(tx)
	}
	parent, err := query.Where(cols.Id, task.ParentId).WhereNull(cols.DeletedAt).
		Fields(cols.CreatorId, cols.ExecutorId).One()
	if err != nil {
		return false, err
	}
	if parent.IsEmpty() {
		return false, nil
	}
	if parent[cols.CreatorId].String() == userID || parent[cols.ExecutorId].String() == userID {
		return true, nil
	}
	return isTaskMemberTx(ctx, tx, task.ParentId, userID)
}

// AddMembers 添加参与者;任务相关方可以操作,执行人与创建人不进成员表。
//
// 本操作不是幂等的：已存在的成员会返回 400，便于前端提示；但重复 ID 在入参
// 内会被先去重。日志按人逐条写，保证活动流能还原每次添加。
func AddMembers(ctx context.Context, actorID, actorName, taskID string, input AddMembersInput) error {
	userIDs := make([]string, 0, len(input.UserIds))
	for _, userID := range input.UserIds {
		if trimmed := strings.TrimSpace(userID); trimmed != "" {
			userIDs = append(userIDs, trimmed)
		}
	}
	userIDs = uniqueStrings(userIDs)
	if len(userIDs) == 0 {
		return gerror.NewCode(consts.CodeBadRequest, "任务成员不能为空")
	}
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		allowed, err := isTaskReader(ctx, tx, task.Entity, actorID)
		if err != nil {
			return err
		}
		if !allowed {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建者、管理员或任务成员可以做这个操作")
		}
		if slices.Contains(userIDs, task.Entity.CreatorId) {
			return gerror.NewCode(consts.CodeBadRequest, "创建者不必进成员表(他是 tc_task.creator_id)")
		}
		if task.Entity.ExecutorId != "" && slices.Contains(userIDs, task.Entity.ExecutorId) {
			return gerror.NewCode(consts.CodeBadRequest, "这个人已经是任务的执行人了")
		}
		if err = assertTaskUsersExist(ctx, tx, userIDs, true, "用户不存在"); err != nil {
			return err
		}
		cols := dao.TcMember.Columns()
		records, err := dao.TcMember.Ctx(ctx).TX(tx).
			Where(cols.TaskId, taskID).
			WhereIn(cols.UserId, userIDs).
			WhereNull(cols.DeletedAt).
			Fields(cols.UserId).
			All()
		if err != nil {
			return err
		}
		if len(records) > 0 {
			return gerror.NewCode(consts.CodeBadRequest, "这个人已经是任务成员了")
		}
		now := gtime.Now()
		if err = insertTaskMemberRows(ctx, tx, taskID, userIDs, actorID, now); err != nil {
			return err
		}
		for _, userID := range userIDs {
			if err = writeTaskLog(ctx, tx, taskLogEntry{
				TaskId: taskID, Event: "member.add", TargetId: userID,
				ActorId: actorID, ActorName: actorName, At: now, Detail: map[string]any{},
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// RemoveMember 移除参与者;仅创建者或管理员,关联表硬删。
//
// 硬删（Unscoped）是刻意为之：软删会占用 (task_id,user_id) 唯一键，
// 导致同一用户被移除后无法再次加入。
// 若该成员仍有 active/queued 未处理动作，禁止移除，避免动作失去处理人。
func RemoveMember(ctx context.Context, actorID, actorName, taskID, userID string) error {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return gerror.NewCode(consts.CodeBadRequest, "成员不能为空")
	}
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		if !admin && task.Entity.CreatorId != actorID {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建者或管理员能做这个操作")
		}
		cols := dao.TcMember.Columns()
		active, err := dao.TcMember.Ctx(ctx).TX(tx).
			Where(cols.TaskId, taskID).
			Where(cols.UserId, userID).
			WhereNull(cols.DeletedAt).
			Count()
		if err != nil {
			return err
		}
		if active == 0 {
			// 不存在的关系/执行人/创建人不进成员表：幂等成功，不写日志。
			return nil
		}
		actionCols := dao.TcAction.Columns()
		pending, err := dao.TcAction.Ctx(ctx).TX(tx).
			Where(actionCols.TaskId, taskID).
			Where(actionCols.AssigneeId, userID).
			WhereIn(actionCols.ActionStatus, liveActionStatuses).
			WhereNull(actionCols.DeletedAt).
			Count()
		if err != nil {
			return err
		}
		if pending > 0 {
			return gerror.NewCode(consts.CodeBadRequest, "该成员还有未完成的动作，不能移除")
		}
		result, err := dao.TcMember.Ctx(ctx).TX(tx).Unscoped().
			Where(cols.TaskId, taskID).
			Where(cols.UserId, userID).
			Delete()
		if err != nil {
			return err
		}
		removed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if removed == 0 {
			return nil
		}
		now := gtime.Now()
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "member.remove", TargetId: userID,
			ActorId: actorID, ActorName: actorName, At: now,
		})
	})
}

// TransferExecutor 把执行人转交给同任务参与者;管理员或当前执行人可以操作。
//
// 事务内的顺序：锁任务 → 权限 → 校验目标 → 改 executor_id → 重排执行人提醒
// → 维护成员表（新执行人移出、原执行人回补）→ 写日志。提醒重排与执行人变更
// 必须同事务，否则崩溃窗口会留下「提醒发给旧执行人」的脏计划。
// 通知在事务提交后发送，失败不影响转交结果。
func TransferExecutor(ctx context.Context, actorID, actorName, taskID, targetID string) error {
	targetID = strings.TrimSpace(targetID)
	if targetID == "" {
		return gerror.NewCode(consts.CodeBadRequest, "新执行人不能为空")
	}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		if !admin && task.Entity.ExecutorId != actorID {
			return gerror.NewCode(consts.CodeForbidden, "只有执行者或管理员能转交")
		}
		if targetID == task.Entity.CreatorId {
			return gerror.NewCode(consts.CodeBadRequest, "不能转交给创建者(他不在成员表里)")
		}
		if task.Entity.ExecutorId != "" && targetID == task.Entity.ExecutorId {
			return gerror.NewCode(consts.CodeBadRequest, "不能转交给当前执行人")
		}
		if targetID == actorID {
			return gerror.NewCode(consts.CodeBadRequest, "不能转交给自己")
		}
		memberCols := dao.TcMember.Columns()
		exists, err := dao.TcMember.Ctx(ctx).TX(tx).
			Where(memberCols.TaskId, taskID).
			Where(memberCols.UserId, targetID).
			WhereNull(memberCols.DeletedAt).
			Count()
		if err != nil {
			return err
		}
		if exists == 0 {
			return gerror.NewCode(consts.CodeBadRequest, "只能转交给这条任务的参与者")
		}
		if err = assertTaskUsersExist(ctx, tx, []string{targetID}, true, "新执行人不存在或已停用"); err != nil {
			return err
		}

		fromID := task.Entity.ExecutorId
		now := gtime.Now()
		taskCols := dao.TcTask.Columns()
		if _, err = dao.TcTask.Ctx(ctx).TX(tx).
			Where(taskCols.Id, taskID).
			Data(gdb.Map{
				taskCols.ExecutorId: targetID,
				taskCols.UpdatedAt:  now,
				taskCols.UpdatedBy:  actorID,
			}).Update(); err != nil {
			return err
		}
		nextTask := task.Entity
		nextTask.ExecutorId = targetID
		if err = rescheduleTaskReminders(ctx, tx, nextTask, now, reminderKindExecutor); err != nil {
			return err
		}
		if _, err = dao.TcMember.Ctx(ctx).TX(tx).Unscoped().
			Where(memberCols.TaskId, taskID).
			Where(memberCols.UserId, targetID).
			Delete(); err != nil {
			return err
		}
		if fromID != "" && fromID != targetID && fromID != task.Entity.CreatorId {
			existing, findErr := dao.TcMember.Ctx(ctx).TX(tx).
				Where(memberCols.TaskId, taskID).
				Where(memberCols.UserId, fromID).
				WhereNull(memberCols.DeletedAt).
				Count()
			if findErr != nil {
				return findErr
			}
			if existing == 0 {
				if err = insertTaskMemberRows(ctx, tx, taskID, []string{fromID}, actorID, now); err != nil {
					return err
				}
			}
		}
		var fromValue any
		if fromID != "" {
			fromValue = fromID
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "member.transfer", TargetId: targetID,
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{"from": fromValue},
		})
	})
	if err != nil {
		return err
	}
	notifyTaskUsers(ctx, actorID, "task.assigned", "task", taskID, taskID, []string{targetID},
		"task.transfer:"+taskID+":"+targetID, "任务已转交给你", "请及时查看并处理任务")
	return nil
}
