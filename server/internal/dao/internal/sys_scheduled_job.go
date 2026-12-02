// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysScheduledJobDao is the data access object for the table sys_scheduled_job.
type SysScheduledJobDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  SysScheduledJobColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// SysScheduledJobColumns defines and stores column names for the table sys_scheduled_job.
type SysScheduledJobColumns struct {
	Id                string // 主键
	Name              string // 任务名称
	Handler           string // 处理器名称
	IntervalSeconds   string // 间隔秒数
	Status            string // 是否启用
	NextRunAt         string // 下次执行时间
	LockedUntil       string // 租约截止时间
	LockToken         string // 租约令牌
	Attempts          string // 当前重试次数
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
	TimeoutSeconds    string // 超时秒数
	MaxAttempts       string // 最大尝试次数
	RetryDelaySeconds string // 重试间隔秒数
	CronExpression    string // Cron 表达式
	Timezone          string // Cron 时区
	CreatedBy         string // 创建人 id
	UpdatedBy         string // 最后修改人 id
	DeletedAt         string // 软删除时间(null = 未删除)
}

// sysScheduledJobColumns holds the columns for the table sys_scheduled_job.
var sysScheduledJobColumns = SysScheduledJobColumns{
	Id:                "id",
	Name:              "name",
	Handler:           "handler",
	IntervalSeconds:   "interval_seconds",
	Status:            "status",
	NextRunAt:         "next_run_at",
	LockedUntil:       "locked_until",
	LockToken:         "lock_token",
	Attempts:          "attempts",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
	TimeoutSeconds:    "timeout_seconds",
	MaxAttempts:       "max_attempts",
	RetryDelaySeconds: "retry_delay_seconds",
	CronExpression:    "cron_expression",
	Timezone:          "timezone",
	CreatedBy:         "created_by",
	UpdatedBy:         "updated_by",
	DeletedAt:         "deleted_at",
}

// NewSysScheduledJobDao creates and returns a new DAO object for table data access.
func NewSysScheduledJobDao(handlers ...gdb.ModelHandler) *SysScheduledJobDao {
	return &SysScheduledJobDao{
		group:    "default",
		table:    "sys_scheduled_job",
		columns:  sysScheduledJobColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysScheduledJobDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysScheduledJobDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysScheduledJobDao) Columns() SysScheduledJobColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysScheduledJobDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysScheduledJobDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysScheduledJobDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
