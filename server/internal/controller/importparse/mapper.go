package importparse

import (
	"context"
	"time"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/library/xlsx"
	filesvc "stacktpl/server/internal/service/file"
	importparsesvc "stacktpl/server/internal/service/importparse"
)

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
		cells := make(map[string]string, len(row.Cells))
		for key, value := range row.Cells {
			cells[key] = value
		}
		var images map[string][]v1.ImportParseImage
		if len(row.Images) > 0 {
			images = make(map[string][]v1.ImportParseImage, len(row.Images))
			for key, refs := range row.Images {
				items := make([]v1.ImportParseImage, 0, len(refs))
				for _, ref := range refs {
					items = append(items, resolveImage(ref))
				}
				images[key] = items
			}
		}
		items = append(items, v1.ImportParseRow{
			ExcelRow: row.ExcelRow, Cells: cells, Images: images, Flags: append([]string{}, row.Flags...),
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
			Columns: toImportParseColumns(sheet.Columns),
		})
	}
	return &v1.ImportParseDatasetView{
		DatasetID: view.ID, FileName: view.FileName, FileSize: view.FileSize,
		CreatedAt: view.CreatedAt.UTC().Format(time.RFC3339),
		Report:    toImportParseReport(view.Report), Sheets: sheets,
		ActiveSheetIndex: view.ActiveSheetIndex, Confirmed: view.Confirmed, Merged: view.Merged,
		Rows: toImportParseRows(ctx, view.Rows),
		Page: view.Page, PageSize: view.PageSize, TotalRows: view.TotalRows,
	}
}
