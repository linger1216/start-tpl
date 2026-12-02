// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcTaskReport is the golang structure of table tc_task_report for DAO operations like Where/Data.
type TcTaskReport struct {
	g.Meta    `orm:"table:tc_task_report, do:true"`
	Id        any         // 主键
	TaskId    any         // 任务 ID
	Draft     any         // 工作稿(600ms 防抖自动保存)
	Synced    any         // 提交给父任务的那一版(点「提交」时从 draft 复制;null=从未提交)
	Revision  any         // 工作稿的乐观锁版本
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	CreatedBy any         // 创建人 id
	UpdatedBy any         // 最后修改人 id
	Status    any         // 0 停用 / 1 启用
	DeletedAt *gtime.Time // 软删除时间(null = 未删除)
}
