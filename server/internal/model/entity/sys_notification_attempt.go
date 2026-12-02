// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotificationAttempt is the golang structure for table sys_notification_attempt.
type SysNotificationAttempt struct {
	Id         string      `json:"id"         orm:"id"          description:"主键"`    // 主键
	DeliveryId string      `json:"deliveryId" orm:"delivery_id" description:"投递 ID"` // 投递 ID
	AttemptNo  int         `json:"attemptNo"  orm:"attempt_no"  description:"尝试序号"`  // 尝试序号
	Status     string      `json:"status"     orm:"status"      description:"尝试状态"`  // 尝试状态
	Provider   string      `json:"provider"   orm:"provider"    description:"服务商"`   // 服务商
	Error      string      `json:"error"      orm:"error"       description:"错误信息"`  // 错误信息
	StartedAt  *gtime.Time `json:"startedAt"  orm:"started_at"  description:"开始时间"`  // 开始时间
	FinishedAt *gtime.Time `json:"finishedAt" orm:"finished_at" description:"结束时间"`  // 结束时间
}
