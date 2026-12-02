// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysFileDao is the data access object for the table sys_file.
type SysFileDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysFileColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysFileColumns defines and stores column names for the table sys_file.
type SysFileColumns struct {
	Id          string // 主键(nanoid,由代码生成)
	Bucket      string // 桶名(app-public 公开直链 / app-private 私有预签名)
	ObjectKey   string // 对象键:{yyyy}/{MM}/{nanoid}.{ext}
	OriginName  string // 原始文件名(下载时进 Content-Disposition)
	Ext         string // 小写后缀(不带点)
	ContentType string // MIME 类型(以对象存储回的为准)
	Size        string // 字节数(confirm 时校准)
	Hash        string // 内容 sha256(仅元数据,不自动去重)
	FileStatus  string // 0 待确认 / 1 正常 / 2 已删除
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	CreatedBy   string // 创建人 id
	UpdatedBy   string // 最后修改人 id
	Status      string // 0 停用 / 1 启用
	DeletedAt   string // 软删除时间(null = 未删除)
}

// sysFileColumns holds the columns for the table sys_file.
var sysFileColumns = SysFileColumns{
	Id:          "id",
	Bucket:      "bucket",
	ObjectKey:   "object_key",
	OriginName:  "origin_name",
	Ext:         "ext",
	ContentType: "content_type",
	Size:        "size",
	Hash:        "hash",
	FileStatus:  "file_status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	CreatedBy:   "created_by",
	UpdatedBy:   "updated_by",
	Status:      "status",
	DeletedAt:   "deleted_at",
}

// NewSysFileDao creates and returns a new DAO object for table data access.
func NewSysFileDao(handlers ...gdb.ModelHandler) *SysFileDao {
	return &SysFileDao{
		group:    "default",
		table:    "sys_file",
		columns:  sysFileColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysFileDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysFileDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysFileDao) Columns() SysFileColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysFileDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysFileDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysFileDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
