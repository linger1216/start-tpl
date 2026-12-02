// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysRateLimitDao is the data access object for the table sys_rate_limit.
type SysRateLimitDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  SysRateLimitColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// SysRateLimitColumns defines and stores column names for the table sys_rate_limit.
type SysRateLimitColumns struct {
	Key       string // 限流键(BA 给的格式;主键)
	Count     string // 当前窗口累计请求数(increment 走这列)
	ExpiresAt string // 过期时刻(创建行时设,后续 increment 不延长)
	Value     string // 通用 KV 值(BA session cache 等用;限流时为空)
}

// sysRateLimitColumns holds the columns for the table sys_rate_limit.
var sysRateLimitColumns = SysRateLimitColumns{
	Key:       "key",
	Count:     "count",
	ExpiresAt: "expires_at",
	Value:     "value",
}

// NewSysRateLimitDao creates and returns a new DAO object for table data access.
func NewSysRateLimitDao(handlers ...gdb.ModelHandler) *SysRateLimitDao {
	return &SysRateLimitDao{
		group:    "default",
		table:    "sys_rate_limit",
		columns:  sysRateLimitColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysRateLimitDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysRateLimitDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysRateLimitDao) Columns() SysRateLimitColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysRateLimitDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysRateLimitDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysRateLimitDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
