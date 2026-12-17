// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataRaw is the golang structure of table data_raw for DAO operations like Where/Data.
type DataRaw struct {
	g.Meta      `orm:"table:data_raw, do:true"`
	Id          any         //
	SourceId    any         //
	AttrsJson   any         // 业务键 → 原始单元格文本
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
	CreatedBy   any         //
	UpdatedBy   any         //
	Status      any         //
	ArchiveJson any         // 最近一次同步的入档结果:{status,reason,message,at}
	SourceTime  *gtime.Time // 该行在源侧时间列上的取值,窗口增量用来圈定覆盖范围
	SourceKey   any         //
}
