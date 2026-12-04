package task

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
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
)

const (
	maxReportTemplateNameLength = 255
	reportConflictMessage       = "填报已被修改，请刷新后重试"
)

// ReportTemplateRow 是填报模板列表项。
type ReportTemplateRow struct {
	Id        string          `json:"id"`
	Name      string          `json:"name"`
	Payload   json.RawMessage `json:"payload"`
	Shared    bool            `json:"shared"`
	CreatorId string          `json:"creatorId"`
	CanManage bool            `json:"canManage"`
	CreatedAt *gtime.Time     `json:"createdAt"`
	UpdatedAt *gtime.Time     `json:"updatedAt"`
}

// ReportTemplateInput 是新建模板入参。
type ReportTemplateInput struct {
	Name    string
	Payload json.RawMessage
	Shared  bool
}

// ReportTemplateUpdateInput 是修改模板入参;nil 表示该字段不动。
type ReportTemplateUpdateInput struct {
	Name    *string
	Payload json.RawMessage
	Shared  *bool
}

// ReportRow 是 tc_task_report 的公开投影。
type ReportRow struct {
	Id        string          `json:"id"`
	TaskId    string          `json:"taskId"`
	Draft     json.RawMessage `json:"draft"`
	Synced    json.RawMessage `json:"synced"`
	Revision  int             `json:"revision"`
	CreatedAt *gtime.Time     `json:"createdAt"`
	UpdatedAt *gtime.Time     `json:"updatedAt"`
}

// ReportTemplateRef 是任务绑定的结构快照。
type ReportTemplateRef struct {
	Id     string          `json:"id"`
	Schema json.RawMessage `json:"schema"`
}

// ReportChild 是直属子任务已提交的填报。
type ReportChild struct {
	TaskId       string              `json:"taskId"`
	Name         string              `json:"name"`
	ExecutorName *string             `json:"executorName"`
	Payload      json.RawMessage     `json:"payload"`
	Submitted    bool                `json:"submitted"`
	Filter       []reportspec.Filter `json:"filter"`
}

// ReportComposedRow 是父级最终视图中的一行。
type ReportComposedRow struct {
	Row       map[string]any `json:"row"`
	Owner     *string        `json:"owner"`
	OwnerName string         `json:"ownerName"`
	Status    string         `json:"status"`
}

// ReportExcelSource 是 Excel 汇总的来源文件。
type ReportExcelSource struct {
	TaskId    string `json:"taskId"`
	OwnerName string `json:"ownerName"`
	FileId    string `json:"fileId"`
	Submitted bool   `json:"submitted"`
}

// TaskReportData 是 reportGet 的完整结果。
type TaskReportData struct {
	Report             ReportRow           `json:"report"`
	Template           ReportTemplateRef   `json:"template"`
	Files              []DetailAttachment  `json:"files"`
	CanEdit            bool                `json:"canEdit"`
	CanSubmitToParent  bool                `json:"canSubmitToParent"`
	SyncedChildren     []ReportChild       `json:"syncedChildren"`
	ParentParticipates bool                `json:"parentParticipates"`
	Composed           []ReportComposedRow `json:"composed"`
	HasChildren        bool                `json:"hasChildren"`
	AllocationRows     []map[string]any    `json:"allocationRows"`
	ExcelSources       []ReportExcelSource `json:"excelSources"`
}

// ReportDraftInput 是保存草稿入参。
type ReportDraftInput struct {
	Revision int
	Draft    json.RawMessage
}

// ReportSubmitResult 是提交给父任务的结果。
type ReportSubmitResult struct {
	Pushed   int
	SyncedAt *gtime.Time
}

// ReportCreateInput 是建任务时绑定填报模板的入参。
type ReportCreateInput struct {
	ReportId string
	Filter   []reportspec.Filter
	Rows     json.RawMessage
}

// ListReportTemplates 返回当前用户可见的模板:分享的、自己创建的,管理员全量。
func ListReportTemplates(ctx context.Context, userID string) ([]ReportTemplateRow, error) {
	admin, err := IsAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	cols := dao.TcReportTemplate.Columns()
	query := dao.TcReportTemplate.Ctx(ctx).WhereNull(cols.DeletedAt)
	if !admin {
		query = query.Where(
			"("+cols.Shared+" = 1 OR "+cols.CreatorId+" = ?)", userID,
		)
	}
	records, err := query.OrderDesc(cols.CreatedAt).OrderDesc(cols.Id).All()
	if err != nil {
		return nil, err
	}
	rows := make([]ReportTemplateRow, 0, len(records))
	for _, record := range records {
		var template entity.TcReportTemplate
		if err = record.Struct(&template); err != nil {
			return nil, err
		}
		rows = append(rows, reportTemplateRowOf(template, admin, userID))
	}
	return rows, nil
}

