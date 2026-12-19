package datasystem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

// 主体类型的名字与字段结构现在有独立的表(data_subject_type)。
// data_subject.subject_type 仍存类型码,类型定义只解释这个码。
var subjectValueTypes = map[string]struct{}{"text": {}, "date": {}, "number": {}, "boolean": {}, "array": {}}

// ListSubjectTypes 读类型定义。类型是档案的容器,独立创建,不从档案反推。
func ListSubjectTypes(ctx context.Context) ([]SubjectTypeSchema, error) {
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
			Type: row.Code, Label: row.Name, ID: row.Id, Fields: fields,
		})
	}
	return results, nil
}

// normalizeSubjectFields 校验并清洗字段定义;类型编辑器与档案编辑器共用。
func normalizeSubjectFields(fields []SubjectFieldSchema) ([]SubjectFieldSchema, error) {
	seen := map[string]struct{}{}
	cleaned := make([]SubjectFieldSchema, 0, len(fields))
	for _, field := range fields {
		key := strings.TrimSpace(field.Key)
		label := strings.TrimSpace(field.Label)
		if !validSubjectFieldKey(key) {
			return nil, configError(fmt.Errorf("字段「%s」缺少有效业务键(长度不超过 128 且不含控制字符)", label))
		}
		if _, ok := seen[key]; ok {
			return nil, configError(fmt.Errorf("字段「%s」重复", label))
		}
		seen[key] = struct{}{}
		if _, ok := subjectValueTypes[field.Type]; !ok {
			return nil, configError(fmt.Errorf("字段「%s」的类型无效", label))
		}
		cleaned = append(cleaned, SubjectFieldSchema{Key: key, Label: label, Type: field.Type, Fixed: field.Fixed, Masked: field.Masked})
	}
	return cleaned, nil
}

