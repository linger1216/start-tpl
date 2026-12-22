package v1

import "github.com/gogf/gf/v2/frame/g"

// BiUserBrief 是分享/评论返回里的用户简要信息。
type BiUserBrief struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// BiShareRow 是分享列表/创建返回的一行。
type BiShareRow struct {
	Id            string       `json:"id"`
	TargetType    string       `json:"targetType"`
	TargetId      string       `json:"targetId"`
	TargetName    string       `json:"targetName"`
	ToUser        *BiUserBrief `json:"toUser"`
	FromUser      *BiUserBrief `json:"fromUser"`
	Permission    string       `json:"permission"`
	ParentShareId *string      `json:"parentShareId"`
	ChildCount    int          `json:"childCount"`
	CreatedAt     *string      `json:"createdAt"`
}

// BiShareGrantee 是目标资源的直接接收人。
type BiShareGrantee struct {
	ShareId    string  `json:"shareId"`
	UserId     string  `json:"userId"`
	UserName   string  `json:"userName"`
	UserEmail  string  `json:"userEmail"`
	Permission string  `json:"permission"`
	CreatedAt  *string `json:"createdAt"`
}

type ListBiSharesReq struct {
	g.Meta    `path:"/bi/shares" method:"get" tags:"BI" summary:"分享列表"`
	Direction string `json:"direction" p:"方向" v:"in:from,to"`
}
type ListBiSharesRes = []BiShareRow

type CreateBiShareReq struct {
	g.Meta        `path:"/bi/shares" method:"post" tags:"BI" summary:"批量创建分享"`
	TargetType    string   `json:"targetType" p:"目标类型" v:"required|in:METRIC,SHEET,REPORT"`
	TargetId      string   `json:"targetId" p:"目标 ID" v:"required|max-length:36"`
	ToUserIds     []string `json:"toUserIds" p:"接收人" v:"required|min-length:1|max-length:50"`
	Permission    string   `json:"permission" p:"权限" v:"required|in:ALLOW,DENY"`
	ParentShareId string   `json:"parentShareId" p:"父分享 ID" v:"max-length:36"`
}
type CreateBiShareRes = []BiShareRow

type DeleteBiShareReq struct {
	g.Meta `path:"/bi/shares/{id}" method:"delete" tags:"BI" summary:"撤销分享"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DeleteBiShareRes = RemovedRes

type ListBiShareGranteesReq struct {
	g.Meta     `path:"/bi/shares/grantees" method:"get" tags:"BI" summary:"目标资源的直接接收人"`
	TargetType string `json:"targetType" p:"目标类型" v:"required|in:METRIC,SHEET,REPORT"`
	TargetId   string `json:"targetId" p:"目标 ID" v:"required|max-length:36"`
}
type ListBiShareGranteesRes = []BiShareGrantee

type RevokeBiShareGrantReq struct {
	g.Meta     `path:"/bi/shares/revoke-grant" method:"post" tags:"BI" summary:"按目标与接收人撤销授权"`
	TargetType string `json:"targetType" p:"目标类型" v:"required|in:METRIC,SHEET,REPORT"`
	TargetId   string `json:"targetId" p:"目标 ID" v:"required|max-length:36"`
	ToUserId   string `json:"toUserId" p:"接收人 ID" v:"required|max-length:36"`
}
type RevokeBiShareGrantRes struct {
	Removed int `json:"removed"`
}
