// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcMemberDao is the data access object for the table tc_member.
type TcMemberDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TcMemberColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TcMemberColumns defines and stores column names for the table tc_member.
type TcMemberColumns struct {
	Id        string // 主键(nanoid,由代码生成)
	TaskId    string // → tc_task.id(不建外键;审计保留已删任务)
	UserId    string // → sys_user.id(不建外键;审计保留已删用户)
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	CreatedBy string // 创建人 id
	UpdatedBy string // 最后修改人 id
	Status    string // 0 停用 / 1 启用
	DeletedAt string // 软删除时间(null = 未删除)
}

// tcMemberColumns holds the columns for the table tc_member.
var tcMemberColumns = TcMemberColumns{
	Id:        "id",
	TaskId:    "task_id",
	UserId:    "user_id",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	CreatedBy: "created_by",
	UpdatedBy: "updated_by",
	Status:    "status",
	DeletedAt: "deleted_at",
}

// NewTcMemberDao creates and returns a new DAO object for table data access.
func NewTcMemberDao(handlers ...gdb.ModelHandler) *TcMemberDao {
	return &TcMemberDao{
		group:    "default",
		table:    "tc_member",
		columns:  tcMemberColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcMemberDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcMemberDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcMemberDao) Columns() TcMemberColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcMemberDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcMemberDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcMemberDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
