// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysParaDao is the data access object for the table sys_para.
type SysParaDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysParaColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysParaColumns defines and stores column names for the table sys_para.
type SysParaColumns struct {
	ParaKey     string // 参数名,如 log.enabled(表的主键)
	Id          string // 主键(nanoid)
	ParaValue   string // 参数值(text,不受 4000 字符列宽限制)
	ParaType    string // 类型码:1:int 2:bool 3:string 4:json(见 lib/para-spec.ts)
	ParaGroup   string // 分组(参数管理页按它归堆)
	Status      string // 1 启用 / 0 停用(参数管理页可读可改)
	Remark      string // 给人看的说明(界面直接展示)
	Editable    string // 0 = 代码内置不允许改
	ParaOptions string // 枚举选项 JSON: {"source":"custom","values":[{label,value}]} 或 {"source":"dict","code":"..."}
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy   string // 创建人 id
	UpdatedBy   string // 最后修改人 id
}

// sysParaColumns holds the columns for the table sys_para.
var sysParaColumns = SysParaColumns{
	ParaKey:     "para_key",
	Id:          "id",
	ParaValue:   "para_value",
	ParaType:    "para_type",
	ParaGroup:   "para_group",
	Status:      "status",
	Remark:      "remark",
	Editable:    "editable",
	ParaOptions: "para_options",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
	CreatedBy:   "created_by",
	UpdatedBy:   "updated_by",
}

// NewSysParaDao creates and returns a new DAO object for table data access.
func NewSysParaDao(handlers ...gdb.ModelHandler) *SysParaDao {
	return &SysParaDao{
		group:    "default",
		table:    "sys_para",
		columns:  sysParaColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysParaDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysParaDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysParaDao) Columns() SysParaColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysParaDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysParaDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysParaDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
