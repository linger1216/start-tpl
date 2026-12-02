// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcComment is the golang structure for table tc_comment.
type TcComment struct {
	Id          string      `json:"id"          orm:"id"          description:"主键(nanoid)"`                                                   // 主键(nanoid)
	TaskId      string      `json:"taskId"      orm:"task_id"     description:"→ tc_task.id(不建外键)"`                                           // → tc_task.id(不建外键)
	AuthorId    string      `json:"authorId"    orm:"author_id"   description:"→ sys_user.id(评论作者,不建外键)"`                                     // → sys_user.id(评论作者,不建外键)
	Content     string      `json:"content"     orm:"content"     description:"评论正文"`                                                         // 评论正文
	Attachments string      `json:"attachments" orm:"attachments" description:"JSON 数组,每项为 sys_file.id(varchar(32));字节在 MinIO,详见 sys_file 表"` // JSON 数组,每项为 sys_file.id(varchar(32));字节在 MinIO,详见 sys_file 表
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"  description:"软删除时间(null = 未删);服务层 list 过滤,author 或 creator 可删"`             // 软删除时间(null = 未删);服务层 list 过滤,author 或 creator 可删
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`                                                         // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间(评论允许编辑)"`                                                 // 更新时间(评论允许编辑)
	CreatedBy   string      `json:"createdBy"   orm:"created_by"  description:"创建人 id"`                                                       // 创建人 id
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"  description:"最后修改人 id"`                                                     // 最后修改人 id
	Status      int         `json:"status"      orm:"status"      description:"0 停用 / 1 启用"`                                                  // 0 停用 / 1 启用
}
