// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSubjectType is the golang structure of table data_subject_type for DAO operations like Where/Data.
type DataSubjectType struct {
	g.Meta     `orm:"table:data_subject_type, do:true"`
	Id         any         //
	Code       any         // 程序里的类型码,如 people
	Name       any         // 显示名,如 人
	FieldsJson any         // 字段定义:[{key,label,type}]
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
	CreatedBy  any         //
	UpdatedBy  any         //
	Status     any         //
}
