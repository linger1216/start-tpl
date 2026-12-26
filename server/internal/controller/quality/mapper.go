package quality

import (
	"encoding/json"
	"strings"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	qualitysvc "stacktpl/server/internal/service/quality"
)

func toQualityRunItem(row qualitysvc.RunRow) v1.QualityRunItem {
	return v1.QualityRunItem{
		CommonDto:           v1.NewCommon(row.Id, row.Status, row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		TriggerScope:        row.TriggerScope,
		RunStatus:           row.RunStatus,
		TotalCount:          row.TotalCount,
		PassedCount:         row.PassedCount,
		FailedCount:         row.FailedCount,
		UnverifiedCount:     row.UnverifiedCount,
		DurationMs:          row.DurationMs,
		ErrorMessage:        row.ErrorMessage,
		ProgressTotal:       row.ProgressTotal,
		ProgressDone:        row.ProgressDone,
		CurrentCaseId:       row.CurrentCaseId,
		CurrentCaseCategory: row.CurrentCaseCategory,
		CurrentCaseTitle:    row.CurrentCaseTitle,
		ProgressDetail:      row.ProgressDetail,
		StartedAt:           convert.TimeString(row.StartedAt),
		FinishedAt:          convert.TimeString(row.FinishedAt),
	}
}

func toQualityRunDetail(row qualitysvc.RunDetail) v1.QualityRunDetailItem {
	item := v1.QualityRunDetailItem{QualityRunItem: toQualityRunItem(row.RunRow)}
	if report := strings.TrimSpace(row.ReportJson); report != "" {
		item.Report = json.RawMessage(report)
	}
	return item
}

func toQualityKnowledgeItems(rows []qualitysvc.Knowledge) []v1.QualityKnowledgeItem {
	items := make([]v1.QualityKnowledgeItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.QualityKnowledgeItem{
			File:    row.File,
			Case:    row.Case,
			Title:   row.Title,
			Content: row.Content,
		})
	}
	return items
}
