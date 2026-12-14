// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataSourceSyncRunDao is the data access object for the table data_source_sync_run.
type DataSourceSyncRunDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  DataSourceSyncRunColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// DataSourceSyncRunColumns defines and stores column names for the table data_source_sync_run.
type DataSourceSyncRunColumns struct {
	Id              string //
	SourceId        string //
	MappingId       string //
	TriggerKind     string // hook / schedule / manual
	RunStatus       string // pending / running / success / failed
	FetchedRows     string // 从外部取到的行数
	ProcessedRows   string //
	UpdatedSubjects string // 本次更新的档案数
	CreatedSubjects string // 本次新建的档案数
	UpdatedFields   string // 本次更新的字段数
	SkippedFields   string // 本次因类型不符或取值冲突被跳过的字段数
	Error           string //
	StartedAt       string //
	FinishedAt      string //
	DurationMs      string //
	CreatedAt       string //
	UpdatedAt       string //
	DeletedAt       string //
	CreatedBy       string //
	UpdatedBy       string //
	Status          string //
	DataChanged     string //
}

// dataSourceSyncRunColumns holds the columns for the table data_source_sync_run.
var dataSourceSyncRunColumns = DataSourceSyncRunColumns{
	Id:              "id",
	SourceId:        "source_id",
	MappingId:       "mapping_id",
	TriggerKind:     "trigger_kind",
	RunStatus:       "run_status",
	FetchedRows:     "fetched_rows",
	ProcessedRows:   "processed_rows",
	UpdatedSubjects: "updated_subjects",
	CreatedSubjects: "created_subjects",
	UpdatedFields:   "updated_fields",
	SkippedFields:   "skipped_fields",
	Error:           "error",
	StartedAt:       "started_at",
	FinishedAt:      "finished_at",
	DurationMs:      "duration_ms",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
	CreatedBy:       "created_by",
	UpdatedBy:       "updated_by",
	Status:          "status",
	DataChanged:     "data_changed",
}

// NewDataSourceSyncRunDao creates and returns a new DAO object for table data access.
func NewDataSourceSyncRunDao(handlers ...gdb.ModelHandler) *DataSourceSyncRunDao {
	return &DataSourceSyncRunDao{
		group:    "default",
		table:    "data_source_sync_run",
		columns:  dataSourceSyncRunColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataSourceSyncRunDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataSourceSyncRunDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataSourceSyncRunDao) Columns() DataSourceSyncRunColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataSourceSyncRunDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataSourceSyncRunDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataSourceSyncRunDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
