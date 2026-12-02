// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDict is the golang structure for table sys_dict.
type SysDict struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(nanoid,由代码生成)"`                                         // 主键(nanoid,由代码生成)
	Code      string      `json:"code"      orm:"code"       description:"字典编码(业务键),如 entity_category —— 读写都按它"`                     // 字典编码(业务键),如 entity_category —— 读写都按它
	Name      string      `json:"name"      orm:"name"       description:"字典名称(中文)"`                                                 // 字典名称(中文)
	Items     string      `json:"items"     orm:"items"      description:"字典项:[{label,value}]"`                                      // 字典项:[{label,value}]
	Remark    string      `json:"remark"    orm:"remark"     description:"说明"`                                                       // 说明
	Status    int         `json:"status"    orm:"status"     description:"1 启用 / 0 停用"`                                              // 1 启用 / 0 停用
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                                     // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                                     // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"` // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                                   // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                                 // 最后修改人 id
}
