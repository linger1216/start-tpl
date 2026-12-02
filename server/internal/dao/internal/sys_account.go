// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysAccountDao is the data access object for the table sys_account.
type SysAccountDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysAccountColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysAccountColumns defines and stores column names for the table sys_account.
type SysAccountColumns struct {
	Id                    string // 主键(better-auth 生成)
	AccountId             string // 外部账号标识(邮箱密码登录时 = 邮箱)
	ProviderId            string // 登录方式标识(邮箱密码 = 'credential';第三方 = 厂商名)
	UserId                string // 用户 id → sys_user.id(级联删除)
	AccessToken           string // OAuth 访问令牌(邮箱密码登录时为 null)
	RefreshToken          string // OAuth 刷新令牌
	IdToken               string // OIDC id_token
	AccessTokenExpiresAt  string // 访问令牌过期时间
	RefreshTokenExpiresAt string // 刷新令牌过期时间
	Scope                 string // OAuth 授权范围
	Password              string // 密码哈希(better-auth 自己的 scrypt;**不可与其它系统的哈希混用**)
	CreatedAt             string // 创建时间(better-auth 口径)
	UpdatedAt             string // 更新时间(better-auth 口径)
	CreatedBy             string // 创建人 id
	UpdatedBy             string // 最后修改人 id
	Status                string // 0 停用 / 1 启用
	DeletedAt             string // 软删除时间(null = 未删除)
}

// sysAccountColumns holds the columns for the table sys_account.
var sysAccountColumns = SysAccountColumns{
	Id:                    "id",
	AccountId:             "account_id",
	ProviderId:            "provider_id",
	UserId:                "user_id",
	AccessToken:           "access_token",
	RefreshToken:          "refresh_token",
	IdToken:               "id_token",
	AccessTokenExpiresAt:  "access_token_expires_at",
	RefreshTokenExpiresAt: "refresh_token_expires_at",
	Scope:                 "scope",
	Password:              "password",
	CreatedAt:             "created_at",
	UpdatedAt:             "updated_at",
	CreatedBy:             "created_by",
	UpdatedBy:             "updated_by",
	Status:                "status",
	DeletedAt:             "deleted_at",
}

// NewSysAccountDao creates and returns a new DAO object for table data access.
func NewSysAccountDao(handlers ...gdb.ModelHandler) *SysAccountDao {
	return &SysAccountDao{
		group:    "default",
		table:    "sys_account",
		columns:  sysAccountColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysAccountDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysAccountDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysAccountDao) Columns() SysAccountColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysAccountDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysAccountDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysAccountDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
