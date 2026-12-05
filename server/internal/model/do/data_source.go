// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSource is the golang structure of table data_source for DAO operations like Where/Data.
type DataSource struct {
	g.Meta     `orm:"table:data_source, do:true"`
	Id         any         //
	Name       any         //
	SourceType any         // 首版 excel
	ConfigJson any         // Excel 工作表、表头和有效输入字段
	Share      any         // 授权范围内是否共享配置
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
	CreatedBy  any         //
	UpdatedBy  any         //
	Status     any         //
}
