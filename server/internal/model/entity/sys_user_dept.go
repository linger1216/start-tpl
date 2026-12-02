// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserDept is the golang structure for table sys_user_dept.
type SysUserDept struct {
	Id           string      `json:"id"           orm:"id"            description:"主键(nanoid,由代码生成)"`          // 主键(nanoid,由代码生成)
	DepartmentId string      `json:"departmentId" orm:"department_id" description:"部门 id → sys_dept.id(级联删除)"` // 部门 id → sys_dept.id(级联删除)
	UserId       string      `json:"userId"       orm:"user_id"       description:"用户 id → sys_user.id(级联删除)"` // 用户 id → sys_user.id(级联删除)
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`                      // 创建时间
	CreatedBy    string      `json:"createdBy"    orm:"created_by"    description:"创建人 id"`                    // 创建人 id
	UpdatedBy    string      `json:"updatedBy"    orm:"updated_by"    description:"最后修改人 id"`                  // 最后修改人 id
	Status       int         `json:"status"       orm:"status"        description:"0 停用 / 1 启用"`               // 0 停用 / 1 启用
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"    description:"软删除时间(null = 未删除)"`         // 软删除时间(null = 未删除)
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`                      // 更新时间
}
