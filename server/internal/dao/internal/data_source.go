// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataSourceDao is the data access object for the table data_source.
type DataSourceDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  DataSourceColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// DataSourceColumns defines and stores column names for the table data_source.
type DataSourceColumns struct {
	Id              string //
	Name            string //
	SourceType      string // excel / http / database
	ConfigJson      string // Excel 工作表、表头和有效输入字段
	Share           string // 授权范围内是否共享配置
	CreatedAt       string //
	UpdatedAt       string //
	DeletedAt       string //
	CreatedBy       string //
	UpdatedBy       string //
	Status          string //
	NextSyncAt      string // 下次同步时间,空表示不参与定时
	SyncLockedUntil string // 同步租约截止时间
	SyncLockToken   string // 同步租约令牌
	LastSyncedAt    string // 最近一次同步完成时间
	LastSyncStatus  string // 最近一次同步结果: success / failed
	LastSyncError   string // 最近一次同步失败原因
}

// dataSourceColumns holds the columns for the table data_source.
var dataSourceColumns = DataSourceColumns{
	Id:              "id",
	Name:            "name",
	SourceType:      "source_type",
	ConfigJson:      "config_json",
	Share:           "share",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
	CreatedBy:       "created_by",
	UpdatedBy:       "updated_by",
	Status:          "status",
	NextSyncAt:      "next_sync_at",
	SyncLockedUntil: "sync_locked_until",
	SyncLockToken:   "sync_lock_token",
	LastSyncedAt:    "last_synced_at",
	LastSyncStatus:  "last_sync_status",
	LastSyncError:   "last_sync_error",
}

// NewDataSourceDao creates and returns a new DAO object for table data access.
func NewDataSourceDao(handlers ...gdb.ModelHandler) *DataSourceDao {
	return &DataSourceDao{
		group:    "default",
		table:    "data_source",
		columns:  dataSourceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DataSourceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DataSourceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DataSourceDao) Columns() DataSourceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DataSourceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DataSourceDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *DataSourceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
