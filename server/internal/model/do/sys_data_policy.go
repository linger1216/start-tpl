// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDataPolicy is the golang structure of table sys_data_policy for DAO operations like Where/Data.
type SysDataPolicy struct {
	g.Meta        `orm:"table:sys_data_policy, do:true"`
	Id            any         // 主键(nanoid,由代码生成)
	PublishStatus any         // 0 停用 / 1 上线(引擎加载)/ 2 启用(还没上线,引擎不加载)
	Subject       any         // 主体:* = 所有人,或 user:<id> / role:<id> / dept:<id>
	Resource      any         // 资源表名(如 demo_grid)
	Column        any         // 配"值"插件时要比的资源列;整类可见 / "整行"插件留空
	PluginKey     any         // 值域插件 → sys_data_plugin.plugin_key(内置的见 lib/data-scope-plugins.ts)
	Remark        any         // 备注
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
	ValueKey      any         // 从插件输出行里取哪个 key 的值去比(id / name / 自建清单的 key);留空 = 老规则按 column 推断
	DeletedAt     *gtime.Time // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy     any         // 创建人 id
	UpdatedBy     any         // 最后修改人 id
	Status        any         // 0 停用 / 1 启用
}
