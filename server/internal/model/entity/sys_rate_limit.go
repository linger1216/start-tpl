// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRateLimit is the golang structure for table sys_rate_limit.
type SysRateLimit struct {
	Key       string      `json:"key"       orm:"key"        description:"限流键(BA 给的格式;主键)"`                    // 限流键(BA 给的格式;主键)
	Count     int         `json:"count"     orm:"count"      description:"当前窗口累计请求数(increment 走这列)"`           // 当前窗口累计请求数(increment 走这列)
	ExpiresAt *gtime.Time `json:"expiresAt" orm:"expires_at" description:"过期时刻(创建行时设,后续 increment 不延长)"`       // 过期时刻(创建行时设,后续 increment 不延长)
	Value     string      `json:"value"     orm:"value"      description:"通用 KV 值(BA session cache 等用;限流时为空)"` // 通用 KV 值(BA session cache 等用;限流时为空)
}
