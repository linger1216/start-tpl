// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTag is the golang structure of table sys_tag for DAO operations like Where/Data.
type SysTag struct {
	g.Meta    `orm:"table:sys_tag, do:true"`
	Id        any         // 主键(nanoid,由代码生成)
	ParentId  any         // 父节点 id(nanoid);null = 维度(一级节点)
	Label     any         // 展示名(维度名 / 标签名);同级内唯一,种子按 (parent_id,label) 判重
	Value     any         // 取值(可空)
	Desc      any         // 含义说明
	Sort      any         // 同级排序,越小越靠前
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
}
