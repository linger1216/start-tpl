// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotification is the golang structure for table sys_notification.
type SysNotification struct {
	Id         string      `json:"id"         orm:"id"          description:"主键"`               // 主键
	Type       string      `json:"type"       orm:"type"        description:"通知类型"`             // 通知类型
	SourceType string      `json:"sourceType" orm:"source_type" description:"来源类型"`             // 来源类型
	SourceId   string      `json:"sourceId"   orm:"source_id"   description:"来源 ID"`            // 来源 ID
	Title      string      `json:"title"      orm:"title"       description:"标题"`               // 标题
	Content    string      `json:"content"    orm:"content"     description:"正文"`               // 正文
	DedupeKey  string      `json:"dedupeKey"  orm:"dedupe_key"  description:"通知幂等键"`            // 通知幂等键
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:"创建时间"`             // 创建时间
	Path       string      `json:"path"       orm:"path"        description:"站内跳转路径（白名单校验后落库）"` // 站内跳转路径（白名单校验后落库）
	Level      string      `json:"level"      orm:"level"       description:"展示级别"`             // 展示级别
	OperatorId string      `json:"operatorId" orm:"operator_id" description:"触发这条通知的操作人"`       // 触发这条通知的操作人
}