// CreateReportTemplate 新建模板;Excel 配置先校验确认文件与目标工作表。
func CreateReportTemplate(
	ctx context.Context, actorID string, input ReportTemplateInput,
) (string, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxReportTemplateNameLength {
		return "", gerror.NewCode(consts.CodeBadRequest, "模板名称不能为空且不能超过 255 个字符")
	}
	schema, err := reportspec.Parse(input.Payload)
	if err != nil {
		return "", gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	if err = validateExcelTemplateWorkbook(ctx, actorID, schema, nil); err != nil {
		return "", err
	}
	id := ids.New()
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err = assertReportTemplateFile(ctx, tx, actorID, schema, nil); err != nil {
			return err
		}
		now := gtime.Now()
		_, err = dao.TcReportTemplate.Ctx(ctx).TX(tx).Data(do.TcReportTemplate{
			Id: id, Name: name, CreatorId: actorID, Payload: string(input.Payload),
			Shared: boolInt(input.Shared), Status: 1,
			CreatedBy: actorID, UpdatedBy: actorID, CreatedAt: now, UpdatedAt: now,
		}).Insert()
		return err
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

// UpdateReportTemplate 修改模板;只有创建人或管理员可以操作。
func UpdateReportTemplate(
	ctx context.Context, actorID, templateID string, input ReportTemplateUpdateInput,
) error {
	schema, err := reportspec.Parse(input.Payload)
	if err != nil {
		return gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	if err = validateExcelTemplateWorkbook(
		ctx, actorID, schema, existingReportTemplateFileIDs(ctx, templateID),
	); err != nil {
		return err
	}
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		template, err := lockReportTemplate(ctx, tx, templateID, actorID, "发布")
		if err != nil {
			return err
		}
		if input.Name != nil {
			name := strings.TrimSpace(*input.Name)
			if name == "" || utf8.RuneCountInString(name) > maxReportTemplateNameLength {
				return gerror.NewCode(consts.CodeBadRequest, "模板名称不能为空且不能超过 255 个字符")
			}
		}
		oldSchema, _ := reportspec.Parse([]byte(template.Payload))
		if oldSchema == nil {
			oldSchema = &reportspec.Schema{}
		}
		existing := make([]string, 0)
		if oldSchema.Excel != nil {
			existing = append(existing, oldSchema.Excel.TemplateFileId)
		}
		if err = assertReportTemplateFile(ctx, tx, actorID, schema, existing); err != nil {
			return err
		}
		cols := dao.TcReportTemplate.Columns()
		data := gdb.Map{
			cols.Payload: string(input.Payload), cols.UpdatedAt: gtime.Now(), cols.UpdatedBy: actorID,
		}
		if input.Name != nil {
			data[cols.Name] = strings.TrimSpace(*input.Name)
		}
		if input.Shared != nil {
			data[cols.Shared] = boolInt(*input.Shared)
		}
		_, err = dao.TcReportTemplate.Ctx(ctx).TX(tx).Where(cols.Id, templateID).Data(data).Update()
		return err
	})
}

// RemoveReportTemplate 软删模板;历史任务仍可读取结构快照。
func RemoveReportTemplate(ctx context.Context, actorID, templateID string) error {
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := lockReportTemplate(ctx, tx, templateID, actorID, "删除"); err != nil {
			return err
		}
		cols := dao.TcReportTemplate.Columns()
		now := gtime.Now()
		_, err := dao.TcReportTemplate.Ctx(ctx).TX(tx).Where(cols.Id, templateID).Data(gdb.Map{
			cols.DeletedAt: now, cols.UpdatedAt: now, cols.UpdatedBy: actorID,
		}).Update()
		return err
	})
}

func reportTemplateRowOf(row entity.TcReportTemplate, admin bool, userID string) ReportTemplateRow {
	return ReportTemplateRow{
		Id: row.Id, Name: row.Name, Payload: rawJSONMessage(row.Payload),
		Shared: row.Shared != 0, CreatorId: row.CreatorId,
		CanManage: admin || row.CreatorId == userID,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func lockReportTemplate(
	ctx context.Context, tx gdb.TX, templateID, actorID, action string,
) (*entity.TcReportTemplate, error) {
	cols := dao.TcReportTemplate.Columns()
	record, err := dao.TcReportTemplate.Ctx(ctx).TX(tx).
		Where(cols.Id, templateID).WhereNull(cols.DeletedAt).LockUpdate().One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "模板不存在")
	}
	var template entity.TcReportTemplate
	if err = record.Struct(&template); err != nil {
		return nil, err
	}
	admin, err := IsAdmin(ctx, actorID)
	if err != nil {
		return nil, err
	}
	if template.CreatorId != actorID && !admin {
		return nil, gerror.NewCodef(consts.CodeForbidden, "只有模板创建人或管理员可以%s", action)
	}
	return &template, nil
}

func assertReportTemplateFile(
	ctx context.Context, tx gdb.TX, actorID string, schema *reportspec.Schema, existing []string,
) error {
	if schema == nil || schema.Kind != reportspec.KindExcel {
		return nil
	}
	if schema.Excel == nil {
		return gerror.NewCode(consts.CodeBadRequest, "Excel 填报配置无效")
	}
	return assertTaskAttachments(ctx, tx, []string{schema.Excel.TemplateFileId}, existing, actorID)
}

// GetTaskReport 读取任务填报视图;任务没有填报时返回 nil。
func GetTaskReport(ctx context.Context, userID, taskID string) (*TaskReportData, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	readable, err := CanRead(ctx, task.Entity.Id, task.Entity.CreatorId, task.Entity.ExecutorId, userID)
	if err != nil {
		return nil, err
	}
	if !readable {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权查看填报")
	}
	record, err := loadTaskReportRow(ctx, taskID, nil, false)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, nil
	}
	binding, schema, schemaRaw, err := taskReportBindingAndSchema(ctx, nil, task)
	if err != nil {
		return nil, err
	}
	submitted, err := submittedChildrenOf(ctx, nil, task.Entity.Id)
	if err != nil {
		return nil, err
	}
	parentParticipates := submitted.HasChildren && binding.ParentParticipates
	composed, err := composedReportRows(
		schema, rawJSONValue(record.Draft), submitted.Children, parentParticipates, submitted.HasChildren,
	)
	if err != nil {
		return nil, err
	}
	ownDraft := rawJSONValue(record.Draft)
	excelSources := make([]ReportExcelSource, 0)
	if schema.Kind == reportspec.KindExcel {
		excelSources = reportExcelSourcesOf(
			task.Entity.Id, ownDraft, submitted.Children, parentParticipates, submitted.HasChildren,
		)
	}
	files, err := reportFilesOf(ctx, reportFamilyFileIDs(schema, ownDraft, submitted.Children, excelSources))
	if err != nil {
		return nil, err
	}
	allocationRows := make([]map[string]any, 0)
	if schema.Kind == reportspec.KindTable {
		allocationRows = reportspec.RowsOf(schema, ownDraft)
	}
	return &TaskReportData{
		Report:             *record,
		Template:           ReportTemplateRef{Id: binding.ReportId, Schema: schemaRaw},
		Files:              files,
		CanEdit:            canEditReport(task, userID),
		CanSubmitToParent:  task.Entity.ParentId != "",
		SyncedChildren:     submitted.SubmittedChildren(),
		ParentParticipates: parentParticipates,
		Composed:           composed,
		HasChildren:        submitted.HasChildren,
		AllocationRows:     allocationRows,
		ExcelSources:       excelSources,
	}, nil
}

