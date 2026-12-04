package task

import (
	"context"
	"encoding/json"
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
		if err = assertTaskMemberUsersExist(ctx, tx, memberUsers, "任务成员不存在"); err != nil {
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
			basePayload, err = buildTaskPayload(record[cols.Payload].String(), content)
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
			notifyTaskUsers(ctx, actorID, "task", child.id, child.id, []string{child.executor},
				"task.create:"+child.id, "你有一条新任务", "请及时查看并处理任务")
		}
		if len(participants) > 0 {
			notifyTaskUsers(ctx, actorID, "task", taskID, taskID, participants,
				"task.create:"+taskID, "你有一条新任务", "请及时查看并处理任务")
		}
	} else {
		notifyTaskUsers(ctx, actorID, "task", taskID, taskID, append(append([]string{}, executors...), participants...),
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
		if err = assertTaskMemberUsersExist(ctx, tx, targetUserIDs, "下发对象不存在"); err != nil {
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
		notifyTaskUsers(ctx, actorID, "task", childID, childID, []string{targetUserIDs[index]},
			"task.dispatch:"+childID, "任务已下发给你", "请及时查看并处理任务")
	}
	return childIDs, nil
}

// normalizeDispatchTargets 校验下发对象数量、空值、重复与分配方式。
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

// Update 修改任务本体字段与内容区;状态流转不在这里。
func Update(ctx context.Context, actorID, actorName, taskID string, input UpdateInput) error {
	_, err := UpdateWithSync(ctx, actorID, actorName, taskID, input)
	return err
}

// UpdateWithSync 与 Update 相同,额外返回同步更新的直属 / 下级任务数。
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
		if nextReminderConfig != nil && !sameReminderConfig(*nextReminderConfig, previousReminderConfig) {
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
		if synced, err = syncChildrenFromParent(ctx, tx, actorID, actorName, *record, taskSyncValues{
			Name: name, Description: nextDescription, DueAt: nextDueAt,
			Priority: nextPriority, Payload: nextPayloadValue, Reminders: nextReminderConfig,
		}, payloadChanged, now); err != nil {
			return err
		}
		nextTask := record.Entity
		nextTask.DueAt = nextDueAt
		nextTask.Payload = nextPayloadValue
		executorConfigChanged := nextReminderConfig != nil &&
			!sameReminderConfig(nextReminderConfig.Executor, previousReminderConfig.Executor)
		nodeConfigChanged := nextReminderConfig != nil &&
			!sameReminderConfig(nextReminderConfig.Node, previousReminderConfig.Node)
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

// Attach 只维护任务附件,其余内容与状态图快照保持不变。
func Attach(ctx context.Context, actorID, actorName, taskID string, input AttachInput) error {
	_, err := AttachWithSync(ctx, actorID, actorName, taskID, input)
	return err
}

// AttachWithSync 与 Attach 相同,额外返回同步更新的直属 / 下级任务数。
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
		if input.HasExpected && !sameTaskStrings(current.Attachments, input.Expected) {
			return gerror.NewCode(consts.CodeConflict, "附件已被修改，请刷新后重试")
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
// 不同步 status / workflow / executor / members / report / reminders。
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
	for _, record := range records {
		child := taskRecord{}
		if err = record.Struct(&child.Entity); err != nil {
			return synced, err
		}
		if value := record[cols.Priority]; value != nil && !value.IsNil() {
			priority := value.Int()
			child.Priority = &priority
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

		childPayloadChanged := false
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
				childPayloadChanged = true
				changedFields = append(changedFields, "payload")
			}
		}
		childReminderChanged := false
		if next.Reminders != nil {
			oldParentConfig := reminderConfigOfPayload(parent.Entity.Payload)
			childConfig := reminderConfigOfPayload(child.Entity.Payload)
			if sameReminderConfig(childConfig, oldParentConfig) {
				merged, mergeErr := mergePayloadReminders(childNext.Payload, *next.Reminders)
				if mergeErr != nil {
					return synced, mergeErr
				}
				data[cols.Payload] = merged
				childNext.Payload = merged
				childNext.Reminders = next.Reminders
				childPayloadChanged = true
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
		if childPayloadChanged {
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
			ctx, tx, actorID, actorName, child, childNext, childPayloadChanged, now,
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
func mergeInheritedPayload(previousRaw, nextRaw, childRaw string) (string, bool, error) {
	previous := taskContentOf(previousRaw)
	nextContent := taskContentOf(nextRaw)
	childContent := taskContentOf(childRaw)

	previousLinks := make(map[string]bool, len(previous.Links))
	for _, link := range previous.Links {
		previousLinks[link.URL] = true
	}
	seenLinks := make(map[string]bool, len(nextContent.Links)+len(childContent.Links))
	links := make([]LinkBlock, 0, len(nextContent.Links)+len(childContent.Links))
	for _, link := range nextContent.Links {
		if seenLinks[link.URL] {
			continue
		}
		seenLinks[link.URL] = true
		links = append(links, LinkBlock{Kind: "link", URL: link.URL})
	}
	for _, link := range childContent.Links {
		if previousLinks[link.URL] || seenLinks[link.URL] {
			continue
		}
		seenLinks[link.URL] = true
		links = append(links, LinkBlock{Kind: "link", URL: link.URL})
	}

	previousAttachments := make(map[string]bool, len(previous.Attachments))
	for _, fileID := range previous.Attachments {
		previousAttachments[fileID] = true
	}
	seenAttachments := make(map[string]bool, len(nextContent.Attachments)+len(childContent.Attachments))
	attachments := make([]string, 0, len(nextContent.Attachments)+len(childContent.Attachments))
	for _, fileID := range nextContent.Attachments {
		if seenAttachments[fileID] {
			continue
		}
		seenAttachments[fileID] = true
		attachments = append(attachments, fileID)
	}
	for _, fileID := range childContent.Attachments {
		if previousAttachments[fileID] || seenAttachments[fileID] {
			continue
		}
		seenAttachments[fileID] = true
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

func sameTaskPriority(left, right *int) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

// Remove 软删任务及其后代,清理附件引用并逐条写删除日志。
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

		subtree := []taskRecord{*locked}
		seen := map[string]bool{locked.Entity.Id: true}
		frontier := []string{locked.Entity.Id}
		for len(frontier) > 0 {
			records, err := dao.TcTask.Ctx(ctx).TX(tx).
				WhereIn(cols.ParentId, frontier).WhereNull(cols.DeletedAt).
				OrderAsc(cols.Id).LockUpdate().All()
			if err != nil {
				return err
			}
			next := make([]string, 0, len(records))
			for _, descendant := range records {
				row := taskRecord{}
				if err = descendant.Struct(&row.Entity); err != nil {
					return err
				}
				if seen[row.Entity.Id] {
					continue
				}
				if value := descendant[cols.Priority]; value != nil && !value.IsNil() {
					priority := value.Int()
					row.Priority = &priority
				}
				seen[row.Entity.Id] = true
				subtree = append(subtree, row)
				next = append(next, row.Entity.Id)
			}
			frontier = next
		}

		idsValue := make([]string, 0, len(subtree))
		for _, row := range subtree {
			idsValue = append(idsValue, row.Entity.Id)
		}
		now := gtime.Now()
		actionCols := dao.TcAction.Columns()
		actionRecords, err := dao.TcAction.Ctx(ctx).TX(tx).
			WhereIn(actionCols.TaskId, idsValue).
			WhereIn(actionCols.ActionStatus, []string{"active", "queued"}).
			WhereNull(actionCols.DeletedAt).
			Fields(actionCols.Id).All()
		if err != nil {
			return err
		}
		actionIDs := make([]string, 0, len(actionRecords))
		for _, record := range actionRecords {
			actionIDs = append(actionIDs, record[actionCols.Id].String())
		}
		if len(actionIDs) > 0 {
			if _, err = dao.TcAction.Ctx(ctx).TX(tx).
				WhereIn(actionCols.Id, actionIDs).
				WhereIn(actionCols.ActionStatus, []string{"active", "queued"}).
				Data(do.TcAction{ActionStatus: "cancelled", UpdatedAt: now, UpdatedBy: actorID}).
				Update(); err != nil {
				return err
			}
			if err = noticesvc.CancelPendingBySource(ctx, tx, "task_action", actionIDs); err != nil {
				return err
			}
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
	row := &taskRecord{}
	if err = record.Struct(&row.Entity); err != nil {
		return nil, err
	}
	if value := record[cols.Priority]; value != nil && !value.IsNil() {
		priority := value.Int()
		row.Priority = &priority
	}
	return row, nil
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
func syncTaskAttachmentRefs(
	ctx context.Context, tx gdb.TX, taskID string, fileIDs []string, actorID string, now *gtime.Time,
) error {
	return syncAttachmentRefs(ctx, tx, taskID, "task", taskID, fileIDs, actorID, now)
}

// syncAttachmentRefs 按来源(任务 / 评论)同步附件引用;唯一键冲突时复用旧行。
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
		Where(cols.FileStatus, 1).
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

func decodeTaskWorkflowSnapshot(raw string) (Workflow, error) {
	var snapshot Workflow
	if strings.TrimSpace(raw) == "" || json.Unmarshal([]byte(raw), &snapshot) != nil {
		return Workflow{}, gerror.NewCode(consts.CodeBadRequest, "流程模板内容不正确")
	}
	initial := strings.TrimSpace(snapshot.Initial)
	if initial == "" {
		return Workflow{}, gerror.NewCode(consts.CodeBadRequest, "流程模板缺少初始状态")
	}
	for _, status := range snapshot.Statuses {
		if status.Value == initial {
			snapshot.Initial = initial
			return snapshot, nil
		}
	}
	return Workflow{}, gerror.NewCodef(consts.CodeBadRequest, "初始态「%s」不在状态集合里", initial)
}

func taskStatusTerminal(snapshot Workflow, value string) bool {
	for _, status := range snapshot.Statuses {
		if status.Value == value {
			return status.Terminal
		}
	}
	return false
}

func buildTaskPayload(workflowRaw string, content ContentInput) (string, error) {
	fields := map[string]json.RawMessage{}
	if strings.TrimSpace(workflowRaw) != "" {
		if !json.Valid([]byte(workflowRaw)) {
			return "", gerror.NewCode(consts.CodeBadRequest, "流程模板内容不正确")
		}
		fields["workflow"] = json.RawMessage(workflowRaw)
	}
	return marshalPayloadFields(fields, content)
}

func mergePayloadContent(raw string, content ContentInput) (string, error) {
	fields := map[string]json.RawMessage{}
	if strings.TrimSpace(raw) != "" {
		if json.Unmarshal([]byte(raw), &fields) != nil {
			return "", gerror.NewCode(consts.CodeBadRequest, "任务内容格式不正确")
		}
	}
	return marshalPayloadFields(fields, content)
}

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

func taskContentOf(raw string) ContentInput {
	payload := parsePayload(raw)
	links := make([]LinkBlock, 0, len(payload.Links))
	for _, link := range payload.Links {
		links = append(links, LinkBlock{Kind: "link", URL: link.URL})
	}
	return ContentInput{Links: links, Attachments: payload.Attachments}
}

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

func taskContentEqual(left, right ContentInput) bool {
	if len(left.Links) != len(right.Links) || len(left.Attachments) != len(right.Attachments) {
		return false
	}
	for index := range left.Links {
		if left.Links[index].URL != right.Links[index].URL {
			return false
		}
	}
	return sameTaskStrings(left.Attachments, right.Attachments)
}

func sameTaskStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func sameTaskTime(left, right *gtime.Time) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Time.Equal(right.Time)
}

func taskTimeText(value *gtime.Time) any {
	if value == nil {
		return nil
	}
	return value.Time.Format(time.RFC3339)
}

func taskTextOrNil(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func taskLogField(key string, from, to any) map[string]any {
	return map[string]any{"key": key, "from": from, "to": to}
}

func truncateTaskActorName(value string, max int) string {
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	return string([]rune(value)[:max])
}
