// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// QcTestStat is the golang structure for table qc_test_stat.
type QcTestStat struct {
	Id         string      `json:"id"         orm:"id"          ` // 主键
	TestId     string      `json:"testId"     orm:"test_id"     ` // 测试用例 ID（与报告 tests[].id 一致）
	RunCount   int         `json:"runCount"   orm:"run_count"   ` // 累计运行次数
	FailCount  int         `json:"failCount"  orm:"fail_count"  ` // 累计失败次数
	LastStatus string      `json:"lastStatus" orm:"last_status" ` // 最近一次结果
	LastRunAt  *gtime.Time `json:"lastRunAt"  orm:"last_run_at" ` // 最近一次运行时间
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  ` // 创建时间
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  ` // 更新时间
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  ` // 软删除时间(null = 未删除)
	CreatedBy  string      `json:"createdBy"  orm:"created_by"  ` // 创建人 id
	UpdatedBy  string      `json:"updatedBy"  orm:"updated_by"  ` // 修改人 id
	Status     int         `json:"status"     orm:"status"      ` // 是否启用
}