// SaveTaskReportDraft 保存工作稿;revision 是乐观锁,字段级校验与附件归属都在这里。
func SaveTaskReportDraft(
	ctx context.Context, actorID, taskID string, input ReportDraftInput,
) (int, error) {
	if len(input.Draft) > reportspec.MAX_REPORT_BYTES {
		return 0, gerror.NewCode(consts.CodeBadRequest, "填报数据过大")
	}
	if len(strings.TrimSpace(string(input.Draft))) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "填报格式无效")
	}
	var draftValue any
	if json.Unmarshal(input.Draft, &draftValue) == nil {
		if err := validateExcelDraftFile(ctx, actorID, taskID, draftValue); err != nil {
			return 0, err
		}
	}
	nextRevision := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		if !canEditReport(task, actorID) {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建人或当前执行人可以填写")
		}
		record, err := loadTaskReportRow(ctx, taskID, tx, true)
		if err != nil {
			return err
		}
		if record == nil {
			return gerror.NewCode(consts.CodeNotFound, "任务没有填报")
		}
		if record.Revision != input.Revision {
			return gerror.NewCode(consts.CodeConflict, reportConflictMessage)
		}
		_, schema, _, err := taskReportBindingAndSchema(ctx, tx, task)
		if err != nil {
			return err
		}
		value, err := decodeReportDraft(input.Draft)
		if err != nil {
			return err
		}
		now := gtime.Now()
		next := any(nil)
		if schema.Kind == reportspec.KindExcel {
			next, err = excelDraftOf(ctx, tx, actorID, schema, rawJSONValue(record.Draft), value)
			if err != nil {
				return err
			}
		} else {
			rows, rowsErr := reportDraftRows(schema, value)
			if rowsErr != nil {
				return rowsErr
			}
			issues := make([]reportspec.Issue, 0)
			if !(schema.Kind == reportspec.KindTable && len(rows) == 0) {
				issues = reportspec.ValidateValue(schema, value)
			}
			if len(issues) > 0 {
				return gerror.NewCodef(consts.CodeBadRequest, "填报数据无效: %s", issues[0].Message)
			}
			if err = assertTaskAttachments(
				ctx, tx,
				reportspec.AttachmentIDs(schema, rows),
				reportspec.AttachmentIDs(schema, reportspec.RowsOf(schema, rawJSONValue(record.Draft))),
				actorID,
			); err != nil {
				return err
			}
			if err = assertReadOnlyReportFields(schema, rows); err != nil {
				return err
			}
			if schema.Kind == reportspec.KindTable {
				next = rows
			} else if len(rows) > 0 {
				next = rows[0]
			} else {
				next = map[string]any{}
			}
		}
		body, err := json.Marshal(next)
		if err != nil {
			return err
		}
		nextRevision = record.Revision + 1
		cols := dao.TcTaskReport.Columns()
		_, err = dao.TcTaskReport.Ctx(ctx).TX(tx).Where(cols.Id, record.Id).Data(gdb.Map{
			cols.Draft: body, cols.Revision: nextRevision,
			cols.UpdatedAt: now, cols.UpdatedBy: actorID,
		}).Update()
		if err != nil {
			return err
		}
		return syncReportAttachmentRefs(ctx, tx, taskID, "report_draft", schema, next, actorID, now)
	})
	if err != nil {
		return 0, err
	}
	return nextRevision, nil
}

// SetTaskReportParentParticipation 设置父任务是否参与汇总。
func SetTaskReportParentParticipation(
	ctx context.Context, actorID, taskID string, enabled bool,
) (bool, error) {
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		hasChildren, err := hasChildTasks(ctx, tx, taskID)
		if err != nil {
			return err
		}
		if !hasChildren {
			return gerror.NewCode(consts.CodeBadRequest, "只有包含子任务的父任务可以设置参与状态")
		}
		if !canEditReport(task, actorID) {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建人或当前执行人可以修改")
		}
		binding := parsePayload(task.Entity.Payload).Report
		if binding == nil {
			return gerror.NewCode(consts.CodeBadRequest, "任务没有填报配置")
		}
		payload, err := updateTaskReportPayload(task.Entity.Payload, map[string]any{
			"parentParticipates": enabled,
		})
		if err != nil {
			return err
		}
		cols := dao.TcTask.Columns()
		now := gtime.Now()
		_, err = dao.TcTask.Ctx(ctx).TX(tx).Where(cols.Id, taskID).Data(gdb.Map{
			cols.Payload: payload, cols.UpdatedAt: now, cols.UpdatedBy: actorID,
		}).Update()
		return err
	})
	if err != nil {
		return false, err
	}
	return enabled, nil
}

// ClearTaskParentDraft 清空父任务本级填报并关闭参与汇总。
func ClearTaskParentDraft(
	ctx context.Context, actorID, taskID string, revision int,
) (int, bool, error) {
	nextRevision := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		hasChildren, err := hasChildTasks(ctx, tx, taskID)
		if err != nil {
			return err
		}
		if !hasChildren {
			return gerror.NewCode(consts.CodeBadRequest, "只有包含子任务的父任务可以清空本级填报")
		}
		if !canEditReport(task, actorID) {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建人或当前执行人可以清空")
		}
		record, err := loadTaskReportRow(ctx, taskID, tx, true)
		if err != nil {
			return err
		}
		if record == nil {
			return gerror.NewCode(consts.CodeNotFound, "任务没有填报")
		}
		if record.Revision != revision {
			return gerror.NewCode(consts.CodeConflict, reportConflictMessage)
		}
		_, schema, _, err := taskReportBindingAndSchema(ctx, tx, task)
		if err != nil {
			return err
		}
		binding := parsePayload(task.Entity.Payload).Report
		if binding == nil {
			return gerror.NewCode(consts.CodeBadRequest, "任务没有填报配置")
		}
		var empty any
		switch schema.Kind {
		case reportspec.KindTable:
			empty = []map[string]any{}
		case reportspec.KindExcel:
			empty = map[string]any{"fileId": nil}
		default:
			empty = map[string]any{}
		}
		body, err := json.Marshal(empty)
		if err != nil {
			return err
		}
		now := gtime.Now()
		nextRevision = record.Revision + 1
		reportCols := dao.TcTaskReport.Columns()
		if _, err = dao.TcTaskReport.Ctx(ctx).TX(tx).Where(reportCols.Id, record.Id).Data(gdb.Map{
			reportCols.Draft: body, reportCols.Revision: nextRevision,
			reportCols.UpdatedAt: now, reportCols.UpdatedBy: actorID,
		}).Update(); err != nil {
			return err
		}
		if err = syncReportAttachmentRefs(ctx, tx, taskID, "report_draft", schema, empty, actorID, now); err != nil {
			return err
		}
		payload, err := updateTaskReportPayload(task.Entity.Payload, map[string]any{
			"parentParticipates": false,
		})
		if err != nil {
			return err
		}
		taskCols := dao.TcTask.Columns()
		_, err = dao.TcTask.Ctx(ctx).TX(tx).Where(taskCols.Id, taskID).Data(gdb.Map{
			taskCols.Payload: payload, taskCols.UpdatedAt: now, taskCols.UpdatedBy: actorID,
		}).Update()
		return err
	})
	if err != nil {
		return 0, false, err
	}
	return nextRevision, false, nil
}

