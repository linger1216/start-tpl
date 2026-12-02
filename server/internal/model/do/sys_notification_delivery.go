// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotificationDelivery is the golang structure of table sys_notification_delivery for DAO operations like Where/Data.
type SysNotificationDelivery struct {
	g.Meta            `orm:"table:sys_notification_delivery, do:true"`
	Id                any         // 主键
	NotificationId    any         // 通知事件 ID
	RecipientId       any         // 接收人 ID
	Channel           any         // 投递渠道
	Target            any         // 渠道目标
	Status            any         // 投递状态
	ReadAt            *gtime.Time // 站内已读时间
	Attempts          any         // 尝试次数
	NextAttemptAt     *gtime.Time // 下次尝试时间
	LockedUntil       *gtime.Time // 租约截止时间
	LockToken         any         // 租约令牌
	ProviderMessageId any         // 服务商消息 ID
	SentAt            *gtime.Time // 发送时间
	LastError         any         // 最近错误
	CreatedAt         *gtime.Time // 创建时间
	UpdatedAt         *gtime.Time // 更新时间
}
