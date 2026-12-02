// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotification is the golang structure of table sys_notification for DAO operations like Where/Data.
type SysNotification struct {
	g.Meta     `orm:"table:sys_notification, do:true"`
	Id         any         // 主键
	Type       any         // 通知类型
	SourceType any         // 来源类型
	SourceId   any         // 来源 ID
	Title      any         // 标题
	Content    any         // 正文
	DedupeKey  any         // 通知幂等键
	CreatedAt  *gtime.Time // 创建时间
	Path       any         // 站内跳转路径（白名单校验后落库）
	Level      any         // 展示级别
	OperatorId any         // 触发这条通知的操作人
}
