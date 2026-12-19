package datasystem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

const subjectNameHistoryKey = "subjectName"

type subjectHistory map[string][]HistoryEvent

func SaveSubject(ctx context.Context, actor Actor, input Subject) (Subject, error) {
	input.SubjectType = strings.TrimSpace(input.SubjectType)
	if !subjectTypePattern.MatchString(input.SubjectType) {
		return Subject{}, configError(errors.New("请填写主体类型，类型由字母、数字、下划线或连字符组成"))
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()
	// 类型是档案的容器:先有类型,才能往里新建档案。
	var typeRow entity.DataSubjectType
	if err := dao.DataSubjectType.Ctx(ctx).Where("code", input.SubjectType).Scan(&typeRow); err != nil {
		return Subject{}, err
	}
	if typeRow.Id == "" {
		return Subject{}, configError(fmt.Errorf("主体类型「%s」不存在，请先新建这类主体", input.SubjectType))
	}
	var typeFields []SubjectFieldSchema
	if typeRow.FieldsJson != "" {
		_ = json.Unmarshal([]byte(typeRow.FieldsJson), &typeFields)
	}
	schemaTypes := make(map[string]string, len(typeFields))
	for _, field := range typeFields {
		schemaTypes[field.Key] = field.Type
	}
	for key, attr := range input.Attrs {
		if fieldType, ok := schemaTypes[key]; ok && fieldType != attr.Type {
			label := key
			for _, field := range typeFields {
				if field.Key == key && field.Label != "" {
					label = field.Label
					break
				}
			}
			return Subject{}, configError(fmt.Errorf("字段「%s」在主体类型里定义为%s，不能按%s保存", label, subjectValueTypeLabel(fieldType), subjectValueTypeLabel(attr.Type)))
		}
	}
	if input.ID == "" {
		return createSubject(ctx, actor, input, schemaTypes)
	}

	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := time.Now().UTC().Format(time.RFC3339Nano)
		row, err := lockedSubject(ctx, tx, input.ID)
		if err != nil {
			return err
		}
		previous, history, err := subjectSnapshot(row)
		if err != nil {
			return err
		}
		if input.SubjectType != previous.SubjectType {
			return configError(errors.New("主体建档后不能修改主体类型"))
		}
		// 删字段前先看有没有映射还在写它,否则下一次同步会把它原样建回来。
		if err = guardRemovedFields(ctx, previous, input.RemoveAttrs); err != nil {
			return err
		}
		for _, key := range input.RemoveAttrs {
			delete(previous.Attrs, key)
		}
		if err = applyManualSubject(previous, input, history, now, actor.ID, schemaTypes); err != nil {
			return err
		}
		data, err := subjectUpdate(previous.Attrs, history, actor.ID)
		if err != nil {
			return err
		}
		data.Status = input.Status
		_, err = dao.DataSubject.Ctx(ctx).TX(tx).Where("id", input.ID).Data(data).Update()
		return err
	})
	if err != nil {
		return Subject{}, err
	}
	return GetSubject(ctx, input.ID)
}

func createSubject(ctx context.Context, actor Actor, input Subject, schemaTypes map[string]string) (Subject, error) {
	previous := Subject{Attrs: make(map[string]Attribute, len(input.Attrs))}
	history := make(subjectHistory)
	if err := applyManualSubject(previous, input, history, time.Now().UTC().Format(time.RFC3339Nano), actor.ID, schemaTypes); err != nil {
		return Subject{}, err
	}
	data, err := subjectUpdate(previous.Attrs, history, actor.ID)
	if err != nil {
		return Subject{}, err
	}
	id := ids.New()
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		data.Id, data.CreatedBy = id, actor.ID
		data.SubjectType, data.Status = input.SubjectType, input.Status
		_, err := dao.DataSubject.Ctx(ctx).TX(tx).Data(data).Insert()
		return err
	})
	if err != nil {
		return Subject{}, err
	}
	return GetSubject(ctx, id)
}

func lockedSubject(ctx context.Context, tx gdb.TX, id string) (entity.DataSubject, error) {
	return dataRecord[entity.DataSubject](dao.DataSubject.Ctx(ctx).TX(tx).Where("id", id).LockUpdate(), "主体档案")
}

func subjectSnapshot(row entity.DataSubject) (Subject, subjectHistory, error) {
	subject, err := decodeSubject(row)
	if err != nil {
		return Subject{}, nil, err
	}
	history := make(subjectHistory)
	err = json.Unmarshal([]byte(row.HistoryJson), &history)
	return subject, history, err
}

