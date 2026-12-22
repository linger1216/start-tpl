package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	bimodel "stacktpl/server/internal/model/bi"
)

// ImportableBiDataSourcesReq 查询当前用户可导入的数据系统资源。
type ImportableBiDataSourcesReq struct {
	g.Meta `path:"/bi/data-sources/importable" method:"get" tags:"BI" summary:"可导入的数据系统资源"`
}
type ImportableBiDataSourcesRes = bimodel.ImportableDataSources

// BiDataSourceImportItem 是批量导入的一项。
type BiDataSourceImportItem struct {
	Kind  string `json:"kind" p:"导入类型" v:"required|in:database,raw,subject"`
	RefId string `json:"refId" p:"引用 ID" v:"required|max-length:64"`
}

type ImportBiDataSourcesReq struct {
	g.Meta `path:"/bi/data-sources/import" method:"post" tags:"BI" summary:"批量导入数据系统资源为 BI 数据源"`
	Items  []BiDataSourceImportItem `json:"items" p:"导入项" v:"required|min-length:1|max-length:50"`
}

// BiDataSourceImportSkipped 是导入时被跳过的一项。
type BiDataSourceImportSkipped struct {
	RefId  string `json:"refId"`
	Reason string `json:"reason"`
}

type ImportBiDataSourcesRes struct {
	Rows    []BiDataSourceRow           `json:"rows"`
	Skipped []BiDataSourceImportSkipped `json:"skipped"`
}
