// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// QcRun is the golang structure of table qc_run for DAO operations like Where/Data.
type QcRun struct {
	g.Meta              `orm:"table:qc_run, do:true"`
	Id                  any         // 主键
	TriggerScope        any         // 运行范围：all 或 categories:/cases: 列表
	RunStatus           any         // 运行状态：running/success/failed/error
	TotalCount          any         // 用例总数
	PassedCount         any         // 通过数
	FailedCount         any         // 失败数
	UnverifiedCount     any         // 未验证数
	TestTotalCount      any         // 测试用例总数
	TestPassedCount     any         // 测试用例通过数
	TestFailedCount     any         // 测试用例失败数
	TestUnverifiedCount any         // 测试用例未验证数
	DurationMs          any         // 耗时毫秒
	ReportJson          any         // 完整质量报告 JSON
	ErrorMessage        any         // 执行错误信息
	ProgressTotal       any         // 计划检查项总数
	ProgressDone        any         // 已完成检查项数
	CurrentCaseId       any         // 当前运行的检查项 id
	CurrentCaseCategory any         // 当前运行的类别名
	CurrentCaseTitle    any         // 当前运行的检查项名称
	ProgressDetail      any         // 子进度说明
	StatsRecorded       any         // 累计统计是否已记入 qc_test_stat
	StartedAt           *gtime.Time // 开始时间
	FinishedAt          *gtime.Time // 结束时间
	CreatedAt           *gtime.Time // 创建时间
	UpdatedAt           *gtime.Time // 更新时间
	DeletedAt           *gtime.Time // 软删除时间(null = 未删除)
	CreatedBy           any         // 创建人 id
	UpdatedBy           any         // 最后修改人 id
	Status              any         // 是否启用
}
