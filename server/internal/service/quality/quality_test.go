package quality

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
)

func TestLoadQualityCatalogsReturnsSixCategoriesInOrder(t *testing.T) {
	catalogs, err := loadQualityCatalogs()
	if err != nil {
		t.Fatalf("读取质量用例失败: %v", err)
	}
	if len(catalogs) != len(qualityCategoryOrder) {
		t.Fatalf("应有 %d 类用例，实际 %d 类", len(qualityCategoryOrder), len(catalogs))
	}
	seenCases := map[string]bool{}
	for index, category := range catalogs {
		if category.Category != qualityCategoryOrder[index] {
			t.Fatalf("类别顺序错误: 第 %d 个是 %s", index, category.Category)
		}
		if category.Standard == "" || len(category.Cases) == 0 {
			t.Fatalf("类别 %s 缺少标准或用例", category.Category)
		}
		for _, item := range category.Cases {
			if seenCases[item.Id] {
				t.Fatalf("用例 id 重复: %s", item.Id)
			}
			seenCases[item.Id] = true
			if item.Checks == "" || item.Standard == "" {
				t.Fatalf("用例 %s 缺少检查内容或标准", item.Id)
			}
		}
	}
	if !seenCases["fn-go-test"] || !seenCases["sec-audit"] || !seenCases["ux-dialog"] {
		t.Fatal("缺少预期的核心用例")
	}
}

func TestLoadQualityKnowledgeLinksCases(t *testing.T) {
	rows, err := loadQualityKnowledge()
	if err != nil {
		t.Fatalf("读取修复经验失败: %v", err)
	}
	if len(rows) < 4 {
		t.Fatalf("修复经验数量偏少: %d", len(rows))
	}
	foundAudit := false
	for _, row := range rows {
		if row.File == "" || row.Case == "" || row.Title == "" || row.Content == "" {
			t.Fatalf("修复经验字段不完整: %+v", row)
		}
		if row.Case == "sec-audit" {
			foundAudit = true
		}
	}
	if !foundAudit {
		t.Fatal("缺少 sec-audit 的修复经验")
	}
}

func TestParseQualityKnowledgeRejectsMissingFrontmatter(t *testing.T) {
	if _, err := parseQualityKnowledge("正文", "x.md"); err == nil {
		t.Fatal("缺少 frontmatter 应报错")
	}
	if _, err := parseQualityKnowledge("---\ntitle: 缺 case\n---\n", "x.md"); err == nil {
		t.Fatal("缺少 case 应报错")
	}
	item, err := parseQualityKnowledge("---\ncase: cq-biome\ntitle: 基线\n---\n\n正文", "cq-biome.md")
	if err != nil || item.Case != "cq-biome" || item.Title != "基线" {
		t.Fatalf("解析结果不正确: %+v err=%v", item, err)
	}
}

func TestFilterQualityCatalogsRejectsUnknownScope(t *testing.T) {
	catalogs, err := loadQualityCatalogs()
	if err != nil {
		t.Fatalf("读取质量用例失败: %v", err)
	}
	filtered, err := filterQualityCatalogs(catalogs, nil, []string{"ux-dialog"})
	if err != nil {
		t.Fatalf("过滤单个用例失败: %v", err)
	}
	if len(filtered) != 1 || len(filtered[0].Cases) != 1 || filtered[0].Cases[0].Id != "ux-dialog" {
		t.Fatalf("过滤结果不正确: %+v", filtered)
	}
	_, err = filterQualityCatalogs(catalogs, []string{"not-exists"}, nil)
	if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("未知类别应返回 400: %v", err)
	}
	_, err = filterQualityCatalogs(catalogs, nil, []string{"not-exists"})
	if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("未知用例应返回 400: %v", err)
	}
}

func TestLoadQualityInventoryCoversAllTestFiles(t *testing.T) {
	items, err := loadQualityInventory()
	if err != nil {
		t.Fatalf("发现测试用例失败: %v", err)
	}
	if len(items) < 500 {
		t.Fatalf("测试用例数量偏少: %d", len(items))
	}
	sources := map[string]int{}
	seen := map[string]bool{}
	for _, item := range items {
		if item.Id == "" || item.File == "" || item.Title == "" {
			t.Fatalf("测试用例字段不完整: %+v", item)
		}
		if seen[item.Id] {
			t.Fatalf("测试用例 id 重复: %s", item.Id)
		}
		seen[item.Id] = true
		sources[item.Source]++
		validCategory := false
		for _, category := range qualityCategoryOrder {
			if item.Category == category {
				validCategory = true
			}
		}
		if !validCategory {
			t.Fatalf("测试用例类别非法: %+v", item)
		}
	}
	if sources["go"] < 450 || sources["web"] < 40 || sources["e2e"] < 8 {
		t.Fatalf("测试用例来源分布异常: %+v", sources)
	}
}

