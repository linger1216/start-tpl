package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	bimodel "stacktpl/server/internal/model/bi"
)

// BiListQuery 是 BI 模块列表接口的公共分页/关键字参数。
type BiListQuery struct {
	Page     int    `json:"page" p:"页码" v:"min:1|max:1000000"`
	PageSize int    `json:"pageSize" p:"每页条数" v:"min:1|max:100"`
	Keyword  string `json:"keyword" p:"关键字" v:"max-length:128"`
	Status   *int   `json:"status" p:"状态" v:"in:0,1"`
}

// BiDataSourceRow 是数据源列表/详情返回的一行。
type BiDataSourceRow struct {
	CommonDto
	Name          string             `json:"name"`
	SourceType    string             `json:"sourceType"`
	RefID         string             `json:"refId"`
	RefName       string             `json:"refName"`
	Connection    bimodel.Connection `json:"connection"`
	Share         int                `json:"share"`
	CreatedByName string             `json:"createdByName"`
	CanManage     bool               `json:"canManage"`
}

// BiDataSourceInput 是数据源创建/更新入参。
type BiDataSourceInput struct {
	Name       string             `json:"name" p:"名称" v:"required|max-length:128"`
	SourceType string             `json:"sourceType" p:"数据源类型" v:"required|in:mysql,postgresql"`
	Connection bimodel.Connection `json:"connection" p:"连接配置" v:"required"`
	Share      int                `json:"share" p:"共享" v:"in:0,1"`
	Status     *int               `json:"status" p:"状态" v:"in:0,1"`
}

type ListBiDataSourcesReq struct {
	g.Meta `path:"/bi/data-sources" method:"get" tags:"BI" summary:"BI 数据源列表"`
	BiListQuery
}
type ListBiDataSourcesRes struct {
	Rows  []BiDataSourceRow `json:"rows"`
	Total int               `json:"total"`
}

type GetBiDataSourceReq struct {
	g.Meta `path:"/bi/data-sources/{id}" method:"get" tags:"BI" summary:"BI 数据源详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetBiDataSourceRes = BiDataSourceRow

type CreateBiDataSourceReq struct {
	g.Meta `path:"/bi/data-sources" method:"post" tags:"BI" summary:"新建 BI 数据源"`
	BiDataSourceInput
}
type CreateBiDataSourceRes = BiDataSourceRow

// BiDataSourceConnectionInput 是更新/探测数据源时可选传入的连接配置。
// 引用型/内置数据源会忽略该字段;普通数据源仍由服务层校验完整性。
type BiDataSourceConnectionInput struct {
	Host     string `json:"host" p:"主机" v:"max-length:255"`
	Port     int    `json:"port" p:"端口" v:"between:0,65535"`
	Database string `json:"database" p:"数据库名" v:"max-length:128"`
	Username string `json:"username" p:"用户名" v:"max-length:128"`
	Password string `json:"password" p:"密码" v:"max-length:255"`
}

type BiDataSourceUpdateInput struct {
	Name       string                       `json:"name" p:"名称" v:"required|max-length:128"`
	SourceType string                       `json:"sourceType" p:"数据源类型" v:"in:mysql,postgresql,internal_raw,internal_subject"`
	Connection *BiDataSourceConnectionInput `json:"connection" p:"连接配置"`
	Share      int                          `json:"share" p:"共享" v:"in:0,1"`
	Status     *int                         `json:"status" p:"状态" v:"in:0,1"`
}

type UpdateBiDataSourceReq struct {
	g.Meta `path:"/bi/data-sources/{id}" method:"put" tags:"BI" summary:"编辑 BI 数据源"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	BiDataSourceUpdateInput
}
type UpdateBiDataSourceRes = BiDataSourceRow

type DeleteBiDataSourceReq struct {
	g.Meta `path:"/bi/data-sources/{id}" method:"delete" tags:"BI" summary:"删除 BI 数据源"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DeleteBiDataSourceRes = RemovedRes

type ProbeBiDataSourceReq struct {
	g.Meta     `path:"/bi/data-sources/probe" method:"post" tags:"BI" summary:"探测 BI 数据源连接"`
	Id         string                       `json:"id" p:"数据源 ID" v:"max-length:36"`
	SourceType string                       `json:"sourceType" p:"数据源类型" v:"required|in:mysql,postgresql,internal_raw,internal_subject"`
	Connection *BiDataSourceConnectionInput `json:"connection" p:"连接配置"`
}
type ProbeBiDataSourceRes = bimodel.ProbeResult

type GetBiDataSourceSchemaReq struct {
	g.Meta `path:"/bi/data-sources/{id}/schema" method:"get" tags:"BI" summary:"读取 BI 数据源表结构"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetBiDataSourceSchemaRes = bimodel.SchemaResult

type ListBiDataSourceFieldValuesReq struct {
	g.Meta    `path:"/bi/data-sources/{id}/field-values" method:"post" tags:"BI" summary:"提取字段去重值及出现次数"`
	Id        string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	TableName string `json:"tableName" p:"表名" v:"required|max-length:128"`
	Field     string `json:"field" p:"字段" v:"required|max-length:128"`
	Limit     *int   `json:"limit" p:"限制条数" v:"between:1,200"`
}
type ListBiDataSourceFieldValuesRes = bimodel.FieldValuesResult
