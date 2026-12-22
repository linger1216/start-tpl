package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	bimodel "stacktpl/server/internal/model/bi"
)

// BiFilterRow 是筛选条件列表/详情返回的一行。
type BiFilterRow struct {
	CommonDto
	Name          string               `json:"name"`
	Description   string               `json:"description"`
	Config        bimodel.FilterConfig `json:"config"`
	Share         int                  `json:"share"`
	CreatedByName string               `json:"createdByName"`
	CanManage     bool                 `json:"canManage"`
}

// BiFilterInput 是筛选条件创建/更新入参。
type BiFilterInput struct {
	Name        string               `json:"name" p:"名称" v:"required|max-length:128"`
	Description string               `json:"description" p:"说明" v:"max-length:2000"`
	Config      bimodel.FilterConfig `json:"config" p:"筛选配置" v:"required"`
	Share       int                  `json:"share" p:"共享" v:"in:0,1"`
	Status      *int                 `json:"status" p:"状态" v:"in:0,1"`
}

type ListBiFiltersReq struct {
	g.Meta `path:"/bi/filters" method:"get" tags:"BI" summary:"筛选条件列表"`
	BiListQuery
}
type ListBiFiltersRes struct {
	Rows  []BiFilterRow `json:"rows"`
	Total int           `json:"total"`
}

type GetBiFilterReq struct {
	g.Meta `path:"/bi/filters/{id}" method:"get" tags:"BI" summary:"筛选条件详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetBiFilterRes = BiFilterRow

type CreateBiFilterReq struct {
	g.Meta `path:"/bi/filters" method:"post" tags:"BI" summary:"新建筛选条件"`
	BiFilterInput
}
type CreateBiFilterRes = BiFilterRow

type UpdateBiFilterReq struct {
	g.Meta `path:"/bi/filters/{id}" method:"put" tags:"BI" summary:"编辑筛选条件"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	BiFilterInput
}
type UpdateBiFilterRes = BiFilterRow

type DeleteBiFilterReq struct {
	g.Meta `path:"/bi/filters/{id}" method:"delete" tags:"BI" summary:"删除筛选条件"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DeleteBiFilterRes = RemovedRes
