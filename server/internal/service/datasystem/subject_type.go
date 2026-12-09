package datasystem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

// 主体类型的名字与字段结构现在有独立的表(data_subject_type)。
// data_subject.subject_type 仍存类型码,类型定义只解释这个码。
var subjectValueTypes = map[string]struct{}{"text": {}, "date": {}, "number": {}, "boolean": {}}

// ListSubjectTypes 读类型定义;历史档案里出现、表里还没有的类型码会先补一份定义。
func ListSubjectTypes(ctx context.Context) ([]SubjectTypeSchema, error) {
	if err := ensureSubjectTypes(ctx); err != nil {
		return nil, err
	}
	var rows []entity.DataSubjectType
	if err := dao.DataSubjectType.Ctx(ctx).OrderAsc("code").Scan(&rows); err != nil {
		return nil, err
	}
	results := make([]SubjectTypeSchema, 0, len(rows))
	for _, row := range rows {
		var fields []SubjectFieldSchema
		if row.FieldsJson != "" {
			if err := json.Unmarshal([]byte(row.FieldsJson), &fields); err != nil {
				return nil, fmt.Errorf("类型「%s」的字段定义损坏: %w", row.Code, err)
			}
		}
		if fields == nil {
			fields = []SubjectFieldSchema{}
		}
		results = append(results, SubjectTypeSchema{
			Type: row.Code, Label: row.Name, DefinitionID: row.Id, Fields: fields,
		})
	}
	return results, nil
}

// ensureSubjectTypes 为档案里出现过、类型表里还没有的类型码建档:
// 名字取停用的无值档案(旧版类型定义)否则最早一份档案;字段取同类档案的并集。
func ensureSubjectTypes(ctx context.Context) error {
	var rows []struct {
		SubjectType string
	}
	if err := dao.DataSubject.Ctx(ctx).Fields("DISTINCT subject_type").WhereNot("subject_type", "").Scan(&rows); err != nil {
		return err
	}
	codes := make([]string, 0, len(rows))
	for _, row := range rows {
		codes = append(codes, row.SubjectType)
	}
	if len(codes) == 0 {
		return nil
	}
	var existing []struct {
		Code string
	}
	if err := dao.DataSubjectType.Ctx(ctx).Fields("code").Scan(&existing); err != nil {
		return err
	}
	known := make(map[string]struct{}, len(existing))
	for _, row := range existing {
		known[row.Code] = struct{}{}
	}
	for _, code := range codes {
		if _, ok := known[code]; ok {
			continue
		}
		if err := createSubjectTypeFromArchives(ctx, code); err != nil {
			return err
		}
	}
	return nil
}

func createSubjectTypeFromArchives(ctx context.Context, code string) error {
	var subjects []entity.DataSubject
	if err := dao.DataSubject.Ctx(ctx).
		Fields("id, subject_name, subject_type, attrs_json, status").
		Where("subject_type", code).
		OrderAsc("created_at").OrderAsc("id").
		Scan(&subjects); err != nil {
		return err
	}
	if len(subjects) == 0 {
		return nil
	}
	name := strings.TrimSpace(subjects[0].SubjectName)
	for _, subject := range subjects {
		if subject.Status == 0 && !strings.Contains(subject.AttrsJson, `"value"`) {
			name = strings.TrimSpace(subject.SubjectName)
			break
		}
	}
	fields := subjectFieldUnion(subjects)
	_, err := dao.DataSubjectType.Ctx(ctx).Data(do.DataSubjectType{
		Id:         ids.New(),
		Code:       code,
		Name:       name,
		FieldsJson: mustJSON(fields),
		Status:     1,
	}).Insert()
	return err
}

