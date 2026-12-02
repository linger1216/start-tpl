// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDataPlugin is the golang structure of table sys_data_plugin for DAO operations like Where/Data.
type SysDataPlugin struct {
	g.Meta       `orm:"table:sys_data_plugin, do:true"`
	Id           any         // 主键(nanoid,由代码生成)
	PluginKey    any         // 插件标识(策略行按它引用;与内置同名时以内置为准)
	Label        any         // 中文名(界面上显示)
	Status       any         // 1 启用 / 0 停用(停用 = 规则按"插件不可用"处理)
	Remark       any         // 备注
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
	OutputValues any         // v2 起:指定清单 = [{key, value}]。引擎按 value 拼 SQL 的 in(...);key 是任意字符串分类标签(如 town_id / risk_level),不参与 SQL 拼接
	DeletedAt    *gtime.Time // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy    any         // 创建人 id
	UpdatedBy    any         // 最后修改人 id
}
