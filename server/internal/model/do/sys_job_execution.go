// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJobExecution is the golang structure of table sys_job_execution for DAO operations like Where/Data.
type SysJobExecution struct {
	g.Meta     `orm:"table:sys_job_execution, do:true"`
	Id         any         // 主键
	JobId      any         // 调度任务 ID
	StartedAt  *gtime.Time // 开始时间
	FinishedAt *gtime.Time // 结束时间
	Status     any         // 执行状态
	Error      any         // 错误信息
	DurationMs any         // 耗时毫秒
}
