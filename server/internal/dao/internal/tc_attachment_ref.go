// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcAttachmentRefDao is the data access object for the table tc_attachment_ref.
type TcAttachmentRefDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  TcAttachmentRefColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// TcAttachmentRefColumns defines and stores column names for the table tc_attachment_ref.
type TcAttachmentRefColumns struct {
	Id         string //
	TaskId     string // 任务 ID,便于整树查询
	SourceType string // task/comment/report_draft/report_synced/report_template
	SourceId   string // 任务/评论/报表/模板 ID
	FileId     string // → sys_file.id
	Sort       string //
	CreatedAt  string //
	UpdatedAt  string //
	CreatedBy  string //
	UpdatedBy  string //
	Status     string //
	DeletedAt  string //
}

// tcAttachmentRefColumns holds the columns for the table tc_attachment_ref.
var tcAttachmentRefColumns = TcAttachmentRefColumns{
	Id:         "id",
	TaskId:     "task_id",
	SourceType: "source_type",
	SourceId:   "source_id",
	FileId:     "file_id",
	Sort:       "sort",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	CreatedBy:  "created_by",
	UpdatedBy:  "updated_by",
	Status:     "status",
	DeletedAt:  "deleted_at",
}

// NewTcAttachmentRefDao creates and returns a new DAO object for table data access.
func NewTcAttachmentRefDao(handlers ...gdb.ModelHandler) *TcAttachmentRefDao {
	return &TcAttachmentRefDao{
		group:    "default",
		table:    "tc_attachment_ref",
		columns:  tcAttachmentRefColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcAttachmentRefDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcAttachmentRefDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcAttachmentRefDao) Columns() TcAttachmentRefColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcAttachmentRefDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcAttachmentRefDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcAttachmentRefDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