func TestParseQualityReportTestStatuses(t *testing.T) {
	reportJson := `{"categories":[{"category":"functional","cases":[{"id":"fn-go-test","status":"passed","reason":"ok","tests":[{"id":"go:pkg:TestA","status":"passed"},{"id":"go:pkg:TestB","status":"failed"}]}]}]}`
	statuses := parseQualityReportTestStatuses(reportJson)
	if len(statuses) != 2 || statuses["go:pkg:TestA"].Status != "passed" || statuses["go:pkg:TestB"].Status != "failed" {
		t.Fatalf("测试明细状态解析不正确: %+v", statuses)
	}
	if got := parseQualityReportTestStatuses("not-json"); len(got) != 0 {
		t.Fatalf("非法报告应返回空映射: %+v", got)
	}
}

func TestRunQualityCommandParsesProgressLines(t *testing.T) {
	root, err := resolveQualityRoot()
	if err != nil {
		t.Fatalf("resolveQualityRoot: %v", err)
	}
	script := `process.stdout.write('@@QUALITY_PROGRESS@@ {"phase":"case_start","total":2,"done":1,"caseId":"demo","caseTitle":"示例","category":"功能","detail":"子进度"}\n'); console.log("plain output");`
	var events []qualityProgressEvent
	output, err := runQualityCommand(context.Background(), root, []string{"-e", script}, func(event qualityProgressEvent) {
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("runQualityCommand: %v", err)
	}
	if len(events) != 1 || events[0].CaseId != "demo" || events[0].Done != 1 || events[0].Detail != "子进度" {
		t.Fatalf("进度事件解析不正确: %+v", events)
	}
	if strings.Contains(string(output), "QUALITY_PROGRESS") || !strings.Contains(string(output), "plain output") {
		t.Fatalf("进度行不应进入普通输出: %q", string(output))
	}
}

func TestBuildQualityRunScope(t *testing.T) {
	cases := []struct {
		categories []string
		cases      []string
		want       string
	}{
		{nil, nil, "all"},
		{[]string{"security", "ux"}, nil, "categories:security,ux"},
		{nil, []string{"ux-dialog"}, "cases:ux-dialog"},
		{[]string{"security"}, []string{"ux-dialog"}, "categories:security;cases:ux-dialog"},
	}
	for _, item := range cases {
		if got := buildQualityRunScope(item.categories, item.cases); got != item.want {
			t.Fatalf("buildQualityRunScope(%v,%v)=%q, want %q", item.categories, item.cases, got, item.want)
		}
	}
}

func TestCollectTestStatUpdates(t *testing.T) {
	var report qualityReport
	raw := `{"categories":[{"cases":[{"tests":[
		{"id":"go:pkg:TestA","status":"passed"},
		{"id":"go:pkg:TestB","status":"failed"},
		{"id":"go:pkg:TestC","status":"unverified"}
	]}]}]}`
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		t.Fatalf("构造报告失败: %v", err)
	}
	updates := collectTestStatUpdates(report)
	if len(updates) != 2 {
		t.Fatalf("统计条目数不正确（跳过项不应计入）: %+v", updates)
	}
	if updates["go:pkg:TestA"].RunCount != 1 || updates["go:pkg:TestA"].FailCount != 0 {
		t.Fatalf("通过用例统计不正确: %+v", updates["go:pkg:TestA"])
	}
	if updates["go:pkg:TestB"].RunCount != 1 || updates["go:pkg:TestB"].FailCount != 1 {
		t.Fatalf("失败用例统计不正确: %+v", updates["go:pkg:TestB"])
	}
	if _, exists := updates["go:pkg:TestC"]; exists {
		t.Fatalf("未验证用例不应计入累计运行: %+v", updates["go:pkg:TestC"])
	}
}

func TestApplyTestStatUpdatesAccumulates(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过测试用例累计统计集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	testID := "test-stat-" + ids.New()
	statCols := dao.QcTestStat.Columns()
	t.Cleanup(func() {
		_, _ = dao.QcTestStat.Ctx(ctx).Where(statCols.TestId, testID).Unscoped().Delete()
	})
	passReport := fmt.Sprintf(`{"categories":[{"cases":[{"tests":[{"id":"%s","status":"passed"}]}]}]}`, testID)
	failReport := fmt.Sprintf(`{"categories":[{"cases":[{"tests":[{"id":"%s","status":"failed"}]}]}]}`, testID)
	for _, raw := range []string{passReport, failReport} {
		var report qualityReport
		if err = json.Unmarshal([]byte(raw), &report); err != nil {
			t.Fatalf("解析报告失败: %v", err)
		}
		if err = applyTestStatUpdates(ctx, report); err != nil {
			t.Fatalf("累计统计失败: %v", err)
		}
	}
	record, err := dao.QcTestStat.Ctx(ctx).Where(statCols.TestId, testID).One()
	if err != nil || len(record) == 0 {
		t.Fatalf("读取统计记录失败: %v", err)
	}
	if got := record[statCols.RunCount].Int(); got != 2 {
		t.Fatalf("运行次数应为 2，实际 %d", got)
	}
	if got := record[statCols.FailCount].Int(); got != 1 {
		t.Fatalf("失败次数应为 1，实际 %d", got)
	}
	stats, err := loadQualityTestStats(ctx)
	if err != nil {
		t.Fatalf("读取累计统计失败: %v", err)
	}
	if stats[testID].RunCount != 2 || stats[testID].FailCount != 1 {
		t.Fatalf("累计统计映射不正确: %+v", stats[testID])
	}
}

