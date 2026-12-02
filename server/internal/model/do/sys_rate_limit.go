// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRateLimit is the golang structure of table sys_rate_limit for DAO operations like Where/Data.
type SysRateLimit struct {
	g.Meta    `orm:"table:sys_rate_limit, do:true"`
	Key       any         // 限流键(BA 给的格式;主键)
	Count     any         // 当前窗口累计请求数(increment 走这列)
	ExpiresAt *gtime.Time // 过期时刻(创建行时设,后续 increment 不延长)
	Value     any         // 通用 KV 值(BA session cache 等用;限流时为空)
}
