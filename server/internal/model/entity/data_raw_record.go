// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataRawRecord is the golang structure for table data_raw_record.
type DataRawRecord struct {
	Id        string      `json:"id"        orm:"id"         description:""`              //
	SourceId  string      `json:"sourceId"  orm:"source_id"  description:""`              //
	SourceRow int         `json:"sourceRow" orm:"source_row" description:"导入时在源文件里的行号"`   // 导入时在源文件里的行号
	CellsJson string      `json:"cellsJson" orm:"cells_json" description:"业务键 → 原始单元格文本"` // 业务键 → 原始单元格文本
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""`              //
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:""`              //
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:""`              //
	CreatedBy string      `json:"createdBy" orm:"created_by" description:""`              //
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:""`              //
	Status    int         `json:"status"    orm:"status"     description:""`              //
}
