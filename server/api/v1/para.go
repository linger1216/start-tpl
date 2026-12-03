package v1

import "github.com/gogf/gf/v2/frame/g"

type ParaByKeyReq struct {
	g.Meta `path:"/params/{key}" method:"get" tags:"Para" summary:"按键读取参数"`
	Key    string `json:"key" in:"path" p:"键" v:"required"`
}

type ParaByKeyRes struct {
	Value string `json:"value"`
}

type ParaUpdateReq struct {
	g.Meta `path:"/params/{key}" method:"put" tags:"Para" summary:"更新参数值"`
	Key    string `json:"key" in:"path" p:"键" v:"required"`
	Value  string `json:"value"`
}

type ParaUpdateRes struct{}
