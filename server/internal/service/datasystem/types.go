// Package datasystem manages Excel configuration, governed imports and subject archives.
package datasystem

import "stacktpl/server/internal/model/datasystem"

// 数据源类型,值必须与 model/datasystem 里的常量一致。
const (
	SourceTypeExcel    = datasystem.SourceTypeExcel
	SourceTypeHTTP     = datasystem.SourceTypeHTTP
	SourceTypeDatabase = datasystem.SourceTypeDatabase

	SyncTriggerHook     = datasystem.SyncTriggerHook
	SyncTriggerSchedule = datasystem.SyncTriggerSchedule
	SyncTriggerManual   = datasystem.SyncTriggerManual
	SyncTriggerImport   = datasystem.SyncTriggerImport

	SyncStatusPending = datasystem.SyncStatusPending
	SyncStatusRunning = datasystem.SyncStatusRunning
	SyncStatusSuccess = datasystem.SyncStatusSuccess
	SyncStatusFailed  = datasystem.SyncStatusFailed

	SourceHealthHealthy   = datasystem.SourceHealthHealthy
	SourceHealthUnhealthy = datasystem.SourceHealthUnhealthy
)

type (
	Actor                  = datasystem.Actor
	Metadata               = datasystem.Metadata
	SourceField            = datasystem.SourceField
	SourceConfig           = datasystem.SourceConfig
	ExcelSource            = datasystem.ExcelSource
	HTTPSource             = datasystem.HTTPSource
	HTTPProbe              = datasystem.HTTPProbe
	DatabaseSource         = datasystem.DatabaseSource
	DatabaseCondition      = datasystem.DatabaseCondition
	DatabaseProbe          = datasystem.DatabaseProbe
	SyncSchedule           = datasystem.SyncSchedule
	Source                 = datasystem.Source
	SyncRun                = datasystem.SyncRun
	OperatorSlot           = datasystem.OperatorSlot
	OperatorParam          = datasystem.OperatorParam
	OperatorDef            = datasystem.OperatorDef
	Step                   = datasystem.Step
	StepPreviewRow         = datasystem.StepPreviewRow
	PipelineRowPreview     = datasystem.PipelineRowPreview
	MappingPreview         = datasystem.MappingPreview
	PreviewIssueCount      = datasystem.PreviewIssueCount
	OperatorSample         = datasystem.OperatorSample
	RawRecord              = datasystem.RawRecord
	RawArchive             = datasystem.RawArchive
	RawImportResult        = datasystem.RawImportResult
	OutputField            = datasystem.OutputField
	OutputSchema           = datasystem.OutputSchema
	Pipeline               = datasystem.Pipeline
	MatchStrategy          = datasystem.MatchStrategy
	FieldMap               = datasystem.FieldMap
	MappingConfig          = datasystem.MappingConfig
	Mapping                = datasystem.Mapping
	Attribute              = datasystem.Attribute
	Subject                = datasystem.Subject
	SubjectOrigin          = datasystem.SubjectOrigin
	SubjectLink            = datasystem.SubjectLink
	RelatedSubject         = datasystem.RelatedSubject
	RelatedField           = datasystem.RelatedField
	SubjectRelations       = datasystem.SubjectRelations
	RecordLink             = datasystem.RecordLink
	SubjectRecord          = datasystem.SubjectRecord
	SubjectRecordField     = datasystem.SubjectRecordField
	DeleteImpactItem       = datasystem.DeleteImpactItem
	DeleteImpactGroup      = datasystem.DeleteImpactGroup
	DeleteImpactEffect     = datasystem.DeleteImpactEffect
	DeleteImpactChoice     = datasystem.DeleteImpactChoice
	DeleteImpact           = datasystem.DeleteImpact
	SubjectTypeSchema      = datasystem.SubjectTypeSchema
	SubjectTypeCount       = datasystem.SubjectTypeCount
	SubjectFieldSchema     = datasystem.SubjectFieldSchema
	SubjectFieldUsage      = datasystem.SubjectFieldUsage
	SubjectFieldFilter     = datasystem.SubjectFieldFilter
	SubjectFilterField     = datasystem.SubjectFilterField
	Origin                 = datasystem.Origin
	Issue                  = datasystem.Issue
	Change                 = datasystem.Change
	Preview                = datasystem.Preview
	HistoryEvent           = datasystem.HistoryEvent
	HistoryEntry           = datasystem.HistoryEntry
	SubjectProfile         = datasystem.SubjectProfile
	SubjectGeometry        = datasystem.SubjectGeometry
	SubjectGeometryLayer   = datasystem.SubjectGeometryLayer
	SubjectGeometryFace    = datasystem.SubjectGeometryFace
	SubjectGeometryPolygon = datasystem.SubjectGeometryPolygon
	SubjectGeometryPoint   = datasystem.SubjectGeometryPoint
	ProfileField           = datasystem.SubjectProfileField
	ProfileSource          = datasystem.SubjectProfileSource
	ImportResult           = datasystem.ImportResult
)
