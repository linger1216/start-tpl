// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcLogDao is the data access object for the table tc_log.
type TcLogDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TcLogColumns       // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TcLogColumns defines and stores column names for the table tc_log.
type TcLogColumns struct {
	Id         string // 主键(nanoid;与 sys_log.id 同口径)
	TaskId     string // → tc_task.id(不建外键:审计要留住已删任务)
	Event      string // 事件码(英文):task.create / task.update / task.remove / task.transit / action.create / action.respond / action.reply / comment.create / comment.remove / member.add / member.remove / member.transfer
	FromStatus string // 本次事件**之前**的任务状态(value);事件没动状态就是 NULL
	ToStatus   string // 本次事件**之后**的任务状态(value);事件没动状态就是 NULL(「这次想去哪」在 detail.intendedTo)
	TargetId   string // 作用对象 id:tc_action.id / tc_comment.id / sys_user.id;task.* 事件为 NULL(类型由 event 决定,不存 target_type)
	ActorId    string // 操作人 → sys_user.id
	ActorName  string // 操作人姓名**快照**(账号被删后历史仍读得懂;与 sys_log.operator_name 同口径)
	Detail     string // 事件专属补充 JSON(结构由 event 判别,见 src/lib/task/close-log.ts)
	CreatedAt  string // 事件时刻(MySQL 为毫秒精度 datetime(3)——一个事务里可能写多行,秒精度会撞点;达梦侧建表用的是 datetime,精度到秒,读取时靠 id 兜底排序,见 doc/达梦支持.md)
	CreatedBy  string // 创建人 id
	UpdatedBy  string // 最后修改人 id
	Status     string // 0 停用 / 1 启用
	DeletedAt  string // 软删除时间(null = 未删除)
}

// tcLogColumns holds the columns for the table tc_log.
var tcLogColumns = TcLogColumns{
	Id:         "id",
	TaskId:     "task_id",
	Event:      "event",
	FromStatus: "from_status",
	ToStatus:   "to_status",
	TargetId:   "target_id",
	ActorId:    "actor_id",
	ActorName:  "actor_name",
	Detail:     "detail",
	CreatedAt:  "created_at",
	CreatedBy:  "created_by",
	UpdatedBy:  "updated_by",
	Status:     "status",
	DeletedAt:  "deleted_at",
}

// NewTcLogDao creates and returns a new DAO object for table data access.
func NewTcLogDao(handlers ...gdb.ModelHandler) *TcLogDao {
	return &TcLogDao{
		group:    "default",
		table:    "tc_log",
		columns:  tcLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcLogDao) Columns() TcLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
