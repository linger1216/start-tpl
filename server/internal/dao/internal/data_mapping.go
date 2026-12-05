// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataMappingDao is the data access object for the table data_mapping.
type DataMappingDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DataMappingColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DataMappingColumns defines and stores column names for the table data_mapping.
type DataMappingColumns struct {
	Id                string //
	PipelineId        string //
	Name              string //
	TargetSubjectType string //
	MappingJson       string // 主体查找策略数组、字段映射及写入模式
	CreatedAt         string //
	UpdatedAt         string //
	DeletedAt         string //
	CreatedBy         string //
	UpdatedBy         string //
	Status            string //
}

// dataMappingColumns holds the columns for the table data_mapping.
var dataMappingColumns = DataMappingColumns{
	Id:                "id",
	PipelineId:        "pipeline_id",
	Name:              "name",
	TargetSubjectType: "target_subject_type",
	MappingJson:       "mapping_json",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
	DeletedAt:         "deleted_at",
	CreatedBy:         "created_by",
	UpdatedBy:         "updated_by",
	Status:            "status",
}

// NewDataMappingDao creates and returns a new DAO object for table data access.
func NewDataMappingDao(handlers ...gdb.ModelHandler) *DataMappingDao {
	return &DataMappingDao{
		group:    "default",
		table:    "data_mapping",
		columns:  dataMappingColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataMappingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataMappingDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataMappingDao) Columns() DataMappingColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataMappingDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataMappingDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataMappingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
