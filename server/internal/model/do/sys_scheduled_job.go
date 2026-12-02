// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysScheduledJob is the golang structure of table sys_scheduled_job for DAO operations like Where/Data.
type SysScheduledJob struct {
	g.Meta            `orm:"table:sys_scheduled_job, do:true"`
	Id                any         // 主键
	Name              any         // 任务名称
	Handler           any         // 处理器名称
	IntervalSeconds   any         // 间隔秒数
	Status            any         // 是否启用
	NextRunAt         *gtime.Time // 下次执行时间
	LockedUntil       *gtime.Time // 租约截止时间
	LockToken         any         // 租约令牌
	Attempts          any         // 当前重试次数
	CreatedAt         *gtime.Time // 创建时间
	UpdatedAt         *gtime.Time // 更新时间
	TimeoutSeconds    any         // 超时秒数
	MaxAttempts       any         // 最大尝试次数
	RetryDelaySeconds any         // 重试间隔秒数
	CronExpression    any         // Cron 表达式
	Timezone          any         // Cron 时区
	CreatedBy         any         // 创建人 id
	UpdatedBy         any         // 最后修改人 id
	DeletedAt         *gtime.Time // 软删除时间(null = 未删除)
}
