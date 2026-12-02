// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcWorkflow is the golang structure for table tc_workflow.
type TcWorkflow struct {
	Id        string      `json:"id"        orm:"id"         description:"主键 UUID(nanoid)"`                          // 主键 UUID(nanoid)
	Payload   string      `json:"payload"   orm:"payload"    description:"状态图定义(name / statuses / initial / edges)"` // 状态图定义(name / statuses / initial / edges)
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                     // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                     // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除);口径见 lib/soft-delete.ts"` // 软删除时间(null = 未删除);口径见 lib/soft-delete.ts
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                   // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                 // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                              // 0 停用 / 1 启用
}
