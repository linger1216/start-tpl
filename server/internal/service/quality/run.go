package quality

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
)

const (
	qualityRunTimeout     = 30 * time.Minute
	qualityProgressPrefix = "@@QUALITY_PROGRESS@@ "
)

// RunRow 是质量运行记录的摘要。
type RunRow struct {
	Id                  string
	TriggerScope        string
	RunStatus           string
	TotalCount          int
	PassedCount         int
	FailedCount         int
	UnverifiedCount     int
	DurationMs          int
	ErrorMessage        string
	TestTotalCount      int
	TestPassedCount     int
	TestFailedCount     int
	TestUnverifiedCount int
	ProgressTotal       int
	ProgressDone        int
	CurrentCaseId       string
	CurrentCaseCategory string
	CurrentCaseTitle    string
	ProgressDetail      string
	StartedAt           *gtime.Time
	FinishedAt          *gtime.Time
	CreatedAt           *gtime.Time
	UpdatedAt           *gtime.Time
	CreatedBy           string
	UpdatedBy           string
	Status              int
}

// RunDetail 是带完整报告 JSON 的运行记录。
type RunDetail struct {
	RunRow
	ReportJson string
}

// StartRunInput 是发起测试时选择的用例范围。
type StartRunInput struct {
	Categories []string
	Cases      []string
}

type qualityReportDetail struct {
	Total      int `json:"total"`
	Passed     int `json:"passed"`
	Failed     int `json:"failed"`
	Unverified int `json:"unverified"`
}

type qualityReport struct {
	GeneratedAt string `json:"generatedAt"`
	DurationMs  int    `json:"durationMs"`
	Summary     struct {
		Total      int                 `json:"total"`
		Passed     int                 `json:"passed"`
		Failed     int                 `json:"failed"`
		Unverified int                 `json:"unverified"`
		Detail     qualityReportDetail `json:"detail"`
	} `json:"summary"`
	Categories []struct {
		Category string `json:"category"`
		Cases    []struct {
			Id     string `json:"id"`
			Status string `json:"status"`
			Reason string `json:"reason"`
			Tests  []struct {
				Id     string `json:"id"`
				Status string `json:"status"`
			} `json:"tests"`
		} `json:"cases"`
	} `json:"categories"`
}

type qualityProgressEvent struct {
	Phase     string `json:"phase"`
	Total     int    `json:"total"`
	Done      int    `json:"done"`
	CaseId    string `json:"caseId"`
	CaseTitle string `json:"caseTitle"`
	Category  string `json:"category"`
	Detail    string `json:"detail"`
}

// StartRun 校验范围、写入运行记录并在后台启动质量运行器。
func StartRun(ctx context.Context, identityID string, input StartRunInput) (*RunDetail, error) {
	catalogs, err := loadQualityCatalogs()
	if err != nil {
		return nil, err
	}
	categories := uniqueValues(input.Categories)
	cases := uniqueValues(input.Cases)
	filteredCatalogs, err := filterQualityCatalogs(catalogs, categories, cases)
	if err != nil {
		return nil, err
	}
	plannedCount := 0
	for _, catalog := range filteredCatalogs {
		plannedCount += len(catalog.Cases)
	}
	root, err := resolveQualityRoot()
	if err != nil {
		return nil, err
	}
	runID := ids.New()
	startedAt := gtime.Now()
	scope := buildQualityRunScope(categories, cases)
	cols := dao.QcRun.Columns()
	_, err = dao.QcRun.Ctx(ctx).Data(g.Map{
		cols.Id:            runID,
		cols.TriggerScope:  scope,
		cols.RunStatus:     "running",
		cols.ProgressTotal: plannedCount,
		cols.StartedAt:     startedAt,
		cols.CreatedAt:     startedAt,
		cols.UpdatedAt:     startedAt,
		cols.CreatedBy:     identityID,
		cols.UpdatedBy:     identityID,
		cols.Status:        1,
	}).Insert()
	if err != nil {
		return nil, gerror.Wrapf(err, "创建质量运行记录失败")
	}

	reportDir := filepath.Join(root, "quality", "reports", "runs", runID)
	args := []string{"scripts/quality/run.mjs", "--out", reportDir, "--progress"}
	if len(categories) > 0 {
		args = append(args, "--category", strings.Join(categories, ","))
	}
	if len(cases) > 0 {
		args = append(args, "--case", strings.Join(cases, ","))
	}
	go executeQualityRun(runID, root, reportDir, args)

	return &RunDetail{
		RunRow: RunRow{
			Id:                  runID,
			TriggerScope:        scope,
			RunStatus:           "running",
			ProgressTotal:       plannedCount,
			CurrentCaseCategory: "",
			StartedAt:           startedAt,
			CreatedAt:           startedAt,
			UpdatedAt:           startedAt,
			CreatedBy:           identityID,
			UpdatedBy:           identityID,
			Status:              1,
		},
	}, nil
}

