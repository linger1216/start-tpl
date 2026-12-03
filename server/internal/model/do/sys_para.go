// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysPara is the golang structure of table sys_para for DAO operations like Where/Data.
type SysPara struct {
	g.Meta      `orm:"table:sys_para, do:true"`
	ParaKey     any         // 参数名,如 log.enabled(表的主键)
	Id          any         // 主键(nanoid)
	ParaValue   any         // 参数值(text,不受 4000 字符列宽限制)
	ParaType    any         // 类型码:1:int 2:bool 3:string 4:json(见 lib/para-spec.ts)
	ParaGroup   any         // 分组(参数管理页按它归堆)
	Status      any         // 1 启用 / 0 停用(参数管理页可读可改)
	Remark      any         // 给人看的说明(界面直接展示)
	Editable    any         // 0 = 代码内置不允许改
	ParaOptions any         // 枚举选项 JSON: {"source":"custom","values":[{label,value}]} 或 {"source":"dict","code":"..."}
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	DeletedAt   *gtime.Time // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	CreatedBy   any         // 创建人 id
	UpdatedBy   any         // 最后修改人 id
}
