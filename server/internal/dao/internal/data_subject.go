// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataSubjectDao is the data access object for the table data_subject.
type DataSubjectDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DataSubjectColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DataSubjectColumns defines and stores column names for the table data_subject.
type DataSubjectColumns struct {
	Id          string //
	SubjectName string //
	SubjectType string //
	AttrsJson   string // 字段定义和当前值
	HistoryJson string // 按字段依次保存生效值、更新时间和来源
	CreatedAt   string //
	UpdatedAt   string //
	DeletedAt   string //
	CreatedBy   string //
	UpdatedBy   string //
	Status      string //
}

// dataSubjectColumns holds the columns for the table data_subject.
var dataSubjectColumns = DataSubjectColumns{
	Id:          "id",
	SubjectName: "subject_name",
	SubjectType: "subject_type",
	AttrsJson:   "attrs_json",
	HistoryJson: "history_json",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
	CreatedBy:   "created_by",
	UpdatedBy:   "updated_by",
	Status:      "status",
}

// NewDataSubjectDao creates and returns a new DAO object for table data access.
func NewDataSubjectDao(handlers ...gdb.ModelHandler) *DataSubjectDao {
	return &DataSubjectDao{
		group:    "default",
		table:    "data_subject",
		columns:  dataSubjectColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataSubjectDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataSubjectDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataSubjectDao) Columns() DataSubjectColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataSubjectDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataSubjectDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataSubjectDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
