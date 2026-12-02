// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcReportTemplate is the golang structure for table tc_report_template.
type TcReportTemplate struct {
	Id        string      `json:"id"        orm:"id"         description:"主键"`                                          // 主键
	Name      string      `json:"name"      orm:"name"       description:"模板名称"`                                        // 模板名称
	CreatorId string      `json:"creatorId" orm:"creator_id" description:"创建人"`                                         // 创建人
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                                        // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                                        // 更新时间
	Payload   string      `json:"payload"   orm:"payload"    description:"表单结构(kind / fields / rules;原版本表 schema 列并入)"` // 表单结构(kind / fields / rules;原版本表 schema 列并入)
	Shared    int         `json:"shared"    orm:"shared"     description:"1 = 分享(所有人可见)/ 0 = 仅自己可见"`                    // 1 = 分享(所有人可见)/ 0 = 仅自己可见
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"软删除时间(null = 未删除);删除后历史填报仍可读,只是不能再绑定"`        // 软删除时间(null = 未删除);删除后历史填报仍可读,只是不能再绑定
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人 id"`                                      // 创建人 id
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"最后修改人 id"`                                    // 最后修改人 id
	Status    int         `json:"status"    orm:"status"     description:"0 停用 / 1 启用"`                                 // 0 停用 / 1 启用
}