func TestStartRunRecordsReportFromRunner(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过质量运行器集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	cols := dao.QcRun.Columns()

	detail, err := StartRun(ctx, "test-user", StartRunInput{Cases: []string{"ux-dialog"}})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.QcRun.Ctx(ctx).Where(cols.Id, detail.Id).Unscoped().Delete()
	})
	if detail.RunStatus != "running" || detail.TriggerScope != "cases:ux-dialog" {
		t.Fatalf("初始运行记录不正确: %+v", detail)
	}

	deadline := time.Now().Add(60 * time.Second)
	var finished *RunDetail
	for time.Now().Before(deadline) {
		current, loadErr := GetRun(ctx, detail.Id)
		if loadErr != nil {
			t.Fatalf("GetRun: %v", loadErr)
		}
		if current.RunStatus != "running" {
			finished = current
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if finished == nil {
		t.Fatal("质量运行超时未完成")
	}
	if finished.RunStatus != "success" {
		t.Fatalf("人工用例运行应成功，实际 %s: %s", finished.RunStatus, finished.ErrorMessage)
	}
	if finished.TotalCount != 1 || finished.UnverifiedCount != 1 || finished.FailedCount != 0 {
		t.Fatalf("汇总计数不正确: %+v", finished.RunRow)
	}
	if finished.ProgressTotal != 1 || finished.ProgressDone != 1 || finished.CurrentCaseTitle != "" {
		t.Fatalf("完成后进度字段不正确: %+v", finished.RunRow)
	}
	if !strings.Contains(finished.ReportJson, "ux-dialog") {
		t.Fatalf("报告 JSON 缺少用例: %s", finished.ReportJson)
	}
	var report qualityReport
	if err = json.Unmarshal([]byte(finished.ReportJson), &report); err != nil {
		t.Fatalf("报告 JSON 无法解析: %v", err)
	}
	if report.Summary.Total != 1 {
		t.Fatalf("报告汇总不正确: %+v", report.Summary)
	}

	rows, total, err := ListRuns(ctx, 1, 20)
	if err != nil {
		t.Fatalf("ListRuns: %v", err)
	}
	if total < 1 || len(rows) == 0 || rows[0].Id == "" {
		t.Fatalf("列表结果不正确: total=%d rows=%d", total, len(rows))
	}
}

// TestResolveQualityRootHonorsEnvOverride 校验 QUALITY_ROOT 环境变量优先作为质量根目录
func TestResolveQualityRootHonorsEnvOverride(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "custom-root")
	t.Setenv("QUALITY_ROOT", "  "+custom+"  ")
	root, err := resolveQualityRoot()
	if err != nil {
		t.Fatalf("解析质量根目录失败: %v", err)
	}
	if root != custom {
		t.Fatalf("应使用 QUALITY_ROOT 覆盖值 %q，实际 %q", custom, root)
	}
}

// TestResolveQualityRootFindsGoModFromSubdir 校验从子目录向上查找含 go.mod 的仓库根
func TestResolveQualityRootFindsGoModFromSubdir(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/demo\n"), 0o644); err != nil {
		t.Fatalf("写入 go.mod: %v", err)
	}
	subDir := filepath.Join(root, "quality", "deep")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("创建子目录: %v", err)
	}
	t.Setenv("QUALITY_ROOT", "")
	t.Chdir(subDir)
	found, err := resolveQualityRoot()
	if err != nil {
		t.Fatalf("查找仓库根目录失败: %v", err)
	}
	want, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatalf("解析临时目录真实路径: %v", err)
	}
	got, err := filepath.EvalSymlinks(found)
	if err != nil {
		t.Fatalf("解析结果真实路径: %v", err)
	}
	if got != want {
		t.Fatalf("应向上找到仓库根 %q，实际 %q", want, got)
	}
}

func writeQualityFixtureFile(t *testing.T, root, rel, content string) {
	t.Helper()
	fullPath := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("创建目录 %s: %v", rel, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("写入 %s: %v", rel, err)
	}
}