// subjectFieldUnion 合并同类档案的字段:键去重,中文名与类型取第一个非空值。
func subjectFieldUnion(subjects []entity.DataSubject) []SubjectFieldSchema {
	index := map[string]SubjectFieldSchema{}
	for _, subject := range subjects {
		if subject.AttrsJson == "" {
			continue
		}
		var attrs map[string]Attribute
		if err := json.Unmarshal([]byte(subject.AttrsJson), &attrs); err != nil {
			continue
		}
		for key, attr := range attrs {
			field, ok := index[key]
			if !ok {
				field = SubjectFieldSchema{Key: key, Type: "text"}
			}
			if field.Label == "" {
				field.Label = attr.Label
			}
			if attr.Type != "" {
				field.Type = attr.Type
			}
			index[key] = field
		}
	}
	keys := make([]string, 0, len(index))
	for key := range index {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	fields := make([]SubjectFieldSchema, 0, len(keys))
	for _, key := range keys {
		fields = append(fields, index[key])
	}
	return fields
}

// SaveSubjectType 新建或修改类型定义;删字段时先确认没有映射还引用它。
func SaveSubjectType(ctx context.Context, actor Actor, id, code, name string, fields []SubjectFieldSchema) (SubjectTypeSchema, error) {
	code, name = strings.TrimSpace(code), strings.TrimSpace(name)
	if code == "" || name == "" || !subjectTypePattern.MatchString(code) {
		return SubjectTypeSchema{}, configError(errors.New("请填写类型名与类型码，类型码由字母、数字、下划线或连字符组成"))
	}
	seen := map[string]struct{}{}
	cleaned := make([]SubjectFieldSchema, 0, len(fields))
	for _, field := range fields {
		key := strings.TrimSpace(field.Key)
		label := strings.TrimSpace(field.Label)
		if key == "" {
			return SubjectTypeSchema{}, configError(fmt.Errorf("字段「%s」缺少业务键", label))
		}
		if _, ok := seen[key]; ok {
			return SubjectTypeSchema{}, configError(fmt.Errorf("字段「%s」重复", label))
		}
		seen[key] = struct{}{}
		if _, ok := subjectValueTypes[field.Type]; !ok {
			return SubjectTypeSchema{}, configError(fmt.Errorf("字段「%s」的类型无效", label))
		}
		cleaned = append(cleaned, SubjectFieldSchema{Key: key, Label: label, Type: field.Type})
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()

	var previous entity.DataSubjectType
	if id != "" {
		if err := dao.DataSubjectType.Ctx(ctx).Where("id", id).Scan(&previous); err != nil {
			return SubjectTypeSchema{}, err
		}
		if previous.Id == "" {
			return SubjectTypeSchema{}, gerror.NewCode(consts.CodeNotFound, "主体类型不存在或不可访问")
		}
		if previous.Code != code {
			var used int
			if _, err := dao.DataSubject.Ctx(ctx).Where("subject_type", previous.Code).Count(); err != nil {
				return SubjectTypeSchema{}, err
			} else if used > 0 {
				return SubjectTypeSchema{}, configError(errors.New("类型下已有档案，不能改类型码"))
			}
		}
		var old []SubjectFieldSchema
		_ = json.Unmarshal([]byte(previous.FieldsJson), &old)
		if err := guardTypeFieldRemoval(ctx, code, old, cleaned); err != nil {
			return SubjectTypeSchema{}, err
		}
		_, err := dao.DataSubjectType.Ctx(ctx).Where("id", id).Data(do.DataSubjectType{
			Code: code, Name: name, FieldsJson: mustJSON(cleaned), UpdatedBy: actor.ID,
		}).Update()
		if err != nil {
			return SubjectTypeSchema{}, err
		}
		id = previous.Id
	} else {
		var duplicated int
		if n, err := dao.DataSubjectType.Ctx(ctx).Where("code", code).Count(); err != nil {
			return SubjectTypeSchema{}, err
		} else {
			duplicated = n
		}
		if duplicated > 0 {
			return SubjectTypeSchema{}, configError(fmt.Errorf("类型码「%s」已存在", code))
		}
		id = ids.New()
		if _, err := dao.DataSubjectType.Ctx(ctx).Data(do.DataSubjectType{
			Id: id, Code: code, Name: name, FieldsJson: mustJSON(cleaned), Status: 1, CreatedBy: actor.ID, UpdatedBy: actor.ID,
		}).Insert(); err != nil {
			return SubjectTypeSchema{}, err
		}
	}
	return SubjectTypeSchema{Type: code, Label: name, DefinitionID: id, Fields: cleaned}, nil
}

// guardTypeFieldRemoval 类型里去掉的字段如果还被映射引用来写作目标,先拒绝。
func guardTypeFieldRemoval(ctx context.Context, code string, previous, next []SubjectFieldSchema) error {
	kept := make(map[string]struct{}, len(next))
	for _, field := range next {
		kept[field.Key] = struct{}{}
	}
	var removed []string
	for _, field := range previous {
		if _, ok := kept[field.Key]; !ok {
			removed = append(removed, field.Key)
		}
	}
	if len(removed) == 0 {
		return nil
	}
	var mappings []entity.DataMapping
	if err := dao.DataMapping.Ctx(ctx).Fields("id, name, mapping_json").Where("target_subject_type", code).Scan(&mappings); err != nil {
		return err
	}
	for _, row := range mappings {
		var config MappingConfig
		if err := json.Unmarshal([]byte(row.MappingJson), &config); err != nil {
			continue
		}
		for _, key := range removed {
			used := false
			if _, ok := config.FieldMap[key]; ok {
				used = true
			}
			for _, strategy := range config.MatchStrategies {
				if _, ok := strategy.Match[key]; ok {
					used = true
				}
			}
			if used {
				return configError(fmt.Errorf("字段「%s」仍被数据映射「%s」使用，请先在映射里去掉再删", key, row.Name))
			}
		}
	}
	return nil
}

// DeleteSubjectType 只删空类型:类型下还有档案时拒绝,避免档案变成无类型的孤儿。
func DeleteSubjectType(ctx context.Context, actor Actor, id string) error {
	dataWrites.Lock()
	defer dataWrites.Unlock()
	var row entity.DataSubjectType
	if err := dao.DataSubjectType.Ctx(ctx).Where("id", id).Scan(&row); err != nil {
		return err
	}
	if row.Id == "" {
		return gerror.NewCode(consts.CodeNotFound, "主体类型不存在或不可访问")
	}
	used, err := dao.DataSubject.Ctx(ctx).Where("subject_type", row.Code).Count()
	if err != nil {
		return err
	}
	if used > 0 {
		return configError(fmt.Errorf("「%s」还有 %d 份档案，先删除档案再删类型", row.Name, used))
	}
	if _, err := dao.DataSubjectType.Ctx(ctx).Where("id", id).Delete(); err != nil {
		return err
	}
	return nil
}

func mustJSON(value any) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}
