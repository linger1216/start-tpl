package auth

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

const (
	lockoutThreshold = 5
	lockoutDuration  = 15 * time.Minute
	failureWindow    = 5 * time.Minute
)

// loginLockRemaining 返回剩余锁定时间;0 表示未锁。顺手清理已过期的锁定。
func loginLockRemaining(ctx context.Context, email string) (time.Duration, error) {
	cols := dao.SysAccountLockout.Columns()
	record, err := dao.SysAccountLockout.Ctx(ctx).Where(cols.Email, email).One()
	if err != nil || record.IsEmpty() {
		return 0, err
	}
	var row entity.SysAccountLockout
	if err = record.Struct(&row); err != nil {
		return 0, err
	}
	if row.LockedUntil == nil {
		return 0, nil
	}
	now := gtime.Now()
	if row.LockedUntil.After(now) {
		return row.LockedUntil.Time.Sub(now.Time), nil
	}
	// 过期锁定直接删行;失败计数窗口也已过期,删掉语义等价。
	_, err = dao.SysAccountLockout.Ctx(ctx).Where(cols.Email, email).Unscoped().Delete()
	return 0, err
}

// recordLoginFailure 累加一次失败;达到阈值时锁定 15 分钟。
func recordLoginFailure(ctx context.Context, email, ip string) error {
	now := gtime.Now()
	windowStart := gtime.New(now.Time.Add(-failureWindow))
	lockedUntil := gtime.New(now.Time.Add(lockoutDuration))
	// 单条 upsert 原子累加;先计算 locked_until,再更新计数和时间。
	_, err := g.DB().Exec(ctx, `INSERT INTO sys_account_lockout
 (email, failed_attempts, last_failed_at, last_failed_ip, locked_until)
 VALUES (?, 1, ?, ?, NULL)
 ON DUPLICATE KEY UPDATE
 locked_until = CASE WHEN last_failed_at > ? AND failed_attempts + 1 >= ? THEN ? ELSE NULL END,
 failed_attempts = CASE WHEN last_failed_at > ? THEN failed_attempts + 1 ELSE 1 END,
 last_failed_at = ?, last_failed_ip = ?`, email, now, ip, windowStart, lockoutThreshold, lockedUntil, windowStart, now, ip)
	return err
}

// resetLoginLockout 登录成功后清零并解除锁定。
func resetLoginLockout(ctx context.Context, email string) error {
	_, err := dao.SysAccountLockout.Ctx(ctx).
		Where(dao.SysAccountLockout.Columns().Email, email).
		Delete()
	return err
}
