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

// ActionCommitted 是动作事务提交后的通知 / 外部 I/O 挂载点。
// 业务与 tc_log 已在同一事务内完成,这里只处理提交后的副作用。
type ActionCommitted struct {
	Event       string
	TaskId      string
	ActionId    string
	AssigneeIds []string
}

// ActionCommittedHook 由通知层在装配阶段注入;为空时不做任何事。
var ActionCommittedHook func(ctx context.Context, event ActionCommitted)

func fireActionCommitted(ctx context.Context, event ActionCommitted) {
	if ActionCommittedHook != nil {
		ActionCommittedHook(ctx, event)
	}
}

// CreateActionInput 是发起审批 / 征询入参。
type CreateActionInput struct {
	ToStatus        string
	AssigneeId      string
	NextAssigneeIds []string
	FlowMode        string
}

// Transit 沿模板中的 direct 边直接改状态。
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
		workflow := parsePayload(record.Entity.Payload).Workflow
		if !workflowHasStatus(workflow, toStatus) {
			return gerror.NewCodef(consts.CodeBadRequest, "状态图里没有状态:%s", toStatus)
		}
		edge, ok := findWorkflowEdge(workflow, record.Entity.FlowStatus, toStatus, "direct")
		if !ok {
			return gerror.NewCodef(
				consts.CodeBadRequest, "没有 %s → %s 的直接转移", record.Entity.FlowStatus, toStatus,
			)
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		if !admin {
			allowed, err := edgeWhoAllows(ctx, tx, record.Entity, actorID, edge.Who)
			if err != nil {
				return err
			}
			if !allowed {
				return gerror.NewCode(consts.CodeForbidden, "你没有权限做这次状态转移")
			}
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
			workflow := parsePayload(record.Entity.Payload).Workflow
			if !workflowHasStatus(workflow, toStatus) {
				return gerror.NewCodef(consts.CodeBadRequest, "状态图里没有状态:%s", toStatus)
			}
			edge, ok := findWorkflowEdge(workflow, record.Entity.FlowStatus, toStatus, "action")
			if !ok {
				return gerror.NewCodef(
					consts.CodeBadRequest, "没有 %s → %s 的审批边", record.Entity.FlowStatus, toStatus,
				)
			}
			if !admin {
				allowed, err := edgeWhoAllows(ctx, tx, record.Entity, actorID, edge.Who)
				if err != nil {
					return err
				}
				if !allowed {
					return gerror.NewCode(consts.CodeForbidden, "你没有权限发起这次状态变更")
				}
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
		if err = assertTaskUsersExist(ctx, tx, assignees); err != nil {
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
	fireActionCommitted(ctx, ActionCommitted{
		Event: "action.create", TaskId: taskID, ActionId: actionID, AssigneeIds: notifyIDs,
	})
	notifyTaskUsers(ctx, actorID, "task_action", actionID, taskID, notifyIDs,
		"task.action.create:"+actionID, "你有待处理的任务动作", "请及时处理任务审批或征询")
	return actionID, nil
}

// ViewAction 记录处理人首次查看动作的时间,并取消该动作待发的节点提醒。
// 只有动作处理人本人能查看;动作必须仍处于 active。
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
			commentID, err = insertActionComment(ctx, tx, taskID, actorID, prefix+reason, nil, now)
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
		} else if err = cancelActionChain(ctx, tx, actorID, taskID, action.RootActionId, now); err != nil {
			return err
		}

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
				"approved": approved, "reason": taskNilIfEmpty(reason),
				"actionStatus": nextStatus, "nextActionId": nextActionID,
				"commentId": taskNilIfEmpty(commentID),
			},
		})
	})
	if err != nil {
		return "", err
	}
	if notifyAssignee != "" {
		fireActionCommitted(ctx, ActionCommitted{
			Event: "action.activated", TaskId: taskID, AssigneeIds: []string{notifyAssignee},
		})
		notifyTaskUsers(ctx, actorID, "task_action", actionID, taskID, []string{notifyAssignee},
			"task.action.activate:"+actionID, "任务动作已流转到你", "请及时处理任务审批或征询")
	}
	return commentID, nil
}

