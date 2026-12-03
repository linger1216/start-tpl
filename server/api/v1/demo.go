package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/service/demo"
)

type ListDemoGridReq struct {
	g.Meta `path:"/demo-grid" method:"get" tags:"DemoGrid" summary:"网格履职列表(数据范围已应用)"`
}

type ListDemoGridRes struct {
	Rows []demo.Row `json:"rows"`
}
