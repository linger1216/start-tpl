// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAccount is the golang structure for table sys_account.
type SysAccount struct {
	Id                    string      `json:"id"                    orm:"id"                       description:"主键(better-auth 生成)"`                            // 主键(better-auth 生成)
	AccountId             string      `json:"accountId"             orm:"account_id"               description:"外部账号标识(邮箱密码登录时 = 邮箱)"`                          // 外部账号标识(邮箱密码登录时 = 邮箱)
	ProviderId            string      `json:"providerId"            orm:"provider_id"              description:"登录方式标识(邮箱密码 = 'credential';第三方 = 厂商名)"`         // 登录方式标识(邮箱密码 = 'credential';第三方 = 厂商名)
	UserId                string      `json:"userId"                orm:"user_id"                  description:"用户 id → sys_user.id(级联删除)"`                     // 用户 id → sys_user.id(级联删除)
	AccessToken           string      `json:"accessToken"           orm:"access_token"             description:"OAuth 访问令牌(邮箱密码登录时为 null)"`                     // OAuth 访问令牌(邮箱密码登录时为 null)
	RefreshToken          string      `json:"refreshToken"          orm:"refresh_token"            description:"OAuth 刷新令牌"`                                    // OAuth 刷新令牌
	IdToken               string      `json:"idToken"               orm:"id_token"                 description:"OIDC id_token"`                                 // OIDC id_token
	AccessTokenExpiresAt  *gtime.Time `json:"accessTokenExpiresAt"  orm:"access_token_expires_at"  description:"访问令牌过期时间"`                                      // 访问令牌过期时间
	RefreshTokenExpiresAt *gtime.Time `json:"refreshTokenExpiresAt" orm:"refresh_token_expires_at" description:"刷新令牌过期时间"`                                      // 刷新令牌过期时间
	Scope                 string      `json:"scope"                 orm:"scope"                    description:"OAuth 授权范围"`                                    // OAuth 授权范围
	Password              string      `json:"password"              orm:"password"                 description:"密码哈希(better-auth 自己的 scrypt;**不可与其它系统的哈希混用**)"` // 密码哈希(better-auth 自己的 scrypt;**不可与其它系统的哈希混用**)
	CreatedAt             *gtime.Time `json:"createdAt"             orm:"created_at"               description:"创建时间(better-auth 口径)"`                          // 创建时间(better-auth 口径)
	UpdatedAt             *gtime.Time `json:"updatedAt"             orm:"updated_at"               description:"更新时间(better-auth 口径)"`                          // 更新时间(better-auth 口径)
	CreatedBy             string      `json:"createdBy"             orm:"created_by"               description:"创建人 id"`                                        // 创建人 id
	UpdatedBy             string      `json:"updatedBy"             orm:"updated_by"               description:"最后修改人 id"`                                      // 最后修改人 id
	Status                int         `json:"status"                orm:"status"                   description:"0 停用 / 1 启用"`                                   // 0 停用 / 1 启用
	DeletedAt             *gtime.Time `json:"deletedAt"             orm:"deleted_at"               description:"软删除时间(null = 未删除)"`                             // 软删除时间(null = 未删除)
}
