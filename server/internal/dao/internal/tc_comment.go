// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcCommentDao is the data access object for the table tc_comment.
type TcCommentDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TcCommentColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TcCommentColumns defines and stores column names for the table tc_comment.
type TcCommentColumns struct {
	Id          string // 主键(nanoid)
	TaskId      string // → tc_task.id(不建外键)
	AuthorId    string // → sys_user.id(评论作者,不建外键)
	Content     string // 评论正文
	Attachments string // JSON 数组,每项为 sys_file.id(varchar(32));字节在 MinIO,详见 sys_file 表
	DeletedAt   string // 软删除时间(null = 未删);服务层 list 过滤,author 或 creator 可删
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间(评论允许编辑)
	CreatedBy   string // 创建人 id
	UpdatedBy   string // 最后修改人 id
	Status      string // 0 停用 / 1 启用
}

// tcCommentColumns holds the columns for the table tc_comment.
var tcCommentColumns = TcCommentColumns{
	Id:          "id",
	TaskId:      "task_id",
	AuthorId:    "author_id",
	Content:     "content",
	Attachments: "attachments",
	DeletedAt:   "deleted_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	CreatedBy:   "created_by",
	UpdatedBy:   "updated_by",
	Status:      "status",
}

// NewTcCommentDao creates and returns a new DAO object for table data access.
func NewTcCommentDao(handlers ...gdb.ModelHandler) *TcCommentDao {
	return &TcCommentDao{
		group:    "default",
		table:    "tc_comment",
		columns:  tcCommentColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcCommentDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcCommentDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcCommentDao) Columns() TcCommentColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcCommentDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcCommentDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcCommentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
