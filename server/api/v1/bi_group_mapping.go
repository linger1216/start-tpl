package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	bimodel "stacktpl/server/internal/model/bi"
)

// BiGroupMappingRow 是分组映射列表/详情返回的一行。
type BiGroupMappingRow struct {
	CommonDto
	Name          string                    `json:"name"`
	Config        []bimodel.GroupMappingRow `json:"config"`
	Share         int                       `json:"share"`
	CreatedByName string                    `json:"createdByName"`
	CanManage     bool                      `json:"canManage"`
}

// BiGroupMappingInput 是分组映射创建/更新入参。
type BiGroupMappingInput struct {
	Name   string                    `json:"name" p:"名称" v:"required|max-length:128"`
	Config []bimodel.GroupMappingRow `json:"config" p:"映射配置"`
	Share  int                       `json:"share" p:"共享" v:"in:0,1"`
	Status *int                      `json:"status" p:"状态" v:"in:0,1"`
}

type ListBiGroupMappingsReq struct {
	g.Meta `path:"/bi/group-mappings" method:"get" tags:"BI" summary:"分组映射列表"`
	BiListQuery
}
type ListBiGroupMappingsRes struct {
	Rows  []BiGroupMappingRow `json:"rows"`
	Total int                 `json:"total"`
}

type GetBiGroupMappingReq struct {
	g.Meta `path:"/bi/group-mappings/{id}" method:"get" tags:"BI" summary:"分组映射详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetBiGroupMappingRes = BiGroupMappingRow

type CreateBiGroupMappingReq struct {
	g.Meta `path:"/bi/group-mappings" method:"post" tags:"BI" summary:"新建分组映射"`
	BiGroupMappingInput
}
type CreateBiGroupMappingRes = BiGroupMappingRow

type UpdateBiGroupMappingReq struct {
	g.Meta `path:"/bi/group-mappings/{id}" method:"put" tags:"BI" summary:"编辑分组映射"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	BiGroupMappingInput
}
type UpdateBiGroupMappingRes = BiGroupMappingRow

type DeleteBiGroupMappingReq struct {
	g.Meta `path:"/bi/group-mappings/{id}" method:"delete" tags:"BI" summary:"删除分组映射"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DeleteBiGroupMappingRes = RemovedRes
