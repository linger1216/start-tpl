package v1

import "github.com/gogf/gf/v2/frame/g"

type PageFilesReq struct {
	g.Meta   `path:"/files" method:"get" tags:"File" summary:"文件分页台账"`
	Keyword  string `json:"keyword" p:"关键词" v:"max-length:64"`
	Page     int    `json:"page" v:"between:0,100000"`
	PageSize int    `json:"pageSize" v:"between:0,100"`
}

type PageFilesRes struct {
	Items []FileItem `json:"items"`
	Total int        `json:"total"`
	Stats FileStats  `json:"stats"`
}

type ListFilesReq struct {
	g.Meta  `path:"/files/all" method:"get" tags:"File" summary:"文件有限列表"`
	Keyword string `json:"keyword" p:"关键词" v:"max-length:64"`
	Status  *int   `json:"status" p:"状态" v:"in:0,1,2"`
	Limit   int    `json:"limit" p:"条数" v:"between:0,1000"`
}

type ListFilesRes struct {
	Rows []FileItem `json:"rows"`
}

type PresignFileReq struct {
	g.Meta      `path:"/files/presign" method:"post" tags:"File" summary:"签发上传地址"`
	Name        string `json:"name" p:"文件名" v:"required|max-length:255"`
	Size        int64  `json:"size" p:"大小" v:"min:0"`
	ContentType string `json:"contentType" p:"类型" v:"max-length:128"`
	Hash        string `json:"hash" p:"sha256" v:"max-length:64"`
	Kind        string `json:"kind" p:"桶类型" v:"in:public,private"`
}

type PresignFileRes = FilePresignResult

type ConfirmFileReq struct {
	g.Meta    `path:"/files/confirm" method:"post" tags:"File" summary:"确认上传"`
	Bucket    string `json:"bucket" p:"桶" v:"required|max-length:64"`
	ObjectKey string `json:"objectKey" p:"对象键" v:"required|max-length:512"`
	Hash      string `json:"hash" p:"sha256" v:"max-length:64"`
}

type ConfirmFileRes = FileItem

type FileURLReq struct {
	g.Meta   `path:"/files/{id}/url" method:"get" tags:"File" summary:"文件访问地址"`
	Id       string `json:"id" in:"path" p:"ID" v:"required"`
	Download bool   `json:"download" p:"是否下载"`
}

type FileURLRes = FileURLResult

type RenameFileReq struct {
	g.Meta `path:"/files/{id}" method:"patch" tags:"File" summary:"重命名文件"`
	Id     string `json:"id" in:"path" p:"ID" v:"required"`
	Name   string `json:"name" p:"文件名" v:"required|max-length:255"`
}

type RenameFileRes = FileItem

type RemoveFilesReq struct {
	g.Meta `path:"/files" method:"delete" tags:"File" summary:"批量删除文件"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required"`
}

type RemoveFilesRes struct {
	Removed int `json:"removed"`
}
