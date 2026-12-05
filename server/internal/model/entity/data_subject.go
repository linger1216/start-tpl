// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSubject is the golang structure for table data_subject.
type DataSubject struct {
	Id          string      `json:"id"          orm:"id"           ` //
	SubjectName string      `json:"subjectName" orm:"subject_name" ` //
	SubjectType string      `json:"subjectType" orm:"subject_type" ` //
	AttrsJson   string      `json:"attrsJson"   orm:"attrs_json"   ` // 字段定义和当前值
	HistoryJson string      `json:"historyJson" orm:"history_json" ` // 按字段依次保存生效值、更新时间和来源
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   ` //
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   ` //
	CreatedBy   string      `json:"createdBy"   orm:"created_by"   ` //
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"   ` //
	Status      int         `json:"status"      orm:"status"       ` //
}