// SubmitTaskReportToParent 把本级 + 直属子任务已提交版本组合后写入 synced。
func SubmitTaskReportToParent(
	ctx context.Context, actorID, actorName, taskID string,
) (*ReportSubmitResult, error) {
	result := &ReportSubmitResult{}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		if task.Entity.ParentId == "" {
			return gerror.NewCode(consts.CodeBadRequest, "只有子任务可以提交")
		}
		if !canEditReport(task, actorID) {
			return gerror.NewCode(consts.CodeForbidden, "只有任务创建人或当前执行人可以提交")
		}
		_, schema, _, err := taskReportBindingAndSchema(ctx, tx, task)
		if err != nil {
			return err
		}
		record, err := loadTaskReportRow(ctx, taskID, tx, true)
		if err != nil {
			return err
		}
		if record == nil {
			return gerror.NewCode(consts.CodeNotFound, "任务没有填报")
		}
		children, err := submittedChildrenOf(ctx, tx, taskID)
		if err != nil {
			return err
		}
		ownDraft := rawJSONValue(record.Draft)
		participates := children.HasChildren && parsePayload(task.Entity.Payload).Report.ParentParticipates
		composed, err := composedReportRows(
			schema, ownDraft, children.Children, participates, children.HasChildren,
		)
		if err != nil {
			return err
		}
		now := gtime.Now()
		effective := any(ownDraft)
		pushed := 1
		switch schema.Kind {
		case reportspec.KindExcel:
			snapshot := reportExcelSnapshotOf(ownDraft, children.Children, participates, children.HasChildren)
			fileIDs, _ := snapshot["fileIds"].([]string)
			if len(fileIDs) == 0 {
				return gerror.NewCode(consts.CodeBadRequest, "请先上传 Excel 填报文件")
			}
			effective = snapshot
			pushed = len(fileIDs)
		case reportspec.KindTable:
			if children.HasChildren {
				effective = composedReportValueOf(composed, taskID, taskExecutorLabel(ctx, task))
			}
			pushed = len(reportspec.RowsOf(schema, effective))
		default:
			if children.HasChildren {
				effective = composedReportValueOf(composed, taskID, taskExecutorLabel(ctx, task))
				for _, entry := range composed {
					issues := reportspec.ValidateValue(schema, entry.Row)
					if len(issues) > 0 {
						return gerror.NewCode(consts.CodeBadRequest, issues[0].Message)
					}
				}
			}
		}
		body, err := json.Marshal(effective)
		if err != nil {
			return err
		}
		reportCols := dao.TcTaskReport.Columns()
		if _, err = dao.TcTaskReport.Ctx(ctx).TX(tx).Where(reportCols.Id, record.Id).Data(gdb.Map{
			reportCols.Synced: body, reportCols.UpdatedAt: now, reportCols.UpdatedBy: actorID,
		}).Update(); err != nil {
			return err
		}
		if err = syncReportAttachmentRefs(ctx, tx, taskID, "report_synced", schema, effective, actorID, now); err != nil {
			return err
		}
		summary := "提交表单填报给父任务"
		switch schema.Kind {
		case reportspec.KindTable:
			summary = fmt.Sprintf("提交 %d 行给父任务", pushed)
		case reportspec.KindExcel:
			summary = fmt.Sprintf("提交 %d 个工作簿给父任务", pushed)
		}
		if err = writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "report.submit", ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{
				"parentTaskId": task.Entity.ParentId, "pushed": pushed, "summary": summary,
			},
		}); err != nil {
			return err
		}
		result.Pushed = pushed
		result.SyncedAt = now
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

type submittedChildrenResult struct {
	HasChildren bool
	Children    []ReportChild
}

func (result submittedChildrenResult) SubmittedChildren() []ReportChild {
	rows := make([]ReportChild, 0)
	for _, child := range result.Children {
		if child.Submitted {
			rows = append(rows, child)
		}
	}
	return rows
}

func submittedChildrenOf(
	ctx context.Context, tx gdb.TX, taskID string,
) (*submittedChildrenResult, error) {
	cols := dao.TcTask.Columns()
	query := dao.TcTask.Ctx(ctx)
	if tx != nil {
		query = query.TX(tx)
	}
	records, err := query.
		Where(cols.ParentId, taskID).WhereNull(cols.DeletedAt).
		OrderAsc(cols.CreatedAt).OrderAsc(cols.Id).All()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return &submittedChildrenResult{Children: []ReportChild{}}, nil
	}
	children := make([]ReportChild, 0, len(records))
	childIDs := make([]string, 0, len(records))
	executorIDs := make([]string, 0, len(records))
	for _, record := range records {
		payload := parsePayload(record[cols.Payload].String())
		var filter []reportspec.Filter
		if payload.Report != nil {
			filter = payload.Report.Filter
		}
		children = append(children, ReportChild{
			TaskId: record[cols.Id].String(), Name: record[cols.Name].String(), Filter: filter,
		})
		childIDs = append(childIDs, record[cols.Id].String())
		executorIDs = append(executorIDs, record[cols.ExecutorId].String())
	}
	names, err := userNames(ctx, executorIDs)
	if err != nil {
		return nil, err
	}
	reportCols := dao.TcTaskReport.Columns()
	reportQuery := dao.TcTaskReport.Ctx(ctx)
	if tx != nil {
		reportQuery = reportQuery.TX(tx)
	}
	reportRecords, err := reportQuery.
		WhereIn(reportCols.TaskId, childIDs).WhereNull(reportCols.DeletedAt).
		Fields(reportCols.TaskId, reportCols.Synced).All()
	if err != nil {
		return nil, err
	}
	syncedByTask := make(map[string]json.RawMessage, len(reportRecords))
	for _, record := range reportRecords {
		syncedByTask[record[reportCols.TaskId].String()] = rawJSONMessage(record[reportCols.Synced].String())
	}
	for index := range children {
		children[index].ExecutorName = names[executorIDs[index]]
		payload := syncedByTask[children[index].TaskId]
		children[index].Payload = payload
		children[index].Submitted = payload != nil
	}
	return &submittedChildrenResult{HasChildren: true, Children: children}, nil
}

