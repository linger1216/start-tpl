// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysDataPluginDao is the data access object for the table sys_data_plugin.
type SysDataPluginDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  SysDataPluginColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// SysDataPluginColumns defines and stores column names for the table sys_data_plugin.
type SysDataPluginColumns struct {
	Id           string // 主键(nanoid,由代码生成)
	PluginKey    string // 插件标识(策略行按它引用;与内置同名时以内置为准)
	Label        string // 中文名(界面上显示)
	Status       string // 1 启用 / 0 停用(停用 = 规则按"插件不可用"处理)
	Remark       string // 备注
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
	OutputValues string // v2 起:指定清单 = [{key, value}]。引擎按 value 拼 SQL 的 in(...);key 是任意字符串分类标签(如 town_id / risk_level),不参与 SQL 拼接
	DeletedAt    string // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy    string // 创建人 id
	UpdatedBy    string // 最后修改人 id
}

// sysDataPluginColumns holds the columns for the table sys_data_plugin.
var sysDataPluginColumns = SysDataPluginColumns{
	Id:           "id",
	PluginKey:    "plugin_key",
	Label:        "label",
	Status:       "status",
	Remark:       "remark",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	OutputValues: "output_values",
	DeletedAt:    "deleted_at",
	CreatedBy:    "created_by",
	UpdatedBy:    "updated_by",
}

// NewSysDataPluginDao creates and returns a new DAO object for table data access.
func NewSysDataPluginDao(handlers ...gdb.ModelHandler) *SysDataPluginDao {
	return &SysDataPluginDao{
		group:    "default",
		table:    "sys_data_plugin",
		columns:  sysDataPluginColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysDataPluginDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysDataPluginDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysDataPluginDao) Columns() SysDataPluginColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysDataPluginDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysDataPluginDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysDataPluginDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
