// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataRawRecord is the golang structure for table data_raw_record.
type DataRawRecord struct {
	Id            string      `json:"id"            orm:"id"             ` //
	SourceId      string      `json:"sourceId"      orm:"source_id"      ` //
	CellsJson     string      `json:"cellsJson"     orm:"cells_json"     ` // 业务键 → 原始单元格文本
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     ` //
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     ` //
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"     ` //
	CreatedBy     string      `json:"createdBy"     orm:"created_by"     ` //
	UpdatedBy     string      `json:"updatedBy"     orm:"updated_by"     ` //
	Status        int         `json:"status"        orm:"status"         ` //
	IngestStatus  string      `json:"ingestStatus"  orm:"ingest_status"  ` // 最近一次同步的入档结果:done/partial/skipped/failed/pending
	IngestReason  string      `json:"ingestReason"  orm:"ingest_reason"  ` // 未入档或部分跳过的原因码,如 no_match/type_mismatch
	IngestMessage string      `json:"ingestMessage" orm:"ingest_message" ` // 给人看的一句话原因
	IngestAt      *gtime.Time `json:"ingestAt"      orm:"ingest_at"      ` // 这次入档判定的时间
	SourceTime    *gtime.Time `json:"sourceTime"    orm:"source_time"    ` // 该行在源侧时间列上的取值,窗口增量用来圈定覆盖范围
	SourceKey     string      `json:"sourceKey"     orm:"source_key"     ` //
}
