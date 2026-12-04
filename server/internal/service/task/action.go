// Package task 的审批 / 征询动作流。
//
// 动作状态语义：
//   - active    当前处理人待处理，可查看/答复/撤回，锁定动作会阻塞任务改状态；
//   - queued    串行链路中尚未轮到的节点，不出红点、不排节点提醒；
//   - done      已通过或已回复，不再参与锁定计数；
//   - rejected  审批被驳回；同链剩余动作由 cancelLiveActions 置为 cancelled；
//   - cancelled 被撤回/任务删除/进入终态时统一取消，历史仍可查。
//
// 锁顺序固定为「task → action → report」：lockTaskAction 先探测 action 的
// task_id（无锁读），再锁任务行，最后锁动作行；审批结算若涉及任务状态，仍在
// 同一事务内完成。这样与 write.go 的任务写路径保持同一加锁方向，避免死锁。
//
// who 协议：who 为空表示无人可走该边；creator/executor 读任务列，participant
// 读成员表。管理员旁路 who 判断，但不绕过锁（assertTaskUnlockedTx 仍执行）。
package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	noticesvc "stacktpl/server/internal/service/notice"
)

// 动作状态真实值。审批结果只写 done / rejected,不再使用历史文档里的 approved。
const (
	actionStatusActive    = "active"
	actionStatusQueued    = "queued"
	actionStatusDone      = "done"
	actionStatusRejected  = "rejected"
	actionStatusCancelled = "cancelled"
)

var liveActionStatuses = []string{actionStatusActive, actionStatusQueued}

// 审批意见落评论时的前缀,与旧实现的评论流语义保持一致。
const (
	approveNotePrefix = "通过意见:"
	rejectNotePrefix  = "驳回原因:"
)

// CreateActionInput 是发起审批 / 征询入参。
type CreateActionInput struct {
	ToStatus        string
	AssigneeId      string
	NextAssigneeIds []string
	FlowMode        string
}

// Transit 沿模板中的 direct 边直接改状态。
// 仅经由 via=direct 的边，且调用者必须满足 edge.Who；管理员跳过 who 但仍受锁限制。
// 目标状态必须存在于任务自己的 workflow 快照中，防止模板升级后写入未知状态。
func Transit(ctx context.Context, actorID, actorName, taskID, toStatus string) error {
	toStatus = strings.TrimSpace(toStatus)
	if toStatus == "" {
		return gerror.NewCode(consts.CodeBadRequest, "目标状态不能为空")
	}
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		record, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		if record.Entity.FlowStatus == toStatus {
			return gerror.NewCode(consts.CodeBadRequest, "任务已经是这个状态")
		}
		if err = assertTaskUnlockedTx(ctx, tx, taskID); err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		edge, err := resolveTransitionEdge(ctx, tx, record.Entity, toStatus, "direct", admin, actorID)
		if err != nil {
			return err
		}
		fromStatus := record.Entity.FlowStatus
		now := gtime.Now()
		moved, _, err := applyStatusMove(ctx, tx, actorID, record, toStatus, now)
		if err != nil {
			return err
		}
		if !moved {
			return nil
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "task.transit", FromStatus: fromStatus, ToStatus: toStatus,
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{"who": edge.Who},
		})
	})
}

