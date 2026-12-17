package v1

import "github.com/gogf/gf/v2/frame/g"

type DataBureauResourcesReq struct {
	g.Meta `path:"/data-bureau/resources" method:"get" tags:"DataBureau" summary:"数据局视频点位"`
}

type DataBureauResourcesRes struct {
	Rows []*DataBureauResource `json:"rows"`
}

type DataBureauStreamReq struct {
	g.Meta     `path:"/data-bureau/stream-url" method:"get" tags:"DataBureau" summary:"数据局视频播放地址"`
	ResourceId string `json:"resourceId" p:"资源编号" v:"required|max-length:128"`
}

type DataBureauStreamRes = DataBureauStream
