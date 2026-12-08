// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSource is the golang structure of table data_source for DAO operations like Where/Data.
type DataSource struct {
	g.Meta          `orm:"table:data_source, do:true"`
	Id              any         //
	Name            any         //
	SourceType      any         // excel / http / database
	ConfigJson      any         // Excel 工作表、表头和有效输入字段
	Share           any         // 授权范围内是否共享配置
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
	DeletedAt       *gtime.Time //
	CreatedBy       any         //
	UpdatedBy       any         //
	Status          any         //
	NextSyncAt      *gtime.Time // 下次同步时间,空表示不参与定时
	SyncLockedUntil *gtime.Time // 同步租约截止时间
	SyncLockToken   any         // 同步租约令牌
	LastSyncedAt    *gtime.Time // 最近一次同步完成时间
	LastSyncStatus  any         // 最近一次同步结果: success / failed
	LastSyncError   any         // 最近一次同步失败原因
}