// CreateAction 发起审批(toStatus 有值)或征询(toStatus 为空)。
//
// 审批会创建 is_locking=1 的根动作并锁定任务；征询 is_locking=0，不锁任务。
// 串行（默认）只激活首节点，其余 queued；并行立即激活全部后续节点并各自排节点提醒。
// 处理人必须在任务花名册（创建人/执行人/成员）内且用户未删除。
// 返回根动作 ID；通知在事务提交后统一发送，避免回滚后误报。
func CreateAction(
	ctx context.Context, actorID, actorName, taskID string, input CreateActionInput,
) (string, error) {
	toStatus := strings.TrimSpace(input.ToStatus)
	assigneeID := strings.TrimSpace(input.AssigneeId)
	if assigneeID == "" {
		return "", gerror.NewCode(consts.CodeBadRequest, "处理人不能为空")
	}
	flowMode := strings.TrimSpace(input.FlowMode)
	if flowMode == "" {
		flowMode = "serial"
	}
	assignees := make([]string, 0, 1+len(input.NextAssigneeIds))
	assignees = append(assignees, assigneeID)
	for _, value := range input.NextAssigneeIds {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			assignees = append(assignees, trimmed)
		}
	}
	if duplicates := duplicateTaskIDs(assignees); len(duplicates) > 0 {
		return "", gerror.NewCode(consts.CodeBadRequest, "处理人不能重复")
	}

	actionID := ids.New()
	var notifyIDs []string
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		notifyIDs = nil
		record, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		isLocking := toStatus != ""
		if !isLocking {
			if record.Entity.ClosedAt != nil {
				return gerror.NewCode(consts.CodeBadRequest, "任务已结束，不能发起征询")
			}
			if !admin {
				participant, err := isTaskParticipantTx(ctx, tx, record.Entity, actorID)
				if err != nil {
					return err
				}
				if !participant {
					return gerror.NewCode(consts.CodeForbidden, "只有创建者 / 参与者 / 执行者能发起征询")
				}
			}
		} else {
			if err = assertTaskUnlockedTx(ctx, tx, taskID); err != nil {
				return err
			}
			if _, err = resolveTransitionEdge(
				ctx, tx, record.Entity, toStatus, "action", admin, actorID,
			); err != nil {
				return err
			}
		}

		roster, err := taskAssigneeRoster(ctx, tx, record.Entity)
		if err != nil {
			return err
		}
		for _, assignee := range assignees {
			if !roster[assignee] {
				return gerror.NewCode(consts.CodeBadRequest, "处理人必须是任务创建人或成员")
			}
		}
		if err = assertTaskUsersExist(ctx, tx, assignees, false, "处理人不存在"); err != nil {
			return err
		}

		now := gtime.Now()
		isLockingValue := 0
		if isLocking {
			isLockingValue = 1
		}
		rootFrom := record.Entity.FlowStatus
		var rootTo any
		if isLocking {
			rootTo = toStatus
		}
		if _, err = dao.TcAction.Ctx(ctx).TX(tx).Data(do.TcAction{
			Id: actionID, TaskId: taskID, RootActionId: actionID, ParentActionId: nil,
			IsLocking: isLockingValue, FromStatus: rootFrom, ToStatus: rootTo, Sequence: 0,
			CreatorId: actorID, AssigneeId: assigneeID, ActionStatus: actionStatusActive,
			ActivatedAt: now, CreatedAt: now, UpdatedAt: now,
			CreatedBy: actorID, UpdatedBy: actorID, Status: 1,
		}).Insert(); err != nil {
			return err
		}
		if err = scheduleNodeReminders(ctx, tx, record.Entity, entity.TcAction{
			Id: actionID, TaskId: taskID, AssigneeId: assigneeID,
			ActionStatus: actionStatusActive, ActivatedAt: now,
		}, now); err != nil {
			return err
		}
		notifyIDs = append(notifyIDs, assigneeID)

		// root_action_id 始终指向根动作，用于结算时统计「同一条审批链」；
		// parent_action_id 只用于串行接力：serial 时每节点指向前驱，形成链；
		// parallel 时所有节点直接挂在根动作下，彼此并行、互不激活。
		predecessor := actionID
		for index, nextAssigneeID := range assignees[1:] {
			nextID := ids.New()
			parallel := flowMode == "parallel"
			parentID := predecessor
			status := actionStatusQueued
			var activatedAt *gtime.Time
			if parallel {
				parentID = actionID
				status = actionStatusActive
				activatedAt = now
				notifyIDs = append(notifyIDs, nextAssigneeID)
			}
			if _, err = dao.TcAction.Ctx(ctx).TX(tx).Data(do.TcAction{
				Id: nextID, TaskId: taskID, RootActionId: actionID, ParentActionId: parentID,
				IsLocking: isLockingValue, FromStatus: nil, ToStatus: nil, Sequence: index + 1,
				CreatorId: actorID, AssigneeId: nextAssigneeID, ActionStatus: status,
				ActivatedAt: activatedAt, CreatedAt: now, UpdatedAt: now,
				CreatedBy: actorID, UpdatedBy: actorID, Status: 1,
			}).Insert(); err != nil {
				return err
			}
			if parallel {
				if err = scheduleNodeReminders(ctx, tx, record.Entity, entity.TcAction{
					Id: nextID, TaskId: taskID, AssigneeId: nextAssigneeID,
					ActionStatus: actionStatusActive, ActivatedAt: now,
				}, now); err != nil {
					return err
				}
			}
			predecessor = nextID
		}

		var intendedTo any
		if toStatus != "" {
			intendedTo = toStatus
		}
		var intendedFrom any
		if isLocking {
			intendedFrom = record.Entity.FlowStatus
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "action.create", TargetId: actionID,
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{
				"intendedTo": intendedTo, "intendedFrom": intendedFrom,
				"assigneeId": assigneeID, "isLocking": isLocking, "flowMode": flowMode,
			},
		})
	})
	if err != nil {
		return "", err
	}
	notifyTaskUsers(ctx, actorID, "action.assigned", "task_action", actionID, taskID, notifyIDs,
		"task.action.create:"+actionID, "你有待处理的任务动作", "请及时处理任务审批或征询")
	return actionID, nil
}

