package v1

import "github.com/gogf/gf/v2/frame/g"

type NoticeTemplateItem struct {
	Id        string  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
	Path      string  `json:"path"`
	Level     string  `json:"level"`
	Remark    string  `json:"remark"`
	Status    int     `json:"status"`
	CreatedAt *string `json:"createdAt"`
	UpdatedAt *string `json:"updatedAt"`
}

type NoticeTemplateInput struct {
	Code   string `json:"code" p:"模板编码" v:"required|max-length:64"`
	Name   string `json:"name" p:"模板名称" v:"required|max-length:128"`
	Title  string `json:"title" p:"通知标题" v:"required|max-length:128"`
	Body   string `json:"body" p:"正文" v:"max-length:2000"`
	Path   string `json:"path" p:"跳转路径" v:"max-length:255"`
	Level  string `json:"level" p:"类型" v:"required|in:info,success,warn,danger"`
	Remark string `json:"remark" p:"备注" v:"max-length:255"`
	Status *int   `json:"status" p:"状态" v:"in:0,1"`
}

type ListNoticeTemplatesReq struct {
	g.Meta  `path:"/notice-templates" method:"get" tags:"Notice" summary:"通知模板列表"`
	Keyword string `json:"keyword" in:"query" p:"关键字" v:"max-length:128"`
	Status  *int   `json:"status" in:"query" p:"状态" v:"in:0,1"`
}
type ListNoticeTemplatesRes struct {
	Rows []NoticeTemplateItem `json:"rows"`
}

type CreateNoticeTemplateReq struct {
	g.Meta `path:"/notice-templates" method:"post" tags:"Notice" summary:"新增通知模板"`
	NoticeTemplateInput
}
type CreateNoticeTemplateRes = NoticeTemplateItem

type UpdateNoticeTemplateReq struct {
	g.Meta `path:"/notice-templates/{id}" method:"put" tags:"Notice" summary:"编辑通知模板"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	NoticeTemplateInput
}
type UpdateNoticeTemplateRes = NoticeTemplateItem

type RemoveNoticeTemplateReq struct {
	g.Meta `path:"/notice-templates/{id}" method:"delete" tags:"Notice" summary:"删除通知模板"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type RemoveNoticeTemplateRes struct {
	Removed int `json:"removed"`
}
