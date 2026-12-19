// Package task 的任务写路径：创建、下发、修改、附件维护与删除。
//
// 事务与锁顺序（所有写路径一致）：
//  1. 普通写路径先锁当前任务行（lockTaskRecord，SELECT ... FOR UPDATE）；
//  2. 子任务同步沿 parent → child 单向递归；删除子树时先锁父任务再锁当前任务；
//  3. 填报相关写路径统一 task → tc_task_report，动作路径统一 task → action。
//
// 终态口径：closed_at 是任务关闭的唯一事实。创建时若初始态本身终态，直接写
// closed_at；状态推进/动作处理只在该列为空时允许继续写。列表统计的「未结束」
// 一律用 closed_at IS NULL 判断。
//
// 快照口径：workflow 与 report schema 在创建时复制进 payload，后续模板修改
// 不影响历史任务；payload 只合并内容区字段，不覆盖其他键。
package task

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/reportspec"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	filesvc "stacktpl/server/internal/service/file"
	noticesvc "stacktpl/server/internal/service/notice"
)

const (
	maxTaskLinks       = 30
	maxTaskAttachments = 20
	maxDispatchTargets = 100

	dispatchModeFilter = "filter"
	dispatchModeManual = "manual"
)

// ContentInput 是任务内容区的写入形状。
type ContentInput struct {
	Links       []LinkBlock
	Attachments []string
}

// DispatchTarget 是一次下发的目标。
type DispatchTarget struct {
	UserId string
	// Mode 为空时按 filter 处理。
	Mode       string
	Filter     json.RawMessage
	RowIndexes []int
}

// DispatchInput 是任务下发入参。
type DispatchInput struct {
	Targets []DispatchTarget
	// ExpectedRevision 是手动分配时父任务填报的乐观锁版本。
	ExpectedRevision *int
}

// CreateInput 是新建任务入参。
type CreateInput struct {
	Name           string
	Description    string
	DueAt          *gtime.Time
	Priority       *int
	WorkflowId     string
	ExecutorId     string
	Members        []MemberInput
	Payload        *ContentInput
	Report         *ReportCreateInput
	ReminderConfig *ReminderConfig
}

// UpdateInput 是修改任务入参;nil 表示该字段不动。
type UpdateInput struct {
	Name            string
	Description     *string
	DueAt           *gtime.Time
	ClearDueAt      bool
	Priority        *int
	ClearPriority   bool
	Payload         *ContentInput
	ExpectedPayload *ContentInput
	ReminderConfig  *ReminderConfig
}

// AttachInput 是维护任务附件入参。
type AttachInput struct {
	Attachments []string
	Expected    []string
	// HasExpected 为 true 时按旧实现做乐观并发校验。
	HasExpected bool
}

// Create 新建任务:复制流程模板快照,初始化状态并写创建日志。
// 0/1 个执行人走单任务路径;>=2 个执行人时创建 1 个父任务 + N 个直属子任务。
//
// 事务边界：模板/成员/附件/填报的校验与全部插入在同一事务；通知在提交后发送。
// fan-out 的父任务执行人固定为创建人，只用于汇总，不承接执行动作。
// 失败场景：模板不存在/缺初始态、成员不存在、附件非本人上传、表格填报行冲突
// 都会整事务回滚，不会留下半个任务树。
func Create(ctx context.Context, actorID, actorName string, input CreateInput) (string, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return "", gerror.NewCode(consts.CodeBadRequest, "任务名称不能为空")
	}
	var reminderConfig *ReminderConfig
	if input.ReminderConfig != nil {
		prepared, err := prepareReminderConfig(*input.ReminderConfig)
		if err != nil {
			return "", err
		}
		reminderConfig = &prepared
	}
	cols := dao.TcWorkflow.Columns()
	record, err := dao.TcWorkflow.Ctx(ctx).
		Where(cols.Id, input.WorkflowId).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", gerror.NewCode(consts.CodeNotFound, "状态图模板不存在")
	}
	snapshot, err := decodeTaskWorkflowSnapshot(record[cols.Payload].String())
	if err != nil {
		return "", err
	}

	executors, participants, err := normalizeCreateMembers(input.Members, input.ExecutorId, actorID)
	if err != nil {
		return "", err
	}
	executorFilters, err := parseExecutorReportFilters(input.Members, actorID)
	if err != nil {
		return "", err
	}

	taskID := ids.New()
	fanoutChildren := make([]struct{ id, executor string }, 0, len(executors))
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		fanoutChildren = fanoutChildren[:0]
		memberUsers := make([]string, 0, len(executors)+len(participants))
		memberUsers = append(memberUsers, executors...)
		memberUsers = append(memberUsers, participants...)
		if err = assertTaskUsersExist(ctx, tx, memberUsers, true, "任务成员不存在"); err != nil {
			return err
		}

		content := ContentInput{}
		if input.Payload != nil {
			content = normalizeTaskContent(*input.Payload)
			if err = assertTaskAttachments(ctx, tx, content.Attachments, nil, actorID); err != nil {
				return err
			}
		}
		plan, err := prepareTaskReportCreation(ctx, tx, actorID, input.Report, executorFilters)
		if err != nil {
			return err
		}
		if plan != nil {
			if err = plan.assertDisjointRows(executors); err != nil {
				return err
			}
		}
		basePayload := ""
		if plan == nil {
			basePayload, err = buildTaskPayloadWithReport(record[cols.Payload].String(), content, nil)
			if err != nil {
				return err
			}
		}

		now := gtime.Now()
		closedAt := (*gtime.Time)(nil)
		if taskStatusTerminal(snapshot, snapshot.Initial) {
			closedAt = now
		}
		insertOne := func(
			id, executorID, parentID string, taskParticipants []string,
			taskPayload string, reportDraft any, hasReport bool,
		) error {
			if reminderConfig != nil {
				merged, mergeErr := mergePayloadReminders(taskPayload, *reminderConfig)
				if mergeErr != nil {
					return mergeErr
				}
				taskPayload = merged
			}
			if err = insertTaskRecord(ctx, tx, taskRecordInput{
				Id: id, Name: name, Description: input.Description, FlowStatus: snapshot.Initial,
				CreatorId: actorID, ExecutorId: executorID, ParentId: parentID,
				DueAt: input.DueAt, Priority: input.Priority, Payload: taskPayload, ClosedAt: closedAt,
			}, actorID, now); err != nil {
				return err
			}
			if err = rescheduleTaskReminders(ctx, tx, entity.TcTask{
				Id: id, Name: name, CreatorId: actorID, ExecutorId: executorID,
				DueAt: input.DueAt, FlowStatus: snapshot.Initial, Payload: taskPayload,
			}, now, ""); err != nil {
				return err
			}
			if err = insertTaskMemberRows(ctx, tx, id, taskParticipants, actorID, now); err != nil {
				return err
			}
			if err = syncTaskAttachmentRefs(ctx, tx, id, content.Attachments, actorID, now); err != nil {
				return err
			}
			if hasReport {
				if err = insertTaskReportDraft(ctx, tx, id, reportDraft, actorID, now); err != nil {
					return err
				}
				if err = syncReportAttachmentRefs(ctx, tx, id, "report_draft", plan.schema, reportDraft, actorID, now); err != nil {
					return err
				}
			}
			logMembers := make([]map[string]any, 0, len(taskParticipants)+1)
			if executorID != "" {
				logMembers = append(logMembers, map[string]any{"userId": executorID, "role": memberRoleExecutor})
			}
			for _, userID := range taskParticipants {
				logMembers = append(logMembers, map[string]any{"userId": userID, "role": memberRoleParticipant})
			}
			detail := map[string]any{"workflowId": input.WorkflowId, "members": logMembers}
			if parentID != "" {
				detail["parentId"] = parentID
			}
			if hasReport && parentID != "" && executorID != "" {
				detail["filter"] = plan.filterOf(executorID)
				if plan.schema.Kind == reportspec.KindTable {
					detail["allocatedRows"] = len(reportspec.RowsOf(plan.schema, reportDraft))
				}
			}
			return writeTaskLog(ctx, tx, taskLogEntry{
				TaskId: id, Event: "task.create", ToStatus: snapshot.Initial,
				ActorId: actorID, ActorName: actorName, At: now, Detail: detail,
			})
		}

		if len(executors) < 2 {
			executorID := ""
			if len(executors) == 1 {
				executorID = executors[0]
			}
			if plan == nil {
				return insertOne(taskID, executorID, "", participants, basePayload, nil, false)
			}
			taskPayload, err := buildTaskPayloadWithReport(
				record[cols.Payload].String(), content, plan.bindingOf(executorID),
			)
			if err != nil {
				return err
			}
			return insertOne(
				taskID, executorID, "", participants, taskPayload, plan.draftOf(executorID), true,
			)
		}
		// 多执行人 fan-out:父任务执行人 = 创建人,子任务各自由一名执行人持有。
		if plan == nil {
			if err = insertOne(taskID, actorID, "", participants, basePayload, nil, false); err != nil {
				return err
			}
		} else {
			parentPayload, err := buildTaskPayloadWithReport(
				record[cols.Payload].String(), content, plan.parentBinding(),
			)
			if err != nil {
				return err
			}
			if err = insertOne(
				taskID, actorID, "", participants, parentPayload, plan.parentDraft(), true,
			); err != nil {
				return err
			}
		}
		for _, executorID := range executors {
			childPayload := basePayload
			childDraft := any(nil)
			hasReport := false
			if plan != nil {
				var err error
				childPayload, err = buildTaskPayloadWithReport(
					record[cols.Payload].String(), content, plan.bindingOf(executorID),
				)
				if err != nil {
					return err
				}
				childDraft = plan.draftOf(executorID)
				hasReport = true
			}
			childID := ids.New()
			if err = insertOne(childID, executorID, taskID, nil, childPayload, childDraft, hasReport); err != nil {
				return err
			}
			fanoutChildren = append(fanoutChildren, struct{ id, executor string }{id: childID, executor: executorID})
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(executors) >= 2 {
		for _, child := range fanoutChildren {
			notifyTaskUsers(ctx, actorID, "task.assigned", "task", child.id, child.id, []string{child.executor},
				"task.create:"+child.id, "你有一条新任务", "请及时查看并处理任务")
		}
		if len(participants) > 0 {
			notifyTaskUsers(ctx, actorID, "task.assigned", "task", taskID, taskID, participants,
				"task.create:"+taskID, "你有一条新任务", "请及时查看并处理任务")
		}
	} else {
		notifyTaskUsers(ctx, actorID, "task.assigned", "task", taskID, taskID, append(append([]string{}, executors...), participants...),
			"task.create:"+taskID, "你有一条新任务", "请及时查看并处理任务")
	}
	return taskID, nil
}