// ViewAction 记录处理人首次查看动作的时间,并取消该动作待发的节点提醒。
// 只有动作处理人本人能查看;动作必须仍处于 active。
// 重复查看幂等：ViewedAt 已存在时不覆盖，但仍会取消遗留提醒计划（自愈）。
func ViewAction(ctx context.Context, actorID, taskID, actionID string) error {
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, action, err := lockTaskAction(ctx, tx, taskID, actionID)
		if err != nil {
			return err
		}
		if action.AssigneeId != actorID {
			return gerror.NewCode(consts.CodeForbidden, "只有处理人可以查看该动作")
		}
		if action.ActionStatus != actionStatusActive {
			return gerror.NewCode(consts.CodeBadRequest, "该动作已不在待处理状态")
		}
		now := gtime.Now()
		if action.ViewedAt == nil {
			if _, err = dao.TcAction.Ctx(ctx).TX(tx).
				Where(dao.TcAction.Columns().Id, action.Id).
				WhereNull(dao.TcAction.Columns().ViewedAt).
				Data(do.TcAction{ViewedAt: now, UpdatedAt: now, UpdatedBy: actorID}).
				Update(); err != nil {
				return err
			}
		}
		return cancelActionReminders(ctx, tx, []string{action.Id}, now)
	})
}

// RespondAction 处理审批答复:通过后按串行 / 并行规则结算,驳回即取消同链剩余动作。
// reason 非空时同时以评论留档,返回评论 ID。
//
// 通过的前置条件在结算时重新校验：任务必须仍停在根动作的 FromStatus，且 action
// 边在当前快照中仍存在。这样可防止审核期间任务被别处转移后错误通过。
// 是否推进任务状态取决于同 root 下 is_locking 的存活动作数：全部通过才推进，
// 任一驳回则回到根动作的 FromStatus（任务不进入目标态）。
func RespondAction(
	ctx context.Context, actorID, actorName, taskID, actionID string, approved bool, reason string,
) (string, error) {
	var notifyAssignee string
	commentID := ""
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		commentID = ""
		record, action, err := lockTaskAction(ctx, tx, taskID, actionID)
		if err != nil {
			return err
		}
		if action.AssigneeId != actorID {
			return gerror.NewCode(consts.CodeForbidden, "只有指派人能答复这个动作")
		}
		if action.IsLocking == 0 {
			return gerror.NewCode(consts.CodeBadRequest, "征询必须填写意见回复")
		}
		if action.ActionStatus != actionStatusActive {
			return gerror.NewCode(consts.CodeBadRequest, "这个动作已经答复过了")
		}
		reason = strings.TrimSpace(reason)
		if !approved && reason == "" {
			return gerror.NewCode(consts.CodeBadRequest, "驳回要填写原因")
		}

		now := gtime.Now()
		cols := dao.TcAction.Columns()
		rootRecord, err := dao.TcAction.Ctx(ctx).TX(tx).
			Where(cols.Id, action.RootActionId).Where(cols.TaskId, taskID).
			WhereNull(cols.DeletedAt).LockUpdate().One()
		if err != nil {
			return err
		}
		if rootRecord.IsEmpty() {
			return gerror.NewCode(consts.CodeBadRequest, "审批流程缺少根节点")
		}
		var root entity.TcAction
		if err = rootRecord.Struct(&root); err != nil {
			return err
		}
		if approved {
			workflow := parsePayload(record.Entity.Payload).Workflow
			_, ok := findWorkflowEdge(workflow, root.FromStatus, root.ToStatus, "action")
			if !ok || record.Entity.FlowStatus != root.FromStatus {
				return gerror.NewCode(consts.CodeBadRequest, "任务未满足流程条件，无法通过审批")
			}
		}

		nextStatus := actionStatusDone
		if !approved {
			nextStatus = actionStatusRejected
		}
		if _, err = dao.TcAction.Ctx(ctx).TX(tx).Where(cols.Id, action.Id).Data(do.TcAction{
			ActionStatus: nextStatus, UpdatedAt: now, UpdatedBy: actorID,
		}).Update(); err != nil {
			return err
		}
		if err = cancelActionReminders(ctx, tx, []string{action.Id}, now); err != nil {
			return err
		}
		if reason != "" {
			prefix := approveNotePrefix
			if !approved {
				prefix = rejectNotePrefix
			}
			commentID, err = insertCommentRow(ctx, tx, taskID, actorID, prefix+reason, nil, now)
			if err != nil {
				return err
			}
		}

		var nextAction *entity.TcAction
		if approved {
			nextAction, err = activateNextAction(ctx, tx, actorID, record.Entity, action, now)
			if err != nil {
				return err
			}
			if nextAction != nil {
				notifyAssignee = nextAction.AssigneeId
			}
		} else if err = cancelLiveActions(ctx, tx, actorID, taskID, action.RootActionId, now); err != nil {
			return err
		}

		// 同 root 下剩余存活的锁定动作决定任务是否推进：
		// 串行链上还有 queued/active 节点时 remaining > 0，任务保持原状态；
		// 最后一个节点通过才落到根动作的 ToStatus。驳回则立即回到 FromStatus，
		// 即使任务在审批期间被别处改过，也会被拉回审批起点，避免半通过状态。
		remaining, err := liveLockingActionCount(ctx, tx, taskID, action.RootActionId)
		if err != nil {
			return err
		}
		var targetStatus string
		if approved {
			if remaining == 0 {
				targetStatus = root.ToStatus
			}
		} else {
			targetStatus = root.FromStatus
		}

		fromStatus := record.Entity.FlowStatus
		movedTo := ""
		logFrom := ""
		if targetStatus != "" && targetStatus != fromStatus {
			if _, _, err = applyStatusMove(ctx, tx, actorID, record, targetStatus, now); err != nil {
				return err
			}
			movedTo = targetStatus
			logFrom = fromStatus
		}
		var nextActionID any
		if nextAction != nil {
			nextActionID = nextAction.Id
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "action.respond", TargetId: action.Id,
			FromStatus: logFrom, ToStatus: movedTo,
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{
				"approved": approved, "reason": convert.NullableActor(reason),
				"actionStatus": nextStatus, "nextActionId": nextActionID,
				"commentId": convert.NullableActor(commentID),
			},
		})
	})
	if err != nil {
		return "", err
	}
	if notifyAssignee != "" {
		notifyTaskUsers(ctx, actorID, "action.assigned", "task_action", actionID, taskID, []string{notifyAssignee},
			"task.action.activate:"+actionID, "任务动作已流转到你", "请及时处理任务审批或征询")
	}
	return commentID, nil
}