// TestLoadQualityCatalogsValidatesFixtureFiles 校验用例目录的类别排序与字段/重复 id 校验
func TestLoadQualityCatalogsValidatesFixtureFiles(t *testing.T) {
	t.Run("按固定类别顺序返回并忽略非 JSON 文件", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv("QUALITY_ROOT", root)
		writeQualityFixtureFile(
			t,
			root,
			"quality/cases/security.json",
			`{"category":"security","name":"安全","standard":"高危为 0","cases":[{"id":"sec-a","title":"审计","checks":"检查","standard":"0","verify":{"kind":"manual"}}]}`,
		)
		writeQualityFixtureFile(
			t,
			root,
			"quality/cases/functional.json",
			`{"category":"functional","name":"功能","standard":"核心通过","cases":[{"id":"fn-a","title":"单测","checks":"跑单测","standard":"0 失败","verify":{"kind":"manual"}}]}`,
		)
		writeQualityFixtureFile(t, root, "quality/cases/README.txt", "忽略")
		catalogs, err := loadQualityCatalogs()
		if err != nil {
			t.Fatalf("读取用例目录失败: %v", err)
		}
		if len(catalogs) != 2 || catalogs[0].Category != "functional" || catalogs[1].Category != "security" {
			t.Fatalf("类别排序不正确: %+v", catalogs)
		}
		if len(catalogs[0].Cases) != 1 || catalogs[0].Cases[0].Id != "fn-a" {
			t.Fatalf("用例解析不正确: %+v", catalogs[0].Cases)
		}
	})
	t.Run("缺少类别字段时报错", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv("QUALITY_ROOT", root)
		writeQualityFixtureFile(
			t,
			root,
			"quality/cases/functional.json",
			`{"category":"functional","name":"","standard":"标准","cases":[]}`,
		)
		if _, err := loadQualityCatalogs(); err == nil || !strings.Contains(err.Error(), "缺少类别字段") {
			t.Fatalf("缺少类别字段应报错，实际 %v", err)
		}
	})
	t.Run("用例 id 重复时报错", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv("QUALITY_ROOT", root)
		writeQualityFixtureFile(
			t,
			root,
			"quality/cases/functional.json",
			`{"category":"functional","name":"功能","standard":"标准","cases":[{"id":"fn-dup","title":"一","checks":"检查","standard":"0","verify":{"kind":"manual"}},{"id":"fn-dup","title":"二","checks":"检查","standard":"0","verify":{"kind":"manual"}}]}`,
		)
		if _, err := loadQualityCatalogs(); err == nil || !strings.Contains(err.Error(), "用例 id 重复") {
			t.Fatalf("重复 id 应报错，实际 %v", err)
		}
	})
}

