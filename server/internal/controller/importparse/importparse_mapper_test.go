package importparse

import (
	"context"
	"testing"
	"time"

	"stacktpl/server/internal/library/xlsx"
	importparsesvc "stacktpl/server/internal/service/importparse"
)

// TestImportParseProfileAndColumnMapping 验证列画像、列与表结构响应映射
func TestImportParseProfileAndColumnMapping(t *testing.T) {
	profiles := toImportParseColumnProfiles([]importparsesvc.ColumnProfile{{
		Type: "number", NonEmpty: 3, Total: 5, Unique: 2, ImageCount: 1, Samples: []string{"1", "2"},
	}})
	if len(profiles) != 1 || profiles[0].Type != "number" || profiles[0].NonEmpty != 3 || profiles[0].Total != 5 ||
		profiles[0].Unique != 2 || profiles[0].ImageCount != 1 || len(profiles[0].Samples) != 2 {
		t.Fatalf("列画像映射不正确: %+v", profiles)
	}
	columns := toImportParseColumns([]xlsx.ImportColumn{{Key: "col_1", Label: "序号"}, {Key: "col_2", Label: "姓名"}})
	if len(columns) != 2 || columns[0].Key != "col_1" || columns[1].Label != "姓名" {
		t.Fatalf("列映射不正确: %+v", columns)
	}
	if toImportParseColumnProfiles(nil) == nil || toImportParseColumns(nil) == nil {
		t.Fatal("nil 输入应返回空切片")
	}
}

// TestImportParseReportAndResultMapping 验证解析结果、告警与报告映射
func TestImportParseReportAndResultMapping(t *testing.T) {
	result := toParseResult(&importparsesvc.ParseResult{
		SessionID: "s1", FileName: "a.xlsx", FileSize: 10,
		Sheets: []importparsesvc.ParseSheet{{
			Index: 0, Name: "明细", Hidden: false, RowCount: 3, ColumnCount: 2, Included: true,
			HeaderStartRow: 1, HeaderEndRow: 1, DataStartRow: 2, FillMerged: true,
			Confidence: "high", Reasons: []string{"理由"}, Headers: []string{"序号", "姓名"}, Summary: false,
		}},
	})
	if result.SessionID != "s1" || result.FileName != "a.xlsx" || result.FileSize != 10 ||
		len(result.Sheets) != 1 || result.Sheets[0].Name != "明细" || result.Sheets[0].DataStartRow != 2 ||
		len(result.Sheets[0].Headers) != 2 || len(result.Sheets[0].Reasons) != 1 {
		t.Fatalf("解析结果映射不正确: %+v", result)
	}
	warnings := toImportParseWarnings([]importparsesvc.Warning{{Sheet: "明细", Row: 3, Code: "low_fill", Message: "提示"}})
	if len(warnings) != 1 || warnings[0].Sheet != "明细" || warnings[0].Row != 3 || warnings[0].Code != "low_fill" {
		t.Fatalf("告警映射不正确: %+v", warnings)
	}
	report := toImportParseReport(importparsesvc.Report{
		SheetTotal: 2, SheetIncluded: 1, RowTotal: 4, BlankRows: 1, SummaryRows: 1,
		WarningCount: 1, DurationMs: 15, Warnings: []importparsesvc.Warning{{Code: "summary_row"}},
	})
	if report.SheetTotal != 2 || report.SheetIncluded != 1 || report.RowTotal != 4 || report.BlankRows != 1 ||
		report.SummaryRows != 1 || report.WarningCount != 1 || report.DurationMs != 15 || len(report.Warnings) != 1 {
		t.Fatalf("报告映射不正确: %+v", report)
	}
}

// TestImportParseMergePlanMapping 验证合并方案（含 nil 与含数据）的映射
func TestImportParseMergePlanMapping(t *testing.T) {
	if toImportParseMergePlan(nil) != nil {
		t.Fatal("nil 合并方案应返回 nil")
	}
	plan := toImportParseMergePlan(&importparsesvc.MergePlan{
		Sheets: []importparsesvc.MergeSheetPlan{{
			SheetIndex: 1, SheetName: "一组", RowCount: 2,
			Columns: []importparsesvc.MergeSourcePlan{{
				ColumnIndex: 0, SourceLabel: "序号", TargetKey: "col_1", TargetLabel: "序号",
				Match: "header", Confidence: 1,
				Profile: importparsesvc.ColumnProfile{Type: "number", NonEmpty: 2, Unique: 2, Samples: []string{"1"}},
			}},
		}},
		Columns: []importparsesvc.MergeColumnPlan{{
			Key: "col_1", Label: "序号", FilledRows: 2, TotalRows: 2, Type: "number",
			Unique: 2, ImageCount: 0, Samples: []string{"1"}, SourceCount: 1, Warnings: []string{"警告"},
		}},
		SheetCount: 1, TemplateCount: 1, IgnoredCount: 0,
	})
	if plan == nil || len(plan.Sheets) != 1 || plan.Sheets[0].SheetName != "一组" ||
		len(plan.Sheets[0].Columns) != 1 || plan.Sheets[0].Columns[0].TargetKey != "col_1" ||
		plan.Sheets[0].Columns[0].Profile.Type != "number" ||
		len(plan.Columns) != 1 || plan.Columns[0].Label != "序号" || plan.Columns[0].SourceCount != 1 ||
		len(plan.Columns[0].Warnings) != 1 {
		t.Fatalf("合并方案映射不正确: %+v", plan)
	}
}

// TestImportParseRowsAndViewMapping 验证无图片数据行与数据集视图的映射
func TestImportParseRowsAndViewMapping(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	view := &importparsesvc.DatasetView{
		ID: "d1", FileName: "a.xlsx", FileSize: 20, CreatedAt: created,
		Report: importparsesvc.Report{SheetTotal: 1, SheetIncluded: 1, RowTotal: 1},
		Sheets: []importparsesvc.DatasetSheetSummary{{
			Index: 0, Name: "明细", RowCount: 1,
			Columns:  []xlsx.ImportColumn{{Key: "col_1", Label: "序号"}},
			Profiles: []importparsesvc.ColumnProfile{{Type: "number", Total: 1, NonEmpty: 1}},
		}},
		ActiveSheetIndex: 0, Confirmed: true, Merged: false,
		Rows: []importparsesvc.DatasetRow{{
			ExcelRow: 2,
			Cells:    []importparsesvc.DatasetCell{{Text: "1"}, {}},
			Flags:    []string{"summary"},
		}},
		Page: 2, PageSize: 10, TotalRows: 1,
	}
	mapped := toImportParseDatasetView(context.Background(), view)
	if mapped.DatasetID != "d1" || mapped.FileName != "a.xlsx" || mapped.CreatedAt != "2026-01-02T03:04:05Z" ||
		!mapped.Confirmed || mapped.Page != 2 || mapped.PageSize != 10 || mapped.TotalRows != 1 ||
		len(mapped.Sheets) != 1 || mapped.Sheets[0].Name != "明细" || len(mapped.Sheets[0].Profiles) != 1 ||
		len(mapped.Rows) != 1 || mapped.Rows[0].ExcelRow != 2 || len(mapped.Rows[0].Cells) != 2 ||
		mapped.Rows[0].Cells[0] == nil || mapped.Rows[0].Cells[0].Text != "1" || mapped.Rows[0].Cells[1] != nil ||
		len(mapped.Rows[0].Flags) != 1 {
		t.Fatalf("数据集视图映射不正确: %+v", mapped)
	}
}