// ReplyAction 处理征询答复:只结动作、写日志,不改变任务状态。
// 答复内容同时以评论留档,返回评论 ID。
func ReplyAction(ctx context.Context, actorID, actorName, taskID, actionID, content string) (string, error) {
	return ReplyActionWithMedia(ctx, actorID, actorName, taskID, actionID, content, nil, nil)
}

// ReplyActionWithMedia 回复征询,可带附件与 @ 提及。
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
		commentID, err = insertActionComment(ctx, tx, taskID, actorID, content, attachments, now)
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
		fireActionCommitted(ctx, ActionCommitted{
			Event: "action.activated", TaskId: taskID, AssigneeIds: []string{nextAssignee},
		})
		notifyTaskUsers(ctx, actorID, "task_action", actionID, taskID, []string{nextAssignee},
			"task.action.activate:"+actionID, "任务动作已流转到你", "请及时处理任务审批或征询")
	}
	if notifyCreator != "" {
		notifyTaskUsers(ctx, actorID, "task_action", actionID, taskID, []string{notifyCreator},
			"task.action.reply:"+actionID, "征询已有答复", content)
	}
	if len(receivers) > 0 {
		notifyTaskUsers(ctx, actorID, "task", commentID, taskID, receivers,
			"task.comment:"+commentID, "征询回复提到了你", content)
	}
	return commentID, nil
}

// insertActionComment 把审批意见 / 征询答复写进评论流;动作答复不带附件。
func insertActionComment(
	ctx context.Context, tx gdb.TX, taskID, actorID, content string, attachments []string, now *gtime.Time,
) (string, error) {
	commentID := ids.New()
	cols := dao.TcComment.Columns()
	data := gdb.Map{
		cols.Id: commentID, cols.TaskId: taskID, cols.AuthorId: actorID,
		cols.Content: content, cols.CreatedAt: now, cols.UpdatedAt: now,
		cols.CreatedBy: actorID, cols.UpdatedBy: actorID, cols.Status: 1,
	}
	if len(attachments) > 0 {
		body, err := json.Marshal(attachments)
		if err != nil {
			return "", err
		}
		data[cols.Attachments] = string(body)
	}
	if _, err := dao.TcComment.Ctx(ctx).TX(tx).Data(data).Insert(); err != nil {
		return "", err
	}
	if err := syncAttachmentRefs(ctx, tx, taskID, "comment", commentID, attachments, actorID, now); err != nil {
		return "", err
	}
	return commentID, nil
}

// WithdrawAction 撤回动作;审批会取消整条链,征询只取消自己及后续。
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

// cancelActionChain 取消同一 root 下所有未完成动作,并取消对应提醒与未投递通知。
func cancelActionChain(ctx context.Context, tx gdb.TX, actorID, taskID, rootActionID string, now *gtime.Time) error {
	cols := dao.TcAction.Columns()
	values, err := dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.TaskId, taskID).Where(cols.RootActionId, rootActionID).
		WhereIn(cols.ActionStatus, liveActionStatuses).WhereNull(cols.DeletedAt).
		Array(cols.Id)
	if err != nil {
		return err
	}
	actionIDs := make([]string, 0, len(values))
	for _, value := range values {
		actionIDs = append(actionIDs, value.String())
	}
	if len(actionIDs) == 0 {
		return nil
	}
	if _, err = dao.TcAction.Ctx(ctx).TX(tx).
		WhereIn(cols.Id, actionIDs).
		Data(do.TcAction{
			ActionStatus: actionStatusCancelled, UpdatedAt: now, UpdatedBy: actorID,
		}).Update(); err != nil {
		return err
	}
	if err = cancelActionReminders(ctx, tx, actionIDs, now); err != nil {
		return err
	}
	return noticesvc.CancelPendingBySource(ctx, tx, "task_action", actionIDs)
}

func liveLockingActionCount(ctx context.Context, tx gdb.TX, taskID, rootActionID string) (int, error) {
	cols := dao.TcAction.Columns()
	return dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.TaskId, taskID).Where(cols.RootActionId, rootActionID).
		Where(cols.IsLocking, 1).WhereIn(cols.ActionStatus, liveActionStatuses).
		WhereNull(cols.DeletedAt).Count()
}

