// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataSubjectLinkDao is the data access object for the table data_subject_link.
type DataSubjectLinkDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  DataSubjectLinkColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// DataSubjectLinkColumns defines and stores column names for the table data_subject_link.
type DataSubjectLinkColumns struct {
	Id          string //
	SubjectId   string //
	RawRecordId string //
	SourceId    string //
	MappingId   string //
	Status      string //
	CreatedAt   string //
	UpdatedAt   string //
	DeletedAt   string //
	CreatedBy   string //
	UpdatedBy   string //
}

// dataSubjectLinkColumns holds the columns for the table data_subject_link.
var dataSubjectLinkColumns = DataSubjectLinkColumns{
	Id:          "id",
	SubjectId:   "subject_id",
	RawRecordId: "raw_record_id",
	SourceId:    "source_id",
	MappingId:   "mapping_id",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
	CreatedBy:   "created_by",
	UpdatedBy:   "updated_by",
}

// NewDataSubjectLinkDao creates and returns a new DAO object for table data access.
func NewDataSubjectLinkDao(handlers ...gdb.ModelHandler) *DataSubjectLinkDao {
	return &DataSubjectLinkDao{
		group:    "default",
		table:    "data_subject_link",
		columns:  dataSubjectLinkColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataSubjectLinkDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataSubjectLinkDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataSubjectLinkDao) Columns() DataSubjectLinkColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataSubjectLinkDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataSubjectLinkDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataSubjectLinkDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
