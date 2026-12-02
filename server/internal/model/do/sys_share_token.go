// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysShareToken is the golang structure of table sys_share_token for DAO operations like Where/Data.
type SysShareToken struct {
	g.Meta       `orm:"table:sys_share_token, do:true"`
	Id           any         // 主键(nanoid,由代码生成)
	Token        any         // 令牌本体(32 位 hex;外链 ?share= 的值;唯一)
	Remark       any         // 备注(发给谁、看什么)
	AllowedPaths any         // 允许页面的 JSON 数组(路径前缀,如 ["/demo/grid"])
	ExpiresAt    *gtime.Time // 过期时刻;null = 长期有效
	Status       any         // 1 启用 / 0 停用(行级启停就是访客的总开关)
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
	CreatedBy    any         // 创建人 id
	UpdatedBy    any         // 最后修改人 id
	DeletedAt    *gtime.Time // 软删除时间(null = 未删除)
}
