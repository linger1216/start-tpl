// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotificationAttempt is the golang structure of table sys_notification_attempt for DAO operations like Where/Data.
type SysNotificationAttempt struct {
	g.Meta     `orm:"table:sys_notification_attempt, do:true"`
	Id         any         // 主键
	DeliveryId any         // 投递 ID
	AttemptNo  any         // 尝试序号
	Status     any         // 尝试状态
	Provider   any         // 服务商
	Error      any         // 错误信息
	StartedAt  *gtime.Time // 开始时间
	FinishedAt *gtime.Time // 结束时间
}
