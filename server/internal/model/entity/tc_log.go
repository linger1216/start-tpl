// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TcLog is the golang structure for table tc_log.
type TcLog struct {
	Id         string      `json:"id"         orm:"id"          description:"主键(nanoid;与 sys_log.id 同口径)"`                                                                                                                                                                     // 主键(nanoid;与 sys_log.id 同口径)
	TaskId     string      `json:"taskId"     orm:"task_id"     description:"→ tc_task.id(不建外键:审计要留住已删任务)"`                                                                                                                                                                    // → tc_task.id(不建外键:审计要留住已删任务)
	Event      string      `json:"event"      orm:"event"       description:"事件码(英文):task.create / task.update / task.remove / task.transit / action.create / action.respond / action.reply / comment.create / comment.remove / member.add / member.remove / member.transfer"` // 事件码(英文):task.create / task.update / task.remove / task.transit / action.create / action.respond / action.reply / comment.create / comment.remove / member.add / member.remove / member.transfer
	FromStatus string      `json:"fromStatus" orm:"from_status" description:"本次事件**之前**的任务状态(value);事件没动状态就是 NULL"`                                                                                                                                                            // 本次事件**之前**的任务状态(value);事件没动状态就是 NULL
	ToStatus   string      `json:"toStatus"   orm:"to_status"   description:"本次事件**之后**的任务状态(value);事件没动状态就是 NULL(「这次想去哪」在 detail.intendedTo)"`                                                                                                                                // 本次事件**之后**的任务状态(value);事件没动状态就是 NULL(「这次想去哪」在 detail.intendedTo)
	TargetId   string      `json:"targetId"   orm:"target_id"   description:"作用对象 id:tc_action.id / tc_comment.id / sys_user.id;task.* 事件为 NULL(类型由 event 决定,不存 target_type)"`                                                                                                 // 作用对象 id:tc_action.id / tc_comment.id / sys_user.id;task.* 事件为 NULL(类型由 event 决定,不存 target_type)
	ActorId    string      `json:"actorId"    orm:"actor_id"    description:"操作人 → sys_user.id"`                                                                                                                                                                               // 操作人 → sys_user.id
	ActorName  string      `json:"actorName"  orm:"actor_name"  description:"操作人姓名**快照**(账号被删后历史仍读得懂;与 sys_log.operator_name 同口径)"`                                                                                                                                            // 操作人姓名**快照**(账号被删后历史仍读得懂;与 sys_log.operator_name 同口径)
	Detail     string      `json:"detail"     orm:"detail"      description:"事件专属补充 JSON(结构由 event 判别,见 src/lib/task/close-log.ts)"`                                                                                                                                           // 事件专属补充 JSON(结构由 event 判别,见 src/lib/task/close-log.ts)
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:"事件时刻(MySQL 为毫秒精度 datetime(3)——一个事务里可能写多行,秒精度会撞点;达梦侧建表用的是 datetime,精度到秒,读取时靠 id 兜底排序,见 doc/达梦支持.md)"`                                                                                              // 事件时刻(MySQL 为毫秒精度 datetime(3)——一个事务里可能写多行,秒精度会撞点;达梦侧建表用的是 datetime,精度到秒,读取时靠 id 兜底排序,见 doc/达梦支持.md)
	CreatedBy  string      `json:"createdBy"  orm:"created_by"  description:"创建人 id"`                                                                                                                                                                                          // 创建人 id
	UpdatedBy  string      `json:"updatedBy"  orm:"updated_by"  description:"最后修改人 id"`                                                                                                                                                                                        // 最后修改人 id
	Status     int         `json:"status"     orm:"status"      description:"0 停用 / 1 启用"`                                                                                                                                                                                     // 0 停用 / 1 启用
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  description:"软删除时间(null = 未删除)"`                                                                                                                                                                               // 软删除时间(null = 未删除)
}
