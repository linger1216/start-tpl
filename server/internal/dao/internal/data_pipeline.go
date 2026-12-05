// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataPipelineDao is the data access object for the table data_pipeline.
type DataPipelineDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  DataPipelineColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// DataPipelineColumns defines and stores column names for the table data_pipeline.
type DataPipelineColumns struct {
	Id         string //
	SourceId   string //
	Name       string //
	StepsJson  string // 按序执行的字段治理步骤
	OutputJson string // 治理输出字段、类型和约束
	Share      string // 授权范围内是否共享配置
	CreatedAt  string //
	UpdatedAt  string //
	DeletedAt  string //
	CreatedBy  string //
	UpdatedBy  string //
	Status     string //
}

// dataPipelineColumns holds the columns for the table data_pipeline.
var dataPipelineColumns = DataPipelineColumns{
	Id:         "id",
	SourceId:   "source_id",
	Name:       "name",
	StepsJson:  "steps_json",
	OutputJson: "output_json",
	Share:      "share",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	DeletedAt:  "deleted_at",
	CreatedBy:  "created_by",
	UpdatedBy:  "updated_by",
	Status:     "status",
}

// NewDataPipelineDao creates and returns a new DAO object for table data access.
func NewDataPipelineDao(handlers ...gdb.ModelHandler) *DataPipelineDao {
	return &DataPipelineDao{
		group:    "default",
		table:    "data_pipeline",
		columns:  dataPipelineColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataPipelineDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataPipelineDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataPipelineDao) Columns() DataPipelineColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataPipelineDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataPipelineDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataPipelineDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
