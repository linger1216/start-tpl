package v1

import "github.com/gogf/gf/v2/frame/g"

type ShareLinkItem struct {
	CommonDto
	Token        string   `json:"token"`
	Remark       string   `json:"remark"`
	AllowedPaths []string `json:"allowedPaths"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type ListShareLinksReq struct {
	g.Meta `path:"/share-links" method:"get" tags:"ShareLink" summary:"访客令牌列表"`
}

type ListShareLinksRes struct {
	Rows []ShareLinkItem `json:"rows"`
}

type CreateShareLinkReq struct {
	g.Meta       `path:"/share-links" method:"post" tags:"ShareLink" summary:"签发访客令牌"`
	Remark       string   `json:"remark" p:"备注" v:"max-length:255"`
	AllowedPaths []string `json:"allowedPaths" p:"链接入口" v:"required|min-length:1"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type ShareLinkRes = ShareLinkItem

type UpdateShareLinkReq struct {
	g.Meta       `path:"/share-links/{id}" method:"put" tags:"ShareLink" summary:"修改访客令牌"`
	Id           string   `json:"id" in:"path" p:"ID" v:"required"`
	Remark       string   `json:"remark" p:"备注" v:"max-length:255"`
	AllowedPaths []string `json:"allowedPaths" p:"链接入口" v:"required|min-length:1"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type SetShareLinkStatusReq struct {
	g.Meta `path:"/share-links/{id}/status" method:"put" tags:"ShareLink" summary:"启停访客令牌"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
	Status int    `json:"status" p:"状态" v:"required|in:0,1"`
}

type SetShareLinkStatusRes struct {
	Status int `json:"status"`
}

type RemoveShareLinkReq struct {
	g.Meta `path:"/share-links/{id}" method:"delete" tags:"ShareLink" summary:"删除访客令牌"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
}
