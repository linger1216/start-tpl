package v1

import (
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
)

// TaskReportFilterItem 是数据范围的一条 field=value 条件。
type TaskReportFilterItem struct {
	Field string `json:"field" p:"字段" v:"required|max-length:64"`
	Value any    `json:"value" p:"值"`
}

// TaskReportBindingInput 是建任务时绑定填报模板的入参。
type TaskReportBindingInput struct {
	ReportId string                 `json:"reportId" p:"填报模板" v:"required|max-length:36"`
	Filter   []TaskReportFilterItem `json:"filter" p:"数据范围" v:"max-length:20"`
	Rows     json.RawMessage        `json:"rows" p:"初始数据"`
}

// TaskReportTemplateItem 是模板列表项。
type TaskReportTemplateItem struct {
	Id        string          `json:"id"`
	Name      string          `json:"name"`
	Payload   json.RawMessage `json:"payload"`
	Shared    bool            `json:"shared"`
	CreatorId string          `json:"creatorId"`
	CanManage bool            `json:"canManage"`
	CreatedAt *string         `json:"createdAt"`
	UpdatedAt *string         `json:"updatedAt"`
}

type ListTaskReportTemplatesReq struct {
	g.Meta `path:"/task-report-templates" method:"get" tags:"TaskReport" summary:"填报模板列表"`
}

type ListTaskReportTemplatesRes struct {
	Rows []TaskReportTemplateItem `json:"rows"`
}

type CreateTaskReportTemplateReq struct {
	g.Meta  `path:"/task-report-templates" method:"post" tags:"TaskReport" summary:"新建填报模板"`
	Name    string          `json:"name" p:"模板名称" v:"required|max-length:255"`
	Payload json.RawMessage `json:"payload" p:"填报结构"`
	Shared  bool            `json:"shared" p:"是否分享"`
}

type CreateTaskReportTemplateRes struct {
	Id string `json:"id"`
}

type UpdateTaskReportTemplateReq struct {
	g.Meta  `path:"/task-report-templates/{id}" method:"put" tags:"TaskReport" summary:"修改填报模板"`
	Id      string          `json:"id" in:"path" p:"模板 ID" v:"required|max-length:36"`
	Name    *string         `json:"name" p:"模板名称" v:"max-length:255"`
	Payload json.RawMessage `json:"payload" p:"填报结构"`
	Shared  *bool           `json:"shared" p:"是否分享"`
}

type UpdateTaskReportTemplateRes struct {
	Success bool `json:"success"`
}

type RemoveTaskReportTemplateReq struct {
	g.Meta `path:"/task-report-templates/{id}" method:"delete" tags:"TaskReport" summary:"删除填报模板"`
	Id     string `json:"id" in:"path" p:"模板 ID" v:"required|max-length:36"`
}

type RemoveTaskReportTemplateRes struct {
	Success bool `json:"success"`
}

// TaskReportRowItem 是任务填报表行。
type TaskReportRowItem struct {
	Id        string          `json:"id"`
	TaskId    string          `json:"taskId"`
	Draft     json.RawMessage `json:"draft"`
	Synced    json.RawMessage `json:"synced"`
	Revision  int             `json:"revision"`
	CreatedAt *string         `json:"createdAt"`
	UpdatedAt *string         `json:"updatedAt"`
}

// TaskReportTemplateRef 是任务绑定的模板结构快照。
type TaskReportTemplateRef struct {
	Id     string          `json:"id"`
	Schema json.RawMessage `json:"schema"`
}

// TaskReportChildItem 是直属子任务已提交的填报。
type TaskReportChildItem struct {
	TaskId       string                 `json:"taskId"`
	Name         string                 `json:"name"`
	ExecutorName *string                `json:"executorName"`
	Payload      json.RawMessage        `json:"payload"`
	Submitted    bool                   `json:"submitted"`
	Filter       []TaskReportFilterItem `json:"filter"`
}

// TaskReportComposedRowItem 是父级汇总的一行。
type TaskReportComposedRowItem struct {
	Row       map[string]any `json:"row"`
	Owner     *string        `json:"owner"`
	OwnerName string         `json:"ownerName"`
	Status    string         `json:"status"`
}

// TaskReportExcelSourceItem 是 Excel 汇总来源。
type TaskReportExcelSourceItem struct {
	TaskId    string `json:"taskId"`
	OwnerName string `json:"ownerName"`
	FileId    string `json:"fileId"`
	Submitted bool   `json:"submitted"`
}

