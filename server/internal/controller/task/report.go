package task

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/reportspec"
	tasksvc "stacktpl/server/internal/service/task"
)

// ListReportTemplates 处理填报模板列表请求。
func (c *Controller) ListReportTemplates(
	ctx context.Context, req *v1.ListTaskReportTemplatesReq,
) (*v1.ListTaskReportTemplatesRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := tasksvc.ListReportTemplates(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	items := make([]v1.TaskReportTemplateItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskReportTemplateItem{
			Id: row.Id, Name: row.Name, Payload: row.Payload, Shared: row.Shared,
			CreatorId: row.CreatorId, CanManage: row.CanManage,
			CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt),
		})
	}
	return &v1.ListTaskReportTemplatesRes{Rows: items}, nil
}

// CreateReportTemplate 处理新建填报模板请求。
func (c *Controller) CreateReportTemplate(
	ctx context.Context, req *v1.CreateTaskReportTemplateReq,
) (*v1.CreateTaskReportTemplateRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_report_template:add")
	if err != nil {
		return nil, err
	}
	id, err := tasksvc.CreateReportTemplate(ctx, identity.ID, tasksvc.ReportTemplateInput{
		Name: req.Name, Payload: req.Payload, Shared: req.Shared,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateTaskReportTemplateRes{Id: id}, nil
}

// UpdateReportTemplate 处理修改填报模板请求。
func (c *Controller) UpdateReportTemplate(
	ctx context.Context, req *v1.UpdateTaskReportTemplateReq,
) (*v1.UpdateTaskReportTemplateRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_report_template:edit")
	if err != nil {
		return nil, err
	}
	if err = tasksvc.UpdateReportTemplate(ctx, identity.ID, req.Id, tasksvc.ReportTemplateUpdateInput{
		Name: req.Name, Payload: req.Payload, Shared: req.Shared,
	}); err != nil {
		return nil, err
	}
	return &v1.UpdateTaskReportTemplateRes{Success: true}, nil
}

// RemoveReportTemplate 处理删除填报模板请求。
func (c *Controller) RemoveReportTemplate(
	ctx context.Context, req *v1.RemoveTaskReportTemplateReq,
) (*v1.RemoveTaskReportTemplateRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_report_template:remove")
	if err != nil {
		return nil, err
	}
	if err = tasksvc.RemoveReportTemplate(ctx, identity.ID, req.Id); err != nil {
		return nil, err
	}
	return &v1.RemoveTaskReportTemplateRes{Success: true}, nil
}

// GetTaskReport 处理任务填报详情请求。
func (c *Controller) GetTaskReport(
	ctx context.Context, req *v1.GetTaskReportReq,
) (*v1.GetTaskReportRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	data, err := tasksvc.GetTaskReport(ctx, identity.ID, req.Id)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	syncedChildren := make([]v1.TaskReportChildItem, 0, len(data.SyncedChildren))
	for _, child := range data.SyncedChildren {
		syncedChildren = append(syncedChildren, toTaskReportChild(child))
	}
	composed := make([]v1.TaskReportComposedRowItem, 0, len(data.Composed))
	for _, row := range data.Composed {
		composed = append(composed, v1.TaskReportComposedRowItem{
			Row: row.Row, Owner: row.Owner, OwnerName: row.OwnerName, Status: row.Status,
		})
	}
	excelSources := make([]v1.TaskReportExcelSourceItem, 0, len(data.ExcelSources))
	for _, source := range data.ExcelSources {
		excelSources = append(excelSources, v1.TaskReportExcelSourceItem{
			TaskId: source.TaskId, OwnerName: source.OwnerName,
			FileId: source.FileId, Submitted: source.Submitted,
		})
	}
	allocationRows := data.AllocationRows
	if allocationRows == nil {
		allocationRows = []map[string]any{}
	}
	return &v1.GetTaskReportRes{
		Report: v1.TaskReportRowItem{
			Id: data.Report.Id, TaskId: data.Report.TaskId,
			Draft: data.Report.Draft, Synced: data.Report.Synced, Revision: data.Report.Revision,
			CreatedAt: timeString(data.Report.CreatedAt), UpdatedAt: timeString(data.Report.UpdatedAt),
		},
		Template: v1.TaskReportTemplateRef{Id: data.Template.Id, Schema: data.Template.Schema},
		Files:    toTaskAttachments(data.Files), CanEdit: data.CanEdit,
		CanSubmitToParent: data.CanSubmitToParent, SyncedChildren: syncedChildren,
		ParentParticipates: data.ParentParticipates, Composed: composed,
		HasChildren: data.HasChildren, AllocationRows: allocationRows, ExcelSources: excelSources,
	}, nil
}

// SaveTaskReportDraft 处理保存填报草稿请求。
func (c *Controller) SaveTaskReportDraft(
	ctx context.Context, req *v1.SaveTaskReportDraftReq,
) (*v1.SaveTaskReportDraftRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if req.Revision == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "版本不能为空")
	}
	revision, err := tasksvc.SaveTaskReportDraft(ctx, identity.ID, req.Id, tasksvc.ReportDraftInput{
		Revision: *req.Revision, Draft: req.Draft,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SaveTaskReportDraftRes{Revision: revision}, nil
}

// SubmitTaskReport 处理提交填报给父任务请求。
func (c *Controller) SubmitTaskReport(
	ctx context.Context, req *v1.SubmitTaskReportReq,
) (*v1.SubmitTaskReportRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.SubmitTaskReportToParent(ctx, identity.ID, identity.Name, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.SubmitTaskReportRes{Pushed: result.Pushed, SyncedAt: timeString(result.SyncedAt)}, nil
}

// SetTaskReportParentParticipation 处理设置本级参与汇总请求。
func (c *Controller) SetTaskReportParentParticipation(
	ctx context.Context, req *v1.SetTaskReportParentParticipationReq,
) (*v1.SetTaskReportParentParticipationRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if req.Enabled == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "是否参与不能为空")
	}
	enabled, err := tasksvc.SetTaskReportParentParticipation(ctx, identity.ID, req.Id, *req.Enabled)
	if err != nil {
		return nil, err
	}
	return &v1.SetTaskReportParentParticipationRes{ParentParticipates: enabled}, nil
}

// ClearTaskReportParentDraft 处理清空本级填报请求。
func (c *Controller) ClearTaskReportParentDraft(
	ctx context.Context, req *v1.ClearTaskReportParentDraftReq,
) (*v1.ClearTaskReportParentDraftRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if req.Revision == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "版本不能为空")
	}
	revision, participates, err := tasksvc.ClearTaskParentDraft(ctx, identity.ID, req.Id, *req.Revision)
	if err != nil {
		return nil, err
	}
	return &v1.ClearTaskReportParentDraftRes{
		Revision: revision, ParentParticipates: participates,
	}, nil
}

