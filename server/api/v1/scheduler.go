package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/service/scheduler"
)

type ListScheduledJobsReq struct {
	g.Meta `path:"/scheduler/jobs" method:"get" tags:"Scheduler" summary:"调度任务列表"`
}

type ListScheduledJobsRes struct {
	Rows []scheduler.Row `json:"rows"`
}

type ListJobExecutionsReq struct {
	g.Meta `path:"/scheduler/jobs/{id}/executions" method:"get" tags:"Scheduler" summary:"调度执行记录"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Limit  int    `json:"limit" in:"query" p:"条数"`
}

type ListJobExecutionsRes struct {
	Rows []scheduler.ExecutionRow `json:"rows"`
}

type SetJobEnabledReq struct {
	g.Meta  `path:"/scheduler/jobs/{id}/enabled" method:"put" tags:"Scheduler" summary:"启停调度任务"`
	Id      string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Enabled bool   `json:"enabled" p:"是否启用"`
}

type SetJobEnabledRes struct {
	Success bool `json:"success"`
	Enabled bool `json:"enabled"`
}

type ConfigureJobScheduleReq struct {
	g.Meta          `path:"/scheduler/jobs/{id}/schedule" method:"put" tags:"Scheduler" summary:"修改调度计划"`
	Id              string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
	Mode            string `json:"mode" p:"触发方式" v:"required|in:interval,cron"`
	IntervalSeconds int    `json:"intervalSeconds" p:"间隔秒数"`
	CronExpression  string `json:"cronExpression" p:"Cron 表达式" v:"max-length:128"`
	Timezone        string `json:"timezone" p:"时区" v:"max-length:64"`
}

type ConfigureJobScheduleRes struct {
	Success   bool        `json:"success"`
	NextRunAt *gtime.Time `json:"nextRunAt"`
}

type TriggerJobReq struct {
	g.Meta `path:"/scheduler/jobs/{id}/trigger" method:"post" tags:"Scheduler" summary:"手动安排执行"`
	Id     string `json:"id" in:"path" p:"任务 ID" v:"required|max-length:36"`
}

type TriggerJobRes struct {
	Success     bool        `json:"success"`
	ScheduledAt *gtime.Time `json:"scheduledAt"`
}