// taskRecordInput 是创建任务行的公共字段。
type taskRecordInput struct {
	Id          string
	Name        string
	Description string
	FlowStatus  string
	CreatorId   string
	ExecutorId  string
	ParentId    string
	DueAt       *gtime.Time
	Priority    *int
	Payload     string
	ClosedAt    *gtime.Time
}

// insertTaskRecord 写入一条任务行;空字符串与 nil 都落 NULL。
// 空值显式转 NULL 而不是空串，保证唯一索引/统计口径不受空串干扰。
func insertTaskRecord(
	ctx context.Context, tx gdb.TX, input taskRecordInput, actorID string, now *gtime.Time,
) error {
	data := do.TcTask{
		Id:         input.Id,
		Name:       input.Name,
		FlowStatus: input.FlowStatus,
		CreatorId:  input.CreatorId,
		Payload:    input.Payload,
		CreatedBy:  actorID,
		UpdatedBy:  actorID,
		CreatedAt:  now,
		UpdatedAt:  now,
		Status:     1,
	}
	if description := strings.TrimSpace(input.Description); description != "" {
		data.Description = description
	}
	if input.ExecutorId != "" {
		data.ExecutorId = input.ExecutorId
	}
	if input.ParentId != "" {
		data.ParentId = input.ParentId
	}
	if input.DueAt != nil {
		data.DueAt = input.DueAt
	}
	if input.Priority != nil {
		data.Priority = *input.Priority
	}
	if input.ClosedAt != nil {
		data.ClosedAt = input.ClosedAt
	}
	_, err := dao.TcTask.Ctx(ctx).TX(tx).Data(data).Insert()
	return err
}

