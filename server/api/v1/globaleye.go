package v1

import "github.com/gogf/gf/v2/frame/g"

type GlobalEyeAccountsReq struct {
	g.Meta `path:"/global-eye/accounts" method:"get" tags:"GlobalEye" summary:"全球眼账户列表"`
}

type GlobalEyeAccountsRes struct {
	Rows []*GlobalEyeAccount `json:"rows"`
}

type GlobalEyeTreeReq struct {
	g.Meta  `path:"/global-eye/tree" method:"get" tags:"GlobalEye" summary:"视频通道树"`
	Account string `json:"account" p:"账户" v:"max-length:128"`
	Refresh bool   `json:"refresh" p:"强制刷新"`
}

type GlobalEyeTreeRes struct {
	Rows []*GlobalEyeNode `json:"rows"`
}

type GlobalEyeStreamReq struct {
	g.Meta    `path:"/global-eye/stream-url" method:"get" tags:"GlobalEye" summary:"通道 HLS 地址"`
	Account   string `json:"account" p:"账户" v:"max-length:128"`
	ChannelId string `json:"channelId" p:"通道 ID" v:"required|max-length:128"`
	Scheme    string `json:"scheme" p:"取流协议" v:"in:HLS,HLS_HTTPS"`
}

type GlobalEyeStreamRes = GlobalEyeStream
