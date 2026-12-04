package v1

import "github.com/gogf/gf/v2/frame/g"

type DictValueItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type DictItem struct {
	CommonDto
	Code   string          `json:"code"`
	Name   string          `json:"name"`
	Items  []DictValueItem `json:"items"`
	Remark *string         `json:"remark"`
}

type ListDictsReq struct {
	g.Meta `path:"/dicts" method:"get" tags:"Dict" summary:"字典列表"`
}

type ListDictsRes struct {
	Rows []DictItem `json:"rows"`
}

type DictOptionRef struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ListDictOptionsReq struct {
	g.Meta `path:"/dicts/options" method:"get" tags:"Dict" summary:"可选字典(code/name)"`
}

type ListDictOptionsRes struct {
	Rows []DictOptionRef `json:"rows"`
}

// DictReportOption 是填报模板可引用的字典选项。
type DictReportOption struct {
	Code   string   `json:"code"`
	Name   string   `json:"name"`
	Labels []string `json:"labels"`
}

// ListDictReportOptionsReq 是填报模板字典候选入参。
type ListDictReportOptionsReq struct {
	g.Meta `path:"/dicts/report-options" method:"get" tags:"Dict" summary:"填报模板字典候选"`
}

// ListDictReportOptionsRes 是启用字典的候选列表。
type ListDictReportOptionsRes = []DictReportOption

type DictByCodeReq struct {
	g.Meta `path:"/dicts/{code}" method:"get" tags:"Dict" summary:"按编码读取启用的字典"`
	Code   string `json:"code" in:"path" p:"编码" v:"required"`
}

type DictByCodeRes = DictItem

type CreateDictReq struct {
	g.Meta `path:"/dicts" method:"post" tags:"Dict" summary:"新建字典"`
	Code   string          `json:"code" p:"编码" v:"required|max-length:64"`
	Name   string          `json:"name" p:"名称" v:"required|max-length:32"`
	Items  []DictValueItem `json:"items"`
	Remark *string         `json:"remark" p:"备注" v:"max-length:255"`
	Status *int            `json:"status" p:"状态" v:"in:0,1"`
}

type CreateDictRes = DictItem

type UpdateDictReq struct {
	g.Meta `path:"/dicts/{code}" method:"put" tags:"Dict" summary:"修改字典"`
	Code   string          `json:"code" in:"path" p:"编码" v:"required"`
	Name   string          `json:"name" p:"名称" v:"required|max-length:32"`
	Items  []DictValueItem `json:"items"`
	Remark *string         `json:"remark" p:"备注" v:"max-length:255"`
	Status int             `json:"status" p:"状态" v:"required|in:0,1"`
}

type UpdateDictRes struct {
	Code string `json:"code"`
}

type RemoveDictsReq struct {
	g.Meta `path:"/dicts" method:"delete" tags:"Dict" summary:"批量删除字典"`
	Codes  string `json:"codes" in:"query" p:"编码列表" v:"required"`
}

type RemoveDictsRes struct {
	Removed int `json:"removed"`
}

type ImportDictsReq struct {
	g.Meta `path:"/dicts/import" method:"post" tags:"Dict" summary:"批量导入字典项"`
	Rows   []map[string]string `json:"rows" p:"导入行" v:"required|min-length:1|max-length:2000"`
}

type ImportDictsRes struct {
	Total      int              `json:"total"`
	Created    int              `json:"created"`
	Errors     []ImportFeedback `json:"errors"`
	Duplicates []ImportFeedback `json:"duplicates"`
}
