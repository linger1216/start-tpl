package datasystem

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

// ListSubjectRecords 返回关联到这份档案的原始记录。数据现取 data_raw,
// 不复制进档案;原始记录被删掉的关联直接跳过。
func ListSubjectRecords(ctx context.Context, actor Actor, subjectID string, page, pageSize int) ([]SubjectRecord, int, error) {
	row, err := dataRecord[entity.DataSubject](dao.DataSubject.Ctx(ctx).Where("id", subjectID), "主体档案")
	if err != nil {
		return nil, 0, err
	}
	subject, history, err := subjectSnapshot(row)
	if err != nil {
		return nil, 0, err
	}
	// 建档来源:写入过本档案字段的数据源。这些数据源里的原始记录就是本档案自己的原始记录,
	// 不是与其他档案的关联。
	originSources := subjectRecordOriginSources(history)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	visible := visibleSources(ctx, actor).Fields("id")
	visibleRaw := dao.DataRaw.Ctx(ctx).Fields("id").Where("status", 1).WhereNull("deleted_at")
	linkQuery := func() *gdb.Model {
		return dao.DataSubjectLink.Ctx(ctx).
			Where("subject_id", subjectID).Where("status", 1).
			WhereIn("source_id", visible).WhereIn("raw_record_id", visibleRaw)
	}
	total, err := linkQuery().Count()
	if err != nil {
		return nil, 0, err
	}
	var links []entity.DataSubjectLink
	if err = linkQuery().OrderDesc("created_at").OrderDesc("id").Page(page, pageSize).Scan(&links); err != nil {
		return nil, 0, err
	}
	if len(links) == 0 {
		return []SubjectRecord{}, total, nil
	}

	rawIDs := make([]string, 0, len(links))
	sourceIDs := make([]string, 0, len(links))
	mappingIDs := make([]string, 0, len(links))
	for _, link := range links {
		rawIDs = append(rawIDs, link.RawRecordId)
		sourceIDs = append(sourceIDs, link.SourceId)
		mappingIDs = append(mappingIDs, link.MappingId)
	}
	raws, err := rawRecordsByIDs(ctx, rawIDs)
	if err != nil {
		return nil, 0, err
	}
	sources, err := sourceFieldsByIDs(ctx, sourceIDs)
	if err != nil {
		return nil, 0, err
	}
	mappings, err := subjectRecordMappings(ctx, mappingIDs)
	if err != nil {
		return nil, 0, err
	}
	pipelineIDs := make([]string, 0, len(mappings))
	for _, mapping := range mappings {
		if mapping.pipelineID != "" {
			pipelineIDs = append(pipelineIDs, mapping.pipelineID)
		}
	}
	pipelineLabels, err := pipelineFieldLabels(ctx, pipelineIDs)
	if err != nil {
		return nil, 0, err
	}

	records := make([]SubjectRecord, 0, len(links))
	for _, link := range links {
		raw, ok := raws[link.RawRecordId]
		if !ok {
			continue
		}
		source := sources[link.SourceId]
		mapping := mappings[link.MappingId]
		record := SubjectRecord{
			ID: link.Id, RawRecordID: link.RawRecordId,
			SourceID: link.SourceId, SourceName: source.name,
			MappingID: link.MappingId, MappingName: mapping.name,
			Reason:    subjectRecordReason(mapping.config, subject, source, pipelineLabels[mapping.pipelineID]),
			OwnRecord: subjectMappingIsIdentity(mapping.config) && originSources[link.SourceId],
			Cells:     raw,
			Fields:    source.fields,
		}
		if link.CreatedAt != nil {
			record.CreatedAt = link.CreatedAt.String()
		}
		records = append(records, record)
	}
	return records, total, nil
}

// subjectRecordOriginSources 收集写入过本档案字段的数据源 id,用来区分「本档案自己的原始记录」
// 与外部关联进来的记录。
func subjectRecordOriginSources(history subjectHistory) map[string]bool {
	sources := map[string]bool{}
	for _, events := range history {
		for _, event := range events {
			if event.Source.Kind == "import" && event.Source.SourceID != "" {
				sources[event.Source.SourceID] = true
			}
		}
	}
	return sources
}

