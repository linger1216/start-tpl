// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSourceSyncRun is the golang structure of table data_source_sync_run for DAO operations like Where/Data.
type DataSourceSyncRun struct {
	g.Meta          `orm:"table:data_source_sync_run, do:true"`
	Id              any         //
	SourceId        any         //
	MappingId       any         //
	TriggerKind     any         // hook / schedule / manual
	RunStatus       any         // pending / running / success / failed
	FetchedRows     any         // 从外部取到的行数
	ProcessedRows   any         //
	UpdatedSubjects any         // 本次更新的档案数
	CreatedSubjects any         // 本次新建的档案数
	UpdatedFields   any         // 本次更新的字段数
	SkippedFields   any         // 本次因类型不符或取值冲突被跳过的字段数
	Error           any         //
	StartedAt       *gtime.Time //
	FinishedAt      *gtime.Time //
	DurationMs      any         //
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
	DeletedAt       *gtime.Time //
	CreatedBy       any         //
	UpdatedBy       any         //
	Status          any         //
	DataChanged     any         //
}
