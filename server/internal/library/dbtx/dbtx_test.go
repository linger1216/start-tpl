package dbtx

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/database/gdb"

	"stacktpl/server/internal/config"
)

func TestIsRetryable(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{&mysql.MySQLError{Number: 1213}, true},
		{&mysql.MySQLError{Number: 1205}, true},
		{fmt.Errorf("wrapped: %w", &mysql.MySQLError{Number: 1213}), true},
		{&mysql.MySQLError{Number: 1062}, false},
		{errors.New("Deadlock found when trying to get lock"), true},
		{errors.New("Lock wait timeout exceeded"), true},
		{errors.New("other error"), false},
		{nil, false},
	}
	for _, c := range cases {
		if got := isRetryable(c.err); got != c.want {
			t.Fatalf("isRetryable(%v)=%v, want %v", c.err, got, c.want)
		}
	}
}

func TestTransactionPassThrough(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过事务测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := context.Background()
	if err = Transaction(ctx, func(ctx context.Context, tx gdb.TX) error { return nil }); err != nil {
		t.Fatalf("成功事务: %v", err)
	}
	want := errors.New("business error")
	if err = Transaction(ctx, func(ctx context.Context, tx gdb.TX) error { return want }); !errors.Is(err, want) {
		t.Fatalf("普通错误应原样返回: %v", err)
	}
}
