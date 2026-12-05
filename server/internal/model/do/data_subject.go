// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSubject is the golang structure of table data_subject for DAO operations like Where/Data.
type DataSubject struct {
	g.Meta      `orm:"table:data_subject, do:true"`
	Id          any         //
	SubjectName any         //
	SubjectType any         //
	AttrsJson   any         // 字段定义和当前值
	HistoryJson any         // 按字段依次保存生效值、更新时间和来源
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
	CreatedBy   any         //
	UpdatedBy   any         //
	Status      any         //
}