// ReplyActionWithMedia 回复征询,可带附件与 @ 提及。
// 附件必须已上传且归属回复人；@ 仅限任务成员。回复后激活同链下一节点（若有）。
// 通知分三类：下一处理人、征询发起人、被提及成员，均在提交后发送。
func ReplyActionWithMedia(
	ctx context.Context, actorID, actorName, taskID, actionID, content string,
	attachmentIDs, mentionIDs []string,
) (string, error) {
	var nextAssignee string
	var notifyCreator string
	receivers := make([]string, 0)
	commentID := ""
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		commentID = ""
		record, action, err := lockTaskAction(ctx, tx, taskID, actionID)
		if err != nil {
			return err
		}
		if action.AssigneeId != actorID {
			return gerror.NewCode(consts.CodeForbidden, "只有被征询的人能回复")
		}
		if action.IsLocking != 0 {
			return gerror.NewCode(consts.CodeBadRequest, "审批必须通过或驳回")
		}
		if action.ActionStatus != actionStatusActive {
			return gerror.NewCode(consts.CodeBadRequest, "这个征询已经回复过了")
		}
		content = strings.TrimSpace(content)
		if content == "" {
			return gerror.NewCode(consts.CodeBadRequest, "回复内容不能为空")
		}
		attachments, err := normalizeCommentAttachments(attachmentIDs)
		if err != nil {
			return err
		}
		if err = assertTaskAttachments(ctx, tx, attachments, nil, actorID); err != nil {
			return err
		}
		receivers, err = mentionReceivers(ctx, tx, record, actorID, mentionIDs)
		if err != nil {
			return err
		}

		now := gtime.Now()
		if _, err = dao.TcAction.Ctx(ctx).TX(tx).Where(dao.TcAction.Columns().Id, action.Id).
			Data(do.TcAction{
				ActionStatus: actionStatusDone, UpdatedAt: now, UpdatedBy: actorID,
			}).Update(); err != nil {
			return err
		}
		if err = cancelActionReminders(ctx, tx, []string{action.Id}, now); err != nil {
			return err
		}
		notifyCreator = action.CreatorId
		commentID, err = insertCommentRow(ctx, tx, taskID, actorID, content, attachments, now)
		if err != nil {
			return err
		}
		nextAction, err := activateNextAction(ctx, tx, actorID, record.Entity, action, now)
		if err != nil {
			return err
		}
		var nextActionID any
		if nextAction != nil {
			nextActionID = nextAction.Id
			nextAssignee = nextAction.AssigneeId
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			// target 指向意见评论,活动流读取时可据此取摘要。
			TaskId: taskID, Event: "action.reply", TargetId: commentID,
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{
				"consultOf": action.CreatorId, "content": content, "nextActionId": nextActionID,
				"commentId": commentID,
			},
		})
	})
	if err != nil {
		return "", err
	}
	if nextAssignee != "" {
		notifyTaskUsers(ctx, actorID, "action.assigned", "task_action", actionID, taskID, []string{nextAssignee},
			"task.action.activate:"+actionID, "任务动作已流转到你", "请及时处理任务审批或征询")
	}
	if notifyCreator != "" {
		notifyTaskUsers(ctx, actorID, "action.replied", "task_action", actionID, taskID, []string{notifyCreator},
			"task.action.reply:"+actionID, "征询已有答复", content)
	}
	if len(receivers) > 0 {
		notifyTaskUsers(ctx, actorID, "comment.mentioned", "task", taskID, taskID, receivers,
			"task.comment:"+commentID, "征询回复提到了你", content)
	}
	return commentID, nil
}

