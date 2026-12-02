// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcReportTemplate is the golang structure of table tc_report_template for DAO operations like Where/Data.
type TcReportTemplate struct {
	g.Meta    `orm:"table:tc_report_template, do:true"`
	Id        any         // 主键
	Name      any         // 模板名称
	CreatorId any         // 创建人
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Payload   any         // 表单结构(kind / fields / rules;原版本表 schema 列并入)
	Shared    any         // 1 = 分享(所有人可见)/ 0 = 仅自己可见
	DeletedAt *gtime.Time // 软删除时间(null = 未删除);删除后历史填报仍可读,只是不能再绑定
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
}