// SaveSubjectType 新建或修改类型定义;删字段时先确认没有映射还引用它。
func SaveSubjectType(ctx context.Context, actor Actor, id, code, name string, fields []SubjectFieldSchema) (SubjectTypeSchema, error) {
	code, name = strings.TrimSpace(code), strings.TrimSpace(name)
	if code == "" || name == "" || !subjectTypePattern.MatchString(code) {
		return SubjectTypeSchema{}, configError(errors.New("请填写类型名与类型码，类型码由字母、数字、下划线或连字符组成"))
	}
	cleaned, err := normalizeSubjectFields(fields)
	if err != nil {
		return SubjectTypeSchema{}, err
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
			var mappingCount int
			if mappingCount, err = dao.DataMapping.Ctx(ctx).Where("target_subject_type", previous.Code).Count(); err != nil {
				return SubjectTypeSchema{}, err
			}
			if mappingCount > 0 {
				return SubjectTypeSchema{}, configError(fmt.Errorf("主体类型「%s」仍被 %d 个数据映射使用，不能修改类型码", previous.Name, mappingCount))
			}
			var duplicated int
			if duplicated, err = dao.DataSubjectType.Ctx(ctx).Where("code", code).Count(); err != nil {
				return SubjectTypeSchema{}, err
			}
			if duplicated > 0 {
				return SubjectTypeSchema{}, configError(fmt.Errorf("类型码「%s」已存在", code))
			}
		}
		var previousFields []SubjectFieldSchema
		_ = json.Unmarshal([]byte(previous.FieldsJson), &previousFields)
		if err = guardTypeFieldRemoval(ctx, previous.Code, previousFields, cleaned); err != nil {
			return SubjectTypeSchema{}, err
		}
		_, err = dao.DataSubjectType.Ctx(ctx).Where("id", id).Data(do.DataSubjectType{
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
	return SubjectTypeSchema{Type: code, Label: name, ID: id, Fields: cleaned}, nil
}

// guardTypeFieldRemoval 类型里去掉的字段如果还被映射引用,先拒绝。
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
	return guardMappingFieldReferences(ctx, code, removed)
}

// applySubjectTypeFields 把档案编辑器里的字段结构写回类型定义;
// 删字段只影响字段定义,其他档案里的历史值保留为扩展字段。
func applySubjectTypeFields(ctx context.Context, tx gdb.TX, actorID, typeCode string, fields []SubjectFieldSchema) error {
	var row entity.DataSubjectType
	if err := dao.DataSubjectType.Ctx(ctx).TX(tx).Where("code", typeCode).Scan(&row); err != nil {
		return err
	}
	if row.Id == "" {
		return configError(fmt.Errorf("主体类型「%s」不存在", typeCode))
	}
	var previous []SubjectFieldSchema
	_ = json.Unmarshal([]byte(row.FieldsJson), &previous)
	if err := guardTypeFieldRemoval(ctx, typeCode, previous, fields); err != nil {
		return err
	}
	_, err := dao.DataSubjectType.Ctx(ctx).TX(tx).Where("id", row.Id).Data(do.DataSubjectType{
		FieldsJson: mustJSON(fields), UpdatedBy: actorID,
	}).Update()
	return err
}

// ensureSubjectTypeFields 把映射用到的业务键补进主体类型定义:
// 映射写入档案时,业务键和中文名要一起落到类型里,清单列和后续编辑才不会只剩英文键。
func ensureSubjectTypeFields(ctx context.Context, tx gdb.TX, actorID, typeCode string, additions []SubjectFieldSchema) error {
	if len(additions) == 0 {
		return nil
	}
	var row entity.DataSubjectType
	if err := dao.DataSubjectType.Ctx(ctx).TX(tx).Where("code", typeCode).Scan(&row); err != nil {
		return err
	}
	if row.Id == "" {
		return configError(fmt.Errorf("主体类型「%s」不存在", typeCode))
	}
	var fields []SubjectFieldSchema
	_ = json.Unmarshal([]byte(row.FieldsJson), &fields)
	existing := make(map[string]bool, len(fields))
	for _, field := range fields {
		existing[field.Key] = true
	}
	changed := false
	for _, field := range additions {
		if existing[field.Key] {
			continue
		}
		fields = append(fields, field)
		existing[field.Key] = true
		changed = true
	}
	if !changed {
		return nil
	}
	cleaned, err := normalizeSubjectFields(fields)
	if err != nil {
		return err
	}
	return applySubjectTypeFields(ctx, tx, actorID, typeCode, cleaned)
}

// DeleteSubjectType 删除主体类型:有档案或被数据映射引用时拒绝,管理员可选择级联删除。
func DeleteSubjectType(ctx context.Context, actor Actor, id string, opts DeleteOptions) error {
	if err := validateDeleteOptions(actor, opts); err != nil {
		return err
	}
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
	mappingCount, err := dao.DataMapping.Ctx(ctx).Where("target_subject_type", row.Code).Count()
	if err != nil {
		return err
	}
	if (used > 0 || mappingCount > 0) && !canCascadeDelete(opts) {
		if used > 0 && mappingCount > 0 {
			return gerror.NewCodef(consts.CodeConflict, "「%s」还有 %d 份档案、%d 个数据映射在使用，请先处理", row.Name, used, mappingCount)
		}
		if used > 0 {
			return gerror.NewCodef(consts.CodeConflict, "「%s」还有 %d 份档案，先删除档案再删类型", row.Name, used)
		}
		return gerror.NewCodef(consts.CodeConflict, "「%s」仍被 %d 个数据映射引用，请先调整映射", row.Name, mappingCount)
	}
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if canCascadeDelete(opts) {
			var subjectRows []entity.DataSubject
			if err := dao.DataSubject.Ctx(ctx).Where("subject_type", row.Code).Fields("id").Scan(&subjectRows); err != nil {
				return err
			}
			subjectIDs := make([]string, 0, len(subjectRows))
			for _, item := range subjectRows {
				subjectIDs = append(subjectIDs, item.Id)
			}
			var mappingRows []entity.DataMapping
			if err := dao.DataMapping.Ctx(ctx).Where("target_subject_type", row.Code).Fields("id, pipeline_id").Scan(&mappingRows); err != nil {
				return err
			}
			mappingIDs := make([]string, 0, len(mappingRows))
			pipelineSet := map[string]bool{}
			for _, item := range mappingRows {
				mappingIDs = append(mappingIDs, item.Id)
				if item.PipelineId != "" {
					pipelineSet[item.PipelineId] = true
				}
			}
			if len(subjectIDs) > 0 || len(mappingIDs) > 0 {
				linkModel := dao.DataSubjectLink.Ctx(ctx).TX(tx)
				if len(subjectIDs) > 0 {
					if _, err = linkModel.WhereIn("subject_id", subjectIDs).Unscoped().Delete(); err != nil {
						return err
					}
				}
				if len(mappingIDs) > 0 {
					if _, err = dao.DataSubjectLink.Ctx(ctx).TX(tx).WhereIn("mapping_id", mappingIDs).Unscoped().Delete(); err != nil {
						return err
					}
				}
			}
			if _, err = dao.DataSubject.Ctx(ctx).TX(tx).Where("subject_type", row.Code).Delete(); err != nil {
				return err
			}
			if _, err = dao.DataMapping.Ctx(ctx).TX(tx).Where("target_subject_type", row.Code).Delete(); err != nil {
				return err
			}
			// 档案删了以后要清对应源的同步指纹,否则源内容没变时下次同步会直接跳过。
			for pipelineID := range pipelineSet {
				var pipeline entity.DataPipeline
				if err := dao.DataPipeline.Ctx(ctx).Where("id", pipelineID).Fields("source_id").Scan(&pipeline); err != nil {
					return err
				}
				if pipeline.SourceId != "" {
					if _, err := dao.DataSource.Ctx(ctx).TX(tx).Where("id", pipeline.SourceId).Update(g.Map{"last_sync_hash": nil}); err != nil {
						return err
					}
				}
			}
		}
		_, err := dao.DataSubjectType.Ctx(ctx).TX(tx).Where("id", id).Delete()
		return err
	})
	return err
}