// WithdrawAction 撤回动作;审批会取消整条链,征询只取消自己及后续。
//
// 权限：动作发起人、任务创建人或管理员。取消范围用 parent_action_id 闭包计算：
// 审批直接取消同 root 全部节点；征询取消自身及所有后代，避免出现「父已撤回、
// 子仍 active」的悬空动作。仅更新仍处于 active/queued 的行，已结算的不回退。
func WithdrawAction(ctx context.Context, actorID, actorName, taskID, actionID string) error {
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		record, action, err := lockTaskAction(ctx, tx, taskID, actionID)
		if err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		if !admin && actorID != action.CreatorId && actorID != record.Entity.CreatorId {
			return gerror.NewCode(consts.CodeForbidden, "只有动作发起人、任务创建人或管理员可以撤回")
		}
		if !isLiveActionStatus(action.ActionStatus) {
			return gerror.NewCode(consts.CodeBadRequest, "该动作已结束")
		}

		cols := dao.TcAction.Columns()
		records, err := dao.TcAction.Ctx(ctx).TX(tx).
			Where(cols.TaskId, taskID).Where(cols.RootActionId, action.RootActionId).
			WhereNull(cols.DeletedAt).OrderAsc(cols.Sequence).OrderAsc(cols.Id).LockUpdate().All()
		if err != nil {
			return err
		}
		chain := make([]entity.TcAction, 0, len(records))
		for _, item := range records {
			var row entity.TcAction
			if err = item.Struct(&row); err != nil {
				return err
			}
			chain = append(chain, row)
		}

		cancelled := make(map[string]bool, len(chain))
		if action.IsLocking != 0 {
			for _, item := range chain {
				cancelled[item.Id] = true
			}
		} else {
			cancelled[action.Id] = true
		}
		for changed := true; changed; {
			changed = false
			for _, item := range chain {
				if item.ParentActionId != "" && cancelled[item.ParentActionId] && !cancelled[item.Id] {
					cancelled[item.Id] = true
					changed = true
				}
			}
		}
		cancelledIDs := make([]string, 0, len(cancelled))
		for _, item := range chain {
			if cancelled[item.Id] {
				cancelledIDs = append(cancelledIDs, item.Id)
			}
		}
		if len(cancelledIDs) > 0 {
			now := gtime.Now()
			// 与旧实现一致:撤回统一记 cancelled,不引入新的展示语义。
			if _, err = dao.TcAction.Ctx(ctx).TX(tx).
				WhereIn(cols.Id, cancelledIDs).WhereIn(cols.ActionStatus, liveActionStatuses).
				Data(do.TcAction{
					ActionStatus: actionStatusCancelled, UpdatedAt: now, UpdatedBy: actorID,
				}).Update(); err != nil {
				return err
			}
			if err = cancelActionReminders(ctx, tx, cancelledIDs, now); err != nil {
				return err
			}
			if err = noticesvc.CancelPendingBySource(ctx, tx, "task_action", cancelledIDs); err != nil {
				return err
			}
			return writeTaskLog(ctx, tx, taskLogEntry{
				TaskId: taskID, Event: "action.withdraw", TargetId: action.Id,
				ActorId: actorID, ActorName: actorName, At: now,
				Detail: map[string]any{"cancelled": len(cancelledIDs)},
			})
		}
		return nil
	})
}

// lockTaskAction 固定锁顺序:先锁任务,再锁动作。
// 先无锁探测 action 的 task_id，校验动作确实属于该任务后再锁任务行；
// 这样既不会锁错任务，也保持 task → action 的统一顺序。
func lockTaskAction(
	ctx context.Context, tx gdb.TX, taskID, actionID string,
) (*taskRecord, *entity.TcAction, error) {
	cols := dao.TcAction.Columns()
	probe, err := dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.Id, actionID).WhereNull(cols.DeletedAt).Fields(cols.TaskId).One()
	if err != nil {
		return nil, nil, err
	}
	if probe.IsEmpty() || probe[cols.TaskId].String() != taskID {
		return nil, nil, gerror.NewCode(consts.CodeNotFound, "动作不存在")
	}
	record, err := lockTaskRecord(ctx, tx, taskID)
	if err != nil {
		return nil, nil, err
	}
	actionRecord, err := dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.Id, actionID).WhereNull(cols.DeletedAt).LockUpdate().One()
	if err != nil {
		return nil, nil, err
	}
	if actionRecord.IsEmpty() {
		return nil, nil, gerror.NewCode(consts.CodeNotFound, "动作不存在")
	}
	var action entity.TcAction
	if err = actionRecord.Struct(&action); err != nil {
		return nil, nil, err
	}
	return record, &action, nil
}

