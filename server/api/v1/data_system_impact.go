package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/datasystem"
)

type GetDataDeleteImpactReq struct {
	g.Meta `path:"/data-system/delete-impacts" method:"get" tags:"DataSystem" summary:"删除影响预检"`
	Target string `json:"target" in:"query" p:"对象类型" v:"required|in:data_source,data_pipeline,data_mapping,data_raw,data_subject,data_subject_type"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required|max-length:3699"`
}
type GetDataDeleteImpactRes = datasystem.DeleteImpact
