// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAccountLockout is the golang structure for table sys_account_lockout.
type SysAccountLockout struct {
	Email          string      `json:"email"          orm:"email"           description:"邮箱(主键;lower-case 规范化后写入)"` // 邮箱(主键;lower-case 规范化后写入)
	FailedAttempts int         `json:"failedAttempts" orm:"failed_attempts" description:"5 分钟滑动窗口内的连续失败次数(超过阈值即锁)"` // 5 分钟滑动窗口内的连续失败次数(超过阈值即锁)
	LockedUntil    *gtime.Time `json:"lockedUntil"    orm:"locked_until"    description:"锁定到期时间;null 或过去 = 当前未锁"`   // 锁定到期时间;null 或过去 = 当前未锁
	LastFailedAt   *gtime.Time `json:"lastFailedAt"   orm:"last_failed_at"  description:"最后一次失败时间(用于 5 分钟滑动窗口)"`    // 最后一次失败时间(用于 5 分钟滑动窗口)
	LastFailedIp   string      `json:"lastFailedIp"   orm:"last_failed_ip"  description:"最后一次失败的来源 IP(运维参考)"`       // 最后一次失败的来源 IP(运维参考)
}
