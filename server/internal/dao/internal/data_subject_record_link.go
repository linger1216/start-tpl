// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataSubjectRecordLinkDao is the data access object for the table data_subject_record_link.
type DataSubjectRecordLinkDao struct {
	table    string                       // table is the underlying table name of the DAO.
	group    string                       // group is the database configuration group name of the current DAO.
	columns  DataSubjectRecordLinkColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler           // handlers for customized model modification.
}

// DataSubjectRecordLinkColumns defines and stores column names for the table data_subject_record_link.
type DataSubjectRecordLinkColumns struct {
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

// dataSubjectRecordLinkColumns holds the columns for the table data_subject_record_link.
var dataSubjectRecordLinkColumns = DataSubjectRecordLinkColumns{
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

// NewDataSubjectRecordLinkDao creates and returns a new DAO object for table data access.
func NewDataSubjectRecordLinkDao(handlers ...gdb.ModelHandler) *DataSubjectRecordLinkDao {
	return &DataSubjectRecordLinkDao{
		group:    "default",
		table:    "data_subject_record_link",
		columns:  dataSubjectRecordLinkColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataSubjectRecordLinkDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataSubjectRecordLinkDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataSubjectRecordLinkDao) Columns() DataSubjectRecordLinkColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataSubjectRecordLinkDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataSubjectRecordLinkDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataSubjectRecordLinkDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
