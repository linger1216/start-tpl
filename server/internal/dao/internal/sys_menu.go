// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysMenuDao is the data access object for the table sys_menu.
type SysMenuDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysMenuColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysMenuColumns defines and stores column names for the table sys_menu.
type SysMenuColumns struct {
	Id        string // 主键(nanoid,由代码生成)
	ParentId  string // 父菜单 id(nanoid);null = 一级菜单
	Name      string // 菜单名(侧边栏展示名)
	Path      string // 业务键:页面路由(not null + 唯一;纯分组请给占位路径)
	Icon      string // 图标名(小写 kebab-case,与 NAV_ICON_MAP 的键一致)
	Sort      string // 同级排序,越小越靠前
	Visible   string // 1 显示 / 0 隐藏(隐藏的分组连带子树一起不显示)
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Type      string // 1 目录 / 2 菜单 / 3 按钮(按钮只是权限点,不进侧边栏)
	Perm      string // 权限标识,如 sys:role:write;前端 useHasPerm() 认它
	DeletedAt string // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy string // 创建人 id
	UpdatedBy string // 最后修改人 id
	Status    string // 0 停用 / 1 启用
}

// sysMenuColumns holds the columns for the table sys_menu.
var sysMenuColumns = SysMenuColumns{
	Id:        "id",
	ParentId:  "parent_id",
	Name:      "name",
	Path:      "path",
	Icon:      "icon",
	Sort:      "sort",
	Visible:   "visible",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Type:      "type",
	Perm:      "perm",
	DeletedAt: "deleted_at",
	CreatedBy: "created_by",
	UpdatedBy: "updated_by",
	Status:    "status",
}

// NewSysMenuDao creates and returns a new DAO object for table data access.
func NewSysMenuDao(handlers ...gdb.ModelHandler) *SysMenuDao {
	return &SysMenuDao{
		group:    "default",
		table:    "sys_menu",
		columns:  sysMenuColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysMenuDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysMenuDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysMenuDao) Columns() SysMenuColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysMenuDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysMenuDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysMenuDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
