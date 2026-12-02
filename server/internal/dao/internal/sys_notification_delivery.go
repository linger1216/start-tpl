// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysNotificationDeliveryDao is the data access object for the table sys_notification_delivery.
type SysNotificationDeliveryDao struct {
	table    string                         // table is the underlying table name of the DAO.
	group    string                         // group is the database configuration group name of the current DAO.
	columns  SysNotificationDeliveryColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler             // handlers for customized model modification.
}

// SysNotificationDeliveryColumns defines and stores column names for the table sys_notification_delivery.
type SysNotificationDeliveryColumns struct {
	Id                string // 主键
	NotificationId    string // 通知事件 ID
	RecipientId       string // 接收人 ID
	Channel           string // 投递渠道
	Target            string // 渠道目标
	Status            string // 投递状态
	ReadAt            string // 站内已读时间
	Attempts          string // 尝试次数
	NextAttemptAt     string // 下次尝试时间
	LockedUntil       string // 租约截止时间
	LockToken         string // 租约令牌
	ProviderMessageId string // 服务商消息 ID
	SentAt            string // 发送时间
	LastError         string // 最近错误
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
}

// sysNotificationDeliveryColumns holds the columns for the table sys_notification_delivery.
var sysNotificationDeliveryColumns = SysNotificationDeliveryColumns{
	Id:                "id",
	NotificationId:    "notification_id",
	RecipientId:       "recipient_id",
	Channel:           "channel",
	Target:            "target",
	Status:            "status",
	ReadAt:            "read_at",
	Attempts:          "attempts",
	NextAttemptAt:     "next_attempt_at",
	LockedUntil:       "locked_until",
	LockToken:         "lock_token",
	ProviderMessageId: "provider_message_id",
	SentAt:            "sent_at",
	LastError:         "last_error",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewSysNotificationDeliveryDao creates and returns a new DAO object for table data access.
func NewSysNotificationDeliveryDao(handlers ...gdb.ModelHandler) *SysNotificationDeliveryDao {
	return &SysNotificationDeliveryDao{
		group:    "default",
		table:    "sys_notification_delivery",
		columns:  sysNotificationDeliveryColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysNotificationDeliveryDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysNotificationDeliveryDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysNotificationDeliveryDao) Columns() SysNotificationDeliveryColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysNotificationDeliveryDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysNotificationDeliveryDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *SysNotificationDeliveryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
