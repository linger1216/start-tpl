// Package v1 定义对外 HTTP 请求/响应结构,供 OpenAPI 生成使用。
package v1

import "github.com/gogf/gf/v2/frame/g"

type HealthReq struct {
	g.Meta `path:"/healthz" method:"get" tags:"Health" summary:"存活探针"`
}

type HealthRes struct {
	Status string `json:"status"`
}

type ReadyReq struct {
	g.Meta `path:"/readyz" method:"get" tags:"Health" summary:"就绪探针"`
}

type ReadyRes struct {
	Status string `json:"status"`
}

type HealthDetailReq struct {
	g.Meta `path:"/healthz/detail" method:"get" tags:"Health" summary:"系统健康明细"`
}

type HealthDetailRes struct {
	Status       string `json:"status"`
	Database     bool   `json:"database"`
	Storage      bool   `json:"storage"`
	ScheduledJob int    `json:"scheduledJob"`
	Message      string `json:"message"`
}