// activateNextAction 在同一处理链内激活下一个 queued 节点。
// 只沿 parent_action_id 前进一个节点；并行流没有 queued 子节点时返回 nil。
// 激活同时排节点提醒，确保新处理人未查看时能收到提醒。
func activateNextAction(
	ctx context.Context, tx gdb.TX, actorID string, task entity.TcTask,
	action *entity.TcAction, now *gtime.Time,
) (*entity.TcAction, error) {
	cols := dao.TcAction.Columns()
	record, err := dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.TaskId, task.Id).Where(cols.ParentActionId, action.Id).
		Where(cols.IsLocking, action.IsLocking).Where(cols.ActionStatus, actionStatusQueued).
		WhereNull(cols.DeletedAt).OrderAsc(cols.Sequence).OrderAsc(cols.Id).LockUpdate().One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	var next entity.TcAction
	if err = record.Struct(&next); err != nil {
		return nil, err
	}
	if _, err = dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.Id, next.Id).Where(cols.ActionStatus, actionStatusQueued).
		Data(do.TcAction{
			ActionStatus: actionStatusActive, ActivatedAt: now, UpdatedAt: now, UpdatedBy: actorID,
		}).Update(); err != nil {
		return nil, err
	}
	next.ActionStatus = actionStatusActive
	next.ActivatedAt = now
	if err = scheduleNodeReminders(ctx, tx, task, next, now); err != nil {
		return nil, err
	}
	return &next, nil
}

// cancelActionsOfTasks 取消给定任务下所有未完成动作,并取消未投递通知。
//
// 输入：taskIDs 是任务子树 ID（通常来自 walkTaskDescendants）；tx 必须非 nil，
// 调用方已处于事务并持有对应任务锁。返回实际置为 cancelled 的动作 ID，
// 调用方据此继续取消节点提醒或写日志。
// 只更新 active/queued：done/rejected/cancelled 不回退，保证历史结算不可篡改。
// 错误会原样返回；通知取消与动作更新在同一事务内，失败整体回滚。
func cancelActionsOfTasks(
	ctx context.Context, tx gdb.TX, actorID string, taskIDs []string, now *gtime.Time,
) ([]string, error) {
	return cancelActionsOfTasksByRoot(ctx, tx, actorID, taskIDs, "", now)
}

// cancelActionsOfTasksByRoot 查询并存活动作置为 cancelled;rootActionID 非空时只取同一链。
func cancelActionsOfTasksByRoot(
	ctx context.Context, tx gdb.TX, actorID string, taskIDs []string, rootActionID string, now *gtime.Time,
) ([]string, error) {
	cols := dao.TcAction.Columns()
	query := dao.TcAction.Ctx(ctx).TX(tx).
		WhereIn(cols.TaskId, taskIDs).
		WhereIn(cols.ActionStatus, liveActionStatuses).
		WhereNull(cols.DeletedAt)
	if rootActionID != "" {
		query = query.Where(cols.RootActionId, rootActionID)
	}
	values, err := query.Array(cols.Id)
	if err != nil {
		return nil, err
	}
	actionIDs := make([]string, 0, len(values))
	for _, value := range values {
		actionIDs = append(actionIDs, value.String())
	}
	if len(actionIDs) == 0 {
		return actionIDs, nil
	}
	if _, err = dao.TcAction.Ctx(ctx).TX(tx).
		WhereIn(cols.Id, actionIDs).
		WhereIn(cols.ActionStatus, liveActionStatuses).
		Data(do.TcAction{
			ActionStatus: actionStatusCancelled, UpdatedAt: now, UpdatedBy: actorID,
		}).Update(); err != nil {
		return nil, err
	}
	if err = noticesvc.CancelPendingBySource(ctx, tx, "task_action", actionIDs); err != nil {
		return nil, err
	}
	return actionIDs, nil
}

// cancelLiveActions 取消任务下所有未完成动作,并取消对应提醒。
// rootActionID 非空时只结束同一 root 的链(驳回),为空时结束整任务(进入终态)。
func cancelLiveActions(
	ctx context.Context, tx gdb.TX, actorID, taskID, rootActionID string, now *gtime.Time,
) error {
	actionIDs, err := cancelActionsOfTasksByRoot(ctx, tx, actorID, []string{taskID}, rootActionID, now)
	if err != nil {
		return err
	}
	if len(actionIDs) == 0 {
		return nil
	}
	return cancelActionReminders(ctx, tx, actionIDs, now)
}

