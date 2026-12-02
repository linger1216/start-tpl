// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAccountLockout is the golang structure of table sys_account_lockout for DAO operations like Where/Data.
type SysAccountLockout struct {
	g.Meta         `orm:"table:sys_account_lockout, do:true"`
	Email          any         // 邮箱(主键;lower-case 规范化后写入)
	FailedAttempts any         // 5 分钟滑动窗口内的连续失败次数(超过阈值即锁)
	LockedUntil    *gtime.Time // 锁定到期时间;null 或过去 = 当前未锁
	LastFailedAt   *gtime.Time // 最后一次失败时间(用于 5 分钟滑动窗口)
	LastFailedIp   any         // 最后一次失败的来源 IP(运维参考)
}
