package importparse

import (
	"context"
	"time"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/library/xlsx"
	filesvc "stacktpl/server/internal/service/file"
	importparsesvc "stacktpl/server/internal/service/importparse"
)

func toImportParseColumnProfile(profile importparsesvc.ColumnProfile) v1.ImportParseColumnProfile {
	return v1.ImportParseColumnProfile{
		Type: profile.Type, NonEmpty: profile.NonEmpty, Total: profile.Total,
		Unique: profile.Unique, ImageCount: profile.ImageCount,
		Samples: append([]string{}, profile.Samples...),
	}
}

func toImportParseColumnProfiles(profiles []importparsesvc.ColumnProfile) []v1.ImportParseColumnProfile {
	items := make([]v1.ImportParseColumnProfile, 0, len(profiles))
	for _, profile := range profiles {
		items = append(items, toImportParseColumnProfile(profile))
	}
	return items
}

func toImportParseMergePlan(plan *importparsesvc.MergePlan) *v1.ImportParseMergePlan {
	if plan == nil {
		return nil
	}
	sheets := make([]v1.ImportParseMergeSheet, 0, len(plan.Sheets))
	for _, sheet := range plan.Sheets {
		columns := make([]v1.ImportParseMergeSource, 0, len(sheet.Columns))
		for _, source := range sheet.Columns {
			columns = append(columns, v1.ImportParseMergeSource{
				ColumnIndex: source.ColumnIndex, SourceLabel: source.SourceLabel,
				TargetKey: source.TargetKey, TargetLabel: source.TargetLabel,
				Match: source.Match, Confidence: source.Confidence,
				Profile: v1.ImportParseMergeSourceProfile{
					Type: source.Profile.Type, NonEmpty: source.Profile.NonEmpty,
					Unique: source.Profile.Unique, Samples: append([]string{}, source.Profile.Samples...),
				},
			})
		}
		sheets = append(sheets, v1.ImportParseMergeSheet{
			SheetIndex: sheet.SheetIndex, SheetName: sheet.SheetName,
			RowCount: sheet.RowCount, Columns: columns,
		})
	}
	columns := make([]v1.ImportParseMergeColumn, 0, len(plan.Columns))
	for _, column := range plan.Columns {
		columns = append(columns, v1.ImportParseMergeColumn{
			Key: column.Key, Label: column.Label,
			FilledRows: column.FilledRows, TotalRows: column.TotalRows,
			Type: column.Type, Unique: column.Unique, ImageCount: column.ImageCount,
			Samples: append([]string{}, column.Samples...), SourceCount: column.SourceCount,
			Warnings: append([]string{}, column.Warnings...),
		})
	}
	return &v1.ImportParseMergePlan{
		Sheets: sheets, Columns: columns,
		SheetCount: plan.SheetCount, TemplateCount: plan.TemplateCount,
		IgnoredCount: plan.IgnoredCount,
	}
}

func toImportParseColumns(columns []xlsx.ImportColumn) []v1.ImportParseColumn {
	items := make([]v1.ImportParseColumn, 0, len(columns))
	for _, column := range columns {
		items = append(items, v1.ImportParseColumn{Key: column.Key, Label: column.Label})
	}
	return items
}