// Dispatch 把任务下发给直属执行人,每个目标生成一条独立子任务。
// 父任务带填报绑定时,按目标数据范围复制一份独立草稿。
//
// 锁顺序：先锁父任务，再读父填报行（reportSaveDraft 同样顺序），确保手动
// 按行分配看到稳定的行序；ExpectedRevision 只对手动分配强制校验。
// 数据行不可重复分派：taken 在一次下发内全局去重，避免两份草稿包含同一行。
// 子任务复制父任务的执行人/内容/填报绑定，但不复制动作与成员关系。
func Dispatch(
	ctx context.Context, actorID, actorName, taskID string, input DispatchInput,
) ([]string, error) {
	targets, err := normalizeDispatchTargets(input.Targets)
	if err != nil {
		return nil, err
	}
	targetUserIDs := make([]string, 0, len(targets))
	hasManualTarget := false
	for _, target := range targets {
		targetUserIDs = append(targetUserIDs, target.UserId)
		if target.Mode == dispatchModeManual {
			hasManualTarget = true
		}
	}
	if hasManualTarget && input.ExpectedRevision == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "手动分配必须提供填报版本")
	}

	childIDs := make([]string, 0, len(targets))
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 事务可能因死锁重试;每次尝试都从空列表重新收集。
		childIDs = childIDs[:0]
		parent, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		if !admin && parent.Entity.ExecutorId != actorID {
			return gerror.NewCode(consts.CodeForbidden, "只有当前执行人或管理员可以下发")
		}
		if parent.Entity.ClosedAt != nil {
			return gerror.NewCode(consts.CodeBadRequest, "已结束的任务不能继续下发")
		}
		parentPayload := parsePayload(parent.Entity.Payload)
		if err = assertTaskUsersExist(ctx, tx, targetUserIDs, true, "下发对象不存在"); err != nil {
			return err
		}

		targetFilters := make([][]reportspec.Filter, len(targets))
		for index, target := range targets {
			targetFilters[index], err = parseReportFilterRaw(target.Filter)
			if err != nil {
				return err
			}
		}
		var schema *reportspec.Schema
		var schemaRaw json.RawMessage
		var sourceRows []map[string]any
		// targetRows 是每个目标实际分配到的数据行,仅表格填报使用。
		var targetRows [][]map[string]any
		if parentPayload.Report != nil {
			_, schema, schemaRaw, err = taskReportBindingAndSchema(ctx, tx, parent)
			if err != nil {
				return err
			}
			if err = reportspec.ValidateFilters(schema, targetFilters); err != nil {
				return gerror.NewCode(consts.CodeBadRequest, err.Error())
			}
			if schema.Kind != reportspec.KindTable {
				if err = assertNoManualDispatchTarget(targets); err != nil {
					return err
				}
			} else if len(targets) > 1 {
				for index, target := range targets {
					if target.Mode != dispatchModeManual && len(targetFilters[index]) == 0 {
						return gerror.NewCode(consts.CodeBadRequest, "请为每位执行人设置筛选条件，或使用按行手动分配")
					}
				}
			}
			// 与 reportSaveDraft 一致:锁父任务后再锁父填报行,保证手动分配看到稳定的行序。
			own, findErr := loadTaskReportRow(ctx, taskID, tx, true)
			if findErr != nil {
				return findErr
			}
			if hasManualTarget && (own == nil || own.Revision != *input.ExpectedRevision) {
				return gerror.NewCode(consts.CodeConflict, "任务填报已变化，请刷新后重试")
			}
			if schema.Kind == reportspec.KindTable && own != nil {
				sourceRows = reportspec.RowsOf(schema, rawJSONValue(own.Draft))
			}
		} else if err = assertNoManualDispatchTarget(targets); err != nil {
			return err
		}
		if schema != nil && schema.Kind == reportspec.KindTable {
			targetRows = make([][]map[string]any, len(targets))
			taken := make(map[int]bool)
			for index, target := range targets {
				selected := make([]int, 0)
				if target.Mode == dispatchModeManual {
					selected = append(selected, target.RowIndexes...)
					targetFilters[index] = nil
				} else {
					for rowIndex, row := range sourceRows {
						if reportspec.RowMatchesFilter(row, targetFilters[index]) {
							selected = append(selected, rowIndex)
						}
					}
				}
				rows := make([]map[string]any, 0, len(selected))
				for _, rowIndex := range selected {
					if rowIndex < 0 || rowIndex >= len(sourceRows) {
						return gerror.NewCodef(consts.CodeBadRequest, "第 %d 行数据不存在", rowIndex+1)
					}
					if taken[rowIndex] {
						return gerror.NewCode(consts.CodeBadRequest, "一条填报记录不能重复分派")
					}
					taken[rowIndex] = true
					rows = append(rows, sourceRows[rowIndex])
				}
				targetRows[index] = rows
			}
		}

		content := taskContentOf(parent.Entity.Payload)
		initial := strings.TrimSpace(parentPayload.Workflow.Initial)
		if initial == "" {
			initial = parent.Entity.FlowStatus
		}
		now := gtime.Now()
		childClosedAt := (*gtime.Time)(nil)
		if taskStatusTerminal(parentPayload.Workflow, initial) {
			childClosedAt = now
		}
		for index, target := range targets {
			childID := ids.New()
			var binding *ReportBinding
			reportDraft := any(nil)
			hasReport := parentPayload.Report != nil
			if hasReport {
				binding = &ReportBinding{
					ReportId: parentPayload.Report.ReportId, Schema: schemaRaw,
					Filter: targetFilters[index],
				}
				if schema.Kind == reportspec.KindTable {
					reportDraft = targetRows[index]
				} else {
					reportDraft = reportspec.DefaultDraftOf(schema)
				}
			}
			payload, err := buildDispatchTaskPayload(parent.Entity.Payload, content, binding)
			if err != nil {
				return err
			}
			if err = insertTaskRecord(ctx, tx, taskRecordInput{
				Id: childID, Name: parent.Entity.Name, Description: parent.Entity.Description,
				FlowStatus: initial, CreatorId: actorID, ExecutorId: target.UserId,
				ParentId: parent.Entity.Id, DueAt: parent.Entity.DueAt, Priority: parent.Priority,
				Payload: payload, ClosedAt: childClosedAt,
			}, actorID, now); err != nil {
				return err
			}
			if err = rescheduleTaskReminders(ctx, tx, entity.TcTask{
				Id: childID, Name: parent.Entity.Name, CreatorId: actorID, ExecutorId: target.UserId,
				DueAt: parent.Entity.DueAt, FlowStatus: initial, Payload: payload,
			}, now, ""); err != nil {
				return err
			}
			if err = syncTaskAttachmentRefs(ctx, tx, childID, content.Attachments, actorID, now); err != nil {
				return err
			}
			if hasReport {
				if err = insertTaskReportDraft(ctx, tx, childID, reportDraft, actorID, now); err != nil {
					return err
				}
				if err = syncReportAttachmentRefs(ctx, tx, childID, "report_draft", schema, reportDraft, actorID, now); err != nil {
					return err
				}
			}
			detail := map[string]any{
				"parentId": parent.Entity.Id,
				"mode":     target.Mode,
				"members": []map[string]any{
					{"userId": target.UserId, "role": memberRoleExecutor},
				},
			}
			if hasReport {
				detail["filter"] = targetFilters[index]
				if schema.Kind == reportspec.KindTable {
					detail["allocatedRows"] = len(targetRows[index])
				}
			}
			if err = writeTaskLog(ctx, tx, taskLogEntry{
				TaskId: childID, Event: "task.create", ToStatus: initial,
				ActorId: actorID, ActorName: actorName, At: now, Detail: detail,
			}); err != nil {
				return err
			}
			childIDs = append(childIDs, childID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for index, childID := range childIDs {
		if index >= len(targetUserIDs) {
			break
		}
		notifyTaskUsers(ctx, actorID, "task.assigned", "task", childID, childID, []string{targetUserIDs[index]},
			"task.dispatch:"+childID, "任务已下发给你", "请及时查看并处理任务")
	}
	return childIDs, nil
}

// normalizeDispatchTargets 校验下发对象数量、空值、重复与分配方式。
// Mode 缺省为 filter；manual 与 filter 互斥，manual 必须给出非空且不重复的行号。
func normalizeDispatchTargets(targets []DispatchTarget) ([]DispatchTarget, error) {
	if len(targets) < 1 || len(targets) > maxDispatchTargets {
		return nil, gerror.NewCodef(
			consts.CodeBadRequest, "下发对象数量必须在 1 到 %d 之间", maxDispatchTargets,
		)
	}
	normalized := make([]DispatchTarget, 0, len(targets))
	seen := make(map[string]bool, len(targets))
	for _, target := range targets {
		userID := strings.TrimSpace(target.UserId)
		if userID == "" {
			return nil, gerror.NewCode(consts.CodeBadRequest, "下发对象不能为空")
		}
		if seen[userID] {
			return nil, gerror.NewCode(consts.CodeBadRequest, "下发对象不能重复")
		}
		seen[userID] = true
		target.UserId = userID
		mode := strings.ToLower(strings.TrimSpace(target.Mode))
		if mode == "" {
			mode = dispatchModeFilter
		}
		if mode != dispatchModeFilter && mode != dispatchModeManual {
			return nil, gerror.NewCodef(consts.CodeBadRequest, "下发方式无效: %s", target.Mode)
		}
		if mode == dispatchModeFilter {
			if len(target.RowIndexes) > 0 {
				return nil, gerror.NewCode(consts.CodeBadRequest, "按条件筛选下发不能指定数据行")
			}
		} else {
			if hasReportFilterRaw(target.Filter) {
				return nil, gerror.NewCode(consts.CodeBadRequest, "手动分配不能同时指定筛选条件")
			}
			if len(target.RowIndexes) == 0 {
				return nil, gerror.NewCode(consts.CodeBadRequest, "手动分配至少选择一行数据")
			}
			seenRows := make(map[int]bool, len(target.RowIndexes))
			for _, rowIndex := range target.RowIndexes {
				if rowIndex < 0 {
					return nil, gerror.NewCode(consts.CodeBadRequest, "数据行序号无效")
				}
				if seenRows[rowIndex] {
					return nil, gerror.NewCode(consts.CodeBadRequest, "数据行不能重复选择")
				}
				seenRows[rowIndex] = true
			}
		}
		target.Mode = mode
		normalized = append(normalized, target)
	}
	return normalized, nil
}

// assertNoManualDispatchTarget 拒绝对非表格填报使用手动分配。
func assertNoManualDispatchTarget(targets []DispatchTarget) error {
	for _, target := range targets {
		if target.Mode == dispatchModeManual {
			return gerror.NewCode(consts.CodeBadRequest, "手动分配仅支持表格填报")
		}
	}
	return nil
}

// hasReportFilterRaw 判断筛选条件是否真的包含条件(空数组 / null 视为未指定)。
func hasReportFilterRaw(raw json.RawMessage) bool {
	trimmed := strings.TrimSpace(string(raw))
	return trimmed != "" && trimmed != "null" && trimmed != "[]"
}

// UpdateWithSync 修改任务本体字段与内容区;状态流转不在这里。
// 返回同步更新的直属 / 下级任务数。
//
// 锁顺序：先锁当前任务，再在 syncChildrenFromParent 内锁直属子任务并递归；
// 始终自顶向下，避免父子并发修改互锁。
// 并发口径：ExpectedPayload 按「规范化后的内容区」比较，而不是原始 JSON 文本，
// 避免键顺序/空白差异造成误冲突。
// 提醒重排按变更维度拆分：截止时间或执行人规则变 → 重排执行人提醒；
// 仅节点规则变 → 只重排节点提醒，减少无意义的计划重建。
func UpdateWithSync(
	ctx context.Context, actorID, actorName, taskID string, input UpdateInput,
) (int, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return 0, gerror.NewCode(consts.CodeBadRequest, "任务名称不能为空")
	}
	if input.Priority != nil && input.ClearPriority {
		return 0, gerror.NewCode(consts.CodeBadRequest, "优先级与清空优先级不能同时设置")
	}
	var nextReminderConfig *ReminderConfig
	if input.ReminderConfig != nil {
		prepared, err := prepareReminderConfig(*input.ReminderConfig)
		if err != nil {
			return 0, err
		}
		nextReminderConfig = &prepared
	}
	synced := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		synced = 0
		record, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		if !admin && record.Entity.CreatorId != actorID {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建者或管理员能做这个操作")
		}
		if input.ExpectedPayload != nil {
			current := normalizeTaskContent(taskContentOf(record.Entity.Payload))
			expected := normalizeTaskContent(*input.ExpectedPayload)
			if !taskContentEqual(current, expected) {
				return gerror.NewCode(consts.CodeConflict, "任务内容已被修改，请刷新后重试")
			}
		}

		now := gtime.Now()
		cols := dao.TcTask.Columns()
		previousReminderConfig := reminderConfigOfPayload(record.Entity.Payload)
		dueChanged := false
		data := gdb.Map{cols.Name: name, cols.UpdatedAt: now, cols.UpdatedBy: actorID}
		fields := make([]map[string]any, 0, 4)

		if record.Entity.Name != name {
			fields = append(fields, taskLogField("name", record.Entity.Name, name))
		}
		if input.Description != nil {
			nextDescription := strings.TrimSpace(*input.Description)
			if nextDescription != record.Entity.Description {
				if nextDescription == "" {
					data[cols.Description] = gdb.Raw("NULL")
				} else {
					data[cols.Description] = nextDescription
				}
				fields = append(fields, taskLogField(
					"description", taskTextOrNil(record.Entity.Description), taskTextOrNil(nextDescription),
				))
			}
		}
		if input.DueAt != nil || input.ClearDueAt {
			var nextDue *gtime.Time
			if input.DueAt != nil {
				nextDue = input.DueAt
			}
			if !sameTaskTime(record.Entity.DueAt, nextDue) {
				dueChanged = true
				if nextDue == nil {
					data[cols.DueAt] = gdb.Raw("NULL")
				} else {
					data[cols.DueAt] = nextDue
				}
				fields = append(fields, taskLogField("dueAt", taskTimeText(record.Entity.DueAt), taskTimeText(nextDue)))
			}
		}
		if input.Priority != nil {
			if record.Priority == nil || *record.Priority != *input.Priority {
				data[cols.Priority] = *input.Priority
				fields = append(fields, taskLogField("priority", record.Priority, *input.Priority))
			}
		} else if input.ClearPriority && record.Priority != nil {
			data[cols.Priority] = gdb.Raw("NULL")
			fields = append(fields, taskLogField("priority", record.Priority, nil))
		}

		payloadChanged := false
		var refAttachments []string
		nextPayloadValue := record.Entity.Payload
		if input.Payload != nil {
			current := taskContentOf(record.Entity.Payload)
			next := normalizeTaskContent(*input.Payload)
			refAttachments = current.Attachments
			if !taskContentEqual(current, next) {
				if err = assertTaskAttachments(ctx, tx, next.Attachments, current.Attachments, actorID); err != nil {
					return err
				}
				nextPayload, err := mergePayloadContent(record.Entity.Payload, next)
				if err != nil {
					return err
				}
				data[cols.Payload] = nextPayload
				nextPayloadValue = nextPayload
				payloadChanged = true
				refAttachments = next.Attachments
			}
		}

		reminderChanged := false
		if nextReminderConfig != nil && !sameJSONValue(*nextReminderConfig, previousReminderConfig) {
			merged, mergeErr := mergePayloadReminders(nextPayloadValue, *nextReminderConfig)
			if mergeErr != nil {
				return mergeErr
			}
			nextPayloadValue = merged
			data[cols.Payload] = merged
			reminderChanged = true
		}

		if _, err = dao.TcTask.Ctx(ctx).TX(tx).Where(cols.Id, taskID).Data(data).Update(); err != nil {
			return err
		}
		if input.Payload != nil {
			if err = syncTaskAttachmentRefs(ctx, tx, taskID, refAttachments, actorID, now); err != nil {
				return err
			}
		}
		nextDescription := record.Entity.Description
		if input.Description != nil {
			nextDescription = strings.TrimSpace(*input.Description)
		}
		nextDueAt := record.Entity.DueAt
		if input.DueAt != nil || input.ClearDueAt {
			nextDueAt = input.DueAt
		}
		nextPriority := record.Priority
		if input.Priority != nil {
			priority := *input.Priority
			nextPriority = &priority
		} else if input.ClearPriority {
			nextPriority = nil
		}
		executorConfigChanged := nextReminderConfig != nil &&
			!sameJSONValue(nextReminderConfig.Executor, previousReminderConfig.Executor)
		nodeConfigChanged := nextReminderConfig != nil &&
			!sameJSONValue(nextReminderConfig.Node, previousReminderConfig.Node)
		var syncReminders *ReminderConfig
		if executorConfigChanged || nodeConfigChanged {
			syncReminders = nextReminderConfig
		}
		if synced, err = syncChildrenFromParent(ctx, tx, actorID, actorName, *record, taskSyncValues{
			Name: name, Description: nextDescription, DueAt: nextDueAt,
			Priority: nextPriority, Payload: nextPayloadValue, Reminders: syncReminders,
		}, payloadChanged, now); err != nil {
			return err
		}
		nextTask := record.Entity
		nextTask.DueAt = nextDueAt
		nextTask.Payload = nextPayloadValue
		if dueChanged || executorConfigChanged {
			if err = rescheduleTaskReminders(ctx, tx, nextTask, now, reminderKindExecutor); err != nil {
				return err
			}
		}
		if nodeConfigChanged {
			if err = rescheduleTaskReminders(ctx, tx, nextTask, now, reminderKindNode); err != nil {
				return err
			}
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "task.update",
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{
				"fields": fields, "payloadChanged": payloadChanged || reminderChanged,
			},
		})
	})
	if err != nil {
		return 0, err
	}
	return synced, nil
}

