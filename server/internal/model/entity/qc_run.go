// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// QcRun is the golang structure for table qc_run.
type QcRun struct {
	Id                  string      `json:"id"                  orm:"id"                    ` // 主键
	TriggerScope        string      `json:"triggerScope"        orm:"trigger_scope"         ` // 运行范围：all 或 categories:/cases: 列表
	RunStatus           string      `json:"runStatus"           orm:"run_status"            ` // 运行状态：running/success/failed/error
	TotalCount          int         `json:"totalCount"          orm:"total_count"           ` // 用例总数
	PassedCount         int         `json:"passedCount"         orm:"passed_count"          ` // 通过数
	FailedCount         int         `json:"failedCount"         orm:"failed_count"          ` // 失败数
	UnverifiedCount     int         `json:"unverifiedCount"     orm:"unverified_count"      ` // 未验证数
	TestTotalCount      int         `json:"testTotalCount"      orm:"test_total_count"      ` // 测试用例总数
	TestPassedCount     int         `json:"testPassedCount"     orm:"test_passed_count"     ` // 测试用例通过数
	TestFailedCount     int         `json:"testFailedCount"     orm:"test_failed_count"     ` // 测试用例失败数
	TestUnverifiedCount int         `json:"testUnverifiedCount" orm:"test_unverified_count" ` // 测试用例未验证数
	DurationMs          int         `json:"durationMs"          orm:"duration_ms"           ` // 耗时毫秒
	ReportJson          string      `json:"reportJson"          orm:"report_json"           ` // 完整质量报告 JSON
	ErrorMessage        string      `json:"errorMessage"        orm:"error_message"         ` // 执行错误信息
	ProgressTotal       int         `json:"progressTotal"       orm:"progress_total"        ` // 计划检查项总数
	ProgressDone        int         `json:"progressDone"        orm:"progress_done"         ` // 已完成检查项数
	CurrentCaseId       string      `json:"currentCaseId"       orm:"current_case_id"       ` // 当前运行的检查项 id
	CurrentCaseCategory string      `json:"currentCaseCategory" orm:"current_case_category" ` // 当前运行的类别名
	CurrentCaseTitle    string      `json:"currentCaseTitle"    orm:"current_case_title"    ` // 当前运行的检查项名称
	ProgressDetail      string      `json:"progressDetail"      orm:"progress_detail"       ` // 子进度说明
	StatsRecorded       int         `json:"statsRecorded"       orm:"stats_recorded"        ` // 累计统计是否已记入 qc_test_stat
	StartedAt           *gtime.Time `json:"startedAt"           orm:"started_at"            ` // 开始时间
	FinishedAt          *gtime.Time `json:"finishedAt"          orm:"finished_at"           ` // 结束时间
	CreatedAt           *gtime.Time `json:"createdAt"           orm:"created_at"            ` // 创建时间
	UpdatedAt           *gtime.Time `json:"updatedAt"           orm:"updated_at"            ` // 更新时间
	DeletedAt           *gtime.Time `json:"deletedAt"           orm:"deleted_at"            ` // 软删除时间(null = 未删除)
	CreatedBy           string      `json:"createdBy"           orm:"created_by"            ` // 创建人 id
	UpdatedBy           string      `json:"updatedBy"           orm:"updated_by"            ` // 最后修改人 id
	Status              int         `json:"status"              orm:"status"                ` // 是否启用
}
