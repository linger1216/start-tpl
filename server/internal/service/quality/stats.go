package quality

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
)

// testStatUpdate 是单次运行中一条测试用例的统计增量。
type testStatUpdate struct {
	RunCount  int
	FailCount int
	Status    string
}

// TestStatCounts 是测试用例的累计运行/失败次数。
type TestStatCounts struct {
	RunCount  int
	FailCount int
}

// collectTestStatUpdates 汇总一次报告里每条测试用例的运行次数与失败次数。
// 只统计真正执行的 passed / failed；跳过或未验证的测试不计入累计运行。
func collectTestStatUpdates(report qualityReport) map[string]testStatUpdate {
	updates := map[string]testStatUpdate{}
	for _, category := range report.Categories {
		for _, item := range category.Cases {
			for _, test := range item.Tests {
				testID := strings.TrimSpace(test.Id)
				if testID == "" || (test.Status != "passed" && test.Status != "failed") {
					continue
				}
				entry := updates[testID]
				entry.RunCount++
				if test.Status == "failed" {
					entry.FailCount++
				}
				entry.Status = test.Status
				updates[testID] = entry
			}
		}
	}
	return updates
}

const upsertTestStatSQL = `INSERT INTO qc_test_stat
(id, test_id, run_count, fail_count, last_status, last_run_at, created_at, updated_at, status)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1)
ON DUPLICATE KEY UPDATE
  run_count = run_count + VALUES(run_count),
  fail_count = fail_count + VALUES(fail_count),
  last_status = VALUES(last_status),
  last_run_at = VALUES(last_run_at),
  updated_at = VALUES(updated_at)`

// applyTestStatUpdates 把一次运行里的测试明细累加到 qc_test_stat。
func applyTestStatUpdates(ctx context.Context, report qualityReport) error {
	updates := collectTestStatUpdates(report)
	if len(updates) == 0 {
		return nil
	}
	now := gtime.Now()
	for testID, update := range updates {
		if _, err := g.DB().Exec(
			ctx,
			upsertTestStatSQL,
			ids.New(),
			testID,
			update.RunCount,
			update.FailCount,
			update.Status,
			now,
			now,
			now,
		); err != nil {
			return gerror.Wrapf(err, "更新测试用例累计统计失败")
		}
	}
	return nil
}

func markRunStatsRecorded(ctx context.Context, runID string, detail qualityReportDetail) error {
	cols := dao.QcRun.Columns()
	_, err := dao.QcRun.Ctx(ctx).
		Where(cols.Id, runID).
		WhereNull(cols.DeletedAt).
		Data(g.Map{
			cols.StatsRecorded:       1,
			cols.TestTotalCount:      detail.Total,
			cols.TestPassedCount:     detail.Passed,
			cols.TestFailedCount:     detail.Failed,
			cols.TestUnverifiedCount: detail.Unverified,
			cols.UpdatedAt:           gtime.Now(),
		}).
		Update()
	return err
}

// BackfillQualityTestStats 把历史运行报告中尚未计入统计的运行补记到 qc_test_stat。
func BackfillQualityTestStats(ctx context.Context) error {
	cols := dao.QcRun.Columns()
	records, err := dao.QcRun.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		WhereNotNull(cols.ReportJson).
		WhereNot(cols.ReportJson, "").
		Where(cols.StatsRecorded, 0).
		OrderAsc(cols.StartedAt).
		All()
	if err != nil {
		return err
	}
	for _, record := range records {
		runID := record[cols.Id].String()
		var report qualityReport
		if unmarshalErr := json.Unmarshal([]byte(record[cols.ReportJson].String()), &report); unmarshalErr != nil {
			// 非法历史报告直接标记已处理，避免每次启动重复扫描。
			if markErr := markRunStatsRecorded(ctx, runID, qualityReportDetail{}); markErr != nil {
				return markErr
			}
			continue
		}
		if err = applyTestStatUpdates(ctx, report); err != nil {
			return err
		}
		if err = markRunStatsRecorded(ctx, runID, report.Summary.Detail); err != nil {
			return err
		}
	}
	// 已记过累计统计但缺少测试用例计数的历史运行（旧版本只存了检查项计数），只补 qc_run 的 test_* 字段。
	missingTestCounts, err := dao.QcRun.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		Where(cols.StatsRecorded, 1).
		Where(cols.TestTotalCount, 0).
		WhereNotNull(cols.ReportJson).
		WhereLike(cols.ReportJson, `%"tests":[{%`).
		All()
	if err != nil {
		return err
	}
	for _, record := range missingTestCounts {
		var report qualityReport
		if unmarshalErr := json.Unmarshal([]byte(record[cols.ReportJson].String()), &report); unmarshalErr != nil {
			continue
		}
		if err = markRunStatsRecorded(ctx, record[cols.Id].String(), report.Summary.Detail); err != nil {
			return err
		}
	}
	return nil
}

// loadQualityTestStats 读取全部测试用例的累计统计。
func loadQualityTestStats(ctx context.Context) (map[string]TestStatCounts, error) {
	cols := dao.QcTestStat.Columns()
	records, err := dao.QcTestStat.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		Fields(cols.TestId, cols.RunCount, cols.FailCount).
		All()
	if err != nil {
		return nil, err
	}
	stats := make(map[string]TestStatCounts, len(records))
	for _, record := range records {
		testID := record[cols.TestId].String()
		if testID == "" {
			continue
		}
		stats[testID] = TestStatCounts{
			RunCount:  record[cols.RunCount].Int(),
			FailCount: record[cols.FailCount].Int(),
		}
	}
	return stats, nil
}
