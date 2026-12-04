package task

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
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

// assertTaskMemberUsersExist 验证成员用户在启用且未删除状态。
func assertTaskMemberUsersExist(ctx context.Context, tx gdb.TX, userIDs []string, message string) error {
	unique := uniqueStrings(userIDs)
	if len(unique) == 0 {
		return nil
	}
	cols := dao.SysUser.Columns()
	count, err := dao.SysUser.Ctx(ctx).TX(tx).
		WhereIn(cols.Id, unique).
		Where(cols.Status, 1).
		WhereNull(cols.DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if count != len(unique) {
		return gerror.NewCode(consts.CodeNotFound, message)
	}
	return nil
}

func insertTaskMemberRows(
	ctx context.Context, tx gdb.TX, taskID string, userIDs []string, actorID string, now *gtime.Time,
) error {
	for _, userID := range uniqueStrings(userIDs) {
		if _, err := dao.TcMember.Ctx(ctx).TX(tx).Data(do.TcMember{
			Id: ids.New(), TaskId: taskID, UserId: userID,
			CreatedBy: actorID, UpdatedBy: actorID, Status: 1, CreatedAt: now, UpdatedAt: now,
		}).Insert(); err != nil {
			return err
		}
	}
	return nil
}

// isTaskParticipantUser 判定任务相关方:创建人 / 执行人 / 管理员 / 在成员表里的人。
func isTaskParticipantUser(
	ctx context.Context, tx gdb.TX, task *taskRecord, userID string,
) (bool, error) {
	admin, err := IsAdmin(ctx, userID)
	if err != nil || admin {
		return admin, err
	}
	if task.Entity.CreatorId == userID || task.Entity.ExecutorId == userID {
		return true, nil
	}
	cols := dao.TcMember.Columns()
	count, err := dao.TcMember.Ctx(ctx).TX(tx).
		Where(cols.TaskId, task.Entity.Id).
		Where(cols.UserId, userID).
		WhereNull(cols.DeletedAt).
		Count()
	return count > 0, err
}

// AddMembers 添加参与者;任务相关方可以操作,执行人与创建人不进成员表。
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
		allowed, err := isTaskParticipantUser(ctx, tx, task, actorID)
		if err != nil {
			return err
		}
		if !allowed {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建者、管理员或任务成员可以做这个操作")
		}
		if containsString(userIDs, task.Entity.CreatorId) {
			return gerror.NewCode(consts.CodeBadRequest, "创建者不必进成员表(他是 tc_task.creator_id)")
		}
		if task.Entity.ExecutorId != "" && containsString(userIDs, task.Entity.ExecutorId) {
			return gerror.NewCode(consts.CodeBadRequest, "这个人已经是任务的执行人了")
		}
		if err = assertTaskMemberUsersExist(ctx, tx, userIDs, "用户不存在"); err != nil {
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
		cols := dao.TcMember.Columns()
		if _, err = dao.TcMember.Ctx(ctx).TX(tx).Unscoped().
			Where(cols.TaskId, taskID).
			Where(cols.UserId, userID).
			Delete(); err != nil {
			return err
		}
		now := gtime.Now()
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "member.remove", TargetId: userID,
			ActorId: actorID, ActorName: actorName, At: now,
		})
	})
}

// TransferExecutor 把执行人转交给同任务参与者;管理员或当前执行人可以操作。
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
	notifyTaskUsers(ctx, actorID, "task", taskID, taskID, []string{targetID},
		"task.transfer:"+taskID+":"+targetID, "任务已转交给你", "请及时查看并处理任务")
	return nil
}
