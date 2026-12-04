package v1

import "github.com/gogf/gf/v2/frame/g"

type GlobalEyeTreeReq struct {
	g.Meta  `path:"/global-eye/tree" method:"get" tags:"GlobalEye" summary:"视频通道树"`
	Refresh bool `json:"refresh" p:"强制刷新"`
}

type GlobalEyeTreeRes struct {
	Rows []*GlobalEyeNode `json:"rows"`
}

type GlobalEyeStreamReq struct {
	g.Meta    `path:"/global-eye/stream-url" method:"get" tags:"GlobalEye" summary:"通道 HLS 地址"`
	ChannelId string `json:"channelId" p:"通道 ID" v:"required|max-length:128"`
}

type GlobalEyeStreamRes = GlobalEyeStream
