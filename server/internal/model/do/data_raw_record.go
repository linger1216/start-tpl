// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataRawRecord is the golang structure of table data_raw_record for DAO operations like Where/Data.
type DataRawRecord struct {
	g.Meta    `orm:"table:data_raw_record, do:true"`
	Id        any         //
	SourceId  any         //
	SourceRow any         // 导入时在源文件里的行号
	CellsJson any         // 业务键 → 原始单元格文本
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
	CreatedBy any         //
	UpdatedBy any         //
	Status    any         //
}
