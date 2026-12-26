// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// QcRunDao is the data access object for the table qc_run.
type QcRunDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  QcRunColumns       // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// QcRunColumns defines and stores column names for the table qc_run.
type QcRunColumns struct {
	Id                  string // 主键
	TriggerScope        string // 运行范围：all 或 categories:/cases: 列表
	RunStatus           string // 运行状态：running/success/failed/error
	TotalCount          string // 用例总数
	PassedCount         string // 通过数
	FailedCount         string // 失败数
	UnverifiedCount     string // 未验证数
	TestTotalCount      string // 测试用例总数
	TestPassedCount     string // 测试用例通过数
	TestFailedCount     string // 测试用例失败数
	TestUnverifiedCount string // 测试用例未验证数
	DurationMs          string // 耗时毫秒
	ReportJson          string // 完整质量报告 JSON
	ErrorMessage        string // 执行错误信息
	ProgressTotal       string // 计划检查项总数
	ProgressDone        string // 已完成检查项数
	CurrentCaseId       string // 当前运行的检查项 id
	CurrentCaseCategory string // 当前运行的类别名
	CurrentCaseTitle    string // 当前运行的检查项名称
	ProgressDetail      string // 子进度说明
	StatsRecorded       string // 累计统计是否已记入 qc_test_stat
	StartedAt           string // 开始时间
	FinishedAt          string // 结束时间
	CreatedAt           string // 创建时间
	UpdatedAt           string // 更新时间
	DeletedAt           string // 软删除时间(null = 未删除)
	CreatedBy           string // 创建人 id
	UpdatedBy           string // 最后修改人 id
	Status              string // 是否启用
}

// qcRunColumns holds the columns for the table qc_run.
var qcRunColumns = QcRunColumns{
	Id:                  "id",
	TriggerScope:        "trigger_scope",
	RunStatus:           "run_status",
	TotalCount:          "total_count",
	PassedCount:         "passed_count",
	FailedCount:         "failed_count",
	UnverifiedCount:     "unverified_count",
	TestTotalCount:      "test_total_count",
	TestPassedCount:     "test_passed_count",
	TestFailedCount:     "test_failed_count",
	TestUnverifiedCount: "test_unverified_count",
	DurationMs:          "duration_ms",
	ReportJson:          "report_json",
	ErrorMessage:        "error_message",
	ProgressTotal:       "progress_total",
	ProgressDone:        "progress_done",
	CurrentCaseId:       "current_case_id",
	CurrentCaseCategory: "current_case_category",
	CurrentCaseTitle:    "current_case_title",
	ProgressDetail:      "progress_detail",
	StatsRecorded:       "stats_recorded",
	StartedAt:           "started_at",
	FinishedAt:          "finished_at",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
	DeletedAt:           "deleted_at",
	CreatedBy:           "created_by",
	UpdatedBy:           "updated_by",
	Status:              "status",
}

// NewQcRunDao creates and returns a new DAO object for table data access.
func NewQcRunDao(handlers ...gdb.ModelHandler) *QcRunDao {
	return &QcRunDao{
		group:    "default",
		table:    "qc_run",
		columns:  qcRunColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *QcRunDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *QcRunDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *QcRunDao) Columns() QcRunColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *QcRunDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *QcRunDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *QcRunDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
