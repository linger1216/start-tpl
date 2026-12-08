// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSource is the golang structure for table data_source.
type DataSource struct {
	Id              string      `json:"id"              orm:"id"                ` //
	Name            string      `json:"name"            orm:"name"              ` //
	SourceType      string      `json:"sourceType"      orm:"source_type"       ` // excel / http / database
	ConfigJson      string      `json:"configJson"      orm:"config_json"       ` // Excel 工作表、表头和有效输入字段
	Share           int         `json:"share"           orm:"share"             ` // 授权范围内是否共享配置
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"        ` //
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"        ` //
	DeletedAt       *gtime.Time `json:"deletedAt"       orm:"deleted_at"        ` //
	CreatedBy       string      `json:"createdBy"       orm:"created_by"        ` //
	UpdatedBy       string      `json:"updatedBy"       orm:"updated_by"        ` //
	Status          int         `json:"status"          orm:"status"            ` //
	NextSyncAt      *gtime.Time `json:"nextSyncAt"      orm:"next_sync_at"      ` // 下次同步时间,空表示不参与定时
	SyncLockedUntil *gtime.Time `json:"syncLockedUntil" orm:"sync_locked_until" ` // 同步租约截止时间
	SyncLockToken   string      `json:"syncLockToken"   orm:"sync_lock_token"   ` // 同步租约令牌
	LastSyncedAt    *gtime.Time `json:"lastSyncedAt"    orm:"last_synced_at"    ` // 最近一次同步完成时间
	LastSyncStatus  string      `json:"lastSyncStatus"  orm:"last_sync_status"  ` // 最近一次同步结果: success / failed
	LastSyncError   string      `json:"lastSyncError"   orm:"last_sync_error"   ` // 最近一次同步失败原因
}
