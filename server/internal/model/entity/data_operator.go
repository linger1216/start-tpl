// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DataOperator is the golang structure for table data_operator.
type DataOperator struct {
	Id         string      `json:"id"         orm:"id"          description:""`                                      //
	Name       string      `json:"name"       orm:"name"        description:""`                                      //
	Op         string      `json:"op"         orm:"op"          description:"trim / normalize_date / split_contact"` // trim / normalize_date / split_contact
	ParamsJson string      `json:"paramsJson" orm:"params_json" description:"算子参数,如日期格式列表"`                          // 算子参数,如日期格式列表
	Share      int         `json:"share"      orm:"share"       description:"授权范围内是否共享配置"`                           // 授权范围内是否共享配置
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:""`                                      //
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:""`                                      //
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  description:""`                                      //
	CreatedBy  string      `json:"createdBy"  orm:"created_by"  description:""`                                      //
	UpdatedBy  string      `json:"updatedBy"  orm:"updated_by"  description:""`                                      //
	Status     int         `json:"status"     orm:"status"      description:""`                                      //
}
