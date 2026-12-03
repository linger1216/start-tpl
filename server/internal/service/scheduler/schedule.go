package scheduler

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/robfig/cron/v3"
)

const (
	PollSeconds        = 5
	BatchSize          = 20
	leaseBuffer        = 60 * time.Second
	maxIntervalSeconds = 31536000
	maxRetryDelay      = 24 * time.Hour
)

type Schedule struct {
	IntervalSeconds int
	CronExpression  string
	Timezone        string
}

func ParseSchedule(mode string, intervalSeconds int, cronExpression, timezone string) (Schedule, error) {
	timezone = normalizeTimezone(timezone)
	if _, err := time.LoadLocation(timezone); err != nil {
		return Schedule{}, fmt.Errorf("时区无效: %w", err)
	}
	switch mode {
	case "interval":
		if intervalSeconds < 1 || intervalSeconds > maxIntervalSeconds {
			return Schedule{}, fmt.Errorf("调度间隔必须在 1..%d 秒", maxIntervalSeconds)
		}
		return Schedule{IntervalSeconds: intervalSeconds, Timezone: timezone}, nil
	case "cron":
		if cronExpression == "" || len(cronExpression) > 128 {
			return Schedule{}, fmt.Errorf("Cron 表达式不能为空且最长 128")
		}
		if _, err := cron.ParseStandard(cronExpression); err != nil {
			return Schedule{}, fmt.Errorf("Cron 表达式无效: %w", err)
		}
		return Schedule{CronExpression: cronExpression, Timezone: timezone}, nil
	default:
		return Schedule{}, fmt.Errorf("调度方式只能是 interval 或 cron")
	}
}

func NextRun(schedule Schedule, after time.Time) (time.Time, error) {
	if schedule.CronExpression != "" {
		location, err := time.LoadLocation(normalizeTimezone(schedule.Timezone))
		if err != nil {
			return time.Time{}, fmt.Errorf("时区无效: %w", err)
		}
		parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		parsed, err := parser.Parse(schedule.CronExpression)
		if err != nil {
			return time.Time{}, fmt.Errorf("Cron 表达式无效: %w", err)
		}
		next := parsed.Next(after.In(location))
		if next.IsZero() {
			return time.Time{}, fmt.Errorf("调度表达式没有下一次执行时间")
		}
		return next, nil
	}
	if schedule.IntervalSeconds < 1 {
		return time.Time{}, fmt.Errorf("调度间隔必须为正整数")
	}
	return after.Add(time.Duration(schedule.IntervalSeconds) * time.Second), nil
}

func normalizeTimezone(value string) string {
	if value == "" {
		return "UTC"
	}
	return value
}