// liveLockingActionCount 统计同 root 下仍存活的锁定动作数。
// 审批结算用它判断「是否全员通过」，done/rejected/cancelled 都不计数。
func liveLockingActionCount(ctx context.Context, tx gdb.TX, taskID, rootActionID string) (int, error) {
	cols := dao.TcAction.Columns()
	return dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.TaskId, taskID).Where(cols.RootActionId, rootActionID).
		Where(cols.IsLocking, 1).WhereIn(cols.ActionStatus, liveActionStatuses).
		WhereNull(cols.DeletedAt).Count()
}

// applyStatusMove 在同一事务内推进任务状态,终态写 closed_at,离开终态清空。
//
// closed_at 口径：只在进入终态且原值为空时写入；离开终态必须清空，允许任务重开。
// 进入终态会取消该任务所有存活动作（审批/征询），避免终态任务仍带待办。
// 仅当进入或离开终态时重排提醒；普通状态间流转不动提醒计划。
func applyStatusMove(
	ctx context.Context, tx gdb.TX, actorID string, record *taskRecord, next string, now *gtime.Time,
) (bool, string, error) {
	from := record.Entity.FlowStatus
	if from == next {
		return false, from, nil
	}
	workflow := parsePayload(record.Entity.Payload).Workflow
	if taskStatusTerminal(workflow, next) {
		if err := cancelLiveActions(ctx, tx, actorID, record.Entity.Id, "", now); err != nil {
			return false, from, err
		}
	}
	cols := dao.TcTask.Columns()
	data := gdb.Map{cols.FlowStatus: next, cols.UpdatedAt: now, cols.UpdatedBy: actorID}
	if taskStatusTerminal(workflow, next) {
		if record.Entity.ClosedAt == nil {
			data[cols.ClosedAt] = now
		}
	} else {
		data[cols.ClosedAt] = gdb.Raw("NULL")
	}
	if _, err := dao.TcTask.Ctx(ctx).TX(tx).Where(cols.Id, record.Entity.Id).Data(data).Update(); err != nil {
		return false, from, err
	}
	record.Entity.FlowStatus = next
	if taskStatusTerminal(workflow, next) {
		if record.Entity.ClosedAt == nil {
			record.Entity.ClosedAt = now
		}
	} else {
		record.Entity.ClosedAt = nil
	}
	// 进入 / 离开终态时重排提醒:终态取消除,重开按当前规则补齐。
	if taskStatusTerminal(workflow, from) || taskStatusTerminal(workflow, next) {
		if err := rescheduleTaskReminders(ctx, tx, record.Entity, now, ""); err != nil {
			return false, from, err
		}
	}
	return true, from, nil
}

// assertTaskUnlockedTx 锁定期(存在未完成的 is_locking 动作)拒绝直接改状态。
// 管理员同样受限：旁路只影响 who，不解除锁。
func assertTaskUnlockedTx(ctx context.Context, tx gdb.TX, taskID string) error {
	cols := dao.TcAction.Columns()
	count, err := dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.TaskId, taskID).Where(cols.IsLocking, 1).
		WhereIn(cols.ActionStatus, liveActionStatuses).WhereNull(cols.DeletedAt).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCode(consts.CodeBadRequest, "有未完成的审批动作,任务被锁定")
	}
	return nil
}

// isTaskParticipantTx 是 who 与征询权限共用的任务相关方判据。
func isTaskParticipantTx(ctx context.Context, tx gdb.TX, task entity.TcTask, userID string) (bool, error) {
	if task.CreatorId == userID || task.ExecutorId == userID {
		return true, nil
	}
	return isTaskMemberTx(ctx, tx, task.Id, userID)
}

// isTaskMemberTx 判断用户是否为任务成员（未软删）；tx 为 nil 时走非事务连接。
func isTaskMemberTx(ctx context.Context, tx gdb.TX, taskID, userID string) (bool, error) {
	cols := dao.TcMember.Columns()
	query := dao.TcMember.Ctx(ctx)
	if tx != nil {
		query = query.TX(tx)
	}
	count, err := query.
		Where(cols.TaskId, taskID).Where(cols.UserId, userID).WhereNull(cols.DeletedAt).Count()
	return count > 0, err
}

// edgeWhoAllows 实现 who 协议:participant 读成员表,其余角色复用 whoMatches。
// 调用方负责管理员旁路，这里始终按 who 严格判断。
func edgeWhoAllows(
	ctx context.Context, tx gdb.TX, task entity.TcTask, userID string, who []string,
) (bool, error) {
	if len(who) == 0 {
		return false, nil
	}
	isParticipant, err := isTaskMemberTx(ctx, tx, task.Id, userID)
	if err != nil {
		return false, err
	}
	return whoMatches(who, task.CreatorId, task.ExecutorId, userID, isParticipant), nil
}

