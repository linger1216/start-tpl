// Package ratelimit 用 sys_rate_limit 做固定窗口计数(登录失败按 IP 限流)。
package ratelimit

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/model/do"
)

const (
	// LoginLimit 是单个 IP 在窗口内允许的失败次数。
	LoginLimit = 20
	// LoginWindow 是固定窗口长度。
	LoginWindow = 10 * time.Minute
)

// LoginKey 是登录失败计数的限流键;IP 为空时返回空串,调用方应跳过限流。
func LoginKey(ip string) string {
	if ip == "" {
		return ""
	}
	return "login:ip:" + ip
}

// IsWithinLimit 判断 key 是否仍在限额内;空 key 恒为允许。
func IsWithinLimit(ctx context.Context, key string, limit int) (bool, error) {
	if key == "" {
		return true, nil
	}
	cols := dao.SysRateLimit.Columns()
	record, err := dao.SysRateLimit.Ctx(ctx).Where(cols.Key, key).One()
	if err != nil {
		return false, err
	}
	if record.IsEmpty() {
		return true, nil
	}
	expires := record[cols.ExpiresAt].GTime()
	if expires == nil || expires.Before(gtime.Now()) {
		return true, nil
	}
	return record[cols.Count].Int() < limit, nil
}

// Increment 记一次失败;窗口过期或不存在时重新开窗。
func Increment(ctx context.Context, key string) error {
	if key == "" {
		return nil
	}
	cols := dao.SysRateLimit.Columns()
	now := gtime.Now()
	expires := gtime.New(now.Add(LoginWindow))
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		record, err := dao.SysRateLimit.Ctx(ctx).TX(tx).Where(cols.Key, key).LockUpdate().One()
		if err != nil {
			return err
		}
		if record.IsEmpty() {
			_, err = dao.SysRateLimit.Ctx(ctx).TX(tx).Data(do.SysRateLimit{
				Key:       key,
				Count:     1,
				ExpiresAt: expires,
			}).Insert()
			return err
		}
		current := record[cols.ExpiresAt].GTime()
		if current == nil || current.Before(now) {
			_, err = dao.SysRateLimit.Ctx(ctx).TX(tx).Where(cols.Key, key).Data(do.SysRateLimit{
				Count:     1,
				ExpiresAt: expires,
			}).Update()
			return err
		}
		_, err = dao.SysRateLimit.Ctx(ctx).TX(tx).Where(cols.Key, key).Increment(cols.Count, 1)
		return err
	})
}
