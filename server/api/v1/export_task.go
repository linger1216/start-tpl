package v1

import "github.com/gogf/gf/v2/frame/g"

type ExportTaskItem struct {
	Id           string  `json:"id"`
	Name         string  `json:"name"`
	Resource     string  `json:"resource"`
	Filters      string  `json:"filters"`
	FileName     string  `json:"fileName"`
	FileSize     int64   `json:"fileSize"`
	TaskStatus   string  `json:"taskStatus"`
	ErrorMessage string  `json:"errorMessage"`
	CreatedAt    *string `json:"createdAt"`
	UpdatedAt    *string `json:"updatedAt"`
}

type CreateExportTaskReq struct {
	g.Meta   `path:"/export-tasks" method:"post" tags:"Transfer" summary:"创建导出任务"`
	Name     string            `json:"name" p:"任务名称" v:"required|max-length:128"`
	Resource string            `json:"resource" p:"导出资源" v:"required|in:users,dicts,logs,notice_templates"`
	Filters  map[string]string `json:"filters" p:"筛选条件"`
}
type CreateExportTaskRes = ExportTaskItem

type ListExportTasksReq struct {
	g.Meta   `path:"/export-tasks" method:"get" tags:"Transfer" summary:"导出任务列表"`
	Keyword  string `json:"keyword" in:"query" p:"关键字" v:"max-length:128"`
	Page     int    `json:"page" in:"query" v:"between:0,100000"`
	PageSize int    `json:"pageSize" in:"query" v:"between:0,100"`
}
type ListExportTasksRes struct {
	Rows  []ExportTaskItem `json:"rows"`
	Total int              `json:"total"`
}

type DownloadExportTaskReq struct {
	g.Meta `path:"/export-tasks/{id}/download" method:"get" tags:"Transfer" summary:"下载导出文件"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DownloadExportTaskRes struct {
	Url      string `json:"url"`
	FileName string `json:"fileName"`
}

type RemoveExportTaskReq struct {
	g.Meta `path:"/export-tasks/{id}" method:"delete" tags:"Transfer" summary:"删除导出任务"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type RemoveExportTaskRes struct {
	Removed int `json:"removed"`
}
