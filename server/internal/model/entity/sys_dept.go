// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDept is the golang structure for table sys_dept.
type SysDept struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(nanoid,由代码生成)"`                                         // 主键(nanoid,由代码生成)
	ParentId  string      `json:"parentId"  orm:"parent_id"  description:"上级部门 id;null = 顶级"`                                        // 上级部门 id;null = 顶级
	Name      string      `json:"name"      orm:"name"       description:"部门名"`                                                      // 部门名
	Sort      int         `json:"sort"      orm:"sort"       description:"同级排序,越小越靠前"`                                               // 同级排序,越小越靠前
	Status    int         `json:"status"    orm:"status"     description:"1 启用 / 0 停用"`                                              // 1 启用 / 0 停用
	Remark    string      `json:"remark"    orm:"remark"     description:"备注"`                                                       // 备注
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                                     // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                                     // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"` // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                                   // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                                 // 最后修改人 id
}
