// 任务填报（report）与 Excel 导入导出的 HTTP 契约。
//
// 填报的生命周期：模板定义结构 → 任务绑定模板（快照）→ 执行人保存草稿（draft）
// → 提交后写入 synced 并逐级向上汇总。revision 是乐观锁版本号：客户端每次保存
// 必须携带自己看到的版本，服务端版本不一致返回冲突，避免覆盖他人修改。
// Excel 相关接口遵循严格模板契约（列顺序/表头/行标识），失败以 issues 返回。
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

// ListTaskReportTemplatesReq 是填报模板列表入参；返回当前用户可见模板。
type ListTaskReportTemplatesReq struct {
	g.Meta `path:"/task-report-templates" method:"get" tags:"TaskReport" summary:"填报模板列表"`
}

// ListTaskReportTemplatesRes 是填报模板列表结果；Rows 含用户自己的与共享模板。
type ListTaskReportTemplatesRes struct {
	Rows []TaskReportTemplateItem `json:"rows"`
}

// CreateTaskReportTemplateReq 是新建模板入参。
// Payload 必须满足 reportspec 的字段契约，否则返回校验错误。
type CreateTaskReportTemplateReq struct {
	g.Meta  `path:"/task-report-templates" method:"post" tags:"TaskReport" summary:"新建填报模板"`
	Name    string          `json:"name" p:"模板名称" v:"required|max-length:255"`
	Payload json.RawMessage `json:"payload" p:"填报结构"`
	Shared  bool            `json:"shared" p:"是否分享"`
}

// CreateTaskReportTemplateRes 是新建模板结果。
type CreateTaskReportTemplateRes struct {
	Id string `json:"id"`
}

// UpdateTaskReportTemplateReq 是修改模板入参。
// Payload 必传并全量覆盖；Name/Shared 可选，未传则保持原值。
// 模板被任务绑定后按快照读取，改模板不影响已绑定任务。
type UpdateTaskReportTemplateReq struct {
	g.Meta  `path:"/task-report-templates/{id}" method:"put" tags:"TaskReport" summary:"修改填报模板"`
	Id      string          `json:"id" in:"path" p:"模板 ID" v:"required|max-length:36"`
	Name    *string         `json:"name" p:"模板名称" v:"max-length:255"`
	Payload json.RawMessage `json:"payload" p:"填报结构" v:"required"`
	Shared  *bool           `json:"shared" p:"是否分享"`
}

// UpdateTaskReportTemplateRes 是修改模板结果。
type UpdateTaskReportTemplateRes struct {
	Success bool `json:"success"`
}

// RemoveTaskReportTemplateReq 是删除模板入参；仅创建人或管理员可删。
type RemoveTaskReportTemplateReq struct {
	g.Meta `path:"/task-report-templates/{id}" method:"delete" tags:"TaskReport" summary:"删除填报模板"`
	Id     string `json:"id" in:"path" p:"模板 ID" v:"required|max-length:36"`
}

// RemoveTaskReportTemplateRes 是删除模板结果。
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

// GetTaskReportReq 是任务填报详情入参。
type GetTaskReportReq struct {
	g.Meta `path:"/tasks/{id}/report" method:"get" tags:"TaskReport" summary:"任务填报详情"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
}

// GetTaskReportRes 是任务填报详情结果。
// Report 是本任务行；Template 是绑定时的模板快照；Composed/AllocationRows
// 是父级汇总口径；ExcelSources 标记哪些子任务提供了 Excel 附件。
// CanSubmitToParent 仅表示任务有父任务（ParentId 非空）。
type GetTaskReportRes struct {
	Report             TaskReportRowItem           `json:"report"`
	Template           TaskReportTemplateRef       `json:"template"`
	Files              []TaskAttachmentItem        `json:"files"`
	CanEdit            bool                        `json:"canEdit"`
	CanSubmitToParent  bool                        `json:"canSubmitToParent"`
	ParentParticipates bool                        `json:"parentParticipates"`
	Composed           []TaskReportComposedRowItem `json:"composed"`
	HasChildren        bool                        `json:"hasChildren"`
	AllocationRows     []map[string]any            `json:"allocationRows"`
	ExcelSources       []TaskReportExcelSourceItem `json:"excelSources"`
}

// SaveTaskReportDraftReq 是保存草稿入参。
// Revision 必传：服务端据此做乐观并发控制；Draft 为完整草稿，不做增量合并。
type SaveTaskReportDraftReq struct {
	g.Meta   `path:"/tasks/{id}/report/draft" method:"put" tags:"TaskReport" summary:"保存填报草稿"`
	Id       string          `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Revision *int            `json:"revision" p:"版本" v:"required|min:0"`
	Draft    json.RawMessage `json:"draft" p:"草稿"`
}

// SaveTaskReportDraftRes 是保存草稿结果，返回递增后的 revision。
type SaveTaskReportDraftRes struct {
	Revision int `json:"revision"`
}