// TestLoadQualityKnowledgeSkipsNonEntryFiles 校验修复经验目录跳过 README/下划线文件并按文件名排序
func TestLoadQualityKnowledgeSkipsNonEntryFiles(t *testing.T) {
	root := t.TempDir()
	t.Setenv("QUALITY_ROOT", root)
	writeQualityFixtureFile(t, root, "quality/knowledge/README.md", "# 说明")
	writeQualityFixtureFile(t, root, "quality/knowledge/_template.md", "---\ncase: x\n---\n")
	writeQualityFixtureFile(
		t,
		root,
		"quality/knowledge/b-fix.md",
		"---\r\ncase: fn-b\r\ntitle: 乙\r\n---\r\n\r\n正文B",
	)
	writeQualityFixtureFile(t, root, "quality/knowledge/a-fix.md", "---\ncase: fn-a\n---\n\n正文A")
	rows, err := loadQualityKnowledge()
	if err != nil {
		t.Fatalf("读取修复经验失败: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("应跳过说明与模板文件，实际 %d 条", len(rows))
	}
	if rows[0].File != "a-fix.md" || rows[1].File != "b-fix.md" {
		t.Fatalf("修复经验应按文件名排序: %+v", rows)
	}
	if rows[0].Title != "a-fix" {
		t.Fatalf("缺少 title 应回退为文件名: %+v", rows[0])
	}
	if rows[1].Title != "乙" || strings.Contains(rows[1].Content, "\r") {
		t.Fatalf("CRLF 内容应归一化: %+v", rows[1])
	}
}

// TestLoadQualityKnowledgeReturnsEmptyWhenDirMissing 校验修复经验目录不存在时返回空列表
func TestLoadQualityKnowledgeReturnsEmptyWhenDirMissing(t *testing.T) {
	t.Setenv("QUALITY_ROOT", t.TempDir())
	rows, err := loadQualityKnowledge()
	if err != nil {
		t.Fatalf("目录缺失不应报错: %v", err)
	}
	if len(rows) != 0 {
		t.Fatalf("目录缺失应返回空列表: %+v", rows)
	}
}

// TestLoadQualityKnowledgeRejectsInvalidEntry 校验修复经验缺少 frontmatter 时报错
func TestLoadQualityKnowledgeRejectsInvalidEntry(t *testing.T) {
	root := t.TempDir()
	t.Setenv("QUALITY_ROOT", root)
	writeQualityFixtureFile(t, root, "quality/knowledge/bad.md", "没有 frontmatter")
	if _, err := loadQualityKnowledge(); err == nil || !strings.Contains(err.Error(), "缺少 frontmatter") {
		t.Fatalf("非法修复经验应报错，实际 %v", err)
	}
}

// TestParseQualityKnowledgeNormalizesCRLFAndDefaultsTitle 校验修复经验解析归一化 CRLF 与缺省标题
func TestParseQualityKnowledgeNormalizesCRLFAndDefaultsTitle(t *testing.T) {
	item, err := parseQualityKnowledge("---\r\ncase: fn-a\r\n---\r\n\r\n正文", "fn-a-fix.md")
	if err != nil {
		t.Fatalf("解析修复经验失败: %v", err)
	}
	if item.Case != "fn-a" || item.Title != "fn-a-fix" || strings.Contains(item.Content, "\r") {
		t.Fatalf("解析结果不正确: %+v", item)
	}
	if _, err = parseQualityKnowledge("---\ncase: fn-a\n", "x.md"); err == nil || !strings.Contains(err.Error(), "未闭合") {
		t.Fatalf("未闭合 frontmatter 应报错，实际 %v", err)
	}
}

// TestFilterQualityCatalogsCombinesCategoryAndCase 校验类别与用例过滤同时生效及组合为空的情况
func TestFilterQualityCatalogsCombinesCategoryAndCase(t *testing.T) {
	catalogs := []Category{
		{
			Category: "functional",
			Name:     "功能",
			Standard: "标准",
			Cases:    []Case{{Id: "fn-a"}, {Id: "fn-b"}},
		},
		{Category: "security", Name: "安全", Standard: "标准", Cases: []Case{{Id: "sec-a"}}},
	}
	filtered, err := filterQualityCatalogs(catalogs, []string{" security "}, []string{"sec-a"})
	if err != nil {
		t.Fatalf("过滤类别与用例失败: %v", err)
	}
	if len(filtered) != 1 || filtered[0].Category != "security" || len(filtered[0].Cases) != 1 || filtered[0].Cases[0].Id != "sec-a" {
		t.Fatalf("组合过滤结果不正确: %+v", filtered)
	}
	empty, err := filterQualityCatalogs(catalogs, []string{"functional"}, []string{"sec-a"})
	if err != nil {
		t.Fatalf("组合过滤为空不应报错: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("类别与用例无交集应返回空结果: %+v", empty)
	}
	byCategory, err := filterQualityCatalogs(catalogs, []string{"functional"}, nil)
	if err != nil || len(byCategory) != 1 || len(byCategory[0].Cases) != 2 {
		t.Fatalf("仅按类别过滤结果不正确: %+v err=%v", byCategory, err)
	}
	byCase, err := filterQualityCatalogs(catalogs, nil, []string{"fn-b"})
	if err != nil || len(byCase) != 1 || len(byCase[0].Cases) != 1 || byCase[0].Cases[0].Id != "fn-b" {
		t.Fatalf("仅按用例过滤结果不正确: %+v err=%v", byCase, err)
	}
}

// TestUniqueValuesTrimsBlanksAndDedupes 校验去重列表裁剪空白、忽略空值并保持顺序
func TestUniqueValuesTrimsBlanksAndDedupes(t *testing.T) {
	got := uniqueValues([]string{" a ", "", "b", "a", "  ", "c", " b "})
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("去重结果数量不正确: %v", got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("去重结果顺序不正确: %v", got)
		}
	}
}

// TestTruncateRunesKeepsRuneBoundary 校验按字符截断超长文本并追加省略号
func TestTruncateRunesKeepsRuneBoundary(t *testing.T) {
	if got := truncateRunes("质量模块测试", 3); got != "质量模…" {
		t.Fatalf("中文截断应保留完整字符: %q", got)
	}
	if got := truncateRunes("ab", 2); got != "ab" {
		t.Fatalf("未超长不应截断: %q", got)
	}
	if got := truncateRunes("质量", 5); got != "质量" {
		t.Fatalf("长度不足不应截断: %q", got)
	}
}

// TestParseQualityReportStatusesReadsCaseSnapshots 校验解析报告中检查项的状态与原因
func TestParseQualityReportStatusesReadsCaseSnapshots(t *testing.T) {
	reportJson := `{"categories":[{"category":"functional","cases":[{"id":"fn-a","status":"passed","reason":"退出码 0"},{"id":"fn-b","status":"failed","reason":"退出码 1"},{"id":"","status":"passed","reason":"忽略"},{"id":"fn-c","status":"","reason":"忽略"}]}]}`
	statuses := parseQualityReportStatuses(reportJson)
	if len(statuses) != 2 {
		t.Fatalf("检查项状态数量不正确: %+v", statuses)
	}
	if got := statuses["fn-a"]; got.Status != "passed" || got.Reason != "退出码 0" {
		t.Fatalf("通过项解析不正确: %+v", got)
	}
	if got := statuses["fn-b"]; got.Status != "failed" || got.Reason != "退出码 1" {
		t.Fatalf("失败项解析不正确: %+v", got)
	}
	for _, raw := range []string{"", "   ", "not-json"} {
		if got := parseQualityReportStatuses(raw); len(got) != 0 {
			t.Fatalf("非法报告应返回空映射: %q -> %+v", raw, got)
		}
	}
}

// TestParseQualityReportTestStatusesKeepsLastDuplicate 校验重复测试明细时以最后一次状态为准
func TestParseQualityReportTestStatusesKeepsLastDuplicate(t *testing.T) {
	reportJson := `{"categories":[{"category":"functional","cases":[{"id":"fn-a","tests":[{"id":"go:pkg:TestA","status":"passed"},{"id":"","status":"passed"}]}]},{"category":"security","cases":[{"id":"sec-a","tests":[{"id":"go:pkg:TestA","status":"failed"},{"id":"go:pkg:TestB","status":""}]}]}]}`
	statuses := parseQualityReportTestStatuses(reportJson)
	if len(statuses) != 1 || statuses["go:pkg:TestA"].Status != "failed" {
		t.Fatalf("重复测试明细应保留最后状态: %+v", statuses)
	}
}

// TestMapRunRecordMapsAllColumns 校验运行记录数据库行映射到摘要字段
func TestMapRunRecordMapsAllColumns(t *testing.T) {
	cols := dao.QcRun.Columns()
	started := gtime.New("2026-01-02 03:04:05")
	finished := gtime.New("2026-01-02 03:05:06")
	record := gdb.Record{
		cols.Id:                  gvar.New("run-1"),
		cols.TriggerScope:        gvar.New("cases:ux-dialog"),
		cols.RunStatus:           gvar.New("failed"),
		cols.TotalCount:          gvar.New(2),
		cols.PassedCount:         gvar.New(1),
		cols.FailedCount:         gvar.New(1),
		cols.UnverifiedCount:     gvar.New(0),
		cols.DurationMs:          gvar.New(1500),
		cols.ErrorMessage:        gvar.New("boom"),
		cols.TestTotalCount:      gvar.New(4),
		cols.TestPassedCount:     gvar.New(3),
		cols.TestFailedCount:     gvar.New(1),
		cols.TestUnverifiedCount: gvar.New(0),
		cols.ProgressTotal:       gvar.New(4),
		cols.ProgressDone:        gvar.New(4),
		cols.CurrentCaseId:       gvar.New("ux-dialog"),
		cols.CurrentCaseCategory: gvar.New("用户体验"),
		cols.CurrentCaseTitle:    gvar.New("弹窗与滚动行为"),
		cols.ProgressDetail:      gvar.New("收尾"),
		cols.StartedAt:           gvar.New(started),
		cols.FinishedAt:          gvar.New(finished),
		cols.CreatedAt:           gvar.New(started),
		cols.UpdatedAt:           gvar.New(finished),
		cols.CreatedBy:           gvar.New("u1"),
		cols.UpdatedBy:           gvar.New("u2"),
		cols.Status:              gvar.New(1),
	}
	row := mapRunRecord(record)
	if row.Id != "run-1" || row.TriggerScope != "cases:ux-dialog" || row.RunStatus != "failed" {
		t.Fatalf("基础字段映射不正确: %+v", row)
	}
	if row.TotalCount != 2 || row.PassedCount != 1 || row.FailedCount != 1 || row.DurationMs != 1500 {
		t.Fatalf("检查项计数映射不正确: %+v", row)
	}
	if row.TestTotalCount != 4 || row.TestPassedCount != 3 || row.TestFailedCount != 1 || row.ErrorMessage != "boom" {
		t.Fatalf("测试计数映射不正确: %+v", row)
	}
	if row.ProgressTotal != 4 || row.ProgressDone != 4 || row.CurrentCaseId != "ux-dialog" ||
		row.CurrentCaseCategory != "用户体验" || row.CurrentCaseTitle != "弹窗与滚动行为" || row.ProgressDetail != "收尾" {
		t.Fatalf("进度字段映射不正确: %+v", row)
	}
	if row.StartedAt == nil || row.FinishedAt == nil || row.CreatedAt == nil || row.UpdatedAt == nil {
		t.Fatalf("时间字段映射丢失: %+v", row)
	}
	if row.CreatedBy != "u1" || row.UpdatedBy != "u2" || row.Status != 1 {
		t.Fatalf("操作人与状态映射不正确: %+v", row)
	}
}

func applyQualityTestDB(t *testing.T) {
	t.Helper()
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过质量集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
}

func insertQualityRunRow(t *testing.T, ctx context.Context, runID string, extra g.Map) {
	t.Helper()
	cols := dao.QcRun.Columns()
	now := gtime.Now()
	data := g.Map{
		cols.Id:            runID,
		cols.TriggerScope:  "all",
		cols.RunStatus:     "running",
		cols.StartedAt:     now,
		cols.CreatedAt:     now,
		cols.UpdatedAt:     now,
		cols.CreatedBy:     "test-user",
		cols.UpdatedBy:     "test-user",
		cols.Status:        1,
		cols.StatsRecorded: 0,
	}
	for key, value := range extra {
		data[key] = value
	}
	if _, err := dao.QcRun.Ctx(ctx).Data(data).Insert(); err != nil {
		t.Fatalf("插入运行记录 %s: %v", runID, err)
	}
}

// TestGetRunRejectsMissingRecord 校验运行记录不存在时返回未找到错误码
func TestGetRunRejectsMissingRecord(t *testing.T) {
	applyQualityTestDB(t)
	ctx := gctx.New()
	if _, err := GetRun(ctx, "missing-"+ids.New()); err == nil || gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("不存在的运行记录应返回未找到错误，实际 %v", err)
	}
}

