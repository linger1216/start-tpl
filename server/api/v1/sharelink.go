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

type ShareLinkInput struct {
	Remark       string   `json:"remark"`
	AllowedPaths []string `json:"allowedPaths"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type CreateShareLinkReq struct {
	g.Meta       `path:"/share-links" method:"post" tags:"ShareLink" summary:"签发访客令牌"`
	Remark       string   `json:"remark"`
	AllowedPaths []string `json:"allowedPaths"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type ShareLinkRes = ShareLinkItem

type UpdateShareLinkReq struct {
	g.Meta       `path:"/share-links/{id}" method:"put" tags:"ShareLink" summary:"修改访客令牌"`
	Id           string   `json:"id" in:"path"`
	Remark       string   `json:"remark"`
	AllowedPaths []string `json:"allowedPaths"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type SetShareLinkStatusReq struct {
	g.Meta `path:"/share-links/{id}/status" method:"put" tags:"ShareLink" summary:"启停访客令牌"`
	Id     string `json:"id" in:"path"`
	Status int    `json:"status"`
}

type SetShareLinkStatusRes struct {
	Status int `json:"status"`
}

type RemoveShareLinkReq struct {
	g.Meta `path:"/share-links/{id}" method:"delete" tags:"ShareLink" summary:"删除访客令牌"`
	Id     string `json:"id" in:"path"`
}