// executeQualityRun 在后台执行 CLI 并把结果写回运行记录。
func executeQualityRun(runID, root, reportDir string, args []string) {
	runCtx, cancel := context.WithTimeout(context.Background(), qualityRunTimeout)
	defer cancel()

	output, runErr := runQualityCommand(runCtx, root, args, func(event qualityProgressEvent) {
		applyQualityProgress(runID, event)
	})
	completeQualityRun(runID, reportDir, output, runErr)
}

func runQualityCommand(
	ctx context.Context,
	root string,
	args []string,
	onProgress func(qualityProgressEvent),
) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "node", args...)
	cmd.Dir = root
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	const maxTail = 16_000
	outputTail := make([]byte, 0, maxTail)
	appendTail := func(text string) {
		outputTail = append(outputTail, text...)
		if len(outputTail) > maxTail {
			outputTail = outputTail[len(outputTail)-maxTail:]
		}
	}
	scanner := bufio.NewScanner(stdoutPipe)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, qualityProgressPrefix) {
			payload := strings.TrimPrefix(line, qualityProgressPrefix)
			var event qualityProgressEvent
			if json.Unmarshal([]byte(payload), &event) == nil && onProgress != nil {
				onProgress(event)
			}
			continue
		}
		appendTail(line + "\n")
	}
	waitErr := cmd.Wait()
	if stderr.Len() > 0 {
		appendTail(stderr.String())
	}
	return outputTail, waitErr
}

func applyQualityProgress(runID string, event qualityProgressEvent) {
	ctx := context.Background()
	cols := dao.QcRun.Columns()
	data := g.Map{
		cols.ProgressTotal:       event.Total,
		cols.ProgressDone:        event.Done,
		cols.CurrentCaseId:       truncateRunes(event.CaseId, 64),
		cols.CurrentCaseCategory: truncateRunes(event.Category, 32),
		cols.CurrentCaseTitle:    truncateRunes(event.CaseTitle, 255),
		cols.ProgressDetail:      truncateRunes(event.Detail, 500),
		cols.UpdatedAt:           gtime.Now(),
	}
	if err := updateQualityRun(ctx, runID, data); err != nil {
		g.Log().Warningf(ctx, "更新质量进度 %s 失败: %v", runID, err)
	}
}

// completeQualityRun 读取运行器产出的 report.json 并更新运行记录。
func completeQualityRun(runID, reportDir string, output []byte, runErr error) {
	ctx := context.Background()
	cols := dao.QcRun.Columns()
	now := gtime.Now()
	reportPath := filepath.Join(reportDir, "report.json")
	raw, readErr := os.ReadFile(reportPath)
	if readErr != nil {
		message := strings.TrimSpace(string(output))
		if message == "" && runErr != nil {
			message = runErr.Error()
		}
		if message == "" {
			message = readErr.Error()
		}
		updateErr := updateQualityRun(ctx, runID, g.Map{
			cols.RunStatus:           "error",
			cols.ErrorMessage:        truncateRunes(message, 500),
			cols.ProgressDetail:      "",
			cols.CurrentCaseId:       "",
			cols.CurrentCaseCategory: "",
			cols.CurrentCaseTitle:    "",
			cols.FinishedAt:          now,
			cols.UpdatedAt:           now,
		})
		if updateErr != nil {
			g.Log().Warningf(ctx, "更新质量运行 %s 失败: %v", runID, updateErr)
		}
		return
	}

	var report qualityReport
	if unmarshalErr := json.Unmarshal(raw, &report); unmarshalErr != nil {
		updateErr := updateQualityRun(ctx, runID, g.Map{
			cols.RunStatus:           "error",
			cols.ErrorMessage:        truncateRunes("解析质量报告失败: "+unmarshalErr.Error(), 500),
			cols.ProgressDetail:      "",
			cols.CurrentCaseId:       "",
			cols.CurrentCaseCategory: "",
			cols.CurrentCaseTitle:    "",
			cols.FinishedAt:          now,
			cols.UpdatedAt:           now,
		})
		if updateErr != nil {
			g.Log().Warningf(ctx, "更新质量运行 %s 失败: %v", runID, updateErr)
		}
		return
	}

	runStatus := "success"
	if report.Summary.Failed > 0 {
		runStatus = "failed"
	}
	updateErr := updateQualityRun(ctx, runID, g.Map{
		cols.RunStatus:           runStatus,
		cols.TotalCount:          report.Summary.Total,
		cols.PassedCount:         report.Summary.Passed,
		cols.FailedCount:         report.Summary.Failed,
		cols.UnverifiedCount:     report.Summary.Unverified,
		cols.DurationMs:          report.DurationMs,
		cols.ReportJson:          string(raw),
		cols.ErrorMessage:        "",
		cols.TestTotalCount:      report.Summary.Detail.Total,
		cols.TestPassedCount:     report.Summary.Detail.Passed,
		cols.TestFailedCount:     report.Summary.Detail.Failed,
		cols.TestUnverifiedCount: report.Summary.Detail.Unverified,
		cols.ProgressTotal:       report.Summary.Total,
		cols.ProgressDone:        report.Summary.Total,
		cols.CurrentCaseId:       "",
		cols.CurrentCaseCategory: "",
		cols.CurrentCaseTitle:    "",
		cols.ProgressDetail:      "",
		cols.FinishedAt:          now,
		cols.UpdatedAt:           now,
	})
	if updateErr != nil {
		g.Log().Warningf(ctx, "更新质量运行 %s 失败: %v", runID, updateErr)
		return
	}
	if statErr := applyTestStatUpdates(ctx, report); statErr != nil {
		g.Log().Warningf(ctx, "累计测试用例统计 %s 失败: %v", runID, statErr)
		return
	}
	if markErr := markRunStatsRecorded(ctx, runID, report.Summary.Detail); markErr != nil {
		g.Log().Warningf(ctx, "标记统计已记录 %s 失败: %v", runID, markErr)
	}
}

