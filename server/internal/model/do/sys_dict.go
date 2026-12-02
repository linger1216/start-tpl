// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDict is the golang structure of table sys_dict for DAO operations like Where/Data.
type SysDict struct {
	g.Meta    `orm:"table:sys_dict, do:true"`
	Id        any         // 主键(nanoid,由代码生成)
	Code      any         // 字典编码(业务键),如 entity_category —— 读写都按它
	Name      any         // 字典名称(中文)
	Items     any         // 字典项:[{label,value}]
	Remark    any         // 说明
	Status    any         // 1 启用 / 0 停用
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
}
