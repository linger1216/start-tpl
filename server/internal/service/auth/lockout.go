package auth

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/do"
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
	cols := dao.SysAccountLockout.Columns()
	now := gtime.Now()
	windowStart := gtime.New(now.Time.Add(-failureWindow))

	prev := 0
	record, err := dao.SysAccountLockout.Ctx(ctx).Where(cols.Email, email).One()
	if err != nil {
		return err
	}
	if !record.IsEmpty() {
		var row entity.SysAccountLockout
		if err = record.Struct(&row); err != nil {
			return err
		}
		// 滑动窗口内才叠加;窗口外的旧失败从 1 重新计数。
		if row.LastFailedAt != nil && row.LastFailedAt.Time.After(windowStart.Time) {
			prev = row.FailedAttempts
		}
	}

	next := prev + 1
	locked := next >= lockoutThreshold
	data := do.SysAccountLockout{FailedAttempts: next, LastFailedAt: now, LastFailedIp: ip}
	if locked {
		data.LockedUntil = gtime.New(now.Time.Add(lockoutDuration))
	}

	// update → 0 行则 insert → 撞唯一键回轮 update。
	for attempt := 0; attempt < 2; attempt++ {
		result, err := dao.SysAccountLockout.Ctx(ctx).Where(cols.Email, email).Data(data).Update()
		if err != nil {
			return err
		}
		if affected, _ := result.RowsAffected(); affected > 0 {
			return nil
		}
		insertData := data
		insertData.Email = email
		if _, err = dao.SysAccountLockout.Ctx(ctx).Data(insertData).Insert(); err == nil {
			return nil
		}
	}
	return nil
}

// resetLoginLockout 登录成功后清零并解除锁定。
func resetLoginLockout(ctx context.Context, email string) error {
	_, err := dao.SysAccountLockout.Ctx(ctx).
		Where(dao.SysAccountLockout.Columns().Email, email).
		Delete()
	return err
}
