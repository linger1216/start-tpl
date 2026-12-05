// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSource is the golang structure for table data_source.
type DataSource struct {
	Id         string      `json:"id"         orm:"id"          ` //
	Name       string      `json:"name"       orm:"name"        ` //
	SourceType string      `json:"sourceType" orm:"source_type" ` // 首版 excel
	ConfigJson string      `json:"configJson" orm:"config_json" ` // Excel 工作表、表头和有效输入字段
	Share      int         `json:"share"      orm:"share"       ` // 授权范围内是否共享配置
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  ` //
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  ` //
	CreatedBy  string      `json:"createdBy"  orm:"created_by"  ` //
	UpdatedBy  string      `json:"updatedBy"  orm:"updated_by"  ` //
	Status     int         `json:"status"     orm:"status"      ` //
}
