// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataMapping is the golang structure for table data_mapping.
type DataMapping struct {
	Id                string      `json:"id"                orm:"id"                  ` //
	PipelineId        string      `json:"pipelineId"        orm:"pipeline_id"         ` //
	Name              string      `json:"name"              orm:"name"                ` //
	TargetSubjectType string      `json:"targetSubjectType" orm:"target_subject_type" ` //
	MappingJson       string      `json:"mappingJson"       orm:"mapping_json"        ` // 主体查找策略数组、字段映射及写入模式
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          ` //
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          ` //
	DeletedAt         *gtime.Time `json:"deletedAt"         orm:"deleted_at"          ` //
	CreatedBy         string      `json:"createdBy"         orm:"created_by"          ` //
	UpdatedBy         string      `json:"updatedBy"         orm:"updated_by"          ` //
	Status            int         `json:"status"            orm:"status"              ` //
}
