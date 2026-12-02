// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJobExecution is the golang structure for table sys_job_execution.
type SysJobExecution struct {
	Id         string      `json:"id"         orm:"id"          description:"主键"`      // 主键
	JobId      string      `json:"jobId"      orm:"job_id"      description:"调度任务 ID"` // 调度任务 ID
	StartedAt  *gtime.Time `json:"startedAt"  orm:"started_at"  description:"开始时间"`    // 开始时间
	FinishedAt *gtime.Time `json:"finishedAt" orm:"finished_at" description:"结束时间"`    // 结束时间
	Status     string      `json:"status"     orm:"status"      description:"执行状态"`    // 执行状态
	Error      string      `json:"error"      orm:"error"       description:"错误信息"`    // 错误信息
	DurationMs int         `json:"durationMs" orm:"duration_ms" description:"耗时毫秒"`    // 耗时毫秒
}