// TestRecoverInterruptedRunsMarksStaleRunningRows 校验重启恢复会把运行中的记录标为异常并清空进度
func TestRecoverInterruptedRunsMarksStaleRunningRows(t *testing.T) {
	applyQualityTestDB(t)
	ctx := gctx.New()
	cols := dao.QcRun.Columns()
	runID := ids.New()
	t.Cleanup(func() {
		_, _ = dao.QcRun.Ctx(ctx).Where(cols.Id, runID).Unscoped().Delete()
	})
	insertQualityRunRow(t, ctx, runID, g.Map{
		cols.RunStatus:           "running",
		cols.ProgressTotal:       3,
		cols.ProgressDone:        1,
		cols.CurrentCaseId:       "fn-a",
		cols.CurrentCaseCategory: "功能",
		cols.CurrentCaseTitle:    "Go 测试套件",
		cols.ProgressDetail:      "执行中",
	})
	if err := RecoverInterruptedRuns(ctx); err != nil {
		t.Fatalf("恢复中断运行失败: %v", err)
	}
	record, err := dao.QcRun.Ctx(ctx).Where(cols.Id, runID).One()
	if err != nil || len(record) == 0 {
		t.Fatalf("读取运行记录失败: %v", err)
	}
	if record[cols.RunStatus].String() != "error" || record[cols.ErrorMessage].String() != "服务重启，运行中断" {
		t.Fatalf("恢复后状态或错误信息不正确: %+v", record)
	}
	if record[cols.CurrentCaseId].String() != "" || record[cols.CurrentCaseCategory].String() != "" ||
		record[cols.CurrentCaseTitle].String() != "" || record[cols.ProgressDetail].String() != "" {
		t.Fatalf("恢复后应清空进度字段: %+v", record)
	}
	if record[cols.FinishedAt].GTime() == nil {
		t.Fatalf("恢复后应写入结束时间: %+v", record)
	}
}

