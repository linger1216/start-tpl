package scheduler

import (
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/api/v1"
	schedulersvc "stacktpl/server/internal/service/scheduler"
)

func TestSchedulerMappers(t *testing.T) {
	now := gtime.NewFromTime(gtime.Now().Time)
	cron := "0 9 * * *"
	row := schedulersvc.Row{
		Id: "j1", Name: "任务", Handler: "test.handler", Enabled: true, IntervalSeconds: 60,
		CronExpression: &cron, Timezone: "UTC", TimeoutSeconds: 30, NextRunAt: now, LockedUntil: now,
	}
	items, err := toScheduledJobItems([]schedulersvc.Row{row})
	if err != nil || !reflect.DeepEqual(items, []v1.ScheduledJobItem{{
		Id: row.Id, Name: row.Name, Handler: row.Handler, Enabled: row.Enabled,
		IntervalSeconds: row.IntervalSeconds, CronExpression: row.CronExpression, Timezone: row.Timezone,
		TimeoutSeconds: row.TimeoutSeconds, NextRunAt: row.NextRunAt, LockedUntil: row.LockedUntil,
	}}) {
		t.Fatalf("toScheduledJobItems: %+v %v", items, err)
	}
	execution := schedulersvc.ExecutionRow{
		Id: "e1", Status: "success", Error: "", DurationMs: 12, StartedAt: now, FinishedAt: now,
	}
	executions, err := toScheduledExecutionItems([]schedulersvc.ExecutionRow{execution})
	if err != nil || !reflect.DeepEqual(executions, []v1.ScheduledJobExecutionItem{{
		Id: execution.Id, Status: execution.Status, Error: execution.Error, DurationMs: execution.DurationMs,
		StartedAt: execution.StartedAt, FinishedAt: execution.FinishedAt,
	}}) {
		t.Fatalf("toScheduledExecutionItems: %+v %v", executions, err)
	}
}