func taskReportBindingAndSchema(
	ctx context.Context, tx gdb.TX, task *taskRecord,
) (*ReportBinding, *reportspec.Schema, json.RawMessage, error) {
	binding := parsePayload(task.Entity.Payload).Report
	if binding == nil || strings.TrimSpace(binding.ReportId) == "" {
		return nil, nil, nil, gerror.NewCode(consts.CodeNotFound, "任务没有填报模板引用")
	}
	if schemaRaw := rawJSONMessage(string(binding.Schema)); schemaRaw != nil {
		schema, err := reportspec.Parse(schemaRaw)
		if err != nil {
			return nil, nil, nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
		}
		return binding, schema, schemaRaw, nil
	}
	cols := dao.TcReportTemplate.Columns()
	query := dao.TcReportTemplate.Ctx(ctx)
	if tx != nil {
		query = query.TX(tx)
	}
	record, err := query.Where(cols.Id, binding.ReportId).Fields(cols.Payload).One()
	if err != nil {
		return nil, nil, nil, err
	}
	if record.IsEmpty() {
		return nil, nil, nil, gerror.NewCode(consts.CodeNotFound, "填报模板不存在")
	}
	schemaRaw := rawJSONMessage(record[cols.Payload].String())
	schema, err := reportspec.Parse(schemaRaw)
	if err != nil {
		return nil, nil, nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	return binding, schema, schemaRaw, nil
}

func composedReportRows(
	schema *reportspec.Schema,
	ownDraft any,
	children []ReportChild,
	parentParticipates, hasChildren bool,
) ([]ReportComposedRow, error) {
	parentRows := make([]ReportComposedRow, 0)
	for _, row := range reportspec.RowsOf(schema, ownDraft) {
		parentRows = append(parentRows, ReportComposedRow{Row: row, OwnerName: "本任务", Status: "parent"})
	}
	if !hasChildren {
		return parentRows, nil
	}
	childRows := make([]ReportComposedRow, 0)
	for _, child := range children {
		payload := rawJSONValue(string(child.Payload))
		sources := reportSourcesOf(payload)
		ownerName := child.Name
		if child.ExecutorName != nil && *child.ExecutorName != "" {
			ownerName = *child.ExecutorName
		}
		for index, row := range reportspec.RowsOf(schema, payload) {
			owner := child.TaskId
			rowOwnerName := ownerName
			if index < len(sources) {
				if value, ok := sources[index]["owner"].(string); ok && value != "" {
					owner = value
				}
				if value, ok := sources[index]["ownerName"].(string); ok && value != "" {
					rowOwnerName = value
				}
			}
			ownerCopy := owner
			status := "pending"
			if child.Submitted {
				status = "submitted"
			}
			childRows = append(childRows, ReportComposedRow{
				Row: row, Owner: &ownerCopy, OwnerName: rowOwnerName, Status: status,
			})
		}
	}
	composed := childRows
	if parentParticipates {
		composed = append(parentRows, childRows...)
	}
	if len(composed) > reportspec.MAX_REPORT_ROWS {
		return nil, gerror.NewCode(consts.CodeBadRequest, "层级汇总数据超过上限，请分批下发或减少填报记录")
	}
	body, err := json.Marshal(composed)
	if err != nil {
		return nil, err
	}
	if len(body) > reportspec.MAX_REPORT_BYTES {
		return nil, gerror.NewCode(consts.CodeBadRequest, "层级汇总数据超过上限，请分批下发或减少填报记录")
	}
	return composed, nil
}

func reportSourcesOf(payload any) []map[string]any {
	record, ok := payload.(map[string]any)
	if !ok {
		return nil
	}
	values, ok := record["__sources"].([]any)
	if !ok {
		return nil
	}
	sources := make([]map[string]any, 0, len(values))
	for _, value := range values {
		if source, ok := value.(map[string]any); ok {
			sources = append(sources, source)
		}
	}
	return sources
}

func composedReportValueOf(rows []ReportComposedRow, taskID, ownerName string) map[string]any {
	records := make([]any, 0, len(rows))
	sources := make([]any, 0, len(rows))
	for _, entry := range rows {
		records = append(records, entry.Row)
		owner := taskID
		name := ownerName
		if entry.Owner != nil {
			owner = *entry.Owner
			name = entry.OwnerName
		}
		sources = append(sources, map[string]any{"owner": owner, "ownerName": name})
	}
	return map[string]any{"__records": records, "__sources": sources}
}

func reportExcelSourcesOf(
	taskID string, ownDraft any, children []ReportChild, parentParticipates, hasChildren bool,
) []ReportExcelSource {
	sources := make([]ReportExcelSource, 0)
	ownFileID := excelFileIDOf(ownDraft)
	if !hasChildren {
		if ownFileID != "" {
			sources = append(sources, ReportExcelSource{
				TaskId: taskID, OwnerName: "本任务", FileId: ownFileID, Submitted: true,
			})
		}
		return sources
	}
	if parentParticipates && ownFileID != "" {
		sources = append(sources, ReportExcelSource{
			TaskId: taskID, OwnerName: "本任务", FileId: ownFileID, Submitted: true,
		})
	}
	for _, child := range children {
		ownerName := child.Name
		if child.ExecutorName != nil && *child.ExecutorName != "" {
			ownerName = *child.ExecutorName
		}
		for _, fileID := range excelFileIDsOf(rawJSONValue(string(child.Payload))) {
			sources = append(sources, ReportExcelSource{
				TaskId: child.TaskId, OwnerName: ownerName, FileId: fileID, Submitted: child.Submitted,
			})
		}
	}
	return sources
}

func reportExcelSnapshotOf(
	ownDraft any, children []ReportChild, parentParticipates, hasChildren bool,
) map[string]any {
	fileIDs := make([]string, 0)
	if hasChildren {
		if parentParticipates {
			fileIDs = append(fileIDs, excelFileIDsOf(ownDraft)...)
		}
		for _, child := range children {
			fileIDs = append(fileIDs, excelFileIDsOf(rawJSONValue(string(child.Payload)))...)
		}
	} else {
		fileIDs = append(fileIDs, excelFileIDsOf(ownDraft)...)
	}
	return map[string]any{"kind": "EXCEL_SNAPSHOT", "fileIds": uniqueStrings(fileIDs)}
}

func excelFileIDsOf(value any) []string {
	record, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	if values, ok := record["fileIds"].([]any); ok {
		ids := make([]string, 0, len(values))
		for _, value := range values {
			if fileID, ok := value.(string); ok {
				ids = append(ids, fileID)
			}
		}
		return ids
	}
	if fileID, ok := record["fileId"].(string); ok && fileID != "" {
		return []string{fileID}
	}
	return nil
}

func excelFileIDOf(value any) string {
	record, ok := value.(map[string]any)
	if !ok {
		return ""
	}
	fileID, _ := record["fileId"].(string)
	return fileID
}

func reportFamilyFileIDs(
	schema *reportspec.Schema,
	ownDraft any,
	children []ReportChild,
	excelSources []ReportExcelSource,
) []string {
	fileIDs := make([]string, 0)
	fileIDs = append(fileIDs, reportspec.AttachmentIDs(schema, reportspec.RowsOf(schema, ownDraft))...)
	for _, child := range children {
		payload := rawJSONValue(string(child.Payload))
		fileIDs = append(fileIDs, reportspec.AttachmentIDs(schema, reportspec.RowsOf(schema, payload))...)
	}
	if schema != nil && schema.Kind == reportspec.KindExcel && schema.Excel != nil {
		fileIDs = append(fileIDs, schema.Excel.TemplateFileId)
		fileIDs = append(fileIDs, excelFileIDOf(ownDraft))
	}
	for _, source := range excelSources {
		fileIDs = append(fileIDs, source.FileId)
	}
	return uniqueStrings(fileIDs)
}

func reportFilesOf(ctx context.Context, fileIDs []string) ([]DetailAttachment, error) {
	fileIDs = uniqueStrings(fileIDs)
	if len(fileIDs) == 0 {
		return []DetailAttachment{}, nil
	}
	cols := dao.SysFile.Columns()
	records, err := dao.SysFile.Ctx(ctx).
		WhereIn(cols.Id, fileIDs).
		Fields(cols.Id, cols.OriginName, cols.Size, cols.ContentType).All()
	if err != nil {
		return nil, err
	}
	byID := make(map[string]DetailAttachment, len(records))
	for _, record := range records {
		id := record[cols.Id].String()
		byID[id] = DetailAttachment{
			Id: id, Name: record[cols.OriginName].String(), Size: record[cols.Size].Int64(),
			ContentType: ptrString(record[cols.ContentType].String()),
		}
	}
	rows := make([]DetailAttachment, 0, len(fileIDs))
	for _, fileID := range fileIDs {
		if row, ok := byID[fileID]; ok {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func loadTaskReportRow(
	ctx context.Context, taskID string, tx gdb.TX, forUpdate bool,
) (*ReportRow, error) {
	cols := dao.TcTaskReport.Columns()
	query := dao.TcTaskReport.Ctx(ctx).Where(cols.TaskId, taskID).WhereNull(cols.DeletedAt)
	if tx != nil {
		query = query.TX(tx)
	}
	if forUpdate {
		query = query.LockUpdate()
	}
	record, err := query.One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	var row entity.TcTaskReport
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &ReportRow{
		Id: row.Id, TaskId: row.TaskId,
		Draft: rawJSONMessage(row.Draft), Synced: rawJSONMessage(row.Synced),
		Revision: row.Revision, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func decodeReportDraft(raw json.RawMessage) (any, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "填报格式无效")
	}
	return value, nil
}

func reportDraftRows(schema *reportspec.Schema, value any) ([]map[string]any, error) {
	switch schema.Kind {
	case reportspec.KindTable:
		values, ok := value.([]any)
		if !ok {
			return nil, gerror.NewCode(consts.CodeBadRequest, "填报格式无效")
		}
		if len(values) > reportspec.MAX_REPORT_ROWS {
			return nil, gerror.NewCode(consts.CodeBadRequest, "填报格式无效")
		}
		rows := make([]map[string]any, 0, len(values))
		for _, item := range values {
			row, ok := item.(map[string]any)
			if !ok {
				return nil, gerror.NewCode(consts.CodeBadRequest, "填报格式无效")
			}
			rows = append(rows, row)
		}
		return rows, nil
	default:
		row, ok := value.(map[string]any)
		if !ok {
			return nil, gerror.NewCode(consts.CodeBadRequest, "填报格式无效")
		}
		return []map[string]any{row}, nil
	}
}

func excelDraftOf(
	ctx context.Context, tx gdb.TX, actorID string,
	schema *reportspec.Schema, previous any, value any,
) (map[string]any, error) {
	record, ok := value.(map[string]any)
	if !ok {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 填报格式无效")
	}
	fileValue, exists := record["fileId"]
	if !exists {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 填报格式无效")
	}
	fileID := ""
	if fileValue != nil {
		text, ok := fileValue.(string)
		if !ok || text == "" || len(text) > reportspec.MaxFileIDLength {
			return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 填报格式无效")
		}
		fileID = text
	}
	if fileID != "" {
		existing := make([]string, 0)
		if previousID := excelFileIDOf(previous); previousID != "" {
			existing = append(existing, previousID)
		}
		if err := assertTaskAttachments(ctx, tx, []string{fileID}, existing, actorID); err != nil {
			return nil, err
		}
	}
	if schema.Excel == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "Excel 填报配置无效")
	}
	if fileID == "" {
		return map[string]any{"fileId": nil}, nil
	}
	return map[string]any{"fileId": fileID}, nil
}

func assertReadOnlyReportFields(schema *reportspec.Schema, rows []map[string]any) error {
	readOnly := make([]reportspec.Field, 0)
	for _, field := range schema.Fields {
		if field.ReadOnly {
			readOnly = append(readOnly, field)
		}
	}
	if len(readOnly) == 0 {
		return nil
	}
	for _, row := range rows {
		for _, field := range readOnly {
			expected := any(nil)
			if len(field.DefaultValue) > 0 {
				if err := json.Unmarshal(field.DefaultValue, &expected); err != nil {
					expected = nil
				}
			}
			if !sameReportJSON(row[field.Id], expected) {
				return gerror.NewCodef(consts.CodeBadRequest, "只读字段不可修改:%s", field.Label)
			}
		}
	}
	return nil
}

func sameReportJSON(left, right any) bool {
	leftBody, leftErr := json.Marshal(left)
	rightBody, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && string(leftBody) == string(rightBody)
}

func canEditReport(task *taskRecord, userID string) bool {
	if task == nil {
		return false
	}
	return task.Entity.CreatorId == userID || task.Entity.ExecutorId == userID
}

func hasChildTasks(ctx context.Context, tx gdb.TX, taskID string) (bool, error) {
	cols := dao.TcTask.Columns()
	query := dao.TcTask.Ctx(ctx)
	if tx != nil {
		query = query.TX(tx)
	}
	count, err := query.Where(cols.ParentId, taskID).WhereNull(cols.DeletedAt).Count()
	return count > 0, err
}

func taskExecutorLabel(ctx context.Context, task *taskRecord) string {
	if task.Entity.ExecutorId != "" {
		names, err := userNames(ctx, []string{task.Entity.ExecutorId})
		if err == nil {
			if name := names[task.Entity.ExecutorId]; name != nil && *name != "" {
				return *name
			}
		}
	}
	return task.Entity.Name
}

func updateTaskReportPayload(raw string, updates map[string]any) (string, error) {
	fields := map[string]json.RawMessage{}
	if strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &fields); err != nil {
			return "", gerror.NewCode(consts.CodeBadRequest, "任务内容格式不正确")
		}
	}
	report := map[string]json.RawMessage{}
	if value, ok := fields["report"]; ok && string(value) != "null" {
		if err := json.Unmarshal(value, &report); err != nil {
			return "", gerror.NewCode(consts.CodeBadRequest, "任务填报配置格式不正确")
		}
	}
	for key, value := range updates {
		body, err := json.Marshal(value)
		if err != nil {
			return "", err
		}
		report[key] = body
	}
	body, err := json.Marshal(report)
	if err != nil {
		return "", err
	}
	fields["report"] = body
	merged, err := json.Marshal(fields)
	if err != nil {
		return "", err
	}
	return string(merged), nil
}

