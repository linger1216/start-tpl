package v1

import "github.com/gogf/gf/v2/os/gtime"

// NoticeItem 是「我的通知」的一行。
type NoticeItem struct {
	Id         string      `json:"id"`
	Title      string      `json:"title"`
	Body       *string     `json:"body"`
	Path       *string     `json:"path"`
	Level      string      `json:"level"`
	Read       bool        `json:"read"`
	CreateTime *gtime.Time `json:"createTime"`
}

// NoticeList 是通知列表与未读数。
type NoticeList struct {
	Items  []NoticeItem `json:"items"`
	Unread int          `json:"unread"`
}

// NoticeDeliveryItem 是投递记录。
type NoticeDeliveryItem struct {
	Id            string      `json:"id"`
	Title         string      `json:"title"`
	RecipientName *string     `json:"recipientName"`
	Channel       string      `json:"channel"`
	Status        string      `json:"status"`
	Attempts      int         `json:"attempts"`
	Error         *string     `json:"error"`
	CreatedAt     *gtime.Time `json:"createdAt"`
}

// NoticeAttemptItem 是单次投递尝试。
type NoticeAttemptItem struct {
	Id         string      `json:"id"`
	Number     int         `json:"number"`
	Status     string      `json:"status"`
	Provider   *string     `json:"provider"`
	Error      *string     `json:"error"`
	StartedAt  *gtime.Time `json:"startedAt"`
	FinishedAt *gtime.Time `json:"finishedAt"`
}
