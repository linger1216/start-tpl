package v1

import (
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
)

// TaskCommentItem 是任务评论。
type TaskCommentItem struct {
	Id          string               `json:"id"`
	TaskId      string               `json:"taskId"`
	AuthorId    string               `json:"authorId"`
	AuthorName  *string              `json:"authorName"`
	Content     string               `json:"content"`
	Attachments []TaskAttachmentItem `json:"attachments"`
	CreatedAt   *string              `json:"createdAt"`
}

type ListTaskCommentsReq struct {
	g.Meta   `path:"/tasks/{id}/comments" method:"get" tags:"Task" summary:"任务评论列表"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Page     int    `json:"page" p:"页码"`
	PageSize int    `json:"pageSize" p:"每页"`
}

type ListTaskCommentsRes struct {
	Items    []TaskCommentItem `json:"items"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
}

type CreateTaskCommentReq struct {
	g.Meta      `path:"/tasks/{id}/comments" method:"post" tags:"Task" summary:"新建任务评论"`
	Id          string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Content     string   `json:"content" p:"评论内容" v:"required|max-length:5000"`
	Attachments []string `json:"attachments" p:"附件" v:"max-length:20"`
	MentionIds  []string `json:"mentionIds" p:"提及成员" v:"max-length:50"`
}

type CreateTaskCommentRes struct {
	Id         string   `json:"id"`
	MentionIds []string `json:"mentionIds"`
}

type RemoveTaskCommentReq struct {
	g.Meta    `path:"/tasks/{id}/comments/{commentId}" method:"delete" tags:"Task" summary:"删除任务评论"`
	Id        string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	CommentId string `json:"commentId" in:"path" p:"评论 ID" v:"required|max-length:36"`
}

type RemoveTaskCommentRes struct {
	Success bool `json:"success"`
}

// TaskLogItem 是任务活动流中的一条日志。
type TaskLogItem struct {
	Id         string          `json:"id"`
	Event      string          `json:"event"`
	FromStatus *string         `json:"fromStatus"`
	ToStatus   *string         `json:"toStatus"`
	TargetId   *string         `json:"targetId"`
	TargetName *string         `json:"targetName"`
	ActorId    string          `json:"actorId"`
	ActorName  *string         `json:"actorName"`
	Detail     json.RawMessage `json:"detail"`
	Excerpt    *string         `json:"excerpt"`
	CreatedAt  *string         `json:"createdAt"`
}

type ListTaskLogsReq struct {
	g.Meta   `path:"/tasks/{id}/logs" method:"get" tags:"Task" summary:"任务活动日志"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Page     int    `json:"page" p:"页码"`
	PageSize int    `json:"pageSize" p:"每页"`
}

type ListTaskLogsRes struct {
	Items    []TaskLogItem `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}
