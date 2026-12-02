// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcActionDao is the data access object for the table tc_action.
type TcActionDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TcActionColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TcActionColumns defines and stores column names for the table tc_action.
type TcActionColumns struct {
	Id             string // 主键 (nanoid)
	TaskId         string // 所属任务
	RootActionId   string // 根动作 ID;同一处理链中的动作共用
	ParentActionId string // 上级 action;根级为 NULL(只有根级能推进 tc_task.status,子 action 的 from/to 必须 NULL)
	IsLocking      string // 是否锁任务状态(挂载期间任何人都不能直接 transit)
	FromStatus     string // 声明的转移起点;子 action 必须 NULL
	ToStatus       string // 结算后推进到的状态;子 action 必须 NULL
	Sequence       string // 同 root_action_id 内顺序 1,2,3... 用于逐级审批
	CreatorId      string // 发起人
	AssigneeId     string // 处理人;多人处理时每人一条动作
	ActionStatus   string // queued/active/approved/rejected/withdrawn/cancelled
	ViewedAt       string // 处理人首次查看时间
	ActivatedAt    string // 动作激活时间
	CreatedAt      string // 创建时间
	UpdatedAt      string // 更新时间
	CreatedBy      string // 创建人 id
	UpdatedBy      string // 最后修改人 id
	Status         string // 0 停用 / 1 启用
	DeletedAt      string // 软删除时间(null = 未删除)
}

// tcActionColumns holds the columns for the table tc_action.
var tcActionColumns = TcActionColumns{
	Id:             "id",
	TaskId:         "task_id",
	RootActionId:   "root_action_id",
	ParentActionId: "parent_action_id",
	IsLocking:      "is_locking",
	FromStatus:     "from_status",
	ToStatus:       "to_status",
	Sequence:       "sequence",
	CreatorId:      "creator_id",
	AssigneeId:     "assignee_id",
	ActionStatus:   "action_status",
	ViewedAt:       "viewed_at",
	ActivatedAt:    "activated_at",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
	CreatedBy:      "created_by",
	UpdatedBy:      "updated_by",
	Status:         "status",
	DeletedAt:      "deleted_at",
}

// NewTcActionDao creates and returns a new DAO object for table data access.
func NewTcActionDao(handlers ...gdb.ModelHandler) *TcActionDao {
	return &TcActionDao{
		group:    "default",
		table:    "tc_action",
		columns:  tcActionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcActionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcActionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcActionDao) Columns() TcActionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcActionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcActionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcActionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
