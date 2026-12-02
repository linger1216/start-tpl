// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysLogDao is the data access object for the table sys_log.
type SysLogDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysLogColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysLogColumns defines and stores column names for the table sys_log.
type SysLogColumns struct {
	Id           string // 主键(nanoid,由代码生成)
	TraceId      string // 与后端日志同值的追踪号
	Path         string // tRPC 路径(如 role.create)
	Label        string // 中文动作名
	Type         string // query / mutation
	OperatorId   string // 操作人 id
	OperatorName string // 操作人姓名快照
	Ip           string // 来源 IP
	Target       string // 目标描述(尽力而为)
	Status       string // 1 成功 / 0 失败
	ErrorCode    string // 错误码
	ErrorMessage string // 错误消息(已脱敏截断)
	Input        string // 入参快照(已脱敏、截断 2000 字符)
	DurationMs   string // 耗时(毫秒)
	CreatedAt    string // 创建时间
}

// sysLogColumns holds the columns for the table sys_log.
var sysLogColumns = SysLogColumns{
	Id:           "id",
	TraceId:      "trace_id",
	Path:         "path",
	Label:        "label",
	Type:         "type",
	OperatorId:   "operator_id",
	OperatorName: "operator_name",
	Ip:           "ip",
	Target:       "target",
	Status:       "status",
	ErrorCode:    "error_code",
	ErrorMessage: "error_message",
	Input:        "input",
	DurationMs:   "duration_ms",
	CreatedAt:    "created_at",
}

// NewSysLogDao creates and returns a new DAO object for table data access.
func NewSysLogDao(handlers ...gdb.ModelHandler) *SysLogDao {
	return &SysLogDao{
		group:    "default",
		table:    "sys_log",
		columns:  sysLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysLogDao) Columns() SysLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
