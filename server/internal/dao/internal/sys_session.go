// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysSessionDao is the data access object for the table sys_session.
type SysSessionDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysSessionColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysSessionColumns defines and stores column names for the table sys_session.
type SysSessionColumns struct {
	Id        string // 主键(better-auth 生成)
	ExpiresAt string // 过期时间(过了它 better-auth 就不再认这条会话)
	Token     string // 会话令牌(浏览器 cookie 里带的就是它;唯一)
	IpAddress string // 登录来源 IP(可空)
	UserAgent string // 登录来源 UA(可空)
	UserId    string // 用户 id → sys_user.id(级联删除)
	CreatedAt string // 创建时间(better-auth 口径)
	UpdatedAt string // 更新时间(better-auth 口径)
}

// sysSessionColumns holds the columns for the table sys_session.
var sysSessionColumns = SysSessionColumns{
	Id:        "id",
	ExpiresAt: "expires_at",
	Token:     "token",
	IpAddress: "ip_address",
	UserAgent: "user_agent",
	UserId:    "user_id",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewSysSessionDao creates and returns a new DAO object for table data access.
func NewSysSessionDao(handlers ...gdb.ModelHandler) *SysSessionDao {
	return &SysSessionDao{
		group:    "default",
		table:    "sys_session",
		columns:  sysSessionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysSessionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysSessionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysSessionDao) Columns() SysSessionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysSessionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysSessionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysSessionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
