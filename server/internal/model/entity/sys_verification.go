// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysVerification is the golang structure for table sys_verification.
type SysVerification struct {
	Id         string      `json:"id"         orm:"id"         description:"主键(nanoid)"`                           // 主键(nanoid)
	UserId     string      `json:"userId"     orm:"user_id"    description:"发起验证的用户 id"`                           // 发起验证的用户 id
	Identifier string      `json:"identifier" orm:"identifier" description:"要对谁验证(邮箱 / 手机号等)"`                     // 要对谁验证(邮箱 / 手机号等)
	Purpose    string      `json:"purpose"    orm:"purpose"    description:"用途:email_verification / email_change"` // 用途:email_verification / email_change
	Value      string      `json:"value"      orm:"value"      description:"验证码 / 一次性令牌的值"`                        // 验证码 / 一次性令牌的值
	ExpiresAt  *gtime.Time `json:"expiresAt"  orm:"expires_at" description:"过期时间"`                                 // 过期时间
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at" description:"创建时间"`                                 // 创建时间
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at" description:"更新时间"`                                 // 更新时间
}
