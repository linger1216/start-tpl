// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DemoGrid is the golang structure for table demo_grid.
type DemoGrid struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(nanoid,由代码生成)"`                                         // 主键(nanoid,由代码生成)
	Name      string      `json:"name"      orm:"name"       description:"网格名称(片区名)"`                                                // 网格名称(片区名)
	TownName  string      `json:"townName"  orm:"town_name"  description:"所属街镇(文本)"`                                                 // 所属街镇(文本)
	TownId    string      `json:"townId"    orm:"town_id"    description:"所属街镇 → sys_dept.id(数据权限:「我的部门及以下」按它筛)"`                    // 所属街镇 → sys_dept.id(数据权限:「我的部门及以下」按它筛)
	OwnerName string      `json:"ownerName" orm:"owner_name" description:"网格长姓名"`                                                    // 网格长姓名
	OwnerId   string      `json:"ownerId"   orm:"owner_id"   description:"负责人 → sys_user.id(数据权限:「我本人」按它筛)"`                         // 负责人 → sys_user.id(数据权限:「我本人」按它筛)
	Duty      string      `json:"duty"      orm:"duty"       description:"工作职务"`                                                     // 工作职务
	Remark    string      `json:"remark"    orm:"remark"     description:"备注"`                                                       // 备注
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                                     // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                                     // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"` // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                                   // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                                 // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                                              // 0 停用 / 1 启用
}
