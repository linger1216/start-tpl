// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysTagRelationDao is the data access object for the table sys_tag_relation.
type SysTagRelationDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  SysTagRelationColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// SysTagRelationColumns defines and stores column names for the table sys_tag_relation.
type SysTagRelationColumns struct {
	Id        string // 主键(nanoid,由代码生成)
	TagId     string // 标签 id → sys_tag.id(只允许叶子标签)
	ObjId     string // 业务对象主键(字符串,兼容 nanoid / 编号)
	ObjType   string // 业务对象类型(tinyint 码,各业务自己约定;如 1 档案 / 2 数据源)
	CreatedAt string // 创建时间
	CreatedBy string // 创建人 id
	UpdatedBy string // 最后修改人 id
	Status    string // 0 停用 / 1 启用
	DeletedAt string // 软删除时间(null = 未删除)
	UpdatedAt string // 更新时间
}

// sysTagRelationColumns holds the columns for the table sys_tag_relation.
var sysTagRelationColumns = SysTagRelationColumns{
	Id:        "id",
	TagId:     "tag_id",
	ObjId:     "obj_id",
	ObjType:   "obj_type",
	CreatedAt: "created_at",
	CreatedBy: "created_by",
	UpdatedBy: "updated_by",
	Status:    "status",
	DeletedAt: "deleted_at",
	UpdatedAt: "updated_at",
}

// NewSysTagRelationDao creates and returns a new DAO object for table data access.
func NewSysTagRelationDao(handlers ...gdb.ModelHandler) *SysTagRelationDao {
	return &SysTagRelationDao{
		group:    "default",
		table:    "sys_tag_relation",
		columns:  sysTagRelationColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysTagRelationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysTagRelationDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysTagRelationDao) Columns() SysTagRelationColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysTagRelationDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysTagRelationDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysTagRelationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