// AttachWithSync 只维护任务附件,其余内容与状态图快照保持不变。
// 返回同步更新的直属 / 下级任务数。
// HasExpected 为 true 时按附件列表做乐观并发校验；顺序敏感，比较的是规范化列表。
// 附件变化会触发子任务内容继承合并与引用表同步。
func AttachWithSync(
	ctx context.Context, actorID, actorName, taskID string, input AttachInput,
) (int, error) {
	synced := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		synced = 0
		record, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		if !admin && record.Entity.CreatorId != actorID {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建者或管理员可以修改任务附件")
		}

		current := taskContentOf(record.Entity.Payload)
		currentAttachments := normalizeTaskContent(ContentInput{Links: current.Links, Attachments: current.Attachments}).Attachments
		if input.HasExpected {
			expected := normalizeTaskContent(ContentInput{Links: current.Links, Attachments: input.Expected})
			if !slices.Equal(currentAttachments, expected.Attachments) {
				return gerror.NewCode(consts.CodeConflict, "附件已被修改，请刷新后重试")
			}
		}
		next := normalizeTaskContent(ContentInput{Links: current.Links, Attachments: input.Attachments})
		changed := !taskContentEqual(current, next)

		now := gtime.Now()
		cols := dao.TcTask.Columns()
		nextPayloadValue := record.Entity.Payload
		if changed {
			if err = assertTaskAttachments(ctx, tx, next.Attachments, current.Attachments, actorID); err != nil {
				return err
			}
			merged, mergeErr := mergePayloadContent(record.Entity.Payload, next)
			if mergeErr != nil {
				return mergeErr
			}
			nextPayloadValue = merged
			if _, err = dao.TcTask.Ctx(ctx).TX(tx).Where(cols.Id, taskID).Data(gdb.Map{
				cols.Payload: merged, cols.UpdatedAt: now, cols.UpdatedBy: actorID,
			}).Update(); err != nil {
				return err
			}
		}
		if err = syncTaskAttachmentRefs(ctx, tx, taskID, next.Attachments, actorID, now); err != nil {
			return err
		}
		if !changed {
			return nil
		}
		if synced, err = syncChildrenFromParent(ctx, tx, actorID, actorName, *record, taskSyncValues{
			Name: record.Entity.Name, Description: record.Entity.Description, DueAt: record.Entity.DueAt,
			Priority: record.Priority, Payload: nextPayloadValue,
		}, true, now); err != nil {
			return err
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "task.update",
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{"payloadChanged": true, "attachments": len(next.Attachments)},
		})
	})
	if err != nil {
		return 0, err
	}
	return synced, nil
}

