// Package task 的任务填报：模板、草稿、提交与父子汇总。
//
// 数据模型：tc_report_template 存模板；任务 payload.report 存绑定快照
// （reportId + schema + filter + parentParticipates）；tc_task_report 存
// draft/synced/revision。revision 是乐观锁，保存/清空必须携带并严格相等。
//
// 双向口径：
//   - draft   当前执行人的工作稿；
//   - synced  提交给父级的固化数据；父级汇总读取子任务 synced，而不是 draft。
//
// 父任务参与汇总：仅当 parentParticipates=true 且存在子任务时，本级 draft/
// synced 才并入父级视图；清空本级会同时关闭 parentParticipates。
//
// 锁顺序：task（lockTaskRecord）→ report 行（loadTaskReportRow FOR UPDATE）。
// 提交只写本级 synced，不写父任务行；父任务下次读取时动态汇总，避免级联写放大。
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

// ReportTemplateUpdateInput 是修改模板入参;Payload 必传并全量覆盖,nil 字段表示不动。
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
	TaskId       string          `json:"taskId"`
	Name         string          `json:"name"`
	ExecutorName *string         `json:"executorName"`
	Payload      json.RawMessage `json:"payload"`
	Draft        json.RawMessage `json:"-"`
	Submitted    bool            `json:"submitted"`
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
// CanManage 由服务端计算，前端不自行推导。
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
// 事务内再次校验模板文件归属（assertReportTemplateFile），避免 TOCTOU：
// 文件可能在预检后、写入前被删除或转交。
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

// UpdateReportTemplate 修改模板;Payload 必传并全量覆盖,Name/Shared 可选。
// 只有创建人或管理员可以操作。已绑定模板的任务持有 schema 快照，因此修改模板不会回溯历史任务。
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
// 软删而非硬删，保留审计与潜在恢复能力；列表查询统一排除 deleted_at。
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

// reportTemplateRowOf 把模板实体转成列表行，并计算当前用户是否可管理。
func reportTemplateRowOf(row entity.TcReportTemplate, admin bool, userID string) ReportTemplateRow {
	return ReportTemplateRow{
		Id: row.Id, Name: row.Name, Payload: rawJSONMessage(row.Payload),
		Shared: row.Shared != 0, CreatorId: row.CreatorId,
		CanManage: admin || row.CreatorId == userID,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// lockReportTemplate 在事务内锁定模板并校验创建人/管理员权限。
// action 只用于错误文案（发布/删除），不影响判定逻辑。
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

// assertReportTemplateFile 校验 Excel 模板引用的文件已完成上传且归属操作人。
// existing 允许沿用旧模板文件（编辑场景），新文件仍要求本人上传。
func assertReportTemplateFile(
	ctx context.Context, tx gdb.TX, actorID string, schema *reportspec.Schema, existing []string,
) error {
	if schema == nil || schema.Kind != reportspec.KindExcel {
		return nil
	}
	return assertTaskAttachments(ctx, tx, []string{schema.Excel.TemplateFileId}, existing, actorID)
}

// GetTaskReport 读取任务填报视图;任务没有填报时返回 nil。
// 汇总只读：composed 是父级最终视图；
// allocationRows 仅表格填报返回，供下发时按行选择。
func GetTaskReport(ctx context.Context, userID, taskID string) (*TaskReportData, error) {
	task, err := loadReadableTask(ctx, userID, taskID)
	if err != nil {
		return nil, err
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
	submitted, parentParticipates, composed, err := composeReportView(ctx, nil, task, binding, schema, record)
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
	files, err := attachmentsByIDs(ctx, reportFamilyFileIDs(schema, ownDraft, submitted.Children, excelSources), false)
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
		ParentParticipates: parentParticipates,
		Composed:           composed,
		HasChildren:        submitted.HasChildren,
		AllocationRows:     allocationRows,
		ExcelSources:       excelSources,
	}, nil
}

// SaveTaskReportDraft 保存工作稿;revision 是乐观锁,字段级校验与附件归属都在这里。
//
// 事务内顺序：锁任务 → 权限 → 锁填报行 → revision 比对 → schema 校验
// → 附件归属 → 写 draft/revision → 同步 report_draft 引用。版本不在函数内重试，
// 冲突直接返回 CodeConflict，由前端刷新后重提。
// 表格填报允许空行（0 行是合法的清空）；其他类型仍执行字段校验。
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
		if err = updateReportDraftRow(ctx, tx, record.Id, body, nextRevision, actorID, now); err != nil {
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
// 只有含子任务的父任务可设置；该开关写入任务 payload，随任务快照一起持久化。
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
		return updateTaskPayloadColumns(ctx, tx, taskID, payload, actorID, gtime.Now())
	})
	if err != nil {
		return false, err
	}
	return enabled, nil
}

