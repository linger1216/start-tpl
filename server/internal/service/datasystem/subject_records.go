package datasystem

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/database/gdb"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

// ListSubjectRecords 返回关联到这份档案的原始记录。数据现取 data_raw,
// 不复制进档案;原始记录被删掉的关联直接跳过。
func ListSubjectRecords(ctx context.Context, actor Actor, subjectID string, page, pageSize int) ([]SubjectRecord, int, error) {
	if _, err := GetSubject(ctx, subjectID); err != nil {
		return nil, 0, err
	}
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
	mappings, err := mappingNamesByIDs(ctx, mappingIDs)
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
		record := SubjectRecord{
			ID: link.Id, RawRecordID: link.RawRecordId,
			SourceID: link.SourceId, SourceName: source.name,
			MappingID: link.MappingId, MappingName: mappings[link.MappingId],
			Cells:  raw,
			Fields: source.fields,
		}
		if link.CreatedAt != nil {
			record.CreatedAt = link.CreatedAt.String()
		}
		records = append(records, record)
	}
	return records, total, nil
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

func mappingNamesByIDs(ctx context.Context, ids []string) (map[string]string, error) {
	var rows []entity.DataMapping
	if err := dao.DataMapping.Ctx(ctx).WhereIn("id", ids).Scan(&rows); err != nil {
		return nil, err
	}
	result := make(map[string]string, len(rows))
	for _, row := range rows {
		result[row.Id] = row.Name
	}
	return result, nil
}
