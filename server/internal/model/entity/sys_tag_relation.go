// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTagRelation is the golang structure for table sys_tag_relation.
type SysTagRelation struct {
	Id        string      `json:"id"        orm:"id"         description:"主键(nanoid,由代码生成)"`                         // 主键(nanoid,由代码生成)
	TagId     string      `json:"tagId"     orm:"tag_id"     description:"标签 id → sys_tag.id(只允许叶子标签)"`              // 标签 id → sys_tag.id(只允许叶子标签)
	ObjId     string      `json:"objId"     orm:"obj_id"     description:"业务对象主键(字符串,兼容 nanoid / 编号)"`               // 业务对象主键(字符串,兼容 nanoid / 编号)
	ObjType   int         `json:"objType"   orm:"obj_type"   description:"业务对象类型(tinyint 码,各业务自己约定;如 1 档案 / 2 数据源)"` // 业务对象类型(tinyint 码,各业务自己约定;如 1 档案 / 2 数据源)
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                     // 创建时间
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                   // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                 // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                              // 0 停用 / 1 启用
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除)"`                        // 软删除时间(null = 未删除)
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                     // 更新时间
}
