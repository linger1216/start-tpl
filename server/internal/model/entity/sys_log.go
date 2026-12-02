// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLog is the golang structure for table sys_log.
type SysLog struct {
	Id           string      `json:"id"           orm:"id"            description:"主键(nanoid,由代码生成)"`       // 主键(nanoid,由代码生成)
	TraceId      string      `json:"traceId"      orm:"trace_id"      description:"与后端日志同值的追踪号"`            // 与后端日志同值的追踪号
	Path         string      `json:"path"         orm:"path"          description:"tRPC 路径(如 role.create)"` // tRPC 路径(如 role.create)
	Label        string      `json:"label"        orm:"label"         description:"中文动作名"`                  // 中文动作名
	Type         string      `json:"type"         orm:"type"          description:"query / mutation"`       // query / mutation
	OperatorId   string      `json:"operatorId"   orm:"operator_id"   description:"操作人 id"`                 // 操作人 id
	OperatorName string      `json:"operatorName" orm:"operator_name" description:"操作人姓名快照"`                // 操作人姓名快照
	Ip           string      `json:"ip"           orm:"ip"            description:"来源 IP"`                  // 来源 IP
	Target       string      `json:"target"       orm:"target"        description:"目标描述(尽力而为)"`             // 目标描述(尽力而为)
	Status       int         `json:"status"       orm:"status"        description:"1 成功 / 0 失败"`            // 1 成功 / 0 失败
	ErrorCode    string      `json:"errorCode"    orm:"error_code"    description:"错误码"`                    // 错误码
	ErrorMessage string      `json:"errorMessage" orm:"error_message" description:"错误消息(已脱敏截断)"`            // 错误消息(已脱敏截断)
	Input        string      `json:"input"        orm:"input"         description:"入参快照(已脱敏、截断 2000 字符)"`   // 入参快照(已脱敏、截断 2000 字符)
	DurationMs   int         `json:"durationMs"   orm:"duration_ms"   description:"耗时(毫秒)"`                 // 耗时(毫秒)
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`                   // 创建时间
}
