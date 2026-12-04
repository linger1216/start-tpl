package v1

import "github.com/gogf/gf/v2/frame/g"

type ListNoticesReq struct {
	g.Meta `path:"/notices" method:"get" tags:"Notice" summary:"我的通知与未读数"`
	Limit  int `json:"limit" p:"条数" v:"between:0,500"`
}

type ListNoticesRes = NoticeList

type ReadNoticeReq struct {
	g.Meta `path:"/notices/read" method:"post" tags:"Notice" summary:"标记一条通知已读"`
	Id     string `json:"id" p:"投递 ID" v:"required|max-length:36"`
}

type ReadNoticeRes struct {
	Success bool `json:"success"`
}

type ReadAllNoticesReq struct {
	g.Meta `path:"/notices/read-all" method:"post" tags:"Notice" summary:"全部已读"`
}

type ReadAllNoticesRes struct {
	Updated int `json:"updated"`
}

type CreateNoticeReq struct {
	g.Meta  `path:"/notices" method:"post" tags:"Notice" summary:"手动发通知"`
	UserIds []string `json:"userIds" p:"收件人" v:"required|min-length:1|max-length:500"`
	Title   string   `json:"title" p:"标题" v:"required|max-length:128"`
	Body    string   `json:"body" p:"正文" v:"max-length:255"`
	Path    string   `json:"path" p:"跳转路径" v:"max-length:255"`
	Level   string   `json:"level" p:"级别" v:"max-length:16"`
}

type CreateNoticeRes struct {
	Created int `json:"created"`
}

type NoticeHistoryReq struct {
	g.Meta `path:"/notices/history" method:"get" tags:"Notice" summary:"投递记录"`
	Limit  int `json:"limit" p:"条数" v:"between:0,500"`
}

type NoticeHistoryRes struct {
	Rows []NoticeDeliveryItem `json:"rows"`
}

type NoticeAttemptsReq struct {
	g.Meta `path:"/notices/history/{id}/attempts" method:"get" tags:"Notice" summary:"投递尝试记录"`
	Id     string `json:"id" in:"path" p:"投递 ID" v:"required|max-length:36"`
}

type NoticeAttemptsRes struct {
	Rows []NoticeAttemptItem `json:"rows"`
}

type NoticeStreamReq struct {
	g.Meta `path:"/notices/stream" method:"get" tags:"Notice" summary:"通知 SSE 流"`
}

type NoticeStreamRes struct{}
