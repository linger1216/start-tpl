package v1

import "github.com/gogf/gf/v2/frame/g"

// BiCommentMention 是评论里的一次 @提及。
type BiCommentMention struct {
	Id   string      `json:"id"`
	User BiUserBrief `json:"user"`
}

// BiCommentItem 是评论及其回复。
type BiCommentItem struct {
	Id         string             `json:"id"`
	TargetType string             `json:"targetType"`
	TargetId   string             `json:"targetId"`
	UserId     string             `json:"userId"`
	Content    string             `json:"content"`
	ParentId   *string            `json:"parentId"`
	CreatedAt  *string            `json:"createdAt"`
	UpdatedAt  *string            `json:"updatedAt"`
	User       BiUserBrief        `json:"user"`
	Mentions   []BiCommentMention `json:"mentions"`
	Replies    []BiCommentItem    `json:"replies"`
}

type ListBiCommentsReq struct {
	g.Meta     `path:"/bi/comments" method:"get" tags:"BI" summary:"评论列表"`
	TargetType string `json:"targetType" p:"目标类型" v:"required|in:METRIC,SHEET,REPORT"`
	TargetId   string `json:"targetId" p:"目标 ID" v:"required|max-length:36"`
}
type ListBiCommentsRes = []BiCommentItem

type CreateBiCommentReq struct {
	g.Meta     `path:"/bi/comments" method:"post" tags:"BI" summary:"发表评论"`
	TargetType string   `json:"targetType" p:"目标类型" v:"required|in:METRIC,SHEET,REPORT"`
	TargetId   string   `json:"targetId" p:"目标 ID" v:"required|max-length:36"`
	Content    string   `json:"content" p:"评论内容" v:"required|max-length:2000"`
	ParentId   string   `json:"parentId" p:"父评论 ID" v:"max-length:36"`
	Mentions   []string `json:"mentions" p:"提及用户" v:"max-length:50"`
}
type CreateBiCommentRes = BiCommentItem

type DeleteBiCommentReq struct {
	g.Meta `path:"/bi/comments/{id}" method:"delete" tags:"BI" summary:"删除评论"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type DeleteBiCommentRes = RemovedRes
