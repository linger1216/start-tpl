package v1

import "github.com/gogf/gf/v2/os/gtime"

// ScheduledJobItem 是调度任务台账行。
type ScheduledJobItem struct {
	Id              string      `json:"id"`
	Name            string      `json:"name"`
	Handler         string      `json:"handler"`
	Enabled         bool        `json:"enabled"`
	IntervalSeconds int         `json:"intervalSeconds"`
	CronExpression  *string     `json:"cronExpression"`
	Timezone        string      `json:"timezone"`
	TimeoutSeconds  int         `json:"timeoutSeconds"`
	NextRunAt       *gtime.Time `json:"nextRunAt"`
	LockedUntil     *gtime.Time `json:"lockedUntil"`
}

// ScheduledJobExecutionItem 是调度执行记录。
type ScheduledJobExecutionItem struct {
	Id         string      `json:"id"`
	Status     string      `json:"status"`
	Error      string      `json:"error"`
	DurationMs int         `json:"durationMs"`
	StartedAt  *gtime.Time `json:"startedAt"`
	FinishedAt *gtime.Time `json:"finishedAt"`
}
