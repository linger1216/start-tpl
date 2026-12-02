// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysFile is the golang structure for table sys_file.
type SysFile struct {
	Id          string      `json:"id"          orm:"id"           description:"主键(nanoid,由代码生成)"`                        // 主键(nanoid,由代码生成)
	Bucket      string      `json:"bucket"      orm:"bucket"       description:"桶名(app-public 公开直链 / app-private 私有预签名)"` // 桶名(app-public 公开直链 / app-private 私有预签名)
	ObjectKey   string      `json:"objectKey"   orm:"object_key"   description:"对象键:{yyyy}/{MM}/{nanoid}.{ext}"`          // 对象键:{yyyy}/{MM}/{nanoid}.{ext}
	OriginName  string      `json:"originName"  orm:"origin_name"  description:"原始文件名(下载时进 Content-Disposition)"`         // 原始文件名(下载时进 Content-Disposition)
	Ext         string      `json:"ext"         orm:"ext"          description:"小写后缀(不带点)"`                               // 小写后缀(不带点)
	ContentType string      `json:"contentType" orm:"content_type" description:"MIME 类型(以对象存储回的为准)"`                      // MIME 类型(以对象存储回的为准)
	Size        int64       `json:"size"        orm:"size"         description:"字节数(confirm 时校准)"`                        // 字节数(confirm 时校准)
	Hash        string      `json:"hash"        orm:"hash"         description:"内容 sha256(仅元数据,不自动去重)"`                   // 内容 sha256(仅元数据,不自动去重)
	FileStatus  int         `json:"fileStatus"  orm:"file_status"  description:"0 待确认 / 1 正常 / 2 已删除"`                    // 0 待确认 / 1 正常 / 2 已删除
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                                    // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`                                    // 更新时间
	CreatedBy   string      `json:"createdBy"   orm:"created_by"   description:"创建人 id"`                                  // 创建人 id
	UpdatedBy   string      `json:"updatedBy"   orm:"updated_by"   description:"最后修改人 id"`                                // 最后修改人 id
	Status      int         `json:"status"      orm:"status"       description:"0 停用 / 1 启用"`                             // 0 停用 / 1 启用
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:"软删除时间(null = 未删除)"`                       // 软删除时间(null = 未删除)
}
