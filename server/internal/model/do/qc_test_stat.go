// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// QcTestStat is the golang structure of table qc_test_stat for DAO operations like Where/Data.
type QcTestStat struct {
	g.Meta     `orm:"table:qc_test_stat, do:true"`
	Id         any         // 主键
	TestId     any         // 测试用例 ID（与报告 tests[].id 一致）
	RunCount   any         // 累计运行次数
	FailCount  any         // 累计失败次数
	LastStatus any         // 最近一次结果
	LastRunAt  *gtime.Time // 最近一次运行时间
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 更新时间
	DeletedAt  *gtime.Time // 软删除时间(null = 未删除)
	CreatedBy  any         // 创建人 id
	UpdatedBy  any         // 修改人 id
	Status     any         // 是否启用
}
