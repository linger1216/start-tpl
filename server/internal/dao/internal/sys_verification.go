// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysVerificationDao is the data access object for the table sys_verification.
type SysVerificationDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  SysVerificationColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// SysVerificationColumns defines and stores column names for the table sys_verification.
type SysVerificationColumns struct {
	Id         string // 主键(nanoid)
	UserId     string // 发起验证的用户 id
	Identifier string // 要对谁验证(邮箱 / 手机号等)
	Purpose    string // 用途:email_verification / email_change
	Value      string // 验证码 / 一次性令牌的值
	ExpiresAt  string // 过期时间
	CreatedAt  string // 创建时间
	UpdatedAt  string // 更新时间
}

// sysVerificationColumns holds the columns for the table sys_verification.
var sysVerificationColumns = SysVerificationColumns{
	Id:         "id",
	UserId:     "user_id",
	Identifier: "identifier",
	Purpose:    "purpose",
	Value:      "value",
	ExpiresAt:  "expires_at",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewSysVerificationDao creates and returns a new DAO object for table data access.
func NewSysVerificationDao(handlers ...gdb.ModelHandler) *SysVerificationDao {
	return &SysVerificationDao{
		group:    "default",
		table:    "sys_verification",
		columns:  sysVerificationColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysVerificationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysVerificationDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysVerificationDao) Columns() SysVerificationColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysVerificationDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysVerificationDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysVerificationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
