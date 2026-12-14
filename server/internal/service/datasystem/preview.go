package datasystem

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
	schedulersvc "stacktpl/server/internal/service/scheduler"
)

const (
	previewDefaultLimit = 5
	previewMaxLimit     = 50
	// previewScanRows 是找字段样例时最多翻的原始记录数,避免全表扫描。
	previewScanRows = 200
)

func previewLimit(limit int) int {
	if limit <= 0 {
		return previewDefaultLimit
	}
	return min(limit, previewMaxLimit)
}

// previewCells 读数据源最早的若干条原始记录,还原成治理内部单元格结构。
func previewCells(ctx context.Context, sourceID string, limit int) ([]map[string]sourceCell, error) {
	var rows []entity.DataRawRecord
	if err := dao.DataRawRecord.Ctx(ctx).
		Where("source_id", sourceID).
		Fields("id, source_id, cells_json, status, created_at, updated_at, created_by, updated_by").
		OrderAsc("created_at").OrderAsc("id").Limit(limit).Scan(&rows); err != nil {
		return nil, err
	}
	results := make([]map[string]sourceCell, 0, len(rows))
	for _, row := range rows {
		cells := map[string]string{}
		if row.CellsJson != "" {
			if err := json.Unmarshal([]byte(row.CellsJson), &cells); err != nil {
				return nil, err
			}
		}
		staged := make(map[string]sourceCell, len(cells))
		for key, value := range cells {
			staged[key] = sourceCell{text: value, raw: value}
		}
		results = append(results, staged)
	}
	return results, nil
}

// PreviewSourceField 返回某字段在原始数据里出现的前若干条非空值。
func PreviewSourceField(ctx context.Context, actor Actor, sourceID, fieldKey string, limit int) ([]string, error) {
	source, err := GetSource(ctx, actor, sourceID)
	if err != nil {
		return nil, err
	}
	fieldKey = strings.TrimSpace(fieldKey)
	if !sourceHasColumn(source.Config, fieldKey) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "数据源没有字段「"+fieldKey+"」")
	}
	limit = previewLimit(limit)
	cells, err := previewCells(ctx, sourceID, previewScanRows)
	if err != nil {
		return nil, err
	}
	values := make([]string, 0, limit)
	seen := make(map[string]bool, limit)
	for _, row := range cells {
		value := strings.TrimSpace(row[fieldKey].text)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		values = append(values, value)
		if len(values) >= limit {
			break
		}
	}
	return values, nil
}

// PreviewPipelineSteps 用原始数据跑一遍治理步骤链,返回目标步骤的输入与输出。
// steps 应是 up to 目标步骤的子链;target 为其中要展示的步骤序号,first 是同一行算子链的首步序号。
func PreviewPipelineSteps(ctx context.Context, actor Actor, sourceID string, steps []Step, target, first, limit int) ([]StepPreviewRow, error) {
	if _, err := GetSource(ctx, actor, sourceID); err != nil {
		return nil, err
	}
	if target < 0 || target >= len(steps) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "预览的治理步骤不存在")
	}
	if first < 0 || first > target {
		first = target
	}
	limit = previewLimit(limit)
	cells, err := previewCells(ctx, sourceID, limit)
	if err != nil {
		return nil, err
	}
	step := steps[target]
	operator, found := FindOperator(step.OperatorID)
	if !found {
		return nil, gerror.NewCode(consts.CodeBadRequest, "未知的治理算子「"+step.OperatorID+"」")
	}
	originStep := steps[first]
	originOperator, originFound := FindOperator(originStep.OperatorID)
	rows := make([]StepPreviewRow, 0, len(cells))
	for _, staged := range cells {
		item := StepPreviewRow{Inputs: map[string]string{}, Outputs: map[string]string{}}
		var runErr error
		for index := 0; index <= target; index++ {
			current := steps[index]
			// 链首步执行前采原值:再往后输入就被前一步的产出覆盖了。
			if index == first {
				item.Origin = collectInputs(staged, current, originOperator, originFound)
			}
			def, ok := FindOperator(current.OperatorID)
			if !ok {
				runErr = fmt.Errorf("未知的治理算子「%s」", current.OperatorID)
				break
			}
			if err := runGovernanceStep(staged, current, def); err != nil {
				runErr = err
				break
			}
		}
		// 前置步骤执行完再取输入:多步链里本步的输入可能是前一步的产出。
		item.Inputs = collectInputs(staged, step, operator, true)
		if runErr != nil {
			item.Error = trimStepMessage(runErr.Error())
		} else {
			for _, slot := range operator.Outputs {
				item.Outputs[slot.Key] = staged[step.Outputs[slot.Key]].text
			}
		}
		rows = append(rows, item)
	}
	return rows, nil
}

// collectInputs 按算子的输入槽读出当前值;算子缺失时退回步骤里绑定的键(仍可看到原始键名)。
func collectInputs(staged map[string]sourceCell, step Step, operator OperatorDef, found bool) map[string]string {
	if !found {
		return nil
	}
	values := make(map[string]string, len(operator.Inputs))
	for _, slot := range operator.Inputs {
		values[slot.Key] = strings.TrimSpace(staged[step.Inputs[slot.Key]].text)
	}
	return values
}

func sourceHasColumn(config SourceConfig, key string) bool {
	for _, field := range config.Fields {
		if field.Key == key {
			return true
		}
	}
	return false
}

// previewScheduleCount 是调度预览给出的运行时间条数。
const previewScheduleCount = 5