// taskSyncValues 是父任务修改后向子任务传播的目标值。
type taskSyncValues struct {
	Name        string
	Description string
	DueAt       *gtime.Time
	Priority    *int
	Payload     string
	Reminders   *ReminderConfig
}

// syncChildrenFromParent 把父任务的共同字段同步到直属子任务,并递归处理孙任务。
//
// 字段仅在「子任务仍等于父任务修改前的值」时跟随,本地改过的保留自己的值;
// 内容区按继承合并语义处理(新父值 + 子任务自有值,旧父值不再保留)。
// 不同步 status / workflow / executor / members / report；提醒配置仅在子任务仍等于父任务旧值时跟随。
//
// 加锁方式：先 FOR UPDATE 锁定直接子任务行，再逐条更新并递归；递归沿 parent→child
// 单向推进，不会回到父级，因此不会与自身形成锁环。
// 返回 synced 是实际发生变更的任务总数（含后代），供前端提示同步范围。
func syncChildrenFromParent(
	ctx context.Context, tx gdb.TX, actorID, actorName string,
	parent taskRecord, next taskSyncValues, payloadChanged bool, now *gtime.Time,
) (int, error) {
	cols := dao.TcTask.Columns()
	records, err := dao.TcTask.Ctx(ctx).TX(tx).
		Where(cols.ParentId, parent.Entity.Id).
		WhereNull(cols.DeletedAt).
		OrderAsc(cols.Id).
		LockUpdate().All()
	if err != nil {
		return 0, err
	}
	synced := 0
	oldParentConfig := reminderConfigOfPayload(parent.Entity.Payload)
	reminderChangedForChildren := next.Reminders != nil && !sameJSONValue(*next.Reminders, oldParentConfig)
	for _, record := range records {
		child, err := taskRecordOf(record)
		if err != nil {
			return synced, err
		}

		data := gdb.Map{}
		changedFields := make([]string, 0, 5)
		childNext := taskSyncValues{
			Name: child.Entity.Name, Description: child.Entity.Description,
			DueAt: child.Entity.DueAt, Priority: child.Priority, Payload: child.Entity.Payload,
		}
		if parent.Entity.Name != next.Name && child.Entity.Name == parent.Entity.Name {
			data[cols.Name] = next.Name
			childNext.Name = next.Name
			changedFields = append(changedFields, "name")
		}
		if parent.Entity.Description != next.Description &&
			child.Entity.Description == parent.Entity.Description {
			if next.Description == "" {
				data[cols.Description] = gdb.Raw("NULL")
			} else {
				data[cols.Description] = next.Description
			}
			childNext.Description = next.Description
			changedFields = append(changedFields, "description")
		}
		childDueChanged := false
		if !sameTaskTime(parent.Entity.DueAt, next.DueAt) &&
			sameTaskTime(child.Entity.DueAt, parent.Entity.DueAt) {
			if next.DueAt == nil {
				data[cols.DueAt] = gdb.Raw("NULL")
			} else {
				data[cols.DueAt] = next.DueAt
			}
			childNext.DueAt = next.DueAt
			childDueChanged = true
			changedFields = append(changedFields, "dueAt")
		}
		if !sameTaskPriority(parent.Priority, next.Priority) &&
			sameTaskPriority(child.Priority, parent.Priority) {
			if next.Priority == nil {
				data[cols.Priority] = gdb.Raw("NULL")
			} else {
				data[cols.Priority] = *next.Priority
			}
			childNext.Priority = next.Priority
			changedFields = append(changedFields, "priority")
		}

		childContentChanged := false
		if payloadChanged {
			merged, changed, mergeErr := mergeInheritedPayload(
				parent.Entity.Payload, next.Payload, child.Entity.Payload,
			)
			if mergeErr != nil {
				return synced, mergeErr
			}
			if changed {
				data[cols.Payload] = merged
				childNext.Payload = merged
				childContentChanged = true
				changedFields = append(changedFields, "payload")
			}
		}
		childReminderChanged := false
		if reminderChangedForChildren {
			childConfig := reminderConfigOfPayload(child.Entity.Payload)
			if sameJSONValue(childConfig, oldParentConfig) {
				merged, mergeErr := mergePayloadReminders(childNext.Payload, *next.Reminders)
				if mergeErr != nil {
					return synced, mergeErr
				}
				data[cols.Payload] = merged
				childNext.Payload = merged
				childNext.Reminders = next.Reminders
				childReminderChanged = true
				changedFields = append(changedFields, "reminderConfig")
			}
		}
		if len(changedFields) == 0 {
			continue
		}

		data[cols.UpdatedAt] = now
		data[cols.UpdatedBy] = actorID
		if _, err = dao.TcTask.Ctx(ctx).TX(tx).
			Where(cols.Id, child.Entity.Id).Data(data).Update(); err != nil {
			return synced, err
		}
		if childContentChanged {
			content := taskContentOf(childNext.Payload)
			if err = syncTaskAttachmentRefs(
				ctx, tx, child.Entity.Id, content.Attachments, actorID, now,
			); err != nil {
				return synced, err
			}
		}
		if childDueChanged || childReminderChanged {
			nextChild := child.Entity
			nextChild.DueAt = childNext.DueAt
			nextChild.Payload = childNext.Payload
			if err = rescheduleTaskReminders(ctx, tx, nextChild, now, reminderKindExecutor); err != nil {
				return synced, err
			}
			if childReminderChanged {
				if err = rescheduleTaskReminders(ctx, tx, nextChild, now, reminderKindNode); err != nil {
					return synced, err
				}
			}
		}
		if err = writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: child.Entity.Id, Event: "task.update",
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{
				"parentTaskId":       parent.Entity.Id,
				"synchronizedFields": changedFields,
			},
		}); err != nil {
			return synced, err
		}
		synced++
		descendantCount, err := syncChildrenFromParent(
			ctx, tx, actorID, actorName, *child, childNext, childContentChanged, now,
		)
		if err != nil {
			return synced, err
		}
		synced += descendantCount
	}
	return synced, nil
}

