// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataOperator is the golang structure of table data_operator for DAO operations like Where/Data.
type DataOperator struct {
	g.Meta     `orm:"table:data_operator, do:true"`
	Id         any         //
	Name       any         //
	Op         any         // trim / normalize_date / split_contact
	ParamsJson any         // 算子参数,如日期格式列表
	Share      any         // 授权范围内是否共享配置
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
	CreatedBy  any         //
	UpdatedBy  any         //
	Status     any         //
}