func buildTaskPayloadWithReport(
	workflowRaw string, content ContentInput, binding *ReportBinding,
) (string, error) {
	fields := map[string]json.RawMessage{}
	if strings.TrimSpace(workflowRaw) != "" {
		if !json.Valid([]byte(workflowRaw)) {
			return "", gerror.NewCode(consts.CodeBadRequest, "流程模板内容不正确")
		}
		fields["workflow"] = json.RawMessage(workflowRaw)
	}
	if binding != nil {
		body, err := json.Marshal(binding)
		if err != nil {
			return "", err
		}
		fields["report"] = body
	}
	return marshalPayloadFields(fields, content)
}

func buildDispatchTaskPayload(
	parentRaw string, content ContentInput, binding *ReportBinding,
) (string, error) {
	fields := map[string]json.RawMessage{}
	if strings.TrimSpace(parentRaw) != "" {
		if err := json.Unmarshal([]byte(parentRaw), &fields); err != nil {
			return "", gerror.NewCode(consts.CodeBadRequest, "任务内容格式不正确")
		}
	}
	delete(fields, "report")
	if binding != nil {
		body, err := json.Marshal(binding)
		if err != nil {
			return "", err
		}
		fields["report"] = body
	}
	return marshalPayloadFields(fields, content)
}

