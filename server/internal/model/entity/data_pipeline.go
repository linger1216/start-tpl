// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataPipeline is the golang structure for table data_pipeline.
type DataPipeline struct {
	Id         string      `json:"id"         orm:"id"          ` //
	SourceId   string      `json:"sourceId"   orm:"source_id"   ` //
	Name       string      `json:"name"       orm:"name"        ` //
	ConfigJson string      `json:"configJson" orm:"config_json" ` // 治理步骤与输出字段
	Share      int         `json:"share"      orm:"share"       ` // 授权范围内是否共享配置
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  ` //
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  ` //
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  ` //
	CreatedBy  string      `json:"createdBy"  orm:"created_by"  ` //
	UpdatedBy  string      `json:"updatedBy"  orm:"updated_by"  ` //
	Status     int         `json:"status"     orm:"status"      ` //
}
