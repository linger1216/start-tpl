package scheduler

import (
	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	schedulersvc "stacktpl/server/internal/service/scheduler"
)

func toScheduledJobItems(rows []schedulersvc.Row) ([]v1.ScheduledJobItem, error) {
	return convert.MapStructs[v1.ScheduledJobItem](rows)
}

func toScheduledExecutionItems(rows []schedulersvc.ExecutionRow) ([]v1.ScheduledJobExecutionItem, error) {
	return convert.MapStructs[v1.ScheduledJobExecutionItem](rows)
}
