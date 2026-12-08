// Package datasystem manages Excel configuration, governed imports and subject archives.
package datasystem

import "stacktpl/server/internal/model/datasystem"

type (
	Actor            = datasystem.Actor
	Metadata         = datasystem.Metadata
	SourceField      = datasystem.SourceField
	SourceConfig     = datasystem.SourceConfig
	Source           = datasystem.Source
	OperatorSlot     = datasystem.OperatorSlot
	OperatorParam    = datasystem.OperatorParam
	OperatorDef      = datasystem.OperatorDef
	Step             = datasystem.Step
	StepPreviewRow   = datasystem.StepPreviewRow
	OperatorSample   = datasystem.OperatorSample
	RawRecord        = datasystem.RawRecord
	RawImportResult  = datasystem.RawImportResult
	OutputField      = datasystem.OutputField
	OutputSchema     = datasystem.OutputSchema
	Pipeline         = datasystem.Pipeline
	MatchStrategy    = datasystem.MatchStrategy
	FieldMap         = datasystem.FieldMap
	MappingConfig    = datasystem.MappingConfig
	Mapping          = datasystem.Mapping
	Attribute        = datasystem.Attribute
	Subject          = datasystem.Subject
	SubjectOrigin    = datasystem.SubjectOrigin
	SubjectLink      = datasystem.SubjectLink
	RelatedSubject   = datasystem.RelatedSubject
	RelatedField     = datasystem.RelatedField
	SubjectRelations = datasystem.SubjectRelations
	Origin           = datasystem.Origin
	Issue            = datasystem.Issue
	Change           = datasystem.Change
	Preview          = datasystem.Preview
	HistoryEvent     = datasystem.HistoryEvent
	HistoryEntry     = datasystem.HistoryEntry
	ImportResult     = datasystem.ImportResult
)
