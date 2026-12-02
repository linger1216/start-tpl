// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserDept is the golang structure of table sys_user_dept for DAO operations like Where/Data.
type SysUserDept struct {
	g.Meta       `orm:"table:sys_user_dept, do:true"`
	Id           any         // 主键(nanoid,由代码生成)
	DepartmentId any         // 部门 id → sys_dept.id(级联删除)
	UserId       any         // 用户 id → sys_user.id(级联删除)
	CreatedAt    *gtime.Time // 创建时间
	CreatedBy    any         // 创建人 id
	UpdatedBy    any         // 最后修改人 id
	Status       any         // 0 停用 / 1 启用
	DeletedAt    *gtime.Time // 软删除时间(null = 未删除)
	UpdatedAt    *gtime.Time // 更新时间
}
