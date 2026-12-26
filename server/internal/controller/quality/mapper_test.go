package quality

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	qualitysvc "stacktpl/server/internal/service/quality"
)

// TestToQualityRunDetailParsesReport 校验运行详情解析并透传报告 JSON，空报告不输出字段
func TestToQualityRunDetailParsesReport(t *testing.T) {
	now := gtime.Now()
	row := qualitysvc.RunDetail{
		RunRow: qualitysvc.RunRow{
			Id:           "run-1",
			TriggerScope: "all",
			RunStatus:    "failed",
			TotalCount:   3,
			FailedCount:  1,
			StartedAt:    now,
			Status:       1,
		},
		ReportJson: `{"summary":{"total":3}}`,
	}
	item := toQualityRunDetail(row)
	if item.Id != "run-1" || item.RunStatus != "failed" || item.StartedAt == nil {
		t.Fatalf("运行记录映射不正确: %+v", item)
	}
	if !strings.Contains(string(item.Report), `"total":3`) {
		t.Fatalf("报告 JSON 未透传: %s", string(item.Report))
	}
	empty := toQualityRunDetail(qualitysvc.RunDetail{RunRow: qualitysvc.RunRow{Id: "run-2", Status: 1}})
	if len(empty.Report) != 0 {
		t.Fatalf("空报告不应输出 report 字段: %s", string(empty.Report))
	}
}

// TestToQualityKnowledgeItems 校验修复经验条目映射及空切片归一
func TestToQualityKnowledgeItems(t *testing.T) {
	items := toQualityKnowledgeItems([]qualitysvc.Knowledge{
		{File: "a.md", Case: "cq-biome", Title: "基线", Content: "正文"},
	})
	if len(items) != 1 || items[0].File != "a.md" || items[0].Case != "cq-biome" {
		t.Fatalf("修复经验映射不正确: %+v", items)
	}
	if got := toQualityKnowledgeItems(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil 切片应映射为空数组: %#v", got)
	}
}

// TestToQualityRunItemMapsAllFields 校验运行记录响应映射计数、进度、时间与公共字段
func TestToQualityRunItemMapsAllFields(t *testing.T) {
	started := gtime.New("2026-01-02 03:04:05")
	finished := gtime.New("2026-01-02 03:05:06")
	row := qualitysvc.RunRow{
		Id:                  "run-9",
		TriggerScope:        "cases:ux-dialog",
		RunStatus:           "failed",
		TotalCount:          2,
		PassedCount:         1,
		FailedCount:         1,
		UnverifiedCount:     0,
		DurationMs:          1500,
		ErrorMessage:        "boom",
		ProgressTotal:       2,
		ProgressDone:        2,
		CurrentCaseId:       "ux-dialog",
		CurrentCaseCategory: "用户体验",
		CurrentCaseTitle:    "弹窗与滚动行为",
		ProgressDetail:      "收尾",
		StartedAt:           started,
		FinishedAt:          finished,
		CreatedAt:           started,
		UpdatedAt:           finished,
		CreatedBy:           "u1",
		UpdatedBy:           "u2",
		Status:              1,
	}
	item := toQualityRunItem(row)
	if item.Id != "run-9" || item.Status != 1 || item.TriggerScope != "cases:ux-dialog" || item.RunStatus != "failed" {
		t.Fatalf("基础字段映射不正确: %+v", item)
	}
	if item.TotalCount != 2 || item.PassedCount != 1 || item.FailedCount != 1 || item.UnverifiedCount != 0 ||
		item.DurationMs != 1500 || item.ErrorMessage != "boom" {
		t.Fatalf("检查项计数映射不正确: %+v", item)
	}
	if item.ProgressTotal != 2 || item.ProgressDone != 2 || item.CurrentCaseId != "ux-dialog" ||
		item.CurrentCaseCategory != "用户体验" || item.CurrentCaseTitle != "弹窗与滚动行为" || item.ProgressDetail != "收尾" {
		t.Fatalf("进度字段映射不正确: %+v", item)
	}
	if item.StartedAt == nil || item.FinishedAt == nil {
		t.Fatalf("运行时间字段映射丢失: %+v", item)
	}
	if item.CreatedBy == nil || *item.CreatedBy != "u1" || item.UpdatedBy == nil || *item.UpdatedBy != "u2" {
		t.Fatalf("操作人字段映射不正确: %+v", item)
	}
	if item.CreatedAt == nil || item.UpdatedAt == nil {
		t.Fatalf("公共时间字段映射丢失: %+v", item)
	}
}
