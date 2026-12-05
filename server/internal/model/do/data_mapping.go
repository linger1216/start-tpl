// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataMapping is the golang structure of table data_mapping for DAO operations like Where/Data.
type DataMapping struct {
	g.Meta            `orm:"table:data_mapping, do:true"`
	Id                any         //
	PipelineId        any         //
	Name              any         //
	TargetSubjectType any         //
	MappingJson       any         // 主体查找策略数组、字段映射及写入模式
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
	DeletedAt         *gtime.Time //
	CreatedBy         any         //
	UpdatedBy         any         //
	Status            any         //
}
