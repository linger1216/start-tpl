// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcMember is the golang structure for table tc_member.
type TcMember struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(nanoid,由代码生成)"`             // 主键(nanoid,由代码生成)
	TaskId    string      `json:"taskId"    orm:"task_id"    description:"→ tc_task.id(不建外键;审计保留已删任务)"`  // → tc_task.id(不建外键;审计保留已删任务)
	UserId    string      `json:"userId"    orm:"user_id"    description:"→ sys_user.id(不建外键;审计保留已删用户)"` // → sys_user.id(不建外键;审计保留已删用户)
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                         // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                         // 更新时间
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                       // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                     // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                  // 0 停用 / 1 启用
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除)"`            // 软删除时间(null = 未删除)
}
