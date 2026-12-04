package v1

import "github.com/gogf/gf/v2/os/gtime"

// FileItem 是文件台账的一行。
type FileItem struct {
	Id          string      `json:"id"`
	Bucket      string      `json:"bucket"`
	ObjectKey   string      `json:"objectKey"`
	OriginName  string      `json:"originName"`
	Ext         string      `json:"ext"`
	ContentType string      `json:"contentType"`
	Size        int64       `json:"size"`
	Hash        string      `json:"hash"`
	Status      int         `json:"status"`
	ThumbURL    *string     `json:"thumbUrl"`
	CreatedAt   *gtime.Time `json:"createTime"`
	UpdatedAt   *gtime.Time `json:"updateTime"`
}

// FileStats 是文件台账统计。
type FileStats struct {
	Total int   `json:"total"`
	Ready int   `json:"ready"`
	Size  int64 `json:"size"`
}

// FilePresignResult 是签发上传地址的结果。
type FilePresignResult struct {
	Instant   bool      `json:"instant"`
	Bucket    string    `json:"bucket"`
	ObjectKey string    `json:"objectKey"`
	UploadURL string    `json:"uploadUrl"`
	ExpiresIn int       `json:"expiresIn"`
	File      *FileItem `json:"file"`
}

// FileURLResult 是文件访问地址。
type FileURLResult struct {
	URL         string `json:"url"`
	OriginName  string `json:"originName"`
	ContentType string `json:"contentType"`
	IsPublic    bool   `json:"isPublic"`
}
