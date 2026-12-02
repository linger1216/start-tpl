// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysNotificationAttemptDao is the data access object for the table sys_notification_attempt.
type SysNotificationAttemptDao struct {
	table    string                        // table is the underlying table name of the DAO.
	group    string                        // group is the database configuration group name of the current DAO.
	columns  SysNotificationAttemptColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler            // handlers for customized model modification.
}

// SysNotificationAttemptColumns defines and stores column names for the table sys_notification_attempt.
type SysNotificationAttemptColumns struct {
	Id         string // 主键
	DeliveryId string // 投递 ID
	AttemptNo  string // 尝试序号
	Status     string // 尝试状态
	Provider   string // 服务商
	Error      string // 错误信息
	StartedAt  string // 开始时间
	FinishedAt string // 结束时间
}

// sysNotificationAttemptColumns holds the columns for the table sys_notification_attempt.
var sysNotificationAttemptColumns = SysNotificationAttemptColumns{
	Id:         "id",
	DeliveryId: "delivery_id",
	AttemptNo:  "attempt_no",
	Status:     "status",
	Provider:   "provider",
	Error:      "error",
	StartedAt:  "started_at",
	FinishedAt: "finished_at",
}

// NewSysNotificationAttemptDao creates and returns a new DAO object for table data access.
func NewSysNotificationAttemptDao(handlers ...gdb.ModelHandler) *SysNotificationAttemptDao {
	return &SysNotificationAttemptDao{
		group:    "default",
		table:    "sys_notification_attempt",
		columns:  sysNotificationAttemptColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysNotificationAttemptDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysNotificationAttemptDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysNotificationAttemptDao) Columns() SysNotificationAttemptColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysNotificationAttemptDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysNotificationAttemptDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysNotificationAttemptDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
