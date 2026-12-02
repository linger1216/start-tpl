// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysAccountLockoutDao is the data access object for the table sys_account_lockout.
type SysAccountLockoutDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  SysAccountLockoutColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// SysAccountLockoutColumns defines and stores column names for the table sys_account_lockout.
type SysAccountLockoutColumns struct {
	Email          string // 邮箱(主键;lower-case 规范化后写入)
	FailedAttempts string // 5 分钟滑动窗口内的连续失败次数(超过阈值即锁)
	LockedUntil    string // 锁定到期时间;null 或过去 = 当前未锁
	LastFailedAt   string // 最后一次失败时间(用于 5 分钟滑动窗口)
	LastFailedIp   string // 最后一次失败的来源 IP(运维参考)
}

// sysAccountLockoutColumns holds the columns for the table sys_account_lockout.
var sysAccountLockoutColumns = SysAccountLockoutColumns{
	Email:          "email",
	FailedAttempts: "failed_attempts",
	LockedUntil:    "locked_until",
	LastFailedAt:   "last_failed_at",
	LastFailedIp:   "last_failed_ip",
}

// NewSysAccountLockoutDao creates and returns a new DAO object for table data access.
func NewSysAccountLockoutDao(handlers ...gdb.ModelHandler) *SysAccountLockoutDao {
	return &SysAccountLockoutDao{
		group:    "default",
		table:    "sys_account_lockout",
		columns:  sysAccountLockoutColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysAccountLockoutDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysAccountLockoutDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysAccountLockoutDao) Columns() SysAccountLockoutColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysAccountLockoutDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysAccountLockoutDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysAccountLockoutDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