type GetTaskReportReq struct {
	g.Meta `path:"/tasks/{id}/report" method:"get" tags:"TaskReport" summary:"任务填报详情"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
}

type GetTaskReportRes struct {
	Report             TaskReportRowItem           `json:"report"`
	Template           TaskReportTemplateRef       `json:"template"`
	Files              []TaskAttachmentItem        `json:"files"`
	CanEdit            bool                        `json:"canEdit"`
	CanSubmitToParent  bool                        `json:"canSubmitToParent"`
	SyncedChildren     []TaskReportChildItem       `json:"syncedChildren"`
	ParentParticipates bool                        `json:"parentParticipates"`
	Composed           []TaskReportComposedRowItem `json:"composed"`
	HasChildren        bool                        `json:"hasChildren"`
	AllocationRows     []map[string]any            `json:"allocationRows"`
	ExcelSources       []TaskReportExcelSourceItem `json:"excelSources"`
}

type SaveTaskReportDraftReq struct {
	g.Meta   `path:"/tasks/{id}/report/draft" method:"put" tags:"TaskReport" summary:"保存填报草稿"`
	Id       string          `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Revision *int            `json:"revision" p:"版本" v:"required|min:0"`
	Draft    json.RawMessage `json:"draft" p:"草稿"`
}

type SaveTaskReportDraftRes struct {
	Revision int `json:"revision"`
}

type SubmitTaskReportReq struct {
	g.Meta `path:"/tasks/{id}/report/submit" method:"post" tags:"TaskReport" summary:"提交填报给父任务"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
}

type SubmitTaskReportRes struct {
	Pushed   int     `json:"pushed"`
	SyncedAt *string `json:"syncedAt"`
}

type SetTaskReportParentParticipationReq struct {
	g.Meta  `path:"/tasks/{id}/report/parent-participation" method:"post" tags:"TaskReport" summary:"设置本级参与汇总"`
	Id      string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Enabled *bool  `json:"enabled" p:"是否参与" v:"required"`
}

type SetTaskReportParentParticipationRes struct {
	ParentParticipates bool `json:"parentParticipates"`
}

type ClearTaskReportParentDraftReq struct {
	g.Meta   `path:"/tasks/{id}/report/clear-parent-draft" method:"post" tags:"TaskReport" summary:"清空本级填报"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Revision *int   `json:"revision" p:"版本" v:"required|min:0"`
}

type ClearTaskReportParentDraftRes struct {
	Revision           int  `json:"revision"`
	ParentParticipates bool `json:"parentParticipates"`
}

type ExportTaskReportReq struct {
	g.Meta       `path:"/tasks/{id}/report/export" method:"post" tags:"TaskReport" summary:"导出任务填报"`
	Id           string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	TemplateOnly bool   `json:"templateOnly" p:"仅导出模板"`
}

type ExportTaskReportRes struct {
	FileBase64 string `json:"fileBase64"`
	FileName   string `json:"fileName,omitempty"`
}

type ExportTaskReportTemplateReq struct {
	g.Meta `path:"/task-report-templates/{id}/export" method:"post" tags:"TaskReport" summary:"导出填报模板"`
	Id     string `json:"id" in:"path" p:"模板 ID" v:"required|max-length:36"`
}

type ExportTaskReportTemplateRes struct {
	FileBase64 string `json:"fileBase64"`
	FileName   string `json:"fileName,omitempty"`
}

type TaskReportExcelIssue struct {
	Row      *int   `json:"row"`
	Field    string `json:"field,omitempty"`
	Message  string `json:"message"`
	ExcelRow *int   `json:"excelRow"`
}

type TaskReportExcelMeta struct {
	SheetName  string   `json:"sheetName"`
	RowCount   int      `json:"rowCount"`
	SheetNames []string `json:"sheetNames"`
}

type PreviewTaskReportExcelReq struct {
	g.Meta     `path:"/tasks/{id}/report/excel/preview" method:"post" tags:"TaskReport" summary:"预览任务填报 Excel"`
	Id         string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	FileBase64 string `json:"fileBase64" p:"文件内容" v:"required|max-length:7000000"`
}

type PreviewTaskReportExcelRes struct {
	Value  any                    `json:"value"`
	Issues []TaskReportExcelIssue `json:"issues"`
	Excel  *TaskReportExcelMeta   `json:"excel,omitempty"`
}

type PreviewTaskReportTemplateExcelReq struct {
	g.Meta     `path:"/task-report-templates/{id}/excel/preview" method:"post" tags:"TaskReport" summary:"预览填报模板 Excel"`
	Id         string `json:"id" in:"path" p:"模板 ID" v:"required|max-length:36"`
	FileBase64 string `json:"fileBase64" p:"文件内容" v:"required|max-length:7000000"`
}

type PreviewTaskReportTemplateExcelRes struct {
	Value  any                    `json:"value"`
	Issues []TaskReportExcelIssue `json:"issues"`
	Excel  *TaskReportExcelMeta   `json:"excel,omitempty"`
}

// GetTaskReportFileURLReq 是任务填报文件预览地址请求。
type GetTaskReportFileURLReq struct {
	g.Meta `path:"/task-report-files/{fileId}/url" method:"get" tags:"TaskReport" summary:"填报模板文件预览地址"`
	FileId string `json:"fileId" in:"path" p:"文件 ID" v:"required|max-length:36"`
}

// GetTaskReportFileURLRes 是任务填报文件预览地址结果。
type GetTaskReportFileURLRes struct {
	URL         string  `json:"url"`
	OriginName  string  `json:"originName"`
	ContentType *string `json:"contentType"`
	Size        int64   `json:"size"`
	Ext         *string `json:"ext"`
}
