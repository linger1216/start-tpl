// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDataPolicy is the golang structure for table sys_data_policy.
type SysDataPolicy struct {
	Id            string      `json:"id"            orm:"id"             description:"主键(nanoid,由代码生成)"`                                                  // 主键(nanoid,由代码生成)
	PublishStatus int         `json:"publishStatus" orm:"publish_status" description:"0 停用 / 1 上线(引擎加载)/ 2 启用(还没上线,引擎不加载)"`                               // 0 停用 / 1 上线(引擎加载)/ 2 启用(还没上线,引擎不加载)
	Subject       string      `json:"subject"       orm:"subject"        description:"主体:* = 所有人,或 user:<id> / role:<id> / dept:<id>"`                    // 主体:* = 所有人,或 user:<id> / role:<id> / dept:<id>
	Resource      string      `json:"resource"      orm:"resource"       description:"资源表名(如 demo_grid)"`                                                 // 资源表名(如 demo_grid)
	Column        string      `json:"column"        orm:"column"         description:"配\"值\"插件时要比的资源列;整类可见 / \"整行\"插件留空"`                                 // 配"值"插件时要比的资源列;整类可见 / "整行"插件留空
	PluginKey     string      `json:"pluginKey"     orm:"plugin_key"     description:"值域插件 → sys_data_plugin.plugin_key(内置的见 lib/data-scope-plugins.ts)"` // 值域插件 → sys_data_plugin.plugin_key(内置的见 lib/data-scope-plugins.ts)
	Remark        string      `json:"remark"        orm:"remark"         description:"备注"`                                                                // 备注
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`                                                              // 创建时间
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`                                                              // 更新时间
	ValueKey      string      `json:"valueKey"      orm:"value_key"      description:"从插件输出行里取哪个 key 的值去比(id / name / 自建清单的 key);留空 = 老规则按 column 推断"`    // 从插件输出行里取哪个 key 的值去比(id / name / 自建清单的 key);留空 = 老规则按 column 推断
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"     description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"`          // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy     string      `json:"createdBy"     orm:"created_by"     description:"创建人 id"`                                                            // 创建人 id
	UpdatedBy     string      `json:"updatedBy"     orm:"updated_by"     description:"最后修改人 id"`                                                          // 最后修改人 id
	Status        int         `json:"status"        orm:"status"         description:"0 停用 / 1 启用"`                                                       // 0 停用 / 1 启用
}