// PreviewSchedule 按调度配置算出接下来几次运行时间;manual 返回空。
func PreviewSchedule(mode string, intervalSeconds int, cronExpression string) ([]string, error) {
	if mode == "" || mode == "manual" {
		return []string{}, nil
	}
	parsed, err := schedulersvc.ParseSchedule(mode, intervalSeconds, cronExpression, sourceTimezone)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	times := make([]string, 0, previewScheduleCount)
	at := time.Now()
	for range previewScheduleCount {
		next, err := schedulersvc.NextRun(parsed, at)
		if err != nil {
			return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
		}
		times = append(times, next.Format("2006-01-02 15:04:05"))
		at = next
	}
	return times, nil
}

// PreviewPipelineRows 用数据源的原始数据跑整条治理,返回前 limit 行的输出值。
// 只读预览:不写原始数据、不写档案,失败只体现在返回的错误或空行里。
func PreviewPipelineRows(ctx context.Context, actor Actor, pipelineID string, limit int) (PipelineRowPreview, error) {
	pipeline, err := GetPipeline(ctx, actor, pipelineID)
	if err != nil {
		return PipelineRowPreview{}, err
	}
	source, err := GetSource(ctx, actor, pipeline.SourceID)
	if err != nil {
		return PipelineRowPreview{}, err
	}
	limit = previewLimitDefault(limit, 10)
	cells, err := previewCells(ctx, pipeline.SourceID, limit)
	if err != nil {
		return PipelineRowPreview{}, err
	}
	rows := make([]map[string]string, 0, len(cells))
	for _, staged := range cells {
		row := make(map[string]string, len(staged))
		for key, cell := range staged {
			row[key] = cell.text
		}
		rows = append(rows, row)
	}
	governed, _, err := GovernRows(source.Config, pipeline.Steps, pipeline.Output, rows)
	if err != nil {
		return PipelineRowPreview{}, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	results := make([]map[string]string, 0, len(governed))
	for _, item := range governed {
		values := make(map[string]string, len(item.Values))
		for key, value := range item.Values {
			values[key] = governedText(value.Value)
		}
		results = append(results, values)
	}
	return PipelineRowPreview{Fields: pipeline.Output.Fields, Rows: results}, nil
}

// governedText 把治理值还原成展示文本:字符串去引号,数字与布尔按 JSON 原文。
func governedText(value json.RawMessage) string {
	var text string
	if err := json.Unmarshal(value, &text); err == nil {
		return text
	}
	return strings.TrimSpace(string(value))
}

// previewLimitDefault 给整条预览一个默认行数(前 10 行),上限仍走 previewLimit。
func previewLimitDefault(limit, fallback int) int {
	if limit <= 0 {
		limit = fallback
	}
	return previewLimit(limit)
}

// PreviewMapping 用数据源现有的原始数据试跑一份尚未保存的映射:
// 治理 → 匹配 → 写字段,只统计不落库。limit 是读多少行原始数据,默认 100。
func PreviewMapping(ctx context.Context, actor Actor, pipelineID, targetSubjectType string, config MappingConfig, limit int) (MappingPreview, error) {
	pipeline, err := GetPipeline(ctx, actor, pipelineID)
	if err != nil {
		return MappingPreview{}, err
	}
	source, err := GetSource(ctx, actor, pipeline.SourceID)
	if err != nil {
		return MappingPreview{}, err
	}
	if err = ValidateMapping(pipeline.Output, config); err != nil {
		return MappingPreview{}, configError(err)
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > previewScanRows {
		limit = previewScanRows
	}
	cells, err := previewCells(ctx, pipeline.SourceID, limit)
	if err != nil {
		return MappingPreview{}, err
	}
	rows := make([]map[string]string, 0, len(cells))
	for _, staged := range cells {
		row := make(map[string]string, len(staged))
		for key, cell := range staged {
			row[key] = cell.text
		}
		rows = append(rows, row)
	}
	governed, issues, err := GovernRows(source.Config, pipeline.Steps, pipeline.Output, rows)
	if err != nil {
		return MappingPreview{}, configError(err)
	}
	for _, issue := range issues {
		if issue.Blocking {
			return MappingPreview{}, configError(fmt.Errorf("%s（第 %d 行）", issue.Message, issue.Row))
		}
	}
	draft := Mapping{ID: "preview", PipelineID: pipeline.ID, Name: "预览", TargetSubjectType: targetSubjectType, Status: 1, Mapping: config}
	subjects, err := importSubjects(ctx, nil, []Mapping{draft})
	if err != nil {
		return MappingPreview{}, err
	}
	changes, links, mappingIssues, matched := computeMatch(source.Name, source, pipeline, []Mapping{draft}, subjects, governed)
	counts := map[string]*PreviewIssueCount{}
	for _, issue := range append(issues, mappingIssues...) {
		item, ok := counts[issue.Code]
		if !ok {
			item = &PreviewIssueCount{Code: issue.Code, Message: issue.Message}
			counts[issue.Code] = item
		}
		item.Count++
	}
	result := MappingPreview{Rows: len(governed), Matched: len(matched), Changes: len(changes), Links: len(links)}
	created := map[string]struct{}{}
	for _, change := range changes {
		if strings.HasPrefix(change.SubjectID, "new:") {
			created[change.SubjectID] = struct{}{}
		}
	}
	result.Created = len(created)
	codes := make([]string, 0, len(counts))
	for code := range counts {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	for _, code := range codes {
		result.IssueCounts = append(result.IssueCounts, *counts[code])
	}
	return result, nil
}