// taskAssigneeRoster 是可由发起人选择的处理人集合:创建人、执行人、参与者。
// 不包含管理员：管理员可通过旁路操作，但不应自动出现在业务处理人列表中。
func taskAssigneeRoster(ctx context.Context, tx gdb.TX, task entity.TcTask) (map[string]bool, error) {
	cols := dao.TcMember.Columns()
	values, err := dao.TcMember.Ctx(ctx).TX(tx).
		Where(cols.TaskId, task.Id).WhereNull(cols.DeletedAt).Array(cols.UserId)
	if err != nil {
		return nil, err
	}
	roster := map[string]bool{task.CreatorId: true}
	if task.ExecutorId != "" {
		roster[task.ExecutorId] = true
	}
	for _, value := range values {
		roster[value.String()] = true
	}
	return roster, nil
}

// assertTaskUsersExist 校验用户未删除；activeOnly 为 true 时还要求启用。
// 停用用户仍可作为历史处理人，故动作历史场景传 false。
// 只统计唯一 ID，避免重复入参导致 count 与 len 误判。
func assertTaskUsersExist(
	ctx context.Context, tx gdb.TX, userIDs []string, activeOnly bool, message string,
) error {
	unique := uniqueStrings(userIDs)
	if len(unique) == 0 {
		return nil
	}
	cols := dao.SysUser.Columns()
	query := dao.SysUser.Ctx(ctx).TX(tx).
		WhereIn(cols.Id, unique).
		WhereNull(cols.DeletedAt)
	if activeOnly {
		query = query.Where(cols.Status, 1)
	}
	count, err := query.Count()
	if err != nil {
		return err
	}
	if count != len(unique) {
		return gerror.NewCode(consts.CodeNotFound, message)
	}
	return nil
}

// resolveTransitionEdge 统一校验「状态存在 → 查边 → who 授权」:
// 目标状态必须存在于任务快照;from→to 必须有 via 匹配的边;调用者满足
// edge.Who,管理员旁路 who。错误文案按 via 区分直接转移与审批边。
func resolveTransitionEdge(
	ctx context.Context, tx gdb.TX, task entity.TcTask,
	toStatus, via string, admin bool, actorID string,
) (WorkflowEdge, error) {
	workflow := parsePayload(task.Payload).Workflow
	if !workflowHasStatus(workflow, toStatus) {
		return WorkflowEdge{}, gerror.NewCodef(consts.CodeBadRequest, "状态图里没有状态:%s", toStatus)
	}
	edge, ok := findWorkflowEdge(workflow, task.FlowStatus, toStatus, via)
	if !ok {
		if via == "direct" {
			return WorkflowEdge{}, gerror.NewCodef(
				consts.CodeBadRequest, "没有 %s → %s 的直接转移", task.FlowStatus, toStatus,
			)
		}
		return WorkflowEdge{}, gerror.NewCodef(
			consts.CodeBadRequest, "没有 %s → %s 的审批边", task.FlowStatus, toStatus,
		)
	}
	if admin {
		return edge, nil
	}
	allowed, err := edgeWhoAllows(ctx, tx, task, actorID, edge.Who)
	if err != nil {
		return WorkflowEdge{}, err
	}
	if !allowed {
		if via == "direct" {
			return WorkflowEdge{}, gerror.NewCode(consts.CodeForbidden, "你没有权限做这次状态转移")
		}
		return WorkflowEdge{}, gerror.NewCode(consts.CodeForbidden, "你没有权限发起这次状态变更")
	}
	return edge, nil
}

// findWorkflowEdge 在任务快照中查 from→to 且 via 匹配的边。
// via 区分 direct（直接改状态）与 action（走审批），两者不可混用。
func findWorkflowEdge(workflow Workflow, from, to, via string) (WorkflowEdge, bool) {
	for _, edge := range workflow.Edges {
		if edge.From == from && edge.To == to && edge.Via == via {
			return edge, true
		}
	}
	return WorkflowEdge{}, false
}

// workflowHasStatus 判断状态是否存在于任务快照。
func workflowHasStatus(workflow Workflow, value string) bool {
	_, ok := workflowStatusOf(workflow, value)
	return ok
}

// isLiveActionStatus 判断动作是否仍占用处理人（可查看/答复/撤回）。
func isLiveActionStatus(value string) bool {
	return value == actionStatusActive || value == actionStatusQueued
}

// duplicateTaskIDs 返回入参中的重复值（按首次出现后的重复次数累加）。
func duplicateTaskIDs(values []string) []string {
	seen := make(map[string]bool, len(values))
	duplicates := make([]string, 0)
	for _, value := range values {
		if seen[value] {
			duplicates = append(duplicates, value)
			continue
		}
		seen[value] = true
	}
	return duplicates
}
