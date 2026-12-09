// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataSubjectTypeDao is the data access object for the table data_subject_type.
type DataSubjectTypeDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  DataSubjectTypeColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// DataSubjectTypeColumns defines and stores column names for the table data_subject_type.
type DataSubjectTypeColumns struct {
	Id         string //
	Code       string // 程序里的类型码,如 people
	Name       string // 显示名,如 人
	FieldsJson string // 字段定义:[{key,label,type}]
	CreatedAt  string //
	UpdatedAt  string //
	DeletedAt  string //
	CreatedBy  string //
	UpdatedBy  string //
	Status     string //
}

// dataSubjectTypeColumns holds the columns for the table data_subject_type.
var dataSubjectTypeColumns = DataSubjectTypeColumns{
	Id:         "id",
	Code:       "code",
	Name:       "name",
	FieldsJson: "fields_json",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	DeletedAt:  "deleted_at",
	CreatedBy:  "created_by",
	UpdatedBy:  "updated_by",
	Status:     "status",
}

// NewDataSubjectTypeDao creates and returns a new DAO object for table data access.
func NewDataSubjectTypeDao(handlers ...gdb.ModelHandler) *DataSubjectTypeDao {
	return &DataSubjectTypeDao{
		group:    "default",
		table:    "data_subject_type",
		columns:  dataSubjectTypeColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataSubjectTypeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataSubjectTypeDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataSubjectTypeDao) Columns() DataSubjectTypeColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataSubjectTypeDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataSubjectTypeDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataSubjectTypeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
