// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSourceSyncRun is the golang structure for table data_source_sync_run.
type DataSourceSyncRun struct {
	Id              string      `json:"id"              orm:"id"               ` //
	SourceId        string      `json:"sourceId"        orm:"source_id"        ` //
	MappingId       string      `json:"mappingId"       orm:"mapping_id"       ` //
	TriggerKind     string      `json:"triggerKind"     orm:"trigger_kind"     ` // hook / schedule / manual
	RunStatus       string      `json:"runStatus"       orm:"run_status"       ` // pending / running / success / failed
	FetchedRows     int         `json:"fetchedRows"     orm:"fetched_rows"     ` // 从外部取到的行数
	ProcessedRows   int         `json:"processedRows"   orm:"processed_rows"   ` //
	UpdatedSubjects int         `json:"updatedSubjects" orm:"updated_subjects" ` // 本次更新的档案数
	CreatedSubjects int         `json:"createdSubjects" orm:"created_subjects" ` // 本次新建的档案数
	UpdatedFields   int         `json:"updatedFields"   orm:"updated_fields"   ` // 本次更新的字段数
	SkippedFields   int         `json:"skippedFields"   orm:"skipped_fields"   ` // 本次因类型不符或取值冲突被跳过的字段数
	Error           string      `json:"error"           orm:"error"            ` //
	StartedAt       *gtime.Time `json:"startedAt"       orm:"started_at"       ` //
	FinishedAt      *gtime.Time `json:"finishedAt"      orm:"finished_at"      ` //
	DurationMs      int         `json:"durationMs"      orm:"duration_ms"      ` //
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       ` //
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"       ` //
	DeletedAt       *gtime.Time `json:"deletedAt"       orm:"deleted_at"       ` //
	CreatedBy       string      `json:"createdBy"       orm:"created_by"       ` //
	UpdatedBy       string      `json:"updatedBy"       orm:"updated_by"       ` //
	Status          int         `json:"status"          orm:"status"           ` //
	DataChanged     int         `json:"dataChanged"     orm:"data_changed"     ` //
}