func applyManualSubject(previous, input Subject, history subjectHistory, now, actorID string, schemaTypes map[string]string) error {
	for key, attr := range input.Attrs {
		if !validSubjectFieldKey(key) || key == subjectNameHistoryKey {
			return configError(fmt.Errorf("主体字段名 %q 无效或为保留名称", key))
		}
		old, exists := previous.Attrs[key]
		definedType, inSchema := schemaTypes[key]
		if exists && old.Type != attr.Type && old.Value != nil && !(inSchema && definedType == attr.Type) {
			return configError(fmt.Errorf("字段「%s」已有值，不能修改类型", key))
		}
		if attr.Value == nil {
			// 类型已变化时不能静默继承旧类型的值，否则会落成 type 与 value 不一致。
			if exists && old.Value != nil && old.Type != attr.Type {
				return configError(fmt.Errorf("字段「%s」类型已变化，请提供新类型的值", key))
			}
			attr.Value = old.Value
		}
		if err := ValidateValue(attr.Type, attr.Value); err != nil {
			return configError(fmt.Errorf("字段「%s」%w", key, err))
		}
		if attr.Value != nil && (old.Value == nil || !EqualValue(old.Value, attr.Value)) {
			history.appendValue(key, attr.Value, now, actorID, Origin{Kind: "manual"})
		}
		previous.Attrs[key] = attr
	}
	return nil
}

// guardRemovedFields 拒绝删除仍被数据映射引用的字段:删了也会在下次导入时被写回来。
func guardRemovedFields(ctx context.Context, previous Subject, requested []string) error {
	var removed []string
	for _, key := range requested {
		if _, exists := previous.Attrs[key]; exists {
			removed = append(removed, key)
		}
	}
	return guardMappingFieldReferences(ctx, previous.SubjectType, removed)
}

// guardMappingFieldReferences 拒绝删除仍被映射当作匹配条件或写入目标的字段。
func guardMappingFieldReferences(ctx context.Context, typeCode string, fields []string) error {
	if len(fields) == 0 {
		return nil
	}
	slices.Sort(fields)
	var rows []entity.DataMapping
	if err := dao.DataMapping.Ctx(ctx).
		Fields("id, name, mapping_json").
		Where("target_subject_type", typeCode).
		Scan(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		var config MappingConfig
		if err := json.Unmarshal([]byte(row.MappingJson), &config); err != nil {
			continue
		}
		for _, key := range fields {
			if _, ok := config.FieldMap[key]; ok {
				return configError(fmt.Errorf("字段「%s」仍被数据映射「%s」使用，请先在映射里去掉再删", key, row.Name))
			}
			for _, strategy := range config.MatchStrategies {
				if _, ok := strategy.Match[key]; ok {
					return configError(fmt.Errorf("字段「%s」仍被数据映射「%s」使用，请先在映射里去掉再删", key, row.Name))
				}
			}
		}
	}
	return nil
}

func validSubjectFieldKey(key string) bool {
	return key != "" && key == strings.TrimSpace(key) && utf8.RuneCountInString(key) <= 128 &&
		strings.IndexFunc(key, unicode.IsControl) == -1
}

func (history subjectHistory) appendValue(key string, value json.RawMessage, now, actorID string, origin Origin) {
	history[key] = append(history[key], HistoryEvent{Value: value, UpdatedAt: now, ActorID: actorID, Source: origin})
}

func subjectUpdate(attrs map[string]Attribute, history subjectHistory, actorID string) (do.DataSubject, error) {
	attrsJSON, err := json.Marshal(attrs)
	if err != nil {
		return do.DataSubject{}, err
	}
	historyJSON, err := json.Marshal(history)
	if err != nil {
		return do.DataSubject{}, err
	}
	return do.DataSubject{AttrsJson: string(attrsJSON), HistoryJson: string(historyJSON), UpdatedBy: actorID}, nil
}

func RemoveSubjects(ctx context.Context, ids []string) (int, error) {
	// 档案删了以后,源里内容没变也必须允许下一次同步重新建档:
	// 清掉这些主体类型对应数据源的同步指纹,否则 run 会直接走「内容没变」提前结束。
	var subjectTypes []string
	if err := dao.DataSubject.Ctx(ctx).WhereIn("id", ids).Fields("subject_type").Scan(&subjectTypes); err == nil && len(subjectTypes) > 0 {
		var pipelineIDs []string
		if err := dao.DataMapping.Ctx(ctx).WhereIn("target_subject_type", subjectTypes).Fields("pipeline_id").Scan(&pipelineIDs); err == nil && len(pipelineIDs) > 0 {
			var sourceIDs []string
			if err := dao.DataPipeline.Ctx(ctx).WhereIn("id", pipelineIDs).Fields("source_id").Scan(&sourceIDs); err == nil {
				for _, sourceID := range sourceIDs {
					clearSyncFingerprint(ctx, sourceID)
				}
			}
		}
	}
	removed, err := removeDataRecords(ctx, ids, dao.DataSubject.Ctx, func(ctx context.Context, id string) error {
		_, err := GetSubject(ctx, id)
		return err
	})
	if err != nil || removed == 0 {
		return removed, err
	}
	if _, err = dao.DataSubjectLink.Ctx(ctx).WhereIn("subject_id", ids).Unscoped().Delete(); err != nil {
		return 0, err
	}
	return removed, nil
}

