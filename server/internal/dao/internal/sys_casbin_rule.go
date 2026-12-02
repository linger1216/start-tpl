// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysCasbinRuleDao is the data access object for the table sys_casbin_rule.
type SysCasbinRuleDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  SysCasbinRuleColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// SysCasbinRuleColumns defines and stores column names for the table sys_casbin_rule.
type SysCasbinRuleColumns struct {
	Id        string // 主键(nanoid,由代码生成)
	Ptype     string // 规则类型:p(角色 → 权限)/ g(用户 → 角色、角色 → 角色)
	V0        string // p:role:<角色 id>;g:user:<用户 id> 或 role:<角色 id>
	V1        string // p:menu:<菜单/按钮 id>;g:role:<角色 id>
	V2        string // p:access;g:空串
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	CreatedBy string // 创建人 id
	UpdatedBy string // 最后修改人 id
	Status    string // 0 停用 / 1 启用
	DeletedAt string // 软删除时间(null = 未删除)
}

// sysCasbinRuleColumns holds the columns for the table sys_casbin_rule.
var sysCasbinRuleColumns = SysCasbinRuleColumns{
	Id:        "id",
	Ptype:     "ptype",
	V0:        "v0",
	V1:        "v1",
	V2:        "v2",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	CreatedBy: "created_by",
	UpdatedBy: "updated_by",
	Status:    "status",
	DeletedAt: "deleted_at",
}

// NewSysCasbinRuleDao creates and returns a new DAO object for table data access.
func NewSysCasbinRuleDao(handlers ...gdb.ModelHandler) *SysCasbinRuleDao {
	return &SysCasbinRuleDao{
		group:    "default",
		table:    "sys_casbin_rule",
		columns:  sysCasbinRuleColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysCasbinRuleDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysCasbinRuleDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysCasbinRuleDao) Columns() SysCasbinRuleColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysCasbinRuleDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysCasbinRuleDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysCasbinRuleDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
