// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcAttachmentRef is the golang structure of table tc_attachment_ref for DAO operations like Where/Data.
type TcAttachmentRef struct {
	g.Meta     `orm:"table:tc_attachment_ref, do:true"`
	Id         any         //
	TaskId     any         // 任务 ID,便于整树查询
	SourceType any         // task/comment/report_draft/report_synced/report_template
	SourceId   any         // 任务/评论/报表/模板 ID
	FileId     any         // → sys_file.id
	Sort       any         //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	CreatedBy  any         //
	UpdatedBy  any         //
	Status     any         //
	DeletedAt  *gtime.Time //
}
