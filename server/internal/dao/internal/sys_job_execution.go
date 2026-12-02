// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysJobExecutionDao is the data access object for the table sys_job_execution.
type SysJobExecutionDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  SysJobExecutionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// SysJobExecutionColumns defines and stores column names for the table sys_job_execution.
type SysJobExecutionColumns struct {
	Id         string // 主键
	JobId      string // 调度任务 ID
	StartedAt  string // 开始时间
	FinishedAt string // 结束时间
	Status     string // 执行状态
	Error      string // 错误信息
	DurationMs string // 耗时毫秒
}

// sysJobExecutionColumns holds the columns for the table sys_job_execution.
var sysJobExecutionColumns = SysJobExecutionColumns{
	Id:         "id",
	JobId:      "job_id",
	StartedAt:  "started_at",
	FinishedAt: "finished_at",
	Status:     "status",
	Error:      "error",
	DurationMs: "duration_ms",
}

// NewSysJobExecutionDao creates and returns a new DAO object for table data access.
func NewSysJobExecutionDao(handlers ...gdb.ModelHandler) *SysJobExecutionDao {
	return &SysJobExecutionDao{
		group:    "default",
		table:    "sys_job_execution",
		columns:  sysJobExecutionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysJobExecutionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysJobExecutionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysJobExecutionDao) Columns() SysJobExecutionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysJobExecutionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysJobExecutionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysJobExecutionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
