// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDataPlugin is the golang structure for table sys_data_plugin.
type SysDataPlugin struct {
	Id           string      `json:"id"           orm:"id"            description:"主键(nanoid,由代码生成)"`                                                                                       // 主键(nanoid,由代码生成)
	PluginKey    string      `json:"pluginKey"    orm:"plugin_key"    description:"插件标识(策略行按它引用;与内置同名时以内置为准)"`                                                                              // 插件标识(策略行按它引用;与内置同名时以内置为准)
	Label        string      `json:"label"        orm:"label"         description:"中文名(界面上显示)"`                                                                                             // 中文名(界面上显示)
	Status       int         `json:"status"       orm:"status"        description:"1 启用 / 0 停用(停用 = 规则按\"插件不可用\"处理)"`                                                                       // 1 启用 / 0 停用(停用 = 规则按"插件不可用"处理)
	Remark       string      `json:"remark"       orm:"remark"        description:"备注"`                                                                                                     // 备注
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`                                                                                                   // 创建时间
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`                                                                                                   // 更新时间
	OutputValues string      `json:"outputValues" orm:"output_values" description:"v2 起:指定清单 = [{key, value}]。引擎按 value 拼 SQL 的 in(...);key 是任意字符串分类标签(如 town_id / risk_level),不参与 SQL 拼接"` // v2 起:指定清单 = [{key, value}]。引擎按 value 拼 SQL 的 in(...);key 是任意字符串分类标签(如 town_id / risk_level),不参与 SQL 拼接
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"    description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"`                                               // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy    string      `json:"createdBy"    orm:"created_by"    description:"创建人 id"`                                                                                                 // 创建人 id
	UpdatedBy    string      `json:"updatedBy"    orm:"updated_by"    description:"最后修改人 id"`                                                                                               // 最后修改人 id
}
