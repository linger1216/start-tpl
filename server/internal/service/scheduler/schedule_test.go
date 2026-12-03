package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestNextRunCronTimezoneAndInterval(t *testing.T) {
	from := time.Date(2026, 11, 7, 0, 30, 0, 0, time.UTC)
	next, err := NextRun(Schedule{CronExpression: "0 9 * * *", Timezone: "Asia/Shanghai"}, from)
	if err != nil {
		t.Fatalf("cron next: %v", err)
	}
	if next.UTC().Format(time.RFC3339) != "2026-11-07T01:00:00Z" {
		t.Fatalf("cron 时区计算错误: %s", next.UTC().Format(time.RFC3339))
	}
	next, err = NextRun(Schedule{IntervalSeconds: 60}, from)
	if err != nil || next.Sub(from) != time.Minute {
		t.Fatalf("interval 计算错误: %v %v", next, err)
	}
	if _, err = NextRun(Schedule{CronExpression: "invalid"}, from); err == nil {
		t.Fatal("非法 cron 应报错")
	}
	if _, err = ParseSchedule("cron", 0, "0 9 * * *", "Not/AZone"); err == nil {
		t.Fatal("非法时区应报错")
	}
	if _, err = ParseSchedule("interval", 0, "", "UTC"); err == nil {
		t.Fatal("非法间隔应报错")
	}
}

func TestRegisterHandlerRules(t *testing.T) {
	name := "test.handler." + time.Now().Format("150405.000000000")
	if err := Register(name, func(ctx context.Context) error { return nil }); err != nil {
		t.Fatalf("注册: %v", err)
	}
	if err := Register(name, func(ctx context.Context) error { return nil }); err == nil {
		t.Fatal("重复注册应报错")
	}
	if err := Register("bad name!", func(ctx context.Context) error { return nil }); err == nil {
		t.Fatal("非法名称应报错")
	}
}