// mergeInheritedPayload 按旧语义合并内容区:新父值在前,子任务独有值随后,
// 旧父值不再保留;workflow / report / reminders 等其他 payload 字段原样保留。
// 去重与清洗统一交给 normalizeTaskContent;返回 changed=false 表示子任务内容未变。
func mergeInheritedPayload(previousRaw, nextRaw, childRaw string) (string, bool, error) {
	previous := taskContentOf(previousRaw)
	nextContent := taskContentOf(nextRaw)
	childContent := taskContentOf(childRaw)

	previousLinks := make(map[string]bool, len(previous.Links))
	for _, link := range previous.Links {
		previousLinks[link.URL] = true
	}
	links := make([]LinkBlock, 0, len(nextContent.Links)+len(childContent.Links))
	links = append(links, nextContent.Links...)
	for _, link := range childContent.Links {
		if previousLinks[link.URL] {
			continue
		}
		links = append(links, link)
	}

	previousAttachments := make(map[string]bool, len(previous.Attachments))
	for _, fileID := range previous.Attachments {
		previousAttachments[fileID] = true
	}
	attachments := make([]string, 0, len(nextContent.Attachments)+len(childContent.Attachments))
	attachments = append(attachments, nextContent.Attachments...)
	for _, fileID := range childContent.Attachments {
		if previousAttachments[fileID] {
			continue
		}
		attachments = append(attachments, fileID)
	}

	merged := normalizeTaskContent(ContentInput{Links: links, Attachments: attachments})
	if taskContentEqual(taskContentOf(childRaw), merged) {
		return childRaw, false, nil
	}
	payload, err := mergePayloadContent(childRaw, merged)
	if err != nil {
		return "", false, err
	}
	return payload, true, nil
}

// sameTaskPriority 比较可空优先级；nil 与 nil 相等，nil 与具体值不等。
func sameTaskPriority(left, right *int) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

// Remove 软删任务及其后代,清理附件引用并逐条写删除日志。
//
// 锁顺序：先锁父任务（若存在），再锁当前任务，随后自顶向下锁子树；
// 父任务先锁是为了与「父任务修改同步子任务」串行，避免删除过程中被同步。
// 副作用顺序：取消 active/queued 动作 → 取消待发通知 → 取消提醒计划
// → 软删任务 → 软删附件引用。全部同事务，任何一步失败整体回滚。
// 返回实际删除的任务数（含后代），供前端提示。
func Remove(ctx context.Context, actorID, actorName, taskID string) (int, error) {
	deletedCount := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.TcTask.Columns()
		targetRecord, err := dao.TcTask.Ctx(ctx).TX(tx).
			Where(cols.Id, taskID).WhereNull(cols.DeletedAt).One()
		if err != nil {
			return err
		}
		if targetRecord.IsEmpty() {
			return gerror.NewCode(consts.CodeNotFound, "任务不存在")
		}
		var target entity.TcTask
		if err = targetRecord.Struct(&target); err != nil {
			return err
		}

		var parent *taskRecord
		if target.ParentId != "" {
			parent, err = lockTaskRecordOptional(ctx, tx, target.ParentId)
			if err != nil {
				return err
			}
		}
		locked, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		admin, err := IsAdmin(ctx, actorID)
		if err != nil {
			return err
		}
		canRemove := admin || locked.Entity.CreatorId == actorID
		if parent != nil && (parent.Entity.CreatorId == actorID || parent.Entity.ExecutorId == actorID) {
			canRemove = true
		}
		if !canRemove {
			if target.ParentId != "" {
				return gerror.NewCode(consts.CodeForbidden, "只有任务创建者、直属父任务创建者/执行人或管理员可以删除")
			}
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建者或管理员可以删除任务")
		}

		subtree, err := walkTaskDescendants(ctx, tx, locked, true, false, cols.Id)
		if err != nil {
			return err
		}

		idsValue := make([]string, 0, len(subtree))
		for _, row := range subtree {
			idsValue = append(idsValue, row.Entity.Id)
		}
		now := gtime.Now()
		if _, err = cancelActionsOfTasksByRoot(ctx, tx, actorID, idsValue, "", now); err != nil {
			return err
		}
		if err = noticesvc.CancelPendingBySource(ctx, tx, "task", idsValue); err != nil {
			return err
		}
		for _, row := range subtree {
			if err = cancelTaskReminders(ctx, tx, row.Entity.Id, now, ""); err != nil {
				return err
			}
		}
		if _, err = dao.TcTask.Ctx(ctx).TX(tx).WhereIn(cols.Id, idsValue).Data(do.TcTask{
			DeletedAt: now, UpdatedAt: now, UpdatedBy: actorID,
		}).Update(); err != nil {
			return err
		}
		refCols := dao.TcAttachmentRef.Columns()
		if _, err = dao.TcAttachmentRef.Ctx(ctx).TX(tx).
			WhereIn(refCols.TaskId, idsValue).
			WhereIn(refCols.SourceType, []string{"task", "comment", "report_draft", "report_synced"}).
			WhereNull(refCols.DeletedAt).
			Data(do.TcAttachmentRef{DeletedAt: now, UpdatedAt: now, UpdatedBy: actorID}).
			Update(); err != nil {
			return err
		}
		for _, row := range subtree {
			if err = writeTaskLog(ctx, tx, taskLogEntry{
				TaskId: row.Entity.Id, Event: "task.remove",
				ActorId: actorID, ActorName: actorName, At: now,
			}); err != nil {
				return err
			}
		}
		deletedCount = len(idsValue)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return deletedCount, nil
}

