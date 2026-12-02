// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysShareToken is the golang structure for table sys_share_token.
type SysShareToken struct {
	Id           string      `json:"id"           orm:"id"            description:"主键(nanoid,由代码生成)"`                       // 主键(nanoid,由代码生成)
	Token        string      `json:"token"        orm:"token"         description:"令牌本体(32 位 hex;外链 ?share= 的值;唯一)"`        // 令牌本体(32 位 hex;外链 ?share= 的值;唯一)
	Remark       string      `json:"remark"       orm:"remark"        description:"备注(发给谁、看什么)"`                            // 备注(发给谁、看什么)
	AllowedPaths string      `json:"allowedPaths" orm:"allowed_paths" description:"允许页面的 JSON 数组(路径前缀,如 [\"/demo/grid\"])"` // 允许页面的 JSON 数组(路径前缀,如 ["/demo/grid"])
	ExpiresAt    *gtime.Time `json:"expiresAt"    orm:"expires_at"    description:"过期时刻;null = 长期有效"`                       // 过期时刻;null = 长期有效
	Status       int         `json:"status"       orm:"status"        description:"1 启用 / 0 停用(行级启停就是访客的总开关)"`              // 1 启用 / 0 停用(行级启停就是访客的总开关)
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`                                   // 创建时间
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`                                   // 更新时间
	CreatedBy    string      `json:"createdBy"    orm:"created_by"    description:"创建人 id"`                                 // 创建人 id
	UpdatedBy    string      `json:"updatedBy"    orm:"updated_by"    description:"最后修改人 id"`                               // 最后修改人 id
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"    description:"软删除时间(null = 未删除)"`                      // 软删除时间(null = 未删除)
}
