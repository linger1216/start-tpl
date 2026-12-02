// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure for table sys_user.
type SysUser struct {
	Id            string      `json:"id"            orm:"id"             description:"主键(better-auth 生成的字符串)"`                                   // 主键(better-auth 生成的字符串)
	Name          string      `json:"name"          orm:"name"           description:"显示名(顶栏用户菜单展示的就是它)"`                                        // 显示名(顶栏用户菜单展示的就是它)
	Email         string      `json:"email"         orm:"email"          description:"邮箱(登录标识;唯一)"`                                              // 邮箱(登录标识;唯一)
	EmailVerified int         `json:"emailVerified" orm:"email_verified" description:"邮箱是否已验证(0 未验证 / 1 已验证;drizzle 侧映射成布尔)"`                    // 邮箱是否已验证(0 未验证 / 1 已验证;drizzle 侧映射成布尔)
	Image         string      `json:"image"         orm:"image"          description:"头像 URL(可空)"`                                               // 头像 URL(可空)
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:"创建时间(better-auth 口径,注意不是 create_time)"`                    // 创建时间(better-auth 口径,注意不是 create_time)
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间(better-auth 口径)"`                                     // 更新时间(better-auth 口径)
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"     description:"软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts"` // 软删除时间(null = 未删除);列表 / 查重 / 鉴权都要过滤它,见 lib/soft-delete.ts
	Phone         string      `json:"phone"         orm:"phone"          description:"短信通知电话"`                                                   // 短信通知电话
	CreatedBy     string      `json:"createdBy"     orm:"created_by"     description:"创建人 id"`                                                   // 创建人 id
	UpdatedBy     string      `json:"updatedBy"     orm:"updated_by"     description:"最后修改人 id"`                                                 // 最后修改人 id
	Status        int         `json:"status"        orm:"status"         description:"0 停用 / 1 启用"`                                              // 0 停用 / 1 启用
}