// lockTaskRecord 在事务内锁定一条未删除任务。
// 不存在返回 CodeNotFound；调用方必须处于 dbtx.Transaction 中，否则行锁立即释放。
func lockTaskRecord(ctx context.Context, tx gdb.TX, taskID string) (*taskRecord, error) {
	record, err := lockTaskRecordOptional(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "任务不存在")
	}
	return record, nil
}

// lockTaskRecordOptional 锁定任务;不存在时返回 nil。
// 用于「父任务可能已被删除」的场景（如删除子任务前的父任务加锁）。
func lockTaskRecordOptional(ctx context.Context, tx gdb.TX, taskID string) (*taskRecord, error) {
	cols := dao.TcTask.Columns()
	record, err := dao.TcTask.Ctx(ctx).TX(tx).
		Where(cols.Id, taskID).WhereNull(cols.DeletedAt).LockUpdate().One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	return taskRecordOf(record)
}

type taskLogEntry struct {
	TaskId     string
	Event      string
	FromStatus string
	ToStatus   string
	TargetId   string
	ActorId    string
	ActorName  string
	Detail     any
	At         *gtime.Time
}

// writeTaskLog 与业务同事务写 tc_log;日志只增不改。
// Detail 由调用方传 map，这里统一序列化；actor 名称截断到 64 字符，
// 避免超长昵称撑破列宽导致整笔业务失败。
func writeTaskLog(ctx context.Context, tx gdb.TX, entry taskLogEntry) error {
	var detail any
	if entry.Detail != nil {
		body, err := json.Marshal(entry.Detail)
		if err != nil {
			return err
		}
		detail = string(body)
	}
	_, err := dao.TcLog.Ctx(ctx).TX(tx).Data(do.TcLog{
		Id:         ids.New(),
		TaskId:     entry.TaskId,
		Event:      entry.Event,
		FromStatus: taskTextOrNil(entry.FromStatus),
		ToStatus:   taskTextOrNil(entry.ToStatus),
		TargetId:   taskTextOrNil(entry.TargetId),
		ActorId:    entry.ActorId,
		ActorName:  truncateTaskActorName(entry.ActorName, 64),
		Detail:     detail,
		CreatedAt:  entry.At,
		Status:     1,
	}).Insert()
	return err
}

// syncTaskAttachmentRefs 把 payload.attachments 同步到引用表;唯一键冲突时复用旧行。
// source_type=task、source_id=taskID，表示任务内容区附件。
func syncTaskAttachmentRefs(
	ctx context.Context, tx gdb.TX, taskID string, fileIDs []string, actorID string, now *gtime.Time,
) error {
	return syncAttachmentRefs(ctx, tx, taskID, "task", taskID, fileIDs, actorID, now)
}

// syncAttachmentRefs 按来源(任务 / 评论)同步附件引用;唯一键冲突时复用旧行。
//
// 为什么不物理删除：唯一键 (source_type,source_id,file_id) 仍在，物理删除后
// 同一文件重新加入会撞键；这里改为「恢复软删行 / 更新排序 / 软删多余行」。
// Unscoped 读取才能看到已软删行，否则重复添加同一附件会插入失败。
func syncAttachmentRefs(
	ctx context.Context, tx gdb.TX, taskID, sourceType, sourceID string,
	fileIDs []string, actorID string, now *gtime.Time,
) error {
	cols := dao.TcAttachmentRef.Columns()
	records, err := dao.TcAttachmentRef.Ctx(ctx).TX(tx).Unscoped().
		Where(cols.SourceType, sourceType).
		Where(cols.SourceId, sourceID).
		Fields(cols.Id, cols.FileId, cols.Sort, cols.DeletedAt).
		All()
	if err != nil {
		return err
	}
	desired := make(map[string]int, len(fileIDs))
	for index, fileID := range fileIDs {
		desired[fileID] = index
	}
	existing := make(map[string]gdb.Record, len(records))
	for _, record := range records {
		fileID := record[cols.FileId].String()
		existing[fileID] = record
	}
	for _, record := range records {
		fileID := record[cols.FileId].String()
		sortValue, wanted := desired[fileID]
		deleted := record[cols.DeletedAt] != nil && !record[cols.DeletedAt].IsNil()
		switch {
		case wanted && deleted:
			if _, err = dao.TcAttachmentRef.Ctx(ctx).TX(tx).Where(cols.Id, record[cols.Id].String()).Data(gdb.Map{
				cols.DeletedAt: gdb.Raw("NULL"), cols.Sort: sortValue,
				cols.UpdatedAt: now, cols.UpdatedBy: actorID,
			}).Update(); err != nil {
				return err
			}
		case wanted && record[cols.Sort].Int() != sortValue:
			if _, err = dao.TcAttachmentRef.Ctx(ctx).TX(tx).Where(cols.Id, record[cols.Id].String()).Data(gdb.Map{
				cols.Sort: sortValue, cols.UpdatedAt: now, cols.UpdatedBy: actorID,
			}).Update(); err != nil {
				return err
			}
		case !wanted && !deleted:
			if _, err = dao.TcAttachmentRef.Ctx(ctx).TX(tx).Where(cols.Id, record[cols.Id].String()).Data(do.TcAttachmentRef{
				DeletedAt: now, UpdatedAt: now, UpdatedBy: actorID,
			}).Update(); err != nil {
				return err
			}
		}
	}
	for fileID, sortValue := range desired {
		if _, ok := existing[fileID]; ok {
			continue
		}
		if _, err = dao.TcAttachmentRef.Ctx(ctx).TX(tx).Data(do.TcAttachmentRef{
			Id: ids.New(), TaskId: taskID, SourceType: sourceType, SourceId: sourceID,
			FileId: fileID, Sort: sortValue, Status: 1,
			CreatedBy: actorID, UpdatedBy: actorID, CreatedAt: now, UpdatedAt: now,
		}).Insert(); err != nil {
			return err
		}
	}
	return nil
}

