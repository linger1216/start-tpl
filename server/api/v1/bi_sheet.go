package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	bimodel "stacktpl/server/internal/model/bi"
)

// BiSheetRow 是报表列表/详情返回的一行。
type BiSheetRow struct {
	CommonDto
	Name          string              `json:"name"`
	Description   string              `json:"description"`
	Config        bimodel.SheetConfig `json:"config"`
	Share         int                 `json:"share"`
	CreatedByName string              `json:"createdByName"`
	CanManage     bool                `json:"canManage"`
}

// BiSheetInput 是报表创建/更新入参。
type BiSheetInput struct {
	Name        string              `json:"name" p:"名称" v:"required|max-length:128"`
	Description string              `json:"description" p:"说明" v:"max-length:2000"`
	Config      bimodel.SheetConfig `json:"config" p:"报表配置" v:"required"`
	Share       int                 `json:"share" p:"共享" v:"in:0,1"`
	Status      *int                `json:"status" p:"状态" v:"in:0,1"`
}

type ListBiSheetsReq struct {
	g.Meta `path:"/bi/sheets" method:"get" tags:"BI" summary:"报表列表"`
	BiListQuery
	Scope string `json:"scope" p:"可见范围" v:"in:all,owned,sharedByMe,sharedToMe"`
}
type ListBiSheetsRes struct {
	Rows  []BiSheetRow `json:"rows"`
	Total int          `json:"total"`
}

type GetBiSheetReq struct {
	g.Meta `path:"/bi/sheets/{id}" method:"get" tags:"BI" summary:"报表详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetBiSheetRes = BiSheetRow

type CreateBiSheetReq struct {
	g.Meta `path:"/bi/sheets" method:"post" tags:"BI" summary:"新建报表"`
	BiSheetInput
}
type CreateBiSheetRes = BiSheetRow

type UpdateBiSheetReq struct {
	g.Meta `path:"/bi/sheets/{id}" method:"put" tags:"BI" summary:"编辑报表"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	BiSheetInput
}
type UpdateBiSheetRes = BiSheetRow

type DeleteBiSheetReq struct {
	g.Meta `path:"/bi/sheets/{id}" method:"delete" tags:"BI" summary:"删除报表"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DeleteBiSheetRes = RemovedRes

type PreviewBiSheetReq struct {
	g.Meta  `path:"/bi/sheets/preview" method:"post" tags:"BI" summary:"预览报表列数据"`
	Columns []bimodel.SheetPreviewColumn `json:"columns" p:"列配置" v:"required|min-length:1|max-length:100"`
	Total   *bimodel.SheetTotalConfig    `json:"total" p:"合计配置"`
}
type PreviewBiSheetRes = bimodel.SheetPreviewResult

type GetBiSheetCompatReq struct {
	g.Meta      `path:"/bi/sheets/{id}/compat" method:"get" tags:"BI" summary:"检查新指标与报表兼容性"`
	Id          string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	NewMetricId string `json:"newMetricId" p:"新指标 ID" v:"max-length:36"`
}
type GetBiSheetCompatRes = bimodel.SheetCompatResult
