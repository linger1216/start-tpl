// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataRawRecordDao is the data access object for the table data_raw_record.
type DataRawRecordDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  DataRawRecordColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// DataRawRecordColumns defines and stores column names for the table data_raw_record.
type DataRawRecordColumns struct {
	Id            string //
	SourceId      string //
	CellsJson     string // 业务键 → 原始单元格文本
	CreatedAt     string //
	UpdatedAt     string //
	DeletedAt     string //
	CreatedBy     string //
	UpdatedBy     string //
	Status        string //
	IngestStatus  string // 最近一次同步的入档结果:done/partial/skipped/failed/pending
	IngestReason  string // 未入档或部分跳过的原因码,如 no_match/type_mismatch
	IngestMessage string // 给人看的一句话原因
	IngestAt      string // 这次入档判定的时间
	SourceTime    string // 该行在源侧时间列上的取值,窗口增量用来圈定覆盖范围
	SourceKey     string //
}

// dataRawRecordColumns holds the columns for the table data_raw_record.
var dataRawRecordColumns = DataRawRecordColumns{
	Id:            "id",
	SourceId:      "source_id",
	CellsJson:     "cells_json",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
	CreatedBy:     "created_by",
	UpdatedBy:     "updated_by",
	Status:        "status",
	IngestStatus:  "ingest_status",
	IngestReason:  "ingest_reason",
	IngestMessage: "ingest_message",
	IngestAt:      "ingest_at",
	SourceTime:    "source_time",
	SourceKey:     "source_key",
}

// NewDataRawRecordDao creates and returns a new DAO object for table data access.
func NewDataRawRecordDao(handlers ...gdb.ModelHandler) *DataRawRecordDao {
	return &DataRawRecordDao{
		group:    "default",
		table:    "data_raw_record",
		columns:  dataRawRecordColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataRawRecordDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataRawRecordDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataRawRecordDao) Columns() DataRawRecordColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataRawRecordDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataRawRecordDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataRawRecordDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
