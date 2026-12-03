package v1

import "github.com/gogf/gf/v2/frame/g"

type ParaOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type ParaOptions struct {
	Source string       `json:"source"`
	Values []ParaOption `json:"values,omitempty"`
	Code   string       `json:"code,omitempty"`
}

type ParaItem struct {
	CommonDto
	Key      string       `json:"key"`
	Value    string       `json:"value"`
	Type     int          `json:"type"`
	Group    *string      `json:"group"`
	Remark   *string      `json:"remark"`
	Editable bool         `json:"editable"`
	Options  *ParaOptions `json:"options"`
}

type ListParamsReq struct {
	g.Meta `path:"/params" method:"get" tags:"Para" summary:"参数列表"`
}

type ListParamsRes struct {
	Rows []ParaItem `json:"rows"`
}

type CreateParaReq struct {
	g.Meta   `path:"/params" method:"post" tags:"Para" summary:"新建参数"`
	Key      string       `json:"key" p:"参数名" v:"required|max-length:64"`
	Value    string       `json:"value"`
	Type     int          `json:"type" p:"类型" v:"required|in:1,2,3,4,5"`
	Group    string       `json:"group" p:"分组" v:"max-length:32"`
	Remark   string       `json:"remark" p:"说明" v:"max-length:255"`
	Status   int          `json:"status" p:"状态" v:"in:0,1"`
	Editable *int         `json:"editable" p:"可编辑" v:"in:0,1"`
	Options  *ParaOptions `json:"options"`
}

type CreateParaRes struct {
	Key string `json:"key"`
}

type ParaByKeyReq struct {
	g.Meta `path:"/params/{key}" method:"get" tags:"Para" summary:"按键读取参数"`
	Key    string `json:"key" in:"path" p:"键" v:"required"`
}

type ParaByKeyRes struct {
	Value string `json:"value"`
}

type ParaUpdateReq struct {
	g.Meta   `path:"/params/{key}" method:"put" tags:"Para" summary:"更新参数值"`
	Key      string       `json:"key" in:"path" p:"键" v:"required"`
	Value    string       `json:"value"`
	Type     *int         `json:"type" p:"类型" v:"in:1,2,3,4,5"`
	Group    *string      `json:"group" p:"分组" v:"max-length:32"`
	Remark   *string      `json:"remark" p:"说明" v:"max-length:255"`
	Status   *int         `json:"status" p:"状态" v:"in:0,1"`
	Editable *int         `json:"editable" p:"可编辑" v:"in:0,1"`
	Options  *ParaOptions `json:"options"`
}

type ParaUpdateRes struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type RemoveParamsReq struct {
	g.Meta `path:"/params" method:"delete" tags:"Para" summary:"批量删除参数"`
	Keys   string `json:"keys" in:"query" p:"参数名列表" v:"required"`
}

type RemoveParamsRes struct {
	Removed int `json:"removed"`
}

type ImportParamsReq struct {
	g.Meta `path:"/params/import" method:"post" tags:"Para" summary:"批量导入参数"`
	Rows   []map[string]string `json:"rows" p:"导入行" v:"required|min-length:1|max-length:2000"`
}

type ImportParamsRes struct {
	Total      int              `json:"total"`
	Created    int              `json:"created"`
	Errors     []ImportFeedback `json:"errors"`
	Duplicates []ImportFeedback `json:"duplicates"`
}
