// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotificationDelivery is the golang structure for table sys_notification_delivery.
type SysNotificationDelivery struct {
	Id                string      `json:"id"                orm:"id"                  description:"主键"`       // 主键
	NotificationId    string      `json:"notificationId"    orm:"notification_id"     description:"通知事件 ID"`  // 通知事件 ID
	RecipientId       string      `json:"recipientId"       orm:"recipient_id"        description:"接收人 ID"`   // 接收人 ID
	Channel           string      `json:"channel"           orm:"channel"             description:"投递渠道"`     // 投递渠道
	Target            string      `json:"target"            orm:"target"              description:"渠道目标"`     // 渠道目标
	Status            string      `json:"status"            orm:"status"              description:"投递状态"`     // 投递状态
	ReadAt            *gtime.Time `json:"readAt"            orm:"read_at"             description:"站内已读时间"`   // 站内已读时间
	Attempts          int         `json:"attempts"          orm:"attempts"            description:"尝试次数"`     // 尝试次数
	NextAttemptAt     *gtime.Time `json:"nextAttemptAt"     orm:"next_attempt_at"     description:"下次尝试时间"`   // 下次尝试时间
	LockedUntil       *gtime.Time `json:"lockedUntil"       orm:"locked_until"        description:"租约截止时间"`   // 租约截止时间
	LockToken         string      `json:"lockToken"         orm:"lock_token"          description:"租约令牌"`     // 租约令牌
	ProviderMessageId string      `json:"providerMessageId" orm:"provider_message_id" description:"服务商消息 ID"` // 服务商消息 ID
	SentAt            *gtime.Time `json:"sentAt"            orm:"sent_at"             description:"发送时间"`     // 发送时间
	LastError         string      `json:"lastError"         orm:"last_error"          description:"最近错误"`     // 最近错误
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          description:"创建时间"`     // 创建时间
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          description:"更新时间"`     // 更新时间
}
