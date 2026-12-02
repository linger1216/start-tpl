// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcLog is the golang structure of table tc_log for DAO operations like Where/Data.
type TcLog struct {
	g.Meta     `orm:"table:tc_log, do:true"`
	Id         any         // 主键(nanoid;与 sys_log.id 同口径)
	TaskId     any         // → tc_task.id(不建外键:审计要留住已删任务)
	Event      any         // 事件码(英文):task.create / task.update / task.remove / task.transit / action.create / action.respond / action.reply / comment.create / comment.remove / member.add / member.remove / member.transfer
	FromStatus any         // 本次事件**之前**的任务状态(value);事件没动状态就是 NULL
	ToStatus   any         // 本次事件**之后**的任务状态(value);事件没动状态就是 NULL(「这次想去哪」在 detail.intendedTo)
	TargetId   any         // 作用对象 id:tc_action.id / tc_comment.id / sys_user.id;task.* 事件为 NULL(类型由 event 决定,不存 target_type)
	ActorId    any         // 操作人 → sys_user.id
	ActorName  any         // 操作人姓名**快照**(账号被删后历史仍读得懂;与 sys_log.operator_name 同口径)
	Detail     any         // 事件专属补充 JSON(结构由 event 判别,见 src/lib/task/close-log.ts)
	CreatedAt  *gtime.Time // 事件时刻(MySQL 为毫秒精度 datetime(3)——一个事务里可能写多行,秒精度会撞点;达梦侧建表用的是 datetime,精度到秒,读取时靠 id 兜底排序,见 doc/达梦支持.md)
	CreatedBy  any         // 创建人 id
	UpdatedBy  any         // 最后修改人 id
	Status     any         // 0 停用 / 1 启用
	DeletedAt  *gtime.Time // 软删除时间(null = 未删除)
}
