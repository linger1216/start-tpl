// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysShareTokenDao is the data access object for the table sys_share_token.
type SysShareTokenDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  SysShareTokenColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// SysShareTokenColumns defines and stores column names for the table sys_share_token.
type SysShareTokenColumns struct {
	Id           string // 主键(nanoid,由代码生成)
	Token        string // 令牌本体(32 位 hex;外链 ?share= 的值;唯一)
	Remark       string // 备注(发给谁、看什么)
	AllowedPaths string // 允许页面的 JSON 数组(路径前缀,如 ["/demo/grid"])
	ExpiresAt    string // 过期时刻;null = 长期有效
	Status       string // 1 启用 / 0 停用(行级启停就是访客的总开关)
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
	CreatedBy    string // 创建人 id
	UpdatedBy    string // 最后修改人 id
	DeletedAt    string // 软删除时间(null = 未删除)
}

// sysShareTokenColumns holds the columns for the table sys_share_token.
var sysShareTokenColumns = SysShareTokenColumns{
	Id:           "id",
	Token:        "token",
	Remark:       "remark",
	AllowedPaths: "allowed_paths",
	ExpiresAt:    "expires_at",
	Status:       "status",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	CreatedBy:    "created_by",
	UpdatedBy:    "updated_by",
	DeletedAt:    "deleted_at",
}

// NewSysShareTokenDao creates and returns a new DAO object for table data access.
func NewSysShareTokenDao(handlers ...gdb.ModelHandler) *SysShareTokenDao {
	return &SysShareTokenDao{
		group:    "default",
		table:    "sys_share_token",
		columns:  sysShareTokenColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysShareTokenDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysShareTokenDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysShareTokenDao) Columns() SysShareTokenColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysShareTokenDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysShareTokenDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysShareTokenDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
