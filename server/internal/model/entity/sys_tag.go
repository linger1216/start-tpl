// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTag is the golang structure for table sys_tag.
type SysTag struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(nanoid,由代码生成)"`                                         // 主键(nanoid,由代码生成)
	ParentId  string      `json:"parentId"  orm:"parent_id"  description:"父节点 id(nanoid);null = 维度(一级节点)"`                           // 父节点 id(nanoid);null = 维度(一级节点)
	Label     string      `json:"label"     orm:"label"      description:"展示名(维度名 / 标签名);同级内唯一,种子按 (parent_id,label) 判重"`            // 展示名(维度名 / 标签名);同级内唯一,种子按 (parent_id,label) 判重
	Value     string      `json:"value"     orm:"value"      description:"取值(可空)"`                                                   // 取值(可空)
	Desc      string      `json:"desc"      orm:"desc"       description:"含义说明"`                                                     // 含义说明
	Sort      int         `json:"sort"      orm:"sort"       description:"同级排序,越小越靠前"`                                               // 同级排序,越小越靠前
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                                     // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                                     // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"` // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                                   // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                                 // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                                              // 0 停用 / 1 启用
}
