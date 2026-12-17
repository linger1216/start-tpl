// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSubjectLink is the golang structure of table data_subject_link for DAO operations like Where/Data.
type DataSubjectLink struct {
	g.Meta      `orm:"table:data_subject_link, do:true"`
	Id          any         //
	SubjectId   any         //
	RawRecordId any         //
	SourceId    any         //
	MappingId   any         //
	Status      any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
	CreatedBy   any         //
	UpdatedBy   any         //
}
