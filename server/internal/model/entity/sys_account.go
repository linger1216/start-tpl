// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAccount is the golang structure for table sys_account.
type SysAccount struct {
	Id                    string      `json:"id"                    orm:"id"                       description:"主键(nanoid)"`                // 主键(nanoid)
	Identifier            string      `json:"identifier"            orm:"identifier"               description:"登录标识(本地密码登录时为邮箱)"`          // 登录标识(本地密码登录时为邮箱)
	Provider              string      `json:"provider"              orm:"provider"                 description:"登录方式(本地密码 = credential)"`   // 登录方式(本地密码 = credential)
	UserId                string      `json:"userId"                orm:"user_id"                  description:"用户 id → sys_user.id(级联删除)"` // 用户 id → sys_user.id(级联删除)
	AccessToken           string      `json:"accessToken"           orm:"access_token"             description:"OAuth 访问令牌(邮箱密码登录时为 null)"` // OAuth 访问令牌(邮箱密码登录时为 null)
	RefreshToken          string      `json:"refreshToken"          orm:"refresh_token"            description:"OAuth 刷新令牌"`                // OAuth 刷新令牌
	IdToken               string      `json:"idToken"               orm:"id_token"                 description:"OIDC id_token"`             // OIDC id_token
	AccessTokenExpiresAt  *gtime.Time `json:"accessTokenExpiresAt"  orm:"access_token_expires_at"  description:"访问令牌过期时间"`                  // 访问令牌过期时间
	RefreshTokenExpiresAt *gtime.Time `json:"refreshTokenExpiresAt" orm:"refresh_token_expires_at" description:"刷新令牌过期时间"`                  // 刷新令牌过期时间
	Scope                 string      `json:"scope"                 orm:"scope"                    description:"OAuth 授权范围"`                // OAuth 授权范围
	Password              string      `json:"password"              orm:"password"                 description:"密码哈希(scrypt)"`              // 密码哈希(scrypt)
	CreatedAt             *gtime.Time `json:"createdAt"             orm:"created_at"               description:"创建时间"`                      // 创建时间
	UpdatedAt             *gtime.Time `json:"updatedAt"             orm:"updated_at"               description:"更新时间"`                      // 更新时间
	CreatedBy             string      `json:"createdBy"             orm:"created_by"               description:"创建人 id"`                    // 创建人 id
	UpdatedBy             string      `json:"updatedBy"             orm:"updated_by"               description:"最后修改人 id"`                  // 最后修改人 id
	Status                int         `json:"status"                orm:"status"                   description:"0 停用 / 1 启用"`               // 0 停用 / 1 启用
	DeletedAt             *gtime.Time `json:"deletedAt"             orm:"deleted_at"               description:"软删除时间(null = 未删除)"`         // 软删除时间(null = 未删除)
}
