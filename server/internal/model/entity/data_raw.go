// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataRaw is the golang structure for table data_raw.
type DataRaw struct {
	Id          string      `json:"id"          orm:"id"           ` //
	SourceId    string      `json:"sourceId"    orm:"source_id"    ` //
	AttrsJson   string      `json:"attrsJson"   orm:"attrs_json"   ` // 业务键 → 原始单元格文本
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   ` //
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   ` //
	CreatedBy   string      `json:"createdBy"   orm:"created_by"   ` //
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"   ` //
	Status      int         `json:"status"      orm:"status"       ` //
	ArchiveJson string      `json:"archiveJson" orm:"archive_json" ` // 最近一次同步的入档结果:{status,reason,message,at}
	SourceTime  *gtime.Time `json:"sourceTime"  orm:"source_time"  ` // 该行在源侧时间列上的取值,窗口增量用来圈定覆盖范围
	SourceKey   string      `json:"sourceKey"   orm:"source_key"   ` //
}
