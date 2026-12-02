// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysDataPolicyDao is the data access object for the table sys_data_policy.
type SysDataPolicyDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  SysDataPolicyColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// SysDataPolicyColumns defines and stores column names for the table sys_data_policy.
type SysDataPolicyColumns struct {
	Id            string // 主键(nanoid,由代码生成)
	PublishStatus string // 0 停用 / 1 上线(引擎加载)/ 2 启用(还没上线,引擎不加载)
	Subject       string // 主体:* = 所有人,或 user:<id> / role:<id> / dept:<id>
	Resource      string // 资源表名(如 demo_grid)
	Column        string // 配"值"插件时要比的资源列;整类可见 / "整行"插件留空
	PluginKey     string // 值域插件 → sys_data_plugin.plugin_key(内置的见 lib/data-scope-plugins.ts)
	Remark        string // 备注
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	ValueKey      string // 从插件输出行里取哪个 key 的值去比(id / name / 自建清单的 key);留空 = 老规则按 column 推断
	DeletedAt     string // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy     string // 创建人 id
	UpdatedBy     string // 最后修改人 id
	Status        string // 0 停用 / 1 启用
}

// sysDataPolicyColumns holds the columns for the table sys_data_policy.
var sysDataPolicyColumns = SysDataPolicyColumns{
	Id:            "id",
	PublishStatus: "publish_status",
	Subject:       "subject",
	Resource:      "resource",
	Column:        "column",
	PluginKey:     "plugin_key",
	Remark:        "remark",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	ValueKey:      "value_key",
	DeletedAt:     "deleted_at",
	CreatedBy:     "created_by",
	UpdatedBy:     "updated_by",
	Status:        "status",
}

// NewSysDataPolicyDao creates and returns a new DAO object for table data access.
func NewSysDataPolicyDao(handlers ...gdb.ModelHandler) *SysDataPolicyDao {
	return &SysDataPolicyDao{
		group:    "default",
		table:    "sys_data_policy",
		columns:  sysDataPolicyColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysDataPolicyDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysDataPolicyDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysDataPolicyDao) Columns() SysDataPolicyColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysDataPolicyDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysDataPolicyDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysDataPolicyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
