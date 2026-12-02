// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcMember is the golang structure of table tc_member for DAO operations like Where/Data.
type TcMember struct {
	g.Meta    `orm:"table:tc_member, do:true"`
	Id        any         // 主键(nanoid,由代码生成)
	TaskId    any         // → tc_task.id(不建外键;审计保留已删任务)
	UserId    any         // → sys_user.id(不建外键;审计保留已删用户)
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
	DeletedAt *gtime.Time // 软删除时间(null = 未删除)
}
