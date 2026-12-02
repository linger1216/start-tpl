// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure of table sys_user for DAO operations like Where/Data.
type SysUser struct {
	g.Meta        `orm:"table:sys_user, do:true"`
	Id            any         // 主键(better-auth 生成的字符串)
	Name          any         // 显示名(顶栏用户菜单展示的就是它)
	Email         any         // 邮箱(登录标识;唯一)
	EmailVerified any         // 邮箱是否已验证(0 未验证 / 1 已验证;drizzle 侧映射成布尔)
	Image         any         // 头像 URL(可空)
	CreatedAt     *gtime.Time // 创建时间(better-auth 口径,注意不是 create_time)
	UpdatedAt     *gtime.Time // 更新时间(better-auth 口径)
	DeletedAt     *gtime.Time // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	Phone         any         // 短信通知电话
	CreatedBy     any         // 创建人 id
	UpdatedBy     any         // 最后修改人 id
	Status        any         // 0 停用 / 1 启用
}
