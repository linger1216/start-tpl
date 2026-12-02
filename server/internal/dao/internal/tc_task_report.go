// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcTaskReportDao is the data access object for the table tc_task_report.
type TcTaskReportDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  TcTaskReportColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// TcTaskReportColumns defines and stores column names for the table tc_task_report.
type TcTaskReportColumns struct {
	Id        string // 主键
	TaskId    string // 任务 ID
	Draft     string // 工作稿(600ms 防抖自动保存)
	Synced    string // 提交给父任务的那一版(点「提交」时从 draft 复制;null=从未提交)
	Revision  string // 工作稿的乐观锁版本
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	CreatedBy string // 创建人 id
	UpdatedBy string // 最后修改人 id
	Status    string // 0 停用 / 1 启用
	DeletedAt string // 软删除时间(null = 未删除)
}

// tcTaskReportColumns holds the columns for the table tc_task_report.
var tcTaskReportColumns = TcTaskReportColumns{
	Id:        "id",
	TaskId:    "task_id",
	Draft:     "draft",
	Synced:    "synced",
	Revision:  "revision",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	CreatedBy: "created_by",
	UpdatedBy: "updated_by",
	Status:    "status",
	DeletedAt: "deleted_at",
}

// NewTcTaskReportDao creates and returns a new DAO object for table data access.
func NewTcTaskReportDao(handlers ...gdb.ModelHandler) *TcTaskReportDao {
	return &TcTaskReportDao{
		group:    "default",
		table:    "tc_task_report",
		columns:  tcTaskReportColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcTaskReportDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcTaskReportDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcTaskReportDao) Columns() TcTaskReportColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcTaskReportDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcTaskReportDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcTaskReportDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
