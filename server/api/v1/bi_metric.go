package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	bimodel "stacktpl/server/internal/model/bi"
)

// BiMetricRow 是指标列表/详情返回的一行。
type BiMetricRow struct {
	CommonDto
	Name          string               `json:"name"`
	Description   string               `json:"description"`
	Config        bimodel.MetricConfig `json:"config"`
	Share         int                  `json:"share"`
	CreatedByName string               `json:"createdByName"`
	CanManage     bool                 `json:"canManage"`
}

// BiMetricInput 是指标创建/更新入参。
type BiMetricInput struct {
	Name        string               `json:"name" p:"名称" v:"required|max-length:128"`
	Description string               `json:"description" p:"说明" v:"max-length:2000"`
	Config      bimodel.MetricConfig `json:"config" p:"指标配置" v:"required"`
	Share       int                  `json:"share" p:"共享" v:"in:0,1"`
	Status      *int                 `json:"status" p:"状态" v:"in:0,1"`
}

type ListBiMetricsReq struct {
	g.Meta `path:"/bi/metrics" method:"get" tags:"BI" summary:"指标列表"`
	BiListQuery
	Scope string `json:"scope" p:"可见范围" v:"in:all,owned,sharedByMe,sharedToMe"`
}
type ListBiMetricsRes struct {
	Rows  []BiMetricRow `json:"rows"`
	Total int           `json:"total"`
}

type GetBiMetricReq struct {
	g.Meta `path:"/bi/metrics/{id}" method:"get" tags:"BI" summary:"指标详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetBiMetricRes = BiMetricRow

type CreateBiMetricReq struct {
	g.Meta `path:"/bi/metrics" method:"post" tags:"BI" summary:"新建指标"`
	BiMetricInput
}
type CreateBiMetricRes = BiMetricRow

type UpdateBiMetricReq struct {
	g.Meta `path:"/bi/metrics/{id}" method:"put" tags:"BI" summary:"编辑指标"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	BiMetricInput
}
type UpdateBiMetricRes = BiMetricRow

type DeleteBiMetricReq struct {
	g.Meta `path:"/bi/metrics/{id}" method:"delete" tags:"BI" summary:"删除指标"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DeleteBiMetricRes = RemovedRes

type PreviewBiMetricReq struct {
	g.Meta     `path:"/bi/metrics/preview" method:"post" tags:"BI" summary:"预览指标配置"`
	Config     bimodel.MetricConfig `json:"config" p:"指标配置" v:"required"`
	TimeRange  *bimodel.TimeRange   `json:"timeRange" p:"时间范围"`
	Page       int                  `json:"page" p:"页码" v:"min:1|max:1000000"`
	PageSize   int                  `json:"pageSize" p:"每页条数" v:"min:1|max:100"`
	GroupValue string               `json:"groupValue" p:"分组值" v:"max-length:1024"`
}
type PreviewBiMetricRes = bimodel.PreviewResult

type QueryBiMetricReq struct {
	g.Meta     `path:"/bi/metrics/{id}/query" method:"post" tags:"BI" summary:"查询指标数据"`
	Id         string             `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	TimeRange  *bimodel.TimeRange `json:"timeRange" p:"时间范围"`
	Page       int                `json:"page" p:"页码" v:"min:1|max:1000000"`
	PageSize   int                `json:"pageSize" p:"每页条数" v:"min:1|max:100"`
	GroupValue string             `json:"groupValue" p:"分组值" v:"max-length:1024"`
}
type QueryBiMetricRes = bimodel.PreviewResult