// ClearTaskParentDraft 清空父任务本级填报并关闭参与汇总。
// revision 同样严格比对；清空只重置 draft，不删除 synced 历史提交。
// 返回新的 revision 与关闭后的 parentParticipates（恒为 false）。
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
		if err = updateReportDraftRow(ctx, tx, record.Id, body, nextRevision, actorID, now); err != nil {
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
		return updateTaskPayloadColumns(ctx, tx, taskID, payload, actorID, now)
	})
	if err != nil {
		return 0, false, err
	}
	return nextRevision, false, nil
}

// SubmitTaskReportToParent 把本级 + 直属子任务已提交版本组合后写入 synced。
//
// 汇总口径：表格/默认类型在存在子任务时用 composed 视图覆盖本级 draft；
// Excel 类型生成包含多个 fileId 的快照。pushed 是实际提交的行数/工作簿数。
// 只要求子任务已提交（synced 非空），未提交的子任务不计入汇总。
// 提交只写本级 synced，不直接改父任务，父任务读取时再动态组合。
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
		binding, schema, _, err := taskReportBindingAndSchema(ctx, tx, task)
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
		children, parentParticipates, composed, err := composeReportView(ctx, tx, task, binding, schema, record)
		if err != nil {
			return err
		}
		ownDraft := rawJSONValue(record.Draft)
		now := gtime.Now()
		effective := any(ownDraft)
		pushed := 1
		summary := "提交表单填报给父任务"
		switch schema.Kind {
		case reportspec.KindExcel:
			snapshot := reportExcelSnapshotOf(taskID, ownDraft, children.Children, parentParticipates, children.HasChildren)
			fileIDs, _ := snapshot["fileIds"].([]string)
			if len(fileIDs) == 0 {
				return gerror.NewCode(consts.CodeBadRequest, "请先上传 Excel 填报文件")
			}
			effective = snapshot
			pushed = len(fileIDs)
			summary = fmt.Sprintf("提交 %d 个工作簿给父任务", pushed)
		case reportspec.KindTable:
			if children.HasChildren {
				effective = composedReportValueOf(composed, taskID, taskExecutorLabel(ctx, task))
			}
			pushed = len(reportspec.RowsOf(schema, effective))
			summary = fmt.Sprintf("提交 %d 行给父任务", pushed)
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
		if err = validateSubmittedReportValue(schema, effective); err != nil {
			return err
		}
		if err = assertReadOnlyReportFields(schema, reportspec.RowsOf(schema, effective)); err != nil {
			return err
		}
		body, err := json.Marshal(effective)
		if err != nil {
			return err
		}
		// 只固化本级 synced，不写父任务行：父级视图在读取时动态拼装，
		// 避免提交动作沿树级联写放大，也避免并发提交互相覆盖父级数据。
		reportCols := dao.TcTaskReport.Columns()
		if _, err = dao.TcTaskReport.Ctx(ctx).TX(tx).Where(reportCols.Id, record.Id).Data(gdb.Map{
			reportCols.Synced: body, reportCols.UpdatedAt: now, reportCols.UpdatedBy: actorID,
		}).Update(); err != nil {
			return err
		}
		if err = syncReportAttachmentRefs(ctx, tx, taskID, "report_synced", schema, effective, actorID, now); err != nil {
			return err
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

// submittedChildrenOf 读取直属子任务及其 synced 数据。
// Submitted 以 synced 是否存在为判据；没有填报行的子任务视为未提交。
// tx 为 nil 时使用非事务连接（详情读取），非 nil 时与调用方共享事务快照。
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
		children = append(children, ReportChild{
			TaskId: record[cols.Id].String(), Name: record[cols.Name].String(),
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
		Fields(reportCols.TaskId, reportCols.Synced, reportCols.Draft).All()
	if err != nil {
		return nil, err
	}
	syncedByTask := make(map[string]json.RawMessage, len(reportRecords))
	draftByTask := make(map[string]json.RawMessage, len(reportRecords))
	for _, record := range reportRecords {
		taskID := record[reportCols.TaskId].String()
		syncedByTask[taskID] = rawJSONMessage(record[reportCols.Synced].String())
		draftByTask[taskID] = rawJSONMessage(record[reportCols.Draft].String())
	}
	for index := range children {
		children[index].ExecutorName = names[executorIDs[index]]
		payload := syncedByTask[children[index].TaskId]
		children[index].Payload = payload
		children[index].Draft = draftByTask[children[index].TaskId]
		children[index].Submitted = payload != nil
	}
	return &submittedChildrenResult{HasChildren: true, Children: children}, nil
}

// taskReportBindingAndSchema 读取任务绑定的填报模板与生效 schema。
//
// 优先使用 payload.report.schema 里的创建时快照；老任务没有快照时才回落到
// tc_report_template.payload 的当前内容。这样模板升级不会回溯历史任务，
// 而历史数据仍能打开。tx 为 nil 时走非事务连接，调用方在事务内应显式传入
// 以复用同一快照。任务未绑定模板返回 CodeNotFound，坏 schema 返回 400。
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

// composeReportView 汇总本级 draft 与直属子任务已提交版本。
//
// 输入：task 必须已可见；binding/schema 来自同一个任务快照；record 是本级
// tc_task_report 行。tx 为 nil 时走非事务读，在写事务内必须传入，否则可能
// 读到其他事务尚未提交的旧快照。
// 返回：submitted 含直属子任务及其 synced；parentParticipates 已按
// 「存在子任务」收窄；composed 是最终展示行，行数/字节超限返回 400。
// 失败场景：子任务查询失败、synced 结构损坏、汇总超限；不修改任何数据。
func composeReportView(
	ctx context.Context, tx gdb.TX, task *taskRecord,
	binding *ReportBinding, schema *reportspec.Schema, record *ReportRow,
) (*submittedChildrenResult, bool, []ReportComposedRow, error) {
	submitted, err := submittedChildrenOf(ctx, tx, task.Entity.Id)
	if err != nil {
		return nil, false, nil, err
	}
	parentParticipates := submitted.HasChildren && binding.ParentParticipates
	composed, err := composedReportRows(
		schema, rawJSONValue(record.Draft), submitted.Children, parentParticipates, submitted.HasChildren,
	)
	if err != nil {
		return nil, false, nil, err
	}
	return submitted, parentParticipates, composed, nil
}

// composedReportRows 把本级 draft 与子任务 synced 拼成父级视图。
//
// parentParticipates 只在存在子任务且开关为 true 时把本级行放在最前；
// 否则本级行只出现在 All 视图中，不进入需要上报给父级的 composed。
// 子任务行的 Owner 默认是子任务 ID，可被 synced 内的 __sources 覆盖为
// 实际数据归属人（按行分配后一行可能属于另一个执行人）。
// 行数与序列化字节都受上限保护，超限返回 400，避免大填报拖垮接口。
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

// reportSourcesOf 读取组合快照中的 __sources 行归属信息。
// 该键只由 composedReportValueOf 写入，属于内部协议，不属于模板字段；
// 结构损坏时返回 nil，调用方回退到子任务默认归属，不阻断汇总。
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

// composedReportValueOf 把 composed 行固化成可提交给父任务的快照。
// __records 是数据行，__sources 与之一一对应地记录归属任务/姓名；父任务
// 读取时据此还原每行来自哪个执行人。调用方保证 rows 已通过校验。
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

// reportExcelSourcesOf 计算 Excel 汇总实际包含哪些工作簿。
//
// 无子任务时只收本级文件；有子任务时，本级文件仅在 parentParticipates=true
// 时加入，之后按子任务顺序追加其 synced 中的 fileIds。
// Submitted 直接沿用子任务 synced 是否存在，未提交的子任务仍会列出文件引用，
// 前端可据此提示「已上传但未提交」。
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
		if child.Submitted {
			for _, fileID := range excelFileIDsOf(rawJSONValue(string(child.Payload))) {
				sources = append(sources, ReportExcelSource{
					TaskId: child.TaskId, OwnerName: ownerName, FileId: fileID, Submitted: true,
				})
			}
			continue
		}
		if fileID := excelFileIDOf(rawJSONValue(string(child.Draft))); fileID != "" {
			sources = append(sources, ReportExcelSource{
				TaskId: child.TaskId, OwnerName: ownerName, FileId: fileID, Submitted: false,
			})
		}
	}
	return sources
}

// reportExcelSnapshotOf 生成提交给父任务的 Excel 快照。
// 只纳入已提交的来源;未提交草稿只供 GetTaskReport 展示提示,不能进入汇总。
func reportExcelSnapshotOf(
	taskID string, ownDraft any, children []ReportChild, parentParticipates, hasChildren bool,
) map[string]any {
	sources := reportExcelSourcesOf(taskID, ownDraft, children, parentParticipates, hasChildren)
	fileIDs := make([]string, 0, len(sources))
	for _, source := range sources {
		if source.Submitted {
			fileIDs = append(fileIDs, source.FileId)
		}
	}
	return map[string]any{"kind": "EXCEL_SNAPSHOT", "fileIds": uniqueStrings(fileIDs)}
}

// excelFileIDsOf 是 Excel 文件 ID 提取的权威实现:优先单文件 fileId,否则 fileIds;
// 去空白并去重,保证空串和重复引用不会进入附件同步。
func excelFileIDsOf(value any) []string {
	record, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	if fileID, ok := record["fileId"].(string); ok {
		if fileID = strings.TrimSpace(fileID); fileID != "" {
			return []string{fileID}
		}
	}
	var values []string
	switch raw := record["fileIds"].(type) {
	case []string:
		values = raw
	case []any:
		for _, item := range raw {
			if fileID, ok := item.(string); ok {
				values = append(values, fileID)
			}
		}
	}
	out := make([]string, 0, len(values))
	for _, fileID := range values {
		if fileID = strings.TrimSpace(fileID); fileID != "" {
			out = append(out, fileID)
		}
	}
	return uniqueStrings(out)
}

// excelFileIDOf 只读取单文件 Excel 草稿的 fileId；非对象或非字符串返回空串。
// 与 excelFileIDsOf 的区别：这里不识别 fileIds 数组，用于「本级草稿」场景。
func excelFileIDOf(value any) string {
	record, ok := value.(map[string]any)
	if !ok {
		return ""
	}
	fileID, _ := record["fileId"].(string)
	return fileID
}

// reportFamilyFileIDs 收集本次视图需要解析元数据的全部文件 ID。
// 包括本级字段附件、子任务 synced 附件、Excel 模板、本级 Excel 文件与
// excelSources 汇总文件；结果保序去重。仅用于批量查元数据，不构成鉴权：
// 真正的附件归属仍由 tc_attachment_ref 判定。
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

// loadTaskReportRow 读取任务的填报行；没有填报时返回 (nil,nil)。
// forUpdate=true 时加行锁，调用方必须处于事务中并已按 task → report 顺序
// 持有任务锁，避免与保存草稿/提交互相覆盖。draft/synced 的坏 JSON 会被
// rawJSONMessage 降级为 nil，不阻断读取。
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

// updateReportDraftRow 写入填报工作稿并推进 revision，调用方负责事务与版本比对。
func updateReportDraftRow(
	ctx context.Context, tx gdb.TX, recordID string, body json.RawMessage,
	revision int, actorID string, now *gtime.Time,
) error {
	cols := dao.TcTaskReport.Columns()
	_, err := dao.TcTaskReport.Ctx(ctx).TX(tx).Where(cols.Id, recordID).Data(gdb.Map{
		cols.Draft: body, cols.Revision: revision,
		cols.UpdatedAt: now, cols.UpdatedBy: actorID,
	}).Update()
	return err
}

// updateTaskPayloadColumns 写入任务 payload 及操作人/时间列。
func updateTaskPayloadColumns(
	ctx context.Context, tx gdb.TX, taskID, payload, actorID string, now *gtime.Time,
) error {
	cols := dao.TcTask.Columns()
	_, err := dao.TcTask.Ctx(ctx).TX(tx).Where(cols.Id, taskID).Data(gdb.Map{
		cols.Payload: payload, cols.UpdatedAt: now, cols.UpdatedBy: actorID,
	}).Update()
	return err
}

// decodeReportDraft 把草稿原文解码成通用 JSON 值。
// 只负责语法层；字段类型、必填与只读校验由 reportspec 完成。
// 坏 JSON 返回 400「填报格式无效」，不做静默降级，避免保存半截数据。
func decodeReportDraft(raw json.RawMessage) (any, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "填报格式无效")
	}
	return value, nil
}