// subjectRecordReason 把映射的匹配规则翻成一句人话,说明这条原始记录为什么关联到本档案。
func subjectRecordReason(config MappingConfig, subject Subject, source subjectRecordSource, outputLabels map[string]string) string {
	if len(config.MatchStrategies) == 0 {
		return ""
	}
	sourceLabels := map[string]string{}
	for _, field := range source.fields {
		if field.Label != "" {
			sourceLabels[field.Key] = field.Label
		}
	}
	strategies := make([]string, 0, len(config.MatchStrategies))
	for _, strategy := range config.MatchStrategies {
		clauses := make([]string, 0, len(strategy.Match))
		equalities := make([]string, 0, len(strategy.Match))
		for _, subjectKey := range sortedRuleKeys(strategy.Match) {
			outputKey := strategy.Match[subjectKey]
			subjectLabel := subjectFieldReasonLabel(subject, subjectKey)
			sourceLabel := sourceFieldReasonLabel(outputLabels, sourceLabels, outputKey)
			mode := matchModeOf(strategy, subjectKey)
			if isSpatialMatchMode(mode) {
				sourceText := sourceLabel
				if yKey := strings.TrimSpace(strategy.SourceY[subjectKey]); yKey != "" {
					sourceText += "、" + sourceFieldReasonLabel(outputLabels, sourceLabels, yKey)
				}
				if mode == "contains" {
					clauses = append(clauses, fmt.Sprintf("源数据的「%s」包含本档案「%s」", sourceText, subjectLabel))
				} else {
					clauses = append(clauses, fmt.Sprintf("源数据的「%s」落在本档案「%s」内", sourceText, subjectLabel))
				}
				continue
			}
			value := attributeText(subject.Attrs[subjectKey].Value)
			if subjectLabel == sourceLabel {
				if value != "" {
					equalities = append(equalities, fmt.Sprintf("「%s」相同(%s)", subjectLabel, shortenReasonValue(value)))
				} else {
					equalities = append(equalities, fmt.Sprintf("「%s」相同", subjectLabel))
				}
				continue
			}
			if value != "" {
				equalities = append(equalities, fmt.Sprintf("本档案「%s」与源数据「%s」相同(%s)", subjectLabel, sourceLabel, shortenReasonValue(value)))
			} else {
				equalities = append(equalities, fmt.Sprintf("本档案「%s」与源数据「%s」相同", subjectLabel, sourceLabel))
			}
		}
		if len(equalities) > 0 {
			clauses = append([]string{"按" + strings.Join(equalities, "、") + "关联"}, clauses...)
		}
		if len(clauses) > 0 {
			strategies = append(strategies, strings.Join(clauses, "，"))
		}
	}
	return strings.Join(strategies, "；或 ")
}

// subjectFieldReasonLabel 取本档案字段的显示名:优先档案里的显示名,没有就用业务键。
func subjectFieldReasonLabel(subject Subject, key string) string {
	if label := subject.Attrs[key].Label; label != "" {
		return label
	}
	return key
}

// sourceFieldReasonLabel 取治理输出字段的显示名:优先治理输出里的中文名,退到源字段显示名,最后用业务键。
func sourceFieldReasonLabel(outputLabels, sourceLabels map[string]string, key string) string {
	if label := outputLabels[key]; label != "" {
		return label
	}
	if label := sourceLabels[key]; label != "" {
		return label
	}
	return key
}

// shortenReasonValue 只截短特别长的匹配值,免得一个长地址把一行说明撑爆。
func shortenReasonValue(value string) string {
	const limit = 24
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}

type subjectRecordSource struct {
	name   string
	fields []SubjectRecordField
}

func rawRecordsByIDs(ctx context.Context, ids []string) (map[string]map[string]string, error) {
	var rows []entity.DataRaw
	if err := dao.DataRaw.Ctx(ctx).WhereIn("id", ids).Where("status", 1).Scan(&rows); err != nil {
		return nil, err
	}
	result := make(map[string]map[string]string, len(rows))
	for _, row := range rows {
		cells := map[string]string{}
		if err := json.Unmarshal([]byte(row.AttrsJson), &cells); err != nil {
			return nil, err
		}
		result[row.Id] = cells
	}
	return result, nil
}

func sourceFieldsByIDs(ctx context.Context, ids []string) (map[string]subjectRecordSource, error) {
	var rows []entity.DataSource
	if err := dao.DataSource.Ctx(ctx).WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	result := make(map[string]subjectRecordSource, len(rows))
	for _, row := range rows {
		var config SourceConfig
		if err := decodeSourceConfig(row.ConfigJson, &config); err != nil {
			return nil, err
		}
		fields := make([]SubjectRecordField, 0, len(config.Fields))
		for _, field := range config.Fields {
			fields = append(fields, SubjectRecordField{Key: field.Key, Label: field.Label})
		}
		result[row.Id] = subjectRecordSource{name: row.Name, fields: fields}
	}
	return result, nil
}

type subjectRecordMapping struct {
	name       string
	pipelineID string
	config     MappingConfig
}

func subjectRecordMappings(ctx context.Context, ids []string) (map[string]subjectRecordMapping, error) {
	var rows []entity.DataMapping
	if err := dao.DataMapping.Ctx(ctx).WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	result := make(map[string]subjectRecordMapping, len(rows))
	for _, row := range rows {
		var config MappingConfig
		if row.MappingJson != "" {
			if err := json.Unmarshal([]byte(row.MappingJson), &config); err != nil {
				return nil, err
			}
		}
		result[row.Id] = subjectRecordMapping{name: row.Name, pipelineID: row.PipelineId, config: config}
	}
	return result, nil
}

// pipelineFieldLabels 取治理输出字段的业务键 → 中文名,给关联说明用。
func pipelineFieldLabels(ctx context.Context, ids []string) (map[string]map[string]string, error) {
	if len(ids) == 0 {
		return map[string]map[string]string{}, nil
	}
	var rows []entity.DataPipeline
	if err := dao.DataPipeline.Ctx(ctx).WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	result := make(map[string]map[string]string, len(rows))
	for _, row := range rows {
		labels := map[string]string{}
		var config pipelineConfig
		if row.ConfigJson != "" {
			if err := json.Unmarshal([]byte(row.ConfigJson), &config); err != nil {
				return nil, err
			}
		}
		for _, field := range config.Fields.Fields {
			if field.Label != "" {
				labels[field.Key] = field.Label
			}
		}
		result[row.Id] = labels
	}
	return result, nil
}
