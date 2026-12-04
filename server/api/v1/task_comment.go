// 任务评论与活动日志的 HTTP 契约。
//
// 评论是用户可见的正文，活动日志（logs）是状态机与动作产生的结构化事件，
// 两者共用任务详情页但存储与权限不同：评论按任务可见范围校验，日志只读。
// 评论附件必须引用已上传文件 ID，由 service 核验归属后落 attachment_ref。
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

// ListTaskCommentsReq 是任务评论分页入参；按创建时间升序返回。
type ListTaskCommentsReq struct {
	g.Meta   `path:"/tasks/{id}/comments" method:"get" tags:"Task" summary:"任务评论列表"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Page     int    `json:"page" p:"页码"`
	PageSize int    `json:"pageSize" p:"每页"`
}

// ListTaskCommentsRes 是评论分页结果；Total 为评论总数，不受分页影响。
type ListTaskCommentsRes struct {
	Items    []TaskCommentItem `json:"items"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
}

// CreateTaskCommentReq 是新建评论入参。
// MentionIds 只允许任务相关成员；被提及者会收到站内通知。
type CreateTaskCommentReq struct {
	g.Meta      `path:"/tasks/{id}/comments" method:"post" tags:"Task" summary:"新建任务评论"`
	Id          string   `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Content     string   `json:"content" p:"评论内容" v:"required|max-length:5000"`
	Attachments []string `json:"attachments" p:"附件" v:"max-length:20"`
	MentionIds  []string `json:"mentionIds" p:"提及成员" v:"max-length:50"`
}

// CreateTaskCommentRes 是新建评论结果。
// MentionIds 回显实际生效的提及对象（已过滤非成员/重复项）。
type CreateTaskCommentRes struct {
	Id         string   `json:"id"`
	MentionIds []string `json:"mentionIds"`
}

// RemoveTaskCommentReq 是删除评论入参；仅作者或管理员可删。
type RemoveTaskCommentReq struct {
	g.Meta    `path:"/tasks/{id}/comments/{commentId}" method:"delete" tags:"Task" summary:"删除任务评论"`
	Id        string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	CommentId string `json:"commentId" in:"path" p:"评论 ID" v:"required|max-length:36"`
}

// RemoveTaskCommentRes 是删除评论结果；重复删除视为成功。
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

// ListTaskLogsReq 是任务活动日志分页入参；日志不可编辑、只读。
type ListTaskLogsReq struct {
	g.Meta   `path:"/tasks/{id}/logs" method:"get" tags:"Task" summary:"任务活动日志"`
	Id       string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Page     int    `json:"page" p:"页码"`
	PageSize int    `json:"pageSize" p:"每页"`
}

// ListTaskLogsRes 是活动日志分页结果。
// Detail 保留原始 JSON，前端按 Event 自行决定展示方式。
type ListTaskLogsRes struct {
	Items    []TaskLogItem `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}
