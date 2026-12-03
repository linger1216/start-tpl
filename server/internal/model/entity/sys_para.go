// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysPara is the golang structure for table sys_para.
type SysPara struct {
	ParaKey     string      `json:"paraKey"     orm:"para_key"     description:"参数名,如 log.enabled(表的主键)"`                                                                                // 参数名,如 log.enabled(表的主键)
	Id          string      `json:"id"          orm:"id"           description:"主键(nanoid)"`                                                                                             // 主键(nanoid)
	ParaValue   string      `json:"paraValue"   orm:"para_value"   description:"参数值(text,不受 4000 字符列宽限制)"`                                                                               // 参数值(text,不受 4000 字符列宽限制)
	ParaType    int         `json:"paraType"    orm:"para_type"    description:"类型码:1:int 2:bool 3:string 4:json(见 lib/para-spec.ts)"`                                                   // 类型码:1:int 2:bool 3:string 4:json(见 lib/para-spec.ts)
	ParaGroup   string      `json:"paraGroup"   orm:"para_group"   description:"分组(参数管理页按它归堆)"`                                                                                          // 分组(参数管理页按它归堆)
	Status      int         `json:"status"      orm:"status"       description:"1 启用 / 0 停用(参数管理页可读可改)"`                                                                                 // 1 启用 / 0 停用(参数管理页可读可改)
	Remark      string      `json:"remark"      orm:"remark"       description:"给人看的说明(界面直接展示)"`                                                                                         // 给人看的说明(界面直接展示)
	Editable    int         `json:"editable"    orm:"editable"     description:"0 = 代码内置不允许改"`                                                                                           // 0 = 代码内置不允许改
	ParaOptions string      `json:"paraOptions" orm:"para_options" description:"枚举选项 JSON: {\"source\":\"custom\",\"values\":[{label,value}]} 或 {\"source\":\"dict\",\"code\":\"...\"}"` // 枚举选项 JSON: {"source":"custom","values":[{label,value}]} 或 {"source":"dict","code":"..."}
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                                                                                                   // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`                                                                                                   // 更新时间
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"`                                               // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy   string      `json:"createdBy"   orm:"created_by"   description:"创建人 id"`                                                                                                 // 创建人 id
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"   description:"最后修改人 id"`                                                                                               // 最后修改人 id
}
