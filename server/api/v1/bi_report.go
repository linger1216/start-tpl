package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	bimodel "stacktpl/server/internal/model/bi"
)

// BiReportRow 是报告列表/详情返回的一行。
type BiReportRow struct {
	CommonDto
	Name          string               `json:"name"`
	Description   string               `json:"description"`
	Config        bimodel.ReportConfig `json:"config"`
	Share         int                  `json:"share"`
	CreatedByName string               `json:"createdByName"`
	CanManage     bool                 `json:"canManage"`
}

// BiReportInput 是报告创建/更新入参。
type BiReportInput struct {
	Name        string               `json:"name" p:"名称" v:"required|max-length:191"`
	Description string               `json:"description" p:"说明" v:"max-length:2000"`
	Config      bimodel.ReportConfig `json:"config" p:"报告配置" v:"required"`
	Share       int                  `json:"share" p:"共享" v:"in:0,1"`
	Status      *int                 `json:"status" p:"状态" v:"in:0,1"`
}

type ListBiReportsReq struct {
	g.Meta `path:"/bi/reports" method:"get" tags:"BI" summary:"报告列表"`
	BiListQuery
	Scope string `json:"scope" p:"可见范围" v:"in:all,owned,sharedByMe,sharedToMe"`
}
type ListBiReportsRes struct {
	Rows  []BiReportRow `json:"rows"`
	Total int           `json:"total"`
}

type GetBiReportReq struct {
	g.Meta `path:"/bi/reports/{id}" method:"get" tags:"BI" summary:"报告详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetBiReportRes = BiReportRow

type CreateBiReportReq struct {
	g.Meta `path:"/bi/reports" method:"post" tags:"BI" summary:"新建报告"`
	BiReportInput
}
type CreateBiReportRes = BiReportRow

type UpdateBiReportReq struct {
	g.Meta `path:"/bi/reports/{id}" method:"put" tags:"BI" summary:"编辑报告"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	BiReportInput
}
type UpdateBiReportRes = BiReportRow

type DeleteBiReportReq struct {
	g.Meta `path:"/bi/reports/{id}" method:"delete" tags:"BI" summary:"删除报告"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DeleteBiReportRes = RemovedRes

type CloneBiReportReq struct {
	g.Meta `path:"/bi/reports/{id}/clone" method:"post" tags:"BI" summary:"复制报告"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type CloneBiReportRes = BiReportRow