func updateQualityRun(ctx context.Context, runID string, data g.Map) error {
	cols := dao.QcRun.Columns()
	_, err := dao.QcRun.Ctx(ctx).Where(cols.Id, runID).WhereNull(cols.DeletedAt).Data(data).Update()
	return err
}

// RecoverInterruptedRuns 把上次进程退出时仍处于 running 的运行记录标记为 error。
func RecoverInterruptedRuns(ctx context.Context) error {
	cols := dao.QcRun.Columns()
	now := gtime.Now()
	_, err := dao.QcRun.Ctx(ctx).
		Where(cols.RunStatus, "running").
		WhereNull(cols.DeletedAt).
		Data(g.Map{
			cols.RunStatus:           "error",
			cols.ErrorMessage:        "服务重启，运行中断",
			cols.CurrentCaseId:       "",
			cols.CurrentCaseCategory: "",
			cols.CurrentCaseTitle:    "",
			cols.ProgressDetail:      "",
			cols.FinishedAt:          now,
			cols.UpdatedAt:           now,
		}).
		Update()
	return err
}

// ListRuns 分页返回运行记录，按开始时间倒序。
func ListRuns(ctx context.Context, page, pageSize int) ([]RunRow, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	cols := dao.QcRun.Columns()
	total, err := dao.QcRun.Ctx(ctx).WhereNull(cols.DeletedAt).Count()
	if err != nil {
		return nil, 0, err
	}
	records, err := dao.QcRun.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		OrderDesc(cols.StartedAt).
		OrderDesc(cols.Id).
		Page(page, pageSize).
		All()
	if err != nil {
		return nil, 0, err
	}
	rows := make([]RunRow, 0, len(records))
	for _, record := range records {
		rows = append(rows, mapRunRecord(record))
	}
	return rows, total, nil
}

// GetRun 读取指定运行记录（含完整报告）。
func GetRun(ctx context.Context, id string) (*RunDetail, error) {
	cols := dao.QcRun.Columns()
	record, err := dao.QcRun.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if len(record) == 0 {
		return nil, gerror.NewCode(consts.CodeNotFound, "运行记录不存在")
	}
	return &RunDetail{RunRow: mapRunRecord(record), ReportJson: record[cols.ReportJson].String()}, nil
}

// LoadCatalogOverview 汇总用例目录、修复经验与最近一次完成的运行结果。
func LoadCatalogOverview(ctx context.Context) (*CatalogOverview, error) {
	catalogs, err := loadQualityCatalogs()
	if err != nil {
		return nil, err
	}
	knowledge, err := loadQualityKnowledge()
	if err != nil {
		return nil, err
	}
	inventory, inventoryErr := loadQualityInventory()
	if inventoryErr != nil {
		g.Log().Warningf(ctx, "加载测试用例清单失败: %v", inventoryErr)
		inventory = []InventoryItem{}
	}
	testStats, statsErr := loadQualityTestStats(ctx)
	if statsErr != nil {
		g.Log().Warningf(ctx, "加载测试用例累计统计失败: %v", statsErr)
		testStats = map[string]TestStatCounts{}
	}
	inventory = applyInventoryTestStats(inventory, testStats)
	latestRun, statuses, testStatuses, err := loadLatestCompletedRun(ctx)
	if err != nil {
		return nil, err
	}
	return &CatalogOverview{
		Categories:   catalogs,
		Knowledge:    knowledge,
		Inventory:    inventory,
		LatestRun:    latestRun,
		LatestByCase: statuses,
		LatestByTest: testStatuses,
	}, nil
}

