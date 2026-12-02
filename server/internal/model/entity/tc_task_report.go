// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcTaskReport is the golang structure for table tc_task_report.
type TcTaskReport struct {
	Id        string      `json:"id"        orm:"id"         description:"主键"`                                     // 主键
	TaskId    string      `json:"taskId"    orm:"task_id"    description:"任务 ID"`                                  // 任务 ID
	Draft     string      `json:"draft"     orm:"draft"      description:"工作稿(600ms 防抖自动保存)"`                      // 工作稿(600ms 防抖自动保存)
	Synced    string      `json:"synced"    orm:"synced"     description:"提交给父任务的那一版(点「提交」时从 draft 复制;null=从未提交)"` // 提交给父任务的那一版(点「提交」时从 draft 复制;null=从未提交)
	Revision  int         `json:"revision"  orm:"revision"   description:"工作稿的乐观锁版本"`                              // 工作稿的乐观锁版本
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                   // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                   // 更新时间
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                 // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                               // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                            // 0 停用 / 1 启用
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除)"`                      // 软删除时间(null = 未删除)
}