// reportDraftRows 把草稿归一成行数组，并校验顶层形状。
// 表格必须是非空数组（空数组是合法清空，由调用方另行放行）且行数不超限；
// 表单/对象必须是一个对象。元素不是对象时返回 400，不猜测字段映射。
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

// excelDraftOf 校验并规范化 Excel 草稿。
// 草稿形状固定为 {"fileId": string|null}；空值表示清空，但仍保留键，避免
// 前端把「未填写」与「字段缺失」混为一谈。新文件必须由 actor 上传；
// previous 中的旧文件允许沿用，防止编辑时误伤历史附件归属。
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
	if fileID == "" {
		return map[string]any{"fileId": nil}, nil
	}
	return map[string]any{"fileId": fileID}, nil
}

// validateSubmittedReportValue 在固化 synced 前复核最终值，避免非法/必填缺失数据被提交。
// 表格允许空数组（清空语义），仅在非空时逐行校验；Excel 不校验结构化行。
func validateSubmittedReportValue(schema *reportspec.Schema, value any) error {
	if schema == nil || schema.Kind == reportspec.KindExcel {
		return nil
	}
	if schema.Kind == reportspec.KindObject {
		if record, ok := value.(map[string]any); ok {
			if _, composed := record["__records"]; composed {
				for _, row := range reportspec.RowsOf(schema, value) {
					issues := reportspec.ValidateValue(schema, row)
					if len(issues) > 0 {
						return gerror.NewCode(consts.CodeBadRequest, issues[0].Message)
					}
				}
				return nil
			}
		}
		issues := reportspec.ValidateValue(schema, value)
		if len(issues) > 0 {
			return gerror.NewCode(consts.CodeBadRequest, issues[0].Message)
		}
		return nil
	}
	rows := reportspec.RowsOf(schema, value)
	if len(rows) == 0 {
		return nil
	}
	values := make([]any, len(rows))
	for index := range rows {
		values[index] = rows[index]
	}
	issues := reportspec.ValidateValue(schema, values)
	if len(issues) > 0 {
		return gerror.NewCode(consts.CodeBadRequest, issues[0].Message)
	}
	return nil
}