// applyStatusMove 在同一事务内推进任务状态,终态写 closed_at,离开终态清空。
func applyStatusMove(
	ctx context.Context, tx gdb.TX, actorID string, record *taskRecord, next string, now *gtime.Time,
) (bool, string, error) {
	from := record.Entity.FlowStatus
	if from == next {
		return false, from, nil
	}
	workflow := parsePayload(record.Entity.Payload).Workflow
	if taskStatusTerminal(workflow, next) {
		if err := cancelLiveTaskActions(ctx, tx, actorID, record.Entity.Id, now); err != nil {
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

// cancelLiveTaskActions 进入终态时终止该任务所有未完成动作(审批与征询),并取消提醒与通知。
func cancelLiveTaskActions(
	ctx context.Context, tx gdb.TX, actorID, taskID string, now *gtime.Time,
) error {
	cols := dao.TcAction.Columns()
	values, err := dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.TaskId, taskID).WhereIn(cols.ActionStatus, liveActionStatuses).
		WhereNull(cols.DeletedAt).
		Array(cols.Id)
	if err != nil {
		return err
	}
	actionIDs := make([]string, 0, len(values))
	for _, value := range values {
		actionIDs = append(actionIDs, value.String())
	}
	if len(actionIDs) == 0 {
		return nil
	}
	if _, err = dao.TcAction.Ctx(ctx).TX(tx).
		WhereIn(cols.Id, actionIDs).
		Data(do.TcAction{
			ActionStatus: actionStatusCancelled, UpdatedAt: now, UpdatedBy: actorID,
		}).Update(); err != nil {
		return err
	}
	if err = cancelActionReminders(ctx, tx, actionIDs, now); err != nil {
		return err
	}
	return noticesvc.CancelPendingBySource(ctx, tx, "task_action", actionIDs)
}

// assertTaskUnlockedTx 锁定期(存在未完成的 is_locking 动作)拒绝直接改状态。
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

func isTaskMemberTx(ctx context.Context, tx gdb.TX, taskID, userID string) (bool, error) {
	cols := dao.TcMember.Columns()
	count, err := dao.TcMember.Ctx(ctx).TX(tx).
		Where(cols.TaskId, taskID).Where(cols.UserId, userID).WhereNull(cols.DeletedAt).Count()
	return count > 0, err
}

// edgeWhoAllows 实现 who 协议:who 为空不允许;creator / executor 读任务列,participant 读成员表。
func edgeWhoAllows(
	ctx context.Context, tx gdb.TX, task entity.TcTask, userID string, who []string,
) (bool, error) {
	if len(who) == 0 {
		return false, nil
	}
	for _, role := range who {
		switch role {
		case "creator":
			if task.CreatorId == userID {
				return true, nil
			}
		case "executor":
			if task.ExecutorId == userID {
				return true, nil
			}
		case "participant":
			ok, err := isTaskMemberTx(ctx, tx, task.Id, userID)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}
		}
	}
	return false, nil
}

// taskAssigneeRoster 是可由发起人选择的处理人集合:创建人、执行人、参与者。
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

// assertTaskUsersExist 校验处理人都是未删除用户。
func assertTaskUsersExist(ctx context.Context, tx gdb.TX, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	cols := dao.SysUser.Columns()
	count, err := dao.SysUser.Ctx(ctx).TX(tx).
		WhereIn(cols.Id, userIDs).WhereNull(cols.DeletedAt).Count()
	if err != nil {
		return err
	}
	if count != len(userIDs) {
		return gerror.NewCode(consts.CodeNotFound, "处理人不存在")
	}
	return nil
}

func findWorkflowEdge(workflow Workflow, from, to, via string) (WorkflowEdge, bool) {
	for _, edge := range workflow.Edges {
		if edge.From == from && edge.To == to && edge.Via == via {
			return edge, true
		}
	}
	return WorkflowEdge{}, false
}

func workflowHasStatus(workflow Workflow, value string) bool {
	for _, status := range workflow.Statuses {
		if status.Value == value {
			return true
		}
	}
	return false
}

func isLiveActionStatus(value string) bool {
	return value == actionStatusActive || value == actionStatusQueued
}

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

func taskNilIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