func mustJSON(value any) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}

// ListSubjectTypeExtensions 汇总类型下的扩展字段:不在固定字段里的键,按有值档案数排序。
func ListSubjectTypeExtensions(ctx context.Context, id string) ([]SubjectFieldUsage, error) {
	var row entity.DataSubjectType
	if err := dao.DataSubjectType.Ctx(ctx).Where("id", id).Scan(&row); err != nil {
		return nil, err
	}
	if row.Id == "" {
		return nil, gerror.NewCode(consts.CodeNotFound, "主体类型不存在或不可访问")
	}
	var fixed []SubjectFieldSchema
	_ = json.Unmarshal([]byte(row.FieldsJson), &fixed)
	isFixed := make(map[string]struct{}, len(fixed))
	for _, field := range fixed {
		isFixed[field.Key] = struct{}{}
	}
	var subjects []entity.DataSubject
	if err := dao.DataSubject.Ctx(ctx).
		Fields("attrs_json").
		Where("subject_type", row.Code).
		Scan(&subjects); err != nil {
		return nil, err
	}
	total := len(subjects)
	index := map[string]*SubjectFieldUsage{}
	for _, subject := range subjects {
		var attrs map[string]Attribute
		if err := json.Unmarshal([]byte(subject.AttrsJson), &attrs); err != nil {
			continue
		}
		for key, attr := range attrs {
			if _, ok := isFixed[key]; ok {
				continue
			}
			usage, ok := index[key]
			if !ok {
				usage = &SubjectFieldUsage{SubjectFieldSchema: SubjectFieldSchema{Key: key, Label: attr.Label, Type: attr.Type}, Total: total}
				index[key] = usage
			}
			if !EmptyValue(attr.Value) {
				usage.Count++
			}
		}
	}
	result := make([]SubjectFieldUsage, 0, len(index))
	for _, usage := range index {
		result = append(result, *usage)
	}
	sort.Slice(result, func(a, b int) bool {
		if result[a].Count != result[b].Count {
			return result[a].Count > result[b].Count
		}
		return result[a].Key < result[b].Key
	})
	return result, nil
}
