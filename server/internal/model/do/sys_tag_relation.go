// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTagRelation is the golang structure of table sys_tag_relation for DAO operations like Where/Data.
type SysTagRelation struct {
	g.Meta    `orm:"table:sys_tag_relation, do:true"`
	Id        any         // 主键(nanoid,由代码生成)
	TagId     any         // 标签 id → sys_tag.id(只允许叶子标签)
	ObjId     any         // 业务对象主键(字符串,兼容 nanoid / 编号)
	ObjType   any         // 业务对象类型(tinyint 码,各业务自己约定;如 1 档案 / 2 数据源)
	CreatedAt *gtime.Time // 创建时间
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
	DeletedAt *gtime.Time // 软删除时间(null = 未删除)
	UpdatedAt *gtime.Time // 更新时间
}
