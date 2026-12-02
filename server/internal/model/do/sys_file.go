// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysFile is the golang structure of table sys_file for DAO operations like Where/Data.
type SysFile struct {
	g.Meta      `orm:"table:sys_file, do:true"`
	Id          any         // 主键(nanoid,由代码生成)
	Bucket      any         // 桶名(app-public 公开直链 / app-private 私有预签名)
	ObjectKey   any         // 对象键:{yyyy}/{MM}/{nanoid}.{ext}
	OriginName  any         // 原始文件名(下载时进 Content-Disposition)
	Ext         any         // 小写后缀(不带点)
	ContentType any         // MIME 类型(以对象存储回的为准)
	Size        any         // 字节数(confirm 时校准)
	Hash        any         // 内容 sha256(仅元数据,不自动去重)
	FileStatus  any         // 0 待确认 / 1 正常 / 2 已删除
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	CreatedBy   any         // 创建人 id
	UpdatedBy   any         // 最后修改人 id
	Status      any         // 0 停用 / 1 启用
	DeletedAt   *gtime.Time // 软删除时间(null = 未删除)
}