// TestCompleteQualityRunStoresReportAndStats 校验运行完成时写入报告、测试计数并累计测试统计
func TestCompleteQualityRunStoresReportAndStats(t *testing.T) {
	applyQualityTestDB(t)
	ctx := gctx.New()
	cols := dao.QcRun.Columns()
	statCols := dao.QcTestStat.Columns()
	runID := ids.New()
	failedRunID := ids.New()
	passTestID := "test-complete-pass-" + ids.New()
	failTestID := "test-complete-fail-" + ids.New()
	t.Cleanup(func() {
		_, _ = dao.QcTestStat.Ctx(ctx).WhereIn(statCols.TestId, []string{passTestID, failTestID}).Unscoped().Delete()
		_, _ = dao.QcRun.Ctx(ctx).WhereIn(cols.Id, []string{runID, failedRunID}).Unscoped().Delete()
	})
	insertQualityRunRow(t, ctx, runID, g.Map{cols.RunStatus: "running", cols.ProgressTotal: 2})
	insertQualityRunRow(t, ctx, failedRunID, g.Map{cols.RunStatus: "running"})

	reportDir := t.TempDir()
	reportJson := fmt.Sprintf(
		`{"generatedAt":"2026-01-02T03:04:05Z","durationMs":1500,"summary":{"total":2,"passed":1,"failed":1,"unverified":0,"detail":{"total":2,"passed":1,"failed":1,"unverified":0}},"categories":[{"category":"functional","cases":[{"id":"fn-a","status":"passed","reason":"ok","tests":[{"id":"%s","status":"passed"}]},{"id":"fn-b","status":"failed","reason":"bad","tests":[{"id":"%s","status":"failed"}]}]}]}`,
		passTestID,
		failTestID,
	)
	if err := os.WriteFile(filepath.Join(reportDir, "report.json"), []byte(reportJson), 0o644); err != nil {
		t.Fatalf("写入报告文件: %v", err)
	}
	completeQualityRun(runID, reportDir, []byte("ignored output"), nil)

	detail, err := GetRun(ctx, runID)
	if err != nil {
		t.Fatalf("读取运行记录失败: %v", err)
	}
	if detail.RunStatus != "failed" || detail.TotalCount != 2 || detail.PassedCount != 1 || detail.FailedCount != 1 {
		t.Fatalf("运行汇总字段不正确: %+v", detail.RunRow)
	}
	if detail.TestTotalCount != 2 || detail.TestPassedCount != 1 || detail.TestFailedCount != 1 || detail.TestUnverifiedCount != 0 {
		t.Fatalf("测试计数不正确: %+v", detail.RunRow)
	}
	if detail.DurationMs != 1500 || detail.ErrorMessage != "" || detail.FinishedAt == nil {
		t.Fatalf("耗时/错误/结束时间不正确: %+v", detail.RunRow)
	}
	if detail.ProgressTotal != 2 || detail.ProgressDone != 2 || detail.CurrentCaseTitle != "" || detail.ProgressDetail != "" {
		t.Fatalf("完成后的进度字段不正确: %+v", detail.RunRow)
	}
	if !strings.Contains(detail.ReportJson, failTestID) {
		t.Fatalf("报告 JSON 未保存: %s", detail.ReportJson)
	}
	runRecord, err := dao.QcRun.Ctx(ctx).Where(cols.Id, runID).One()
	if err != nil || runRecord[cols.StatsRecorded].Int() != 1 {
		t.Fatalf("运行记录应标记统计已记入: %+v err=%v", runRecord, err)
	}
	passRecord, err := dao.QcTestStat.Ctx(ctx).Where(statCols.TestId, passTestID).One()
	if err != nil || passRecord[statCols.RunCount].Int() != 1 || passRecord[statCols.FailCount].Int() != 0 ||
		passRecord[statCols.LastStatus].String() != "passed" {
		t.Fatalf("通过测试累计统计不正确: %+v err=%v", passRecord, err)
	}
	failRecord, err := dao.QcTestStat.Ctx(ctx).Where(statCols.TestId, failTestID).One()
	if err != nil || failRecord[statCols.RunCount].Int() != 1 || failRecord[statCols.FailCount].Int() != 1 ||
		failRecord[statCols.LastStatus].String() != "failed" {
		t.Fatalf("失败测试累计统计不正确: %+v err=%v", failRecord, err)
	}

	completeQualityRun(failedRunID, t.TempDir(), []byte("runner failed"), errors.New("exit status 1"))
	failedDetail, err := GetRun(ctx, failedRunID)
	if err != nil {
		t.Fatalf("读取异常运行记录失败: %v", err)
	}
	if failedDetail.RunStatus != "error" || failedDetail.ErrorMessage != "runner failed" || failedDetail.FinishedAt == nil {
		t.Fatalf("缺少报告时应标记异常: %+v", failedDetail.RunRow)
	}
	if failedDetail.CurrentCaseTitle != "" || failedDetail.ProgressDetail != "" || failedDetail.ReportJson != "" {
		t.Fatalf("异常运行应清空进度且不保存报告: %+v", failedDetail)
	}
}

