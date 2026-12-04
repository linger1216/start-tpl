// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcAttachmentRef is the golang structure for table tc_attachment_ref.
type TcAttachmentRef struct {
	Id         string      `json:"id"         orm:"id"          description:""`                                                        //
	TaskId     string      `json:"taskId"     orm:"task_id"     description:"任务 ID,便于整树查询"`                                            // 任务 ID,便于整树查询
	SourceType string      `json:"sourceType" orm:"source_type" description:"task/comment/report_draft/report_synced/report_template"` // task/comment/report_draft/report_synced/report_template
	SourceId   string      `json:"sourceId"   orm:"source_id"   description:"任务/评论/报表/模板 ID"`                                          // 任务/评论/报表/模板 ID
	FileId     string      `json:"fileId"     orm:"file_id"     description:"→ sys_file.id"`                                           // → sys_file.id
	Sort       int         `json:"sort"       orm:"sort"        description:""`                                                        //
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:""`                                                        //
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:""`                                                        //
	CreatedBy  string      `json:"createdBy"  orm:"created_by"  description:""`                                                        //
	UpdatedBy  string      `json:"updatedBy"  orm:"updated_by"  description:""`                                                        //
	Status     int         `json:"status"     orm:"status"      description:""`                                                        //
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  description:""`                                                        //
}
