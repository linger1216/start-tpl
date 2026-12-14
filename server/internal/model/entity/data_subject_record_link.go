// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSubjectRecordLink is the golang structure for table data_subject_record_link.
type DataSubjectRecordLink struct {
	Id          string      `json:"id"          orm:"id"            ` //
	SubjectId   string      `json:"subjectId"   orm:"subject_id"    ` //
	RawRecordId string      `json:"rawRecordId" orm:"raw_record_id" ` //
	SourceId    string      `json:"sourceId"    orm:"source_id"     ` //
	MappingId   string      `json:"mappingId"   orm:"mapping_id"    ` //
	Status      int         `json:"status"      orm:"status"        ` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"    ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"    ` //
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"    ` //
	CreatedBy   string      `json:"createdBy"   orm:"created_by"    ` //
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"    ` //
}