func toImportParseRows(ctx context.Context, rows []importparsesvc.DatasetRow) []v1.ImportParseRow {
	imageCache := map[string]v1.ImportParseImage{}
	resolveImage := func(ref importparsesvc.ImageRef) v1.ImportParseImage {
		if cached, ok := imageCache[ref.FileID]; ok {
			return cached
		}
		item := v1.ImportParseImage{
			FileId: ref.FileID, Name: ref.Name, ContentType: ref.ContentType,
		}
		if resolved, err := filesvc.URL(ctx, ref.FileID, false); err == nil {
			item.Url = resolved.URL
			item.Name = resolved.OriginName
			item.ContentType = resolved.ContentType
		}
		imageCache[ref.FileID] = item
		return item
	}
	items := make([]v1.ImportParseRow, 0, len(rows))
	for _, row := range rows {
		cells := make([]*v1.ImportParseCell, len(row.Cells))
		for index, cell := range row.Cells {
			if cell.Text == "" && len(cell.Images) == 0 {
				continue
			}
			converted := &v1.ImportParseCell{Text: cell.Text}
			if len(cell.Images) > 0 {
				images := make([]v1.ImportParseImage, 0, len(cell.Images))
				for _, ref := range cell.Images {
					images = append(images, resolveImage(ref))
				}
				converted.Images = images
			}
			cells[index] = converted
		}
		items = append(items, v1.ImportParseRow{
			ExcelRow: row.ExcelRow, Cells: cells, Flags: append([]string{}, row.Flags...),
		})
	}
	return items
}

func toParseResult(result *importparsesvc.ParseResult) *v1.ParseImportWorkbookRes {
	response := &v1.ParseImportWorkbookRes{
		SessionID: result.SessionID, FileName: result.FileName, FileSize: result.FileSize,
		Sheets: make([]v1.ImportParseSheet, 0, len(result.Sheets)),
	}
	for _, sheet := range result.Sheets {
		response.Sheets = append(response.Sheets, v1.ImportParseSheet{
			Index: sheet.Index, Name: sheet.Name, Hidden: sheet.Hidden,
			RowCount: sheet.RowCount, ColumnCount: sheet.ColumnCount, Included: sheet.Included,
			HeaderStartRow: sheet.HeaderStartRow, HeaderEndRow: sheet.HeaderEndRow,
			DataStartRow: sheet.DataStartRow, FillMerged: sheet.FillMerged,
			Confidence: sheet.Confidence, Reasons: append([]string{}, sheet.Reasons...),
			Headers: append([]string{}, sheet.Headers...), Summary: sheet.Summary,
		})
	}
	return response
}

func toImportParseWarnings(warnings []importparsesvc.Warning) []v1.ImportParseWarning {
	items := make([]v1.ImportParseWarning, 0, len(warnings))
	for _, warning := range warnings {
		items = append(items, v1.ImportParseWarning{
			Sheet: warning.Sheet, Row: warning.Row, Code: warning.Code, Message: warning.Message,
		})
	}
	return items
}

func toImportParseReport(report importparsesvc.Report) v1.ImportParseReport {
	return v1.ImportParseReport{
		SheetTotal: report.SheetTotal, SheetIncluded: report.SheetIncluded,
		RowTotal: report.RowTotal, BlankRows: report.BlankRows, SummaryRows: report.SummaryRows,
		WarningCount: report.WarningCount, DurationMs: report.DurationMs,
		Warnings: toImportParseWarnings(report.Warnings),
	}
}

func toImportParseDatasetView(ctx context.Context, view *importparsesvc.DatasetView) *v1.ImportParseDatasetView {
	sheets := make([]v1.ImportParseDatasetSheet, 0, len(view.Sheets))
	for _, sheet := range view.Sheets {
		sheets = append(sheets, v1.ImportParseDatasetSheet{
			Index: sheet.Index, Name: sheet.Name, RowCount: sheet.RowCount,
			Columns:  toImportParseColumns(sheet.Columns),
			Profiles: toImportParseColumnProfiles(sheet.Profiles),
		})
	}
	return &v1.ImportParseDatasetView{
		DatasetID: view.ID, FileName: view.FileName, FileSize: view.FileSize,
		CreatedAt: view.CreatedAt.UTC().Format(time.RFC3339),
		Report:    toImportParseReport(view.Report), Sheets: sheets,
		ActiveSheetIndex: view.ActiveSheetIndex, Confirmed: view.Confirmed, Merged: view.Merged,
		MergePlan: toImportParseMergePlan(view.MergePlan),
		Rows:      toImportParseRows(ctx, view.Rows),
		Page:      view.Page, PageSize: view.PageSize, TotalRows: view.TotalRows,
	}
}
