// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLog is the golang structure of table sys_log for DAO operations like Where/Data.
type SysLog struct {
	g.Meta       `orm:"table:sys_log, do:true"`
	Id           any         // 主键(nanoid,由代码生成)
	TraceId      any         // 与后端日志同值的追踪号
	Path         any         // tRPC 路径(如 role.create)
	Label        any         // 中文动作名
	Type         any         // query / mutation
	OperatorId   any         // 操作人 id
	OperatorName any         // 操作人姓名快照
	Ip           any         // 来源 IP
	Target       any         // 目标描述(尽力而为)
	Status       any         // 1 成功 / 0 失败
	ErrorCode    any         // 错误码
	ErrorMessage any         // 错误消息(已脱敏截断)
	Input        any         // 入参快照(已脱敏、截断 2000 字符)
	DurationMs   any         // 耗时(毫秒)
	CreatedAt    *gtime.Time // 创建时间
}