func FieldHistory(ctx context.Context, id, fieldKey string, page, size int) ([]HistoryEntry, int, error) {
	if !validSubjectFieldKey(fieldKey) {
		return nil, 0, configError(errors.New("主体字段名无效"))
	}
	path, err := json.Marshal(fieldKey)
	if err != nil {
		return nil, 0, err
	}
	// A bound JSON path extracts only the requested field. JSON quotes keep dotted or quoted field names literal.
	record, err := dao.DataSubject.DB().GetOne(ctx,
		"SELECT JSON_EXTRACT(history_json, ?) AS field_history FROM data_subject WHERE id = ? AND deleted_at IS NULL",
		"$."+string(path), id)
	if err != nil {
		return nil, 0, err
	}
	if record.IsEmpty() {
		return nil, 0, gerror.NewCode(consts.CodeNotFound, "主体档案不存在")
	}
	value := record["field_history"]
	events := []HistoryEvent{}
	if !value.IsNil() {
		if err = json.Unmarshal([]byte(value.String()), &events); err != nil {
			return nil, 0, err
		}
	}
	rows := historyPage(events, page, size)
	actorNames(ctx, rows)
	return rows, len(events), nil
}

// actorNames 把历史里的操作人 ID 换成姓名:页面上不展示账号 ID。
func actorNames(ctx context.Context, rows []HistoryEntry) {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.ActorID != "" {
			ids = append(ids, row.ActorID)
		}
	}
	if len(ids) == 0 {
		return
	}
	cols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).WhereIn(cols.Id, ids).Fields(cols.Id, cols.Name).All()
	if err != nil {
		return
	}
	names := make(map[string]string, len(records))
	for _, record := range records {
		names[record[cols.Id].String()] = record[cols.Name].String()
	}
	for index := range rows {
		if name := names[rows[index].ActorID]; name != "" {
			rows[index].ActorName = name
		}
	}
}

func historyPage(events []HistoryEvent, page, size int) []HistoryEntry {
	page, size = pageBounds(page, size)
	offset := (page - 1) * size
	end := len(events) - offset
	rows := make([]HistoryEntry, 0, size)
	if end <= 0 {
		return rows
	}
	start := max(0, end-size)
	for i, event := range slices.Backward(events[start:end]) {
		index := start + i
		entry := HistoryEntry{HistoryEvent: event, Version: index + 1, BeforePresent: index > 0}
		if index > 0 {
			entry.Before = events[index-1].Value
		}
		rows = append(rows, entry)
	}
	return rows
}

// SubjectProfile 把档案字段按来源拆开:人工维护的进公共字段,导入写过的按数据源分组。
// 只看每个字段最新的那次写入是谁写的,所以字段被人工改过之后会回到公共字段。
func GetSubjectProfile(ctx context.Context, id string) (SubjectProfile, error) {
	row, err := dataRecord[entity.DataSubject](dao.DataSubject.Ctx(ctx).Where("id", id), "主体档案")
	if err != nil {
		return SubjectProfile{}, err
	}
	subject, err := decodeSubject(row)
	if err != nil {
		return SubjectProfile{}, err
	}
	history := make(subjectHistory)
	if row.HistoryJson != "" {
		if err = json.Unmarshal([]byte(row.HistoryJson), &history); err != nil {
			return SubjectProfile{}, err
		}
	}
	profile := SubjectProfile{
		Subject:   subject,
		UpdatedAt: subject.UpdatedAt,
		Common:    []ProfileField{},
		Sources:   []ProfileSource{},
	}
	groups := make(map[string]int)
	for _, key := range slices.Sorted(maps.Keys(subject.Attrs)) {
		attr := subject.Attrs[key]
		field := ProfileField{Key: key, Label: attr.Label, Type: attr.Type, Value: attributeText(attr.Value)}
		if field.Label == "" {
			field.Label = key
		}
		origin := latestImportOrigin(history[key])
		if origin == nil {
			profile.Common = append(profile.Common, field)
			continue
		}
		group := origin.SourceID
		if group == "" {
			group = origin.SourceName
		}
		index, ok := groups[group]
		if !ok {
			index = len(profile.Sources)
			groups[group] = index
			profile.Sources = append(profile.Sources, ProfileSource{SourceID: origin.SourceID, SourceName: origin.SourceName, Fields: []ProfileField{}})
		}
		profile.Sources[index].Fields = append(profile.Sources[index].Fields, field)
	}
	slices.SortStableFunc(profile.Sources, func(a, b ProfileSource) int {
		return strings.Compare(a.SourceName, b.SourceName)
	})
	return profile, nil
}

// latestImportOrigin 找这个字段最近一次由数据源写入的来源;只被人工改过则返回 nil。
func latestImportOrigin(events []HistoryEvent) *Origin {
	for _, event := range slices.Backward(events) {
		if event.Source.SourceName != "" {
			return &event.Source
		}
	}
	return nil
}
