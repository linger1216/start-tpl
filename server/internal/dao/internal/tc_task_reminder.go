// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcTaskReminderDao is the data access object for the table tc_task_reminder.
type TcTaskReminderDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  TcTaskReminderColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// TcTaskReminderColumns defines and stores column names for the table tc_task_reminder.
type TcTaskReminderColumns struct {
	Id             string // 主键
	TaskId         string // 任务 ID
	ActionId       string // 节点动作 ID;执行人提醒为空
	RecipientId    string // 提醒接收人 ID
	Kind           string // 提醒类型:executor 或 node
	OffsetMinutes  string // 距截止时间或节点激活时间的分钟数
	Channels       string // 提醒渠道列表
	ScheduledAt    string // 计划执行时间
	ReminderStatus string // 提醒执行状态
	EventKey       string // 事件幂等键
	CreatedAt      string // 创建时间
	UpdatedAt      string // 更新时间
	CreatedBy      string // 创建人 id
	UpdatedBy      string // 最后修改人 id
	Status         string // 0 停用 / 1 启用
	DeletedAt      string // 软删除时间(null = 未删除)
}

// tcTaskReminderColumns holds the columns for the table tc_task_reminder.
var tcTaskReminderColumns = TcTaskReminderColumns{
	Id:             "id",
	TaskId:         "task_id",
	ActionId:       "action_id",
	RecipientId:    "recipient_id",
	Kind:           "kind",
	OffsetMinutes:  "offset_minutes",
	Channels:       "channels",
	ScheduledAt:    "scheduled_at",
	ReminderStatus: "reminder_status",
	EventKey:       "event_key",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
	CreatedBy:      "created_by",
	UpdatedBy:      "updated_by",
	Status:         "status",
	DeletedAt:      "deleted_at",
}

// NewTcTaskReminderDao creates and returns a new DAO object for table data access.
func NewTcTaskReminderDao(handlers ...gdb.ModelHandler) *TcTaskReminderDao {
	return &TcTaskReminderDao{
		group:    "default",
		table:    "tc_task_reminder",
		columns:  tcTaskReminderColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcTaskReminderDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcTaskReminderDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcTaskReminderDao) Columns() TcTaskReminderColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcTaskReminderDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcTaskReminderDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcTaskReminderDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