// assertReadOnlyReportFields 保证只读字段始终等于模板默认值。
// 客户端可以回传只读值，但不能修改；比较走 sameJSONValue，避免数值类型
// 或键顺序差异造成误报。未配置默认值时只读字段必须是 null。
func assertReadOnlyReportFields(schema *reportspec.Schema, rows []map[string]any) error {
	for _, row := range rows {
		if err := assertReadOnlyFieldSet(schema.Fields, row); err != nil {
			return err
		}
	}
	return nil
}

func assertReadOnlyFieldSet(fields []reportspec.Field, row map[string]any) error {
	for _, field := range fields {
		if field.ReadOnly {
			expected := any(nil)
			if len(field.DefaultValue) > 0 {
				if err := json.Unmarshal(field.DefaultValue, &expected); err != nil {
					expected = nil
				}
			}
			if !sameJSONValue(row[field.Id], expected) {
				label := field.Label
				if label == "" {
					label = field.Id
				}
				return gerror.NewCodef(consts.CodeBadRequest, "只读字段不可修改:%s", label)
			}
		}
		if field.Type == reportspec.TypeArray && len(field.ItemFields) > 0 {
			items, ok := row[field.Id].([]any)
			if !ok {
				continue
			}
			for _, rawItem := range items {
				item, ok := rawItem.(map[string]any)
				if !ok {
					continue
				}
				if err := assertReadOnlyFieldSet(field.ItemFields, item); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// canEditReport 判定填报编辑权：仅任务创建人与当前执行人。
// 参与者与其他管理员不在此函数旁路；管理动作权限由 taskPermissions 单独表达。
func canEditReport(task *taskRecord, userID string) bool {
	if task == nil {
		return false
	}
	return task.Entity.CreatorId == userID || task.Entity.ExecutorId == userID
}

// hasChildTasks 判断任务是否有未删除直属子任务。
// 只数直属，不递归；父级汇总也只覆盖直属子任务，口径保持一致。
// tx 为 nil 时走非事务连接。
func hasChildTasks(ctx context.Context, tx gdb.TX, taskID string) (bool, error) {
	cols := dao.TcTask.Columns()
	query := dao.TcTask.Ctx(ctx)
	if tx != nil {
		query = query.TX(tx)
	}
	count, err := query.Where(cols.ParentId, taskID).WhereNull(cols.DeletedAt).Count()
	return count > 0, err
}

// taskExecutorLabel 返回组合快照中 Ownership 的展示名。
// 优先执行人姓名；用户已删除或姓名为空时回退任务名，保证导出表中
// 「执行人」列不会出现空白。查询失败不阻断导出。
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

// updateTaskReportPayload 在任务 payload 的 report 子对象上做浅合并。
// 只改 updates 指定的键，保留 reportId/schema/filter 等其他键；payload 其他
// 顶层字段（workflow/links/attachments/reminders）原样保留。
// payload 或 report 不是合法对象时返回 400，避免把坏结构写回数据库。
func updateTaskReportPayload(raw string, updates map[string]any) (string, error) {
	fields, err := decodePayloadObject(raw)
	if err != nil {
		return "", err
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

// buildTaskPayloadWithReport 从流程模板原始 JSON + 内容区构造初始 payload。
// 模板 JSON 必须是合法对象，否则拒绝创建；binding 为 nil 时不写 report 键。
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

// buildDispatchTaskPayload 为下发的子任务构造 payload。
// 从父任务 payload 复制 workflow/reminders/links/attachments，但先删除父级
// report 再写入子级 binding：子任务的数据范围与绑定快照必须独立，
// 不能沿用父任务的 report 键。
func buildDispatchTaskPayload(
	parentRaw string, content ContentInput, binding *ReportBinding,
) (string, error) {
	fields, err := decodePayloadObject(parentRaw)
	if err != nil {
		return "", err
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

// insertTaskReportDraft 创建任务时写入初始填报行。
// revision 固定从 0 开始；draft 由 reportCreation 按执行人数据范围生成，
// 调用方必须已在同一事务内校验过绑定模板与附件归属。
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

// prepareTaskReportCreation 在建任务事务内解析填报模板并生成分配计划。
//
// 输入 input=nil 表示任务不绑定填报，直接返回 (nil,nil)。模板必须可见
// （共享/本人/管理员），并在此处锁行读取快照；executorFilters 是各执行人
// 的数据范围（来自创建请求的成员 filter），用于表格填报的按行拆分。
// 返回的 plan 尚未写库，由调用方按父/子任务分别取 draft 与 binding。
// 错误：模板缺失/无权/结构坏、数据范围不合法、初始行格式坏或附件无权，
// 全部返回 400/403/404，由外层事务整体回滚。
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
			if err = assertReadOnlyReportFields(schema, rows); err != nil {
				return nil, err
			}
			plan.masterRows = rows
		}
	}
	return plan, nil
}

// filterOf 返回指定执行人的数据范围：优先其成员级 filter，否则回退任务级
// reportFilter（即下发给多个执行人时共用的默认范围）。
func (plan *reportCreation) filterOf(executorID string) []reportspec.Filter {
	if plan == nil {
		return nil
	}
	if filter, ok := plan.executorFilter[executorID]; ok {
		return filter
	}
	return plan.reportFilter
}

// draftOf 生成执行人的初始草稿：表格按 filter 从母版行拆分，其余类型
// 使用模板默认值（对象/表单）或空 Excel 句柄。filter 不匹配任何行时
// 得到空表格草稿，这是合法状态，由后续编辑补行。
func (plan *reportCreation) draftOf(executorID string) any {
	if plan == nil {
		return nil
	}
	if plan.schema.Kind != reportspec.KindTable {
		return reportspec.DefaultDraftOf(plan.schema)
	}
	return reportspec.FilterRows(plan.masterRows, plan.filterOf(executorID))
}

// parentDraft 生成 fan-out 父任务的初始草稿。
// 表格父任务保留完整母版行（用于后续汇总/分配），不套执行人 filter；
// 其余类型与普通任务一致，取模板默认值。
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

// bindingOf 生成执行人子任务的绑定快照。
// 快照包含模板 ID、schema 与执行人 filter；写进子任务 payload 后，
// 即使模板后续修改，子任务仍按创建时结构渲染与校验。
func (plan *reportCreation) bindingOf(executorID string) *ReportBinding {
	if plan == nil || plan.template == nil {
		return nil
	}
	return &ReportBinding{
		ReportId: plan.template.Id, Schema: plan.template.Schema,
		Filter: plan.filterOf(executorID),
	}
}

// parentBinding 生成 fan-out 父任务的绑定快照。
// 父任务默认不参与汇总（ParentParticipates=false），避免父级行与子任务行
// 重复计入；需要时由 SetTaskReportParentParticipation 显式打开。
func (plan *reportCreation) parentBinding() *ReportBinding {
	if plan == nil || plan.template == nil {
		return nil
	}
	return &ReportBinding{
		ReportId: plan.template.Id, Schema: plan.template.Schema, ParentParticipates: false,
	}
}

// assertDisjointRows 保证同一母版行不会落入多个执行人的 filter。
// 只对表格模板且执行人 >= 2 时生效；行同时匹配多个 filter 会让同一数据被
// 重复下发，返回 400。空 filter 视为全匹配，因此多人下发时必须显式配置范围。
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

// parseReportFilterRaw 解析成员级数据范围；空串与 null 视为未配置（nil）。
// 只做 JSON 形状解码，字段是否存在、类型是否可筛选交给 reportspec.ValidateFilters。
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

// parseExecutorReportFilters 从创建入参中提取执行人级数据范围。
// 只处理 role=executor 且非创建人的成员；空 filter 不落 map，交由 filterOf
// 回退任务级范围。filter JSON 坏时返回 400，不静默忽略以避免错误分配。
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

// rawJSONValue 把数据库中的 JSON 原文/字节解码成通用值。
// RawMessage 与 string 走 json.Unmarshal；null、空白或坏 JSON 返回 nil，
// 让上层按「无数据」处理而不是把坏值当成空对象。其他类型原样返回。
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

// boolInt 把布尔转成数据库的 0/1 小整数，避免 MySQL 布尔字面量差异。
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
		return excelFileIDsOf(value)
	}
	return reportspec.AttachmentIDs(schema, reportspec.RowsOf(schema, value))
}

// syncReportAttachmentRefs 把填报值里的文件 ID 同步到 tc_attachment_ref。
// source_type 只能是 report_draft 或 report_synced，source_id 固定为任务 ID：
// 一个任务每种来源只有一份引用集合，重复保存按集合差异增删。
// 调用方必须处于事务中；附件归属已由保存/提交路径提前校验。
func syncReportAttachmentRefs(
	ctx context.Context, tx gdb.TX, taskID, sourceType string,
	schema *reportspec.Schema, value any, actorID string, now *gtime.Time,
) error {
	return syncAttachmentRefs(ctx, tx, taskID, sourceType, taskID, reportFileIDsOf(schema, value), actorID, now)
}
