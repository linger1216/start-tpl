// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysScheduledJob is the golang structure for table sys_scheduled_job.
type SysScheduledJob struct {
	Id                string      `json:"id"                orm:"id"                  description:"主键"`                // 主键
	Name              string      `json:"name"              orm:"name"                description:"任务名称"`              // 任务名称
	Handler           string      `json:"handler"           orm:"handler"             description:"处理器名称"`             // 处理器名称
	IntervalSeconds   int         `json:"intervalSeconds"   orm:"interval_seconds"    description:"间隔秒数"`              // 间隔秒数
	Status            int         `json:"status"            orm:"status"              description:"是否启用"`              // 是否启用
	NextRunAt         *gtime.Time `json:"nextRunAt"         orm:"next_run_at"         description:"下次执行时间"`            // 下次执行时间
	LockedUntil       *gtime.Time `json:"lockedUntil"       orm:"locked_until"        description:"租约截止时间"`            // 租约截止时间
	LockToken         string      `json:"lockToken"         orm:"lock_token"          description:"租约令牌"`              // 租约令牌
	Attempts          int         `json:"attempts"          orm:"attempts"            description:"当前重试次数"`            // 当前重试次数
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          description:"创建时间"`              // 创建时间
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          description:"更新时间"`              // 更新时间
	TimeoutSeconds    int         `json:"timeoutSeconds"    orm:"timeout_seconds"     description:"超时秒数"`              // 超时秒数
	MaxAttempts       int         `json:"maxAttempts"       orm:"max_attempts"        description:"最大尝试次数"`            // 最大尝试次数
	RetryDelaySeconds int         `json:"retryDelaySeconds" orm:"retry_delay_seconds" description:"重试间隔秒数"`            // 重试间隔秒数
	CronExpression    string      `json:"cronExpression"    orm:"cron_expression"     description:"Cron 表达式"`          // Cron 表达式
	Timezone          string      `json:"timezone"          orm:"timezone"            description:"Cron 时区"`           // Cron 时区
	CreatedBy         string      `json:"createdBy"         orm:"created_by"          description:"创建人 id"`            // 创建人 id
	UpdatedBy         string      `json:"updatedBy"         orm:"updated_by"          description:"最后修改人 id"`          // 最后修改人 id
	DeletedAt         *gtime.Time `json:"deletedAt"         orm:"deleted_at"          description:"软删除时间(null = 未删除)"` // 软删除时间(null = 未删除)
}