// ExportTaskReport 处理任务填报导出请求。
func (c *Controller) ExportTaskReport(
	ctx context.Context, req *v1.ExportTaskReportReq,
) (*v1.ExportTaskReportRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	file, err := tasksvc.ExportTaskReport(ctx, identity.ID, req.Id, req.TemplateOnly)
	if err != nil {
		return nil, err
	}
	return &v1.ExportTaskReportRes{FileBase64: file.FileBase64, FileName: file.FileName}, nil
}

// ExportTaskReportTemplate 处理填报模板导出请求。
func (c *Controller) ExportTaskReportTemplate(
	ctx context.Context, req *v1.ExportTaskReportTemplateReq,
) (*v1.ExportTaskReportTemplateRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	file, err := tasksvc.ExportTaskReportTemplate(ctx, identity.ID, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.ExportTaskReportTemplateRes{FileBase64: file.FileBase64, FileName: file.FileName}, nil
}

// PreviewTaskReportExcel 处理任务填报 Excel 预览请求。
func (c *Controller) PreviewTaskReportExcel(
	ctx context.Context, req *v1.PreviewTaskReportExcelReq,
) (*v1.PreviewTaskReportExcelRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.PreviewTaskReportExcel(ctx, identity.ID, req.Id, req.FileBase64)
	if err != nil {
		return nil, err
	}
	issues := make([]v1.TaskReportExcelIssue, 0, len(result.Issues))
	for _, issue := range result.Issues {
		issues = append(issues, v1.TaskReportExcelIssue{
			Row: issue.Row, Field: issue.Field, Message: issue.Message, ExcelRow: issue.ExcelRow,
		})
	}
	res := &v1.PreviewTaskReportExcelRes{Value: result.Value, Issues: issues}
	if result.Excel != nil {
		res.Excel = &v1.TaskReportExcelMeta{
			SheetName: result.Excel.SheetName, RowCount: result.Excel.RowCount,
			SheetNames: result.Excel.SheetNames,
		}
	}
	return res, nil
}

// PreviewTaskReportTemplateExcel 处理填报模板 Excel 预览请求。
func (c *Controller) PreviewTaskReportTemplateExcel(
	ctx context.Context, req *v1.PreviewTaskReportTemplateExcelReq,
) (*v1.PreviewTaskReportTemplateExcelRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.PreviewTaskReportTemplateExcel(ctx, identity.ID, req.Id, req.FileBase64)
	if err != nil {
		return nil, err
	}
	issues := make([]v1.TaskReportExcelIssue, 0, len(result.Issues))
	for _, issue := range result.Issues {
		issues = append(issues, v1.TaskReportExcelIssue{
			Row: issue.Row, Field: issue.Field, Message: issue.Message, ExcelRow: issue.ExcelRow,
		})
	}
	res := &v1.PreviewTaskReportTemplateExcelRes{Value: result.Value, Issues: issues}
	if result.Excel != nil {
		res.Excel = &v1.TaskReportExcelMeta{
			SheetName: result.Excel.SheetName, RowCount: result.Excel.RowCount,
			SheetNames: result.Excel.SheetNames,
		}
	}
	return res, nil
}

func toTaskReportChild(row tasksvc.ReportChild) v1.TaskReportChildItem {
	filters := make([]v1.TaskReportFilterItem, 0, len(row.Filter))
	for _, filter := range row.Filter {
		filters = append(filters, v1.TaskReportFilterItem{Field: filter.Field, Value: filter.Value})
	}
	return v1.TaskReportChildItem{
		TaskId: row.TaskId, Name: row.Name, ExecutorName: row.ExecutorName,
		Payload: row.Payload, Submitted: row.Submitted, Filter: filters,
	}
}

func toReportCreateInput(input *v1.TaskReportBindingInput) *tasksvc.ReportCreateInput {
	if input == nil {
		return nil
	}
	filters := make([]reportspec.Filter, 0, len(input.Filter))
	for _, filter := range input.Filter {
		filters = append(filters, reportspec.Filter{Field: filter.Field, Value: filter.Value})
	}
	return &tasksvc.ReportCreateInput{
		ReportId: input.ReportId, Filter: filters, Rows: input.Rows,
	}
}

// GetReportFileURL 处理填报模板文件预览地址请求。
func (c *Controller) GetReportFileURL(
	ctx context.Context, req *v1.GetTaskReportFileURLReq,
) (*v1.GetTaskReportFileURLRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.GetTaskReportFileURL(ctx, identity.ID, req.FileId)
	if err != nil {
		return nil, err
	}
	return &v1.GetTaskReportFileURLRes{
		URL: result.URL, OriginName: result.OriginName, ContentType: convert.Optional(result.ContentType),
		Size: result.Size, Ext: convert.Optional(result.Ext),
	}, nil
}