func insertTaskReportDraft(
	ctx context.Context, tx gdb.TX, taskID string, draft any, actorID string, now *gtime.Time,
) error {
	body, err := json.Marshal(draft)
	if err != nil {
		return err
	}
	_, err = dao.TcTaskReport.Ctx(ctx).TX(tx).Data(do.TcTaskReport{
		Id: ids.New(), TaskId: taskID, Draft: string(body), Revision: 0, Status: 1,
		CreatedBy: actorID, UpdatedBy: actorID, CreatedAt: now, UpdatedAt: now,
	}).Insert()
	return err
}

type reportCreation struct {
	template       *ReportTemplateRef
	schema         *reportspec.Schema
	masterRows     []map[string]any
	reportFilter   []reportspec.Filter
	executorFilter map[string][]reportspec.Filter
}

func prepareTaskReportCreation(
	ctx context.Context, tx gdb.TX, actorID string,
	input *ReportCreateInput, executorFilters map[string][]reportspec.Filter,
) (*reportCreation, error) {
	if input == nil {
		return nil, nil
	}
	templateID := strings.TrimSpace(input.ReportId)
	if templateID == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "填报模板不能为空")
	}
	admin, err := IsAdmin(ctx, actorID)
	if err != nil {
		return nil, err
	}
	cols := dao.TcReportTemplate.Columns()
	record, err := dao.TcReportTemplate.Ctx(ctx).TX(tx).
		Where(cols.Id, templateID).WhereNull(cols.DeletedAt).LockUpdate().One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "填报模板已删除，无法用于新任务")
	}
	if record[cols.Shared].Int() != 1 &&
		record[cols.CreatorId].String() != actorID && !admin {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权使用该填报模板")
	}
	schemaRaw := rawJSONMessage(record[cols.Payload].String())
	schema, err := reportspec.Parse(schemaRaw)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	plan := &reportCreation{
		template: &ReportTemplateRef{Id: templateID, Schema: schemaRaw},
		schema:   schema, executorFilter: executorFilters,
	}
	plan.reportFilter = input.Filter
	filters := make([][]reportspec.Filter, 0, len(executorFilters)+1)
	if len(plan.reportFilter) > 0 {
		filters = append(filters, plan.reportFilter)
	}
	for _, filter := range executorFilters {
		if len(filter) > 0 {
			filters = append(filters, filter)
		}
	}
	if err = reportspec.ValidateFilters(schema, filters); err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	if len(input.Rows) > 0 && string(input.Rows) != "null" {
		var values []any
		if err := json.Unmarshal(input.Rows, &values); err != nil {
			return nil, gerror.NewCode(consts.CodeBadRequest, "填报数据格式无效")
		}
		if len(values) > 0 {
			if schema.Kind != reportspec.KindTable {
				return nil, gerror.NewCode(consts.CodeBadRequest, "数据规则只支持表格形式模板")
			}
			rows := make([]map[string]any, 0, len(values))
			for _, value := range values {
				row, ok := value.(map[string]any)
				if !ok {
					return nil, gerror.NewCode(consts.CodeBadRequest, "填报数据格式无效")
				}
				rows = append(rows, row)
			}
			issues := reportspec.ValidateValue(schema, values)
			if len(issues) > 0 {
				return nil, gerror.NewCodef(consts.CodeBadRequest, "填报数据无效:%s", issues[0].Message)
			}
			if err = assertTaskAttachments(
				ctx, tx, reportspec.AttachmentIDs(schema, rows), nil, actorID,
			); err != nil {
				return nil, err
			}
			plan.masterRows = rows
		}
	}
	return plan, nil
}