// SubmitTaskReportReq 是提交填报入参；提交后 synced 固化并触发父级汇总。
type SubmitTaskReportReq struct {
	g.Meta `path:"/tasks/{id}/report/submit" method:"post" tags:"TaskReport" summary:"提交填报给父任务"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
}

// SubmitTaskReportRes 是提交填报结果。
// Pushed 是本次向上推送的数据量：Excel 为工作簿文件数，表格为行数；SyncedAt 是同步时间。
type SubmitTaskReportRes struct {
	Pushed   int     `json:"pushed"`
	SyncedAt *string `json:"syncedAt"`
}

// SetTaskReportParentParticipationReq 是设置「本级是否参与父级汇总」入参。
// 关闭后父级汇总不再包含本任务数据，但本任务自身草稿保留。
type SetTaskReportParentParticipationReq struct {
	g.Meta  `path:"/tasks/{id}/report/parent-participation" method:"post" tags:"TaskReport" summary:"设置本级参与汇总"`
	Id      string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Enabled *bool  `json:"enabled" p:"是否参与" v:"required"`
}

// SetTaskReportParentParticipationRes 是设置参与汇总结果。
type SetTaskReportParentParticipationRes struct {
	ParentParticipates bool `json:"parentParticipates"`
}

// ClearTaskReportParentDraftReq 是清空本级填报入参。
// Revision 同样用于乐观锁；清空只重置草稿，不删除已提交的快照。
type ClearTaskReportParentDraftReq struct {
	g.Meta   `path:"/tasks/{id}/report/clear-parent-draft" method:"post" tags:"TaskReport" summary:"清空本级填报"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Revision *int   `json:"revision" p:"版本" v:"required|min:0"`
}

// ClearTaskReportParentDraftRes 是清空本级填报结果。
type ClearTaskReportParentDraftRes struct {
	Revision           int  `json:"revision"`
	ParentParticipates bool `json:"parentParticipates"`
}

// ExportTaskReportReq 是导出任务填报入参。
// TemplateOnly=true 时只输出空白模板，不带当前数据。
type ExportTaskReportReq struct {
	g.Meta       `path:"/tasks/{id}/report/export" method:"post" tags:"TaskReport" summary:"导出任务填报"`
	Id           string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	TemplateOnly bool   `json:"templateOnly" p:"仅导出模板"`
}

// ExportTaskReportRes 是导出结果，文件以 Base64 内联返回。
type ExportTaskReportRes struct {
	FileBase64 string `json:"fileBase64"`
	FileName   string `json:"fileName,omitempty"`
}

// ExportTaskReportTemplateReq 是导出填报模板入参。
type ExportTaskReportTemplateReq struct {
	g.Meta `path:"/task-report-templates/{id}/export" method:"post" tags:"TaskReport" summary:"导出填报模板"`
	Id     string `json:"id" in:"path" p:"模板 ID" v:"required|max-length:36"`
}

// ExportTaskReportTemplateRes 是导出模板结果，文件以 Base64 内联返回。
type ExportTaskReportTemplateRes struct {
	FileBase64 string `json:"fileBase64"`
	FileName   string `json:"fileName,omitempty"`
}

// TaskReportExcelIssue 是 Excel 解析的一条问题。
// Row 是数据行号（从 0 开始），ExcelRow 是对应表格行号（从 1 开始），
// 两者都为 nil 表示整表级错误。
type TaskReportExcelIssue struct {
	Row      *int   `json:"row"`
	Field    string `json:"field,omitempty"`
	Message  string `json:"message"`
	ExcelRow *int   `json:"excelRow"`
}

// TaskReportExcelMeta 是 Excel 读取的元信息；SheetNames 用于提示用户选错表。
type TaskReportExcelMeta struct {
	SheetName  string   `json:"sheetName"`
	RowCount   int      `json:"rowCount"`
	SheetNames []string `json:"sheetNames"`
}

// PreviewTaskReportExcelReq 是预览任务填报 Excel 入参。
// FileBase64 受请求体上限约束，超限直接拒绝，避免解压炸弹与内存放大。
type PreviewTaskReportExcelReq struct {
	g.Meta     `path:"/tasks/{id}/report/excel/preview" method:"post" tags:"TaskReport" summary:"预览任务填报 Excel"`
	Id         string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	FileBase64 string `json:"fileBase64" p:"文件内容" v:"required|max-length:7000000"`
}

// PreviewTaskReportExcelRes 是 Excel 预览结果。
// Value 是解析后的结构化数据；Issues 非空时前端不应直接导入。
type PreviewTaskReportExcelRes struct {
	Value  any                    `json:"value"`
	Issues []TaskReportExcelIssue `json:"issues"`
	Excel  *TaskReportExcelMeta   `json:"excel,omitempty"`
}

// PreviewTaskReportTemplateExcelReq 是预览模板 Excel 入参。
type PreviewTaskReportTemplateExcelReq struct {
	g.Meta     `path:"/task-report-templates/{id}/excel/preview" method:"post" tags:"TaskReport" summary:"预览填报模板 Excel"`
	Id         string `json:"id" in:"path" p:"模板 ID" v:"required|max-length:36"`
	FileBase64 string `json:"fileBase64" p:"文件内容" v:"required|max-length:7000000"`
}

// PreviewTaskReportTemplateExcelRes 是模板 Excel 预览结果。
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
type GetTaskReportFileURLRes = TaskFileURLRes
