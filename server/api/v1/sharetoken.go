package v1

import "github.com/gogf/gf/v2/frame/g"

type ShareTokenItem struct {
	CommonDto
	Token        string   `json:"token"`
	Remark       string   `json:"remark"`
	AllowedPaths []string `json:"allowedPaths"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type ListShareTokensReq struct {
	g.Meta `path:"/share-tokens" method:"get" tags:"ShareToken" summary:"访客令牌列表"`
}

type ListShareTokensRes struct {
	Rows []ShareTokenItem `json:"rows"`
}

type ShareTokenInput struct {
	Remark       string   `json:"remark"`
	AllowedPaths []string `json:"allowedPaths"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type CreateShareTokenReq struct {
	g.Meta       `path:"/share-tokens" method:"post" tags:"ShareToken" summary:"签发访客令牌"`
	Remark       string   `json:"remark"`
	AllowedPaths []string `json:"allowedPaths"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type ShareTokenRes = ShareTokenItem

type UpdateShareTokenReq struct {
	g.Meta       `path:"/share-tokens/{id}" method:"put" tags:"ShareToken" summary:"修改访客令牌"`
	Id           string   `json:"id" in:"path"`
	Remark       string   `json:"remark"`
	AllowedPaths []string `json:"allowedPaths"`
	ExpiresAt    *string  `json:"expiresAt"`
}

type SetShareTokenStatusReq struct {
	g.Meta `path:"/share-tokens/{id}/status" method:"put" tags:"ShareToken" summary:"启停访客令牌"`
	Id     string `json:"id" in:"path"`
	Status int    `json:"status"`
}

type SetShareTokenStatusRes struct {
	Status int `json:"status"`
}

type RemoveShareTokenReq struct {
	g.Meta `path:"/share-tokens/{id}" method:"delete" tags:"ShareToken" summary:"删除访客令牌"`
	Id     string `json:"id" in:"path"`
}