// assertTaskAttachments 校验附件已确认;新增引用必须是当前操作人上传。
//
// 事务内先查 sys_file：文件必须存在且 file_status=1（上传完成）。
// 归属规则：新增附件必须由 actor 上传；existingIDs 中的旧附件允许保留，
// 这样编辑时不会因为附件来自其他成员而失败。created_by 为空的历史文件放行。
// 缺文件与未完成上传合并计数，返回聚合错误，避免逐条暴露细节。
func assertTaskAttachments(
	ctx context.Context, tx gdb.TX, fileIDs, existingIDs []string, actorID string,
) error {
	if len(fileIDs) == 0 {
		return nil
	}
	cols := dao.SysFile.Columns()
	query := dao.SysFile.Ctx(ctx)
	if tx != nil {
		query = query.TX(tx)
	}
	records, err := query.
		WhereIn(cols.Id, fileIDs).
		Where(cols.FileStatus, filesvc.FileStatusReady).
		Fields(cols.Id, cols.CreatedBy).
		All()
	if err != nil {
		return err
	}
	found := make(map[string]string, len(records))
	for _, record := range records {
		found[record[cols.Id].String()] = record[cols.CreatedBy].String()
	}
	existing := make(map[string]bool, len(existingIDs))
	for _, fileID := range existingIDs {
		existing[fileID] = true
	}
	missing := 0
	for _, fileID := range fileIDs {
		uploader, ok := found[fileID]
		if !ok {
			missing++
			continue
		}
		// created_by 为空的历史文件无法追溯上传人,按历史数据放行;新上传文件仍校验归属。
		if uploader != "" && uploader != actorID && !existing[fileID] {
			return gerror.NewCode(consts.CodeForbidden, "无权使用此附件")
		}
	}
	if missing > 0 {
		return gerror.NewCodef(consts.CodeBadRequest, "%d 个附件不存在或还没上传完成", missing)
	}
	return nil
}

// decodeTaskWorkflowSnapshot 解析并校验流程模板快照，要求初始态存在。
// 只做结构底线校验（合法 JSON + 初始态在集合内），不校验边可达性。
func decodeTaskWorkflowSnapshot(raw string) (Workflow, error) {
	var snapshot Workflow
	if strings.TrimSpace(raw) == "" || json.Unmarshal([]byte(raw), &snapshot) != nil {
		return Workflow{}, gerror.NewCode(consts.CodeBadRequest, "流程模板内容不正确")
	}
	initial := strings.TrimSpace(snapshot.Initial)
	if initial == "" {
		return Workflow{}, gerror.NewCode(consts.CodeBadRequest, "流程模板缺少初始状态")
	}
	if _, ok := workflowStatusOf(snapshot, initial); !ok {
		return Workflow{}, gerror.NewCodef(consts.CodeBadRequest, "初始态「%s」不在状态集合里", initial)
	}
	snapshot.Initial = initial
	return snapshot, nil
}

// taskStatusTerminal 查询状态是否为终态；未知状态按非终态处理。
func taskStatusTerminal(snapshot Workflow, value string) bool {
	status, ok := workflowStatusOf(snapshot, value)
	return ok && status.Terminal
}

// mergePayloadContent 只替换 payload 的 links/attachments，保留 workflow/report/
// reminders 等其余键；坏 payload 直接报 400 而不是静默丢弃。
func mergePayloadContent(raw string, content ContentInput) (string, error) {
	fields, err := decodePayloadObject(raw)
	if err != nil {
		return "", err
	}
	return marshalPayloadFields(fields, content)
}

// marshalPayloadFields 写回 links/attachments：空列表删除键而不是写入 []，
// 保持 payload 紧凑并让历史数据判断「字段缺失」等价于空。
func marshalPayloadFields(fields map[string]json.RawMessage, content ContentInput) (string, error) {
	if len(content.Links) == 0 {
		delete(fields, "links")
	} else {
		body, err := json.Marshal(content.Links)
		if err != nil {
			return "", err
		}
		fields["links"] = body
	}
	if len(content.Attachments) == 0 {
		delete(fields, "attachments")
	} else {
		body, err := json.Marshal(content.Attachments)
		if err != nil {
			return "", err
		}
		fields["attachments"] = body
	}
	body, err := json.Marshal(fields)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// taskContentOf 从 payload 提取内容区，并统一 kind=link 的链接形状。
func taskContentOf(raw string) ContentInput {
	payload := parsePayload(raw)
	links := make([]LinkBlock, 0, len(payload.Links))
	for _, link := range payload.Links {
		links = append(links, LinkBlock{Kind: "link", URL: link.URL})
	}
	return ContentInput{Links: links, Attachments: payload.Attachments}
}

// normalizeTaskContent 清洗内容区：链接限 30 条/URL 2000 rune、附件限 20 个/ID 36。
// 非法链接（非 link、javascript: 等）与重复项被丢弃而非报错，保持前端编辑容错。
func normalizeTaskContent(input ContentInput) ContentInput {
	links := make([]LinkBlock, 0, len(input.Links))
	seenLinks := map[string]bool{}
	for _, link := range input.Links {
		url := strings.TrimSpace(link.URL)
		if link.Kind != "link" || !usableLinkURL(url) || utf8.RuneCountInString(url) > 2000 ||
			seenLinks[url] || len(links) >= maxTaskLinks {
			continue
		}
		seenLinks[url] = true
		links = append(links, LinkBlock{Kind: "link", URL: url})
	}
	attachments := make([]string, 0, len(input.Attachments))
	seenFiles := map[string]bool{}
	for _, fileID := range input.Attachments {
		fileID = strings.TrimSpace(fileID)
		if fileID == "" || len(fileID) > 36 || seenFiles[fileID] || len(attachments) >= maxTaskAttachments {
			continue
		}
		seenFiles[fileID] = true
		attachments = append(attachments, fileID)
	}
	return ContentInput{Links: links, Attachments: attachments}
}

// taskContentEqual 顺序敏感地比较内容区；与前端「增删导致顺序变化」语义一致。
func taskContentEqual(left, right ContentInput) bool {
	if len(left.Links) != len(right.Links) {
		return false
	}
	for index := range left.Links {
		if left.Links[index].URL != right.Links[index].URL {
			return false
		}
	}
	return slices.Equal(left.Attachments, right.Attachments)
}

// sameTaskTime 按时间点比较可空时间，忽略时区表示差异。
func sameTaskTime(left, right *gtime.Time) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Time.Equal(right.Time)
}

// taskTimeText 把时间转成日志展示值；nil 输出 JSON null 而不是空串。
func taskTimeText(value *gtime.Time) any {
	if value == nil {
		return nil
	}
	return value.Time.Format(time.RFC3339)
}

// taskTextOrNil 把空白文本转 nil，用于「清空字段」写库与日志。
func taskTextOrNil(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

// taskLogField 构造字段变更日志结构 {key,from,to}，前端据此渲染 diff。
func taskLogField(key string, from, to any) map[string]any {
	return map[string]any{"key": key, "from": from, "to": to}
}

// truncateTaskActorName 按 rune 截断操作人名称，避免多字节字符被截半。
func truncateTaskActorName(value string, max int) string {
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	return string([]rune(value)[:max])
}
