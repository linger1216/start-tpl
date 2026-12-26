package scheduler

import (
	"strings"
	"testing"
	"time"

	"stacktpl/server/internal/model/entity"
)

// TestLockedTimezoneOfHandlers 验证通知投递处理器锁定 Asia/Shanghai，其它处理器不锁定
func TestLockedTimezoneOfHandlers(t *testing.T) {
	if got := lockedTimezoneOf("notice.delivery"); got != "Asia/Shanghai" {
		t.Fatalf("notice.delivery 时区应锁定为 Asia/Shanghai: %q", got)
	}
	if got := lockedTimezoneOf("file.cleanup"); got != "" {
		t.Fatalf("普通处理器不应锁定时区: %q", got)
	}
}

// TestScheduleModeSelection 验证有 cron 表达式时优先按 cron、否则按 interval
func TestScheduleModeSelection(t *testing.T) {
	if got := scheduleMode(60, "0 9 * * *"); got != "cron" {
		t.Fatalf("有 cron 应返回 cron: %q", got)
	}
	if got := scheduleMode(60, ""); got != "interval" {
		t.Fatalf("无 cron 应返回 interval: %q", got)
	}
}

// TestNormalizeTimezoneDefaults 验证空时区默认回退为 UTC 且保留显式时区
func TestNormalizeTimezoneDefaults(t *testing.T) {
	if got := normalizeTimezone(""); got != "UTC" {
		t.Fatalf("空时区应回退 UTC: %q", got)
	}
	if got := normalizeTimezone("Asia/Shanghai"); got != "Asia/Shanghai" {
		t.Fatalf("显式时区应保留: %q", got)
	}
}

// TestParseScheduleBounds 验证调度解析的边界：非法方式、超长 cron、超界间隔与空时区默认值
func TestParseScheduleBounds(t *testing.T) {
	if _, err := ParseSchedule("", 0, "", "UTC"); err == nil {
		t.Fatal("非法调度方式应报错")
	}
	if _, err := ParseSchedule("cron", 0, strings.Repeat("a", 129), "UTC"); err == nil {
		t.Fatal("超长 cron 应报错")
	}
	if _, err := ParseSchedule("interval", maxIntervalSeconds+1, "", "UTC"); err == nil {
		t.Fatal("超界间隔应报错")
	}
	schedule, err := ParseSchedule("cron", 0, "0 9 * * *", "")
	if err != nil || schedule.Timezone != "UTC" || schedule.CronExpression != "0 9 * * *" {
		t.Fatalf("空时区 cron 应默认 UTC: %+v %v", schedule, err)
	}
	if _, err := NextRun(Schedule{CronExpression: "0 9 * * *", Timezone: "Not/AZone"}, time.Now()); err == nil {
		t.Fatal("NextRun 非法时区应报错")
	}
	if _, err := NextRun(Schedule{IntervalSeconds: 0}, time.Now()); err == nil {
		t.Fatal("NextRun 非正间隔应报错")
	}
}

// TestSchedulerRowHelpers 验证 toRow/optional/nullableActor 与错误文本截断行为
func TestSchedulerRowHelpers(t *testing.T) {
	if optional("") != nil {
		t.Fatal("空串应转 nil 指针")
	}
	if value := optional("x"); value == nil || *value != "x" {
		t.Fatal("非空串应转指针")
	}
	if nullableActor("") != nil {
		t.Fatal("空操作人应转 nil")
	}
	if nullableActor("u1") != "u1" {
		t.Fatal("非空操作人应原样返回")
	}
	job := entity.SysScheduledJob{Id: "j1", Name: "任务", Handler: "h", Status: 1, IntervalSeconds: 60, Timezone: "UTC", TimeoutSeconds: 30}
	row := toRow(job)
	if row.Id != "j1" || !row.Enabled || row.IntervalSeconds != 60 || row.CronExpression != nil || row.Timezone != "UTC" {
		t.Fatalf("toRow 映射错误: %+v", row)
	}
	disabled := toRow(entity.SysScheduledJob{Status: 0, CronExpression: "0 9 * * *"})
	if disabled.Enabled || disabled.CronExpression == nil || *disabled.CronExpression != "0 9 * * *" {
		t.Fatalf("toRow 停用/cron 映射错误: %+v", disabled)
	}
	if got := truncate("  你好世界  ", 2); got != "你好" {
		t.Fatalf("truncate 应先去空白再按字符截断: %q", got)
	}
	if got := truncate("短文本", 10); got != "短文本" {
		t.Fatalf("truncate 未超限应原样返回: %q", got)
	}
}
