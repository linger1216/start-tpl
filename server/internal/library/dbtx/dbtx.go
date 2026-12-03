// Package dbtx 包装数据库事务:MySQL 死锁/锁等待超时自动重试。
package dbtx

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

const maxAttempts = 3

// Transaction 执行事务;死锁或锁等待超时回滚后重试,其余错误直接返回。
func Transaction(ctx context.Context, fn func(ctx context.Context, tx gdb.TX) error) error {
	var err error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		err = g.DB().Transaction(ctx, fn)
		if err == nil || !isRetryable(err) {
			return err
		}
		time.Sleep(time.Duration(attempt+1) * 20 * time.Millisecond)
	}
	return err
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		// 1213 死锁;1205 锁等待超时。
		return mysqlErr.Number == 1213 || mysqlErr.Number == 1205
	}
	message := err.Error()
	return strings.Contains(message, "Deadlock found") || strings.Contains(message, "Lock wait timeout")
}
