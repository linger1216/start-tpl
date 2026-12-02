// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// TcComment is the golang structure of table tc_comment for DAO operations like Where/Data.
type TcComment struct {
	g.Meta      `orm:"table:tc_comment, do:true"`
	Id          any         // 主键(nanoid)
	TaskId      any         // → tc_task.id(不建外键)
	AuthorId    any         // → sys_user.id(评论作者,不建外键)
	Content     any         // 评论正文
	Attachments any         // JSON 数组,每项为 sys_file.id(varchar(32));字节在 MinIO,详见 sys_file 表
	DeletedAt   *gtime.Time // 软删除时间(null = 未删);服务层 list 过滤,author 或 creator 可删
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间(评论允许编辑)
	CreatedBy   any         // 创建人 id
	UpdatedBy   any         // 最后修改人 id
	Status      any         // 0 停用 / 1 启用
}
