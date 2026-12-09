// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSubjectType is the golang structure for table data_subject_type.
type DataSubjectType struct {
	Id         string      `json:"id"         orm:"id"          ` //
	Code       string      `json:"code"       orm:"code"        ` // 程序里的类型码,如 people
	Name       string      `json:"name"       orm:"name"        ` // 显示名,如 人
	FieldsJson string      `json:"fieldsJson" orm:"fields_json" ` // 字段定义:[{key,label,type}]
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  ` //
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  ` //
	CreatedBy  string      `json:"createdBy"  orm:"created_by"  ` //
	UpdatedBy  string      `json:"updatedBy"  orm:"updated_by"  ` //
	Status     int         `json:"status"     orm:"status"      ` //
}
