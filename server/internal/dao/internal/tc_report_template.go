// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TcReportTemplateDao is the data access object for the table tc_report_template.
type TcReportTemplateDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  TcReportTemplateColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// TcReportTemplateColumns defines and stores column names for the table tc_report_template.
type TcReportTemplateColumns struct {
	Id        string // 主键
	Name      string // 模板名称
	CreatorId string // 创建人
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Payload   string // 表单结构(kind / fields / rules;原版本表 schema 列并入)
	Shared    string // 1 = 分享(所有人可见)/ 0 = 仅自己可见
	DeletedAt string // 软删除时间(null = 未删除);删除后历史填报仍可读,只是不能再绑定
	CreatedBy string // 创建人 id
	UpdatedBy string // 最后修改人 id
	Status    string // 0 停用 / 1 启用
}

// tcReportTemplateColumns holds the columns for the table tc_report_template.
var tcReportTemplateColumns = TcReportTemplateColumns{
	Id:        "id",
	Name:      "name",
	CreatorId: "creator_id",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Payload:   "payload",
	Shared:    "shared",
	DeletedAt: "deleted_at",
	CreatedBy: "created_by",
	UpdatedBy: "updated_by",
	Status:    "status",
}

// NewTcReportTemplateDao creates and returns a new DAO object for table data access.
func NewTcReportTemplateDao(handlers ...gdb.ModelHandler) *TcReportTemplateDao {
	return &TcReportTemplateDao{
		group:    "default",
		table:    "tc_report_template",
		columns:  tcReportTemplateColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TcReportTemplateDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TcReportTemplateDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TcReportTemplateDao) Columns() TcReportTemplateColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TcReportTemplateDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TcReportTemplateDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TcReportTemplateDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
