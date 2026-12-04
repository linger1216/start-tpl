// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcTaskDao is the data access object for the table tc_task.
type TcTaskDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TcTaskColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TcTaskColumns defines and stores column names for the table tc_task.
type TcTaskColumns struct {
	Id          string // 主键 UUID(nanoid)
	Name        string // 标题
	Description string // 任务说明
	FlowStatus  string // 工作流当前状态值,取值来自 payload.workflow.statuses(与 sys_*.status 的启停语义无关)
	CreatorId   string // 创建人;任务的固有属性,唯一恒定
	ExecutorId  string // 唯一执行人;任务的固有属性,至多一个(由本列保证),null=未指派
	DueAt       string // 任务期限
	Priority    string // 任务优先级:0=P0 / 1=P1 / 2=P2;null=未设置
	Payload     string // 一列装四样:内容区(links/attachments)+ 状态图快照 workflow + 提醒规则 reminders + 填报绑定 report
	ParentId    string // → tc_task.id(父任务;多执行人 + 填报模板建任务时 fan-out 产生)
	ClosedAt    string // 进入模板终态的时间;重开时清空
	DeletedAt   string // 软删除时间(null = 未删除);口径见 lib/soft-delete.ts
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	CreatedBy   string // 创建人 id
	UpdatedBy   string // 最后修改人 id
	Status      string // 0 停用 / 1 启用
}

// tcTaskColumns holds the columns for the table tc_task.
var tcTaskColumns = TcTaskColumns{
	Id:          "id",
	Name:        "name",
	Description: "description",
	FlowStatus:  "flow_status",
	CreatorId:   "creator_id",
	ExecutorId:  "executor_id",
	DueAt:       "due_at",
	Priority:    "priority",
	Payload:     "payload",
	ParentId:    "parent_id",
	ClosedAt:    "closed_at",
	DeletedAt:   "deleted_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	CreatedBy:   "created_by",
	UpdatedBy:   "updated_by",
	Status:      "status",
}

// NewTcTaskDao creates and returns a new DAO object for table data access.
func NewTcTaskDao(handlers ...gdb.ModelHandler) *TcTaskDao {
	return &TcTaskDao{
		group:    "default",
		table:    "tc_task",
		columns:  tcTaskColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcTaskDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcTaskDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcTaskDao) Columns() TcTaskColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcTaskDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcTaskDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