// applyInventoryTestStats 返回叠加累计统计后的新切片，避免原地修改缓存中的共享清单。
func applyInventoryTestStats(inventory []InventoryItem, stats map[string]TestStatCounts) []InventoryItem {
	out := make([]InventoryItem, len(inventory))
	copy(out, inventory)
	for index := range out {
		if stat, ok := stats[out[index].Id]; ok {
			out[index].RunCount = stat.RunCount
			out[index].FailCount = stat.FailCount
		} else {
			out[index].RunCount = 0
			out[index].FailCount = 0
		}
	}
	return out
}

// ListKnowledge 返回全部修复经验。
func ListKnowledge() ([]Knowledge, error) {
	return loadQualityKnowledge()
}

func loadLatestCompletedRun(ctx context.Context) (*RunRow, map[string]CaseSnapshot, map[string]CaseSnapshot, error) {
	cols := dao.QcRun.Columns()
	record, err := dao.QcRun.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		WhereNotNull(cols.ReportJson).
		WhereNot(cols.ReportJson, "").
		OrderDesc(cols.StartedAt).
		OrderDesc(cols.Id).
		One()
	if err != nil {
		return nil, nil, nil, err
	}
	if len(record) == 0 {
		return nil, map[string]CaseSnapshot{}, map[string]CaseSnapshot{}, nil
	}
	row := mapRunRecord(record)
	reportJson := record[cols.ReportJson].String()
	statuses := parseQualityReportStatuses(reportJson)
	testStatuses := parseQualityReportTestStatuses(reportJson)
	return &row, statuses, testStatuses, nil
}

func parseQualityReportStatuses(reportJson string) map[string]CaseSnapshot {
	statuses := map[string]CaseSnapshot{}
	if strings.TrimSpace(reportJson) == "" {
		return statuses
	}
	var report qualityReport
	if err := json.Unmarshal([]byte(reportJson), &report); err != nil {
		return statuses
	}
	for _, category := range report.Categories {
		for _, item := range category.Cases {
			if item.Id != "" && item.Status != "" {
				statuses[item.Id] = CaseSnapshot{Status: item.Status, Reason: item.Reason}
			}
		}
	}
	return statuses
}

func parseQualityReportTestStatuses(reportJson string) map[string]CaseSnapshot {
	statuses := map[string]CaseSnapshot{}
	if strings.TrimSpace(reportJson) == "" {
		return statuses
	}
	var report qualityReport
	if err := json.Unmarshal([]byte(reportJson), &report); err != nil {
		return statuses
	}
	for _, category := range report.Categories {
		for _, item := range category.Cases {
			for _, test := range item.Tests {
				if test.Id != "" && test.Status != "" {
					statuses[test.Id] = CaseSnapshot{Status: test.Status}
				}
			}
		}
	}
	return statuses
}

func mapRunRecord(record gdb.Record) RunRow {
	cols := dao.QcRun.Columns()
	return RunRow{
		Id:                  record[cols.Id].String(),
		TriggerScope:        record[cols.TriggerScope].String(),
		RunStatus:           record[cols.RunStatus].String(),
		TotalCount:          record[cols.TotalCount].Int(),
		PassedCount:         record[cols.PassedCount].Int(),
		FailedCount:         record[cols.FailedCount].Int(),
		UnverifiedCount:     record[cols.UnverifiedCount].Int(),
		DurationMs:          record[cols.DurationMs].Int(),
		ErrorMessage:        record[cols.ErrorMessage].String(),
		TestTotalCount:      record[cols.TestTotalCount].Int(),
		TestPassedCount:     record[cols.TestPassedCount].Int(),
		TestFailedCount:     record[cols.TestFailedCount].Int(),
		TestUnverifiedCount: record[cols.TestUnverifiedCount].Int(),
		ProgressTotal:       record[cols.ProgressTotal].Int(),
		ProgressDone:        record[cols.ProgressDone].Int(),
		CurrentCaseId:       record[cols.CurrentCaseId].String(),
		CurrentCaseCategory: record[cols.CurrentCaseCategory].String(),
		CurrentCaseTitle:    record[cols.CurrentCaseTitle].String(),
		ProgressDetail:      record[cols.ProgressDetail].String(),
		StartedAt:           record[cols.StartedAt].GTime(),
		FinishedAt:          record[cols.FinishedAt].GTime(),
		CreatedAt:           record[cols.CreatedAt].GTime(),
		UpdatedAt:           record[cols.UpdatedAt].GTime(),
		CreatedBy:           record[cols.CreatedBy].String(),
		UpdatedBy:           record[cols.UpdatedBy].String(),
		Status:              record[cols.Status].Int(),
	}
}

func uniqueValues(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		result = append(result, trimmed)
	}
	return result
}

func truncateRunes(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max]) + "…"
}
