// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataPipeline is the golang structure of table data_pipeline for DAO operations like Where/Data.
type DataPipeline struct {
	g.Meta     `orm:"table:data_pipeline, do:true"`
	Id         any         //
	SourceId   any         //
	Name       any         //
	ConfigJson any         // 治理步骤与输出字段
	Share      any         // 授权范围内是否共享配置
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
	CreatedBy  any         //
	UpdatedBy  any         //
	Status     any         //
}