// TestBackfillQualityTestStatsRecordsLegacyRuns 校验历史报告补记测试统计且重复执行不重复累计
func TestBackfillQualityTestStatsRecordsLegacyRuns(t *testing.T) {
	applyQualityTestDB(t)
	ctx := gctx.New()
	cols := dao.QcRun.Columns()
	statCols := dao.QcTestStat.Columns()
	validRunID := ids.New()
	invalidRunID := ids.New()
	testID := "test-backfill-" + ids.New()
	t.Cleanup(func() {
		_, _ = dao.QcTestStat.Ctx(ctx).Where(statCols.TestId, testID).Unscoped().Delete()
		_, _ = dao.QcRun.Ctx(ctx).WhereIn(cols.Id, []string{validRunID, invalidRunID}).Unscoped().Delete()
	})
	validReport := fmt.Sprintf(
		`{"summary":{"total":1,"passed":1,"failed":0,"unverified":0,"detail":{"total":1,"passed":1,"failed":0,"unverified":0}},"categories":[{"category":"functional","cases":[{"id":"fn-a","status":"passed","tests":[{"id":"%s","status":"passed"}]}]}]}`,
		testID,
	)
	insertQualityRunRow(t, ctx, validRunID, g.Map{
		cols.RunStatus:     "success",
		cols.ReportJson:    validReport,
		cols.StatsRecorded: 0,
	})
	insertQualityRunRow(t, ctx, invalidRunID, g.Map{
		cols.RunStatus:     "success",
		cols.ReportJson:    "{not-json",
		cols.StatsRecorded: 0,
	})
	if err := BackfillQualityTestStats(ctx); err != nil {
		t.Fatalf("补记历史统计失败: %v", err)
	}
	if err := BackfillQualityTestStats(ctx); err != nil {
		t.Fatalf("重复补记历史统计失败: %v", err)
	}
	validRecord, err := dao.QcRun.Ctx(ctx).Where(cols.Id, validRunID).One()
	if err != nil || validRecord[cols.StatsRecorded].Int() != 1 || validRecord[cols.TestTotalCount].Int() != 1 ||
		validRecord[cols.TestPassedCount].Int() != 1 || validRecord[cols.TestFailedCount].Int() != 0 {
		t.Fatalf("合法历史报告补记字段不正确: %+v err=%v", validRecord, err)
	}
	invalidRecord, err := dao.QcRun.Ctx(ctx).Where(cols.Id, invalidRunID).One()
	if err != nil || invalidRecord[cols.StatsRecorded].Int() != 1 || invalidRecord[cols.TestTotalCount].Int() != 0 {
		t.Fatalf("非法历史报告应直接标记已处理: %+v err=%v", invalidRecord, err)
	}
	statRecord, err := dao.QcTestStat.Ctx(ctx).Where(statCols.TestId, testID).One()
	if err != nil || statRecord[statCols.RunCount].Int() != 1 || statRecord[statCols.FailCount].Int() != 0 ||
		statRecord[statCols.LastStatus].String() != "passed" {
		t.Fatalf("补记后的测试累计统计不正确: %+v err=%v", statRecord, err)
	}
}