func (plan *reportCreation) filterOf(executorID string) []reportspec.Filter {
	if plan == nil {
		return nil
	}
	if filter, ok := plan.executorFilter[executorID]; ok {
		return filter
	}
	return plan.reportFilter
}

func (plan *reportCreation) draftOf(executorID string) any {
	if plan == nil {
		return nil
	}
	if plan.schema.Kind != reportspec.KindTable {
		return reportspec.DefaultDraftOf(plan.schema)
	}
	return reportspec.FilterRows(plan.masterRows, plan.filterOf(executorID))
}

func (plan *reportCreation) parentDraft() any {
	if plan == nil {
		return nil
	}
	if plan.schema.Kind != reportspec.KindTable {
		return reportspec.DefaultDraftOf(plan.schema)
	}
	rows := make([]map[string]any, len(plan.masterRows))
	copy(rows, plan.masterRows)
	return rows
}

func (plan *reportCreation) bindingOf(executorID string) *ReportBinding {
	if plan == nil || plan.template == nil {
		return nil
	}
	return &ReportBinding{
		ReportId: plan.template.Id, Schema: plan.template.Schema,
		Filter: plan.filterOf(executorID),
	}
}

func (plan *reportCreation) parentBinding() *ReportBinding {
	if plan == nil || plan.template == nil {
		return nil
	}
	return &ReportBinding{
		ReportId: plan.template.Id, Schema: plan.template.Schema, ParentParticipates: false,
	}
}

func (plan *reportCreation) assertDisjointRows(executors []string) error {
	if plan == nil || plan.schema.Kind != reportspec.KindTable || len(executors) < 2 {
		return nil
	}
	for _, row := range plan.masterRows {
		matches := 0
		for _, executorID := range executors {
			if reportspec.RowMatchesFilter(row, plan.filterOf(executorID)) {
				matches++
			}
		}
		if matches > 1 {
			return gerror.NewCode(consts.CodeBadRequest, "一条填报记录不能分派给多个子任务")
		}
	}
	return nil
}

func parseReportFilterRaw(raw json.RawMessage) ([]reportspec.Filter, error) {
	if len(strings.TrimSpace(string(raw))) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var filters []reportspec.Filter
	if err := json.Unmarshal(raw, &filters); err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "数据范围格式无效")
	}
	return filters, nil
}

func parseExecutorReportFilters(
	members []MemberInput, creatorID string,
) (map[string][]reportspec.Filter, error) {
	filters := make(map[string][]reportspec.Filter)
	for _, member := range members {
		if member.Role != memberRoleExecutor {
			continue
		}
		userID := strings.TrimSpace(member.UserId)
		if userID == "" || userID == creatorID {
			continue
		}
		parsed, err := parseReportFilterRaw(member.Filter)
		if err != nil {
			return nil, err
		}
		if len(parsed) > 0 {
			filters[userID] = parsed
		}
	}
	return filters, nil
}

func rawJSONMessage(value string) json.RawMessage {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || trimmed == "null" || !json.Valid([]byte(trimmed)) {
		return nil
	}
	return json.RawMessage(trimmed)
}

func rawJSONValue(value any) any {
	switch item := value.(type) {
	case json.RawMessage:
		if len(item) == 0 || string(item) == "null" {
			return nil
		}
		var decoded any
		if json.Unmarshal(item, &decoded) != nil {
			return nil
		}
		return decoded
	case string:
		raw := rawJSONMessage(item)
		if raw == nil {
			return nil
		}
		var decoded any
		if json.Unmarshal(raw, &decoded) != nil {
			return nil
		}
		return decoded
	default:
		return value
	}
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// reportFileIDsOf 提取填报草稿/快照引用的文件 ID;Excel 只保存文件句柄。
func reportFileIDsOf(schema *reportspec.Schema, value any) []string {
	if schema == nil {
		return nil
	}
	if schema.Kind == reportspec.KindExcel {
		record, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		if fileID, ok := record["fileId"].(string); ok && strings.TrimSpace(fileID) != "" {
			return []string{fileID}
		}
		out := make([]string, 0)
		switch values := record["fileIds"].(type) {
		case []string:
			out = append(out, values...)
		case []any:
			for _, item := range values {
				if fileID, ok := item.(string); ok {
					out = append(out, fileID)
				}
			}
		}
		filtered := out[:0]
		for _, fileID := range out {
			if strings.TrimSpace(fileID) != "" {
				filtered = append(filtered, fileID)
			}
		}
		return uniqueStrings(filtered)
	}
	return reportspec.AttachmentIDs(schema, reportspec.RowsOf(schema, value))
}

func syncReportAttachmentRefs(
	ctx context.Context, tx gdb.TX, taskID, sourceType string,
	schema *reportspec.Schema, value any, actorID string, now *gtime.Time,
) error {
	return syncAttachmentRefs(ctx, tx, taskID, sourceType, taskID, reportFileIDsOf(schema, value), actorID, now)
}
