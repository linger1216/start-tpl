package datasystem

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

const (
	maxSubjectFieldFilters = 20
	subjectFilterLimit     = 200
)

// ValidateSubjectFieldFilters 校验档案清单上人工选择的字段筛选。
func ValidateSubjectFieldFilters(filters []SubjectFieldFilter) error {
	if len(filters) > maxSubjectFieldFilters {
		return configError(fmt.Errorf("字段筛选最多 %d 个", maxSubjectFieldFilters))
	}
	for _, filter := range filters {
		if !validSubjectFieldKey(filter.Field) {
			return configError(errors.New("字段筛选缺少有效字段"))
		}
		if _, ok := subjectValueTypes[filter.Type]; !ok {
			return configError(fmt.Errorf("字段「%s」的筛选类型无效", filter.Field))
		}
		if filter.Value == "" {
			return configError(fmt.Errorf("字段「%s」的筛选缺少选项值", filter.Field))
		}
		if len(filter.Value) > 512 {
			return configError(fmt.Errorf("字段「%s」的筛选值过长", filter.Field))
		}
	}
	return nil
}

// subjectFieldFilterWhere 把一条字段筛选变成参数化的 JSON 查询条件。
func subjectFieldFilterWhere(filter SubjectFieldFilter) (string, []any) {
	path := subjectValueJSONPath(filter.Field)
	if filter.Type == "array" {
		if json.Valid([]byte(filter.Value)) {
			return "(JSON_CONTAINS(JSON_EXTRACT(attrs_json, ?), JSON_QUOTE(?)) OR JSON_CONTAINS(JSON_EXTRACT(attrs_json, ?), ?))",
				[]any{path, filter.Value, path, filter.Value}
		}
		return "JSON_CONTAINS(JSON_EXTRACT(attrs_json, ?), JSON_QUOTE(?))", []any{path, filter.Value}
	}
	return "JSON_UNQUOTE(JSON_EXTRACT(attrs_json, ?)) = ?", []any{path, filter.Value}
}

func subjectValueJSONPath(field string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(field)
	return `$."` + escaped + `".value`
}

// ListSubjectFilterFields 返回某类档案可筛选的字段:固定字段在前,扩展字段在后,
// 每个字段带上档案里实际出现过的选项值(按出现次数排序,最多 subjectFilterLimit 个)。
func ListSubjectFilterFields(ctx context.Context, subjectType string) ([]SubjectFilterField, error) {
	subjectType = strings.TrimSpace(subjectType)
	if subjectType == "" {
		return nil, configError(errors.New("请选择主体类型"))
	}
	var typeRow entity.DataSubjectType
	if err := dao.DataSubjectType.Ctx(ctx).Where("code", subjectType).Scan(&typeRow); err != nil {
		return nil, err
	}
	if typeRow.Id == "" {
		return nil, gerror.NewCode(consts.CodeNotFound, "主体类型不存在或不可访问")
	}
	var schemaFields []SubjectFieldSchema
	if typeRow.FieldsJson != "" {
		_ = json.Unmarshal([]byte(typeRow.FieldsJson), &schemaFields)
	}
	buckets := make([]*subjectFilterBucket, 0, len(schemaFields))
	byKey := make(map[string]*subjectFilterBucket, len(schemaFields))
	fixedCount := 0
	for _, field := range schemaFields {
		fieldType := field.Type
		if _, ok := subjectValueTypes[fieldType]; !ok {
			fieldType = "text"
		}
		bucket := &subjectFilterBucket{
			field:  SubjectFilterField{Key: field.Key, Label: field.Label, Type: fieldType, Masked: field.Masked, Values: []string{}},
			counts: map[string]int{},
		}
		buckets = append(buckets, bucket)
		byKey[field.Key] = bucket
		fixedCount++
	}

	var records []entity.DataSubject
	if err := dao.DataSubject.Ctx(ctx).Fields("attrs_json").
		Where("subject_type", subjectType).Where("status", 1).Scan(&records); err != nil {
		return nil, err
	}
	for _, record := range records {
		if record.AttrsJson == "" {
			continue
		}
		var attrs map[string]Attribute
		if err := json.Unmarshal([]byte(record.AttrsJson), &attrs); err != nil {
			continue
		}
		keys := make([]string, 0, len(attrs))
		for key := range attrs {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			attr := attrs[key]
			bucket := byKey[key]
			if bucket == nil {
				fieldType := attr.Type
				if _, ok := subjectValueTypes[fieldType]; !ok {
					fieldType = "text"
				}
				bucket = &subjectFilterBucket{
					field:  SubjectFilterField{Key: key, Label: attr.Label, Type: fieldType, Values: []string{}},
					counts: map[string]int{},
				}
				buckets = append(buckets, bucket)
				byKey[key] = bucket
			}
			for _, value := range subjectFilterTokens(bucket.field.Type, attr.Value) {
				bucket.counts[value]++
			}
		}
	}
	extensions := buckets[fixedCount:]
	slices.SortFunc(extensions, func(a, b *subjectFilterBucket) int {
		left, right := a.field.Label, b.field.Label
		if left == "" {
			left = a.field.Key
		}
		if right == "" {
			right = b.field.Key
		}
		if left != right {
			return strings.Compare(left, right)
		}
		return strings.Compare(a.field.Key, b.field.Key)
	})

	result := make([]SubjectFilterField, 0, len(buckets))
	for _, bucket := range buckets {
		if bucket.field.Type == "boolean" {
			for _, value := range []string{"true", "false"} {
				if _, ok := bucket.counts[value]; !ok {
					bucket.counts[value] = 0
				}
			}
		}
		type valueCount struct {
			value string
			count int
		}
		values := make([]valueCount, 0, len(bucket.counts))
		for value, count := range bucket.counts {
			values = append(values, valueCount{value: value, count: count})
		}
		slices.SortFunc(values, func(a, b valueCount) int {
			if a.count != b.count {
				return b.count - a.count
			}
			return strings.Compare(a.value, b.value)
		})
		if len(values) > subjectFilterLimit {
			values = values[:subjectFilterLimit]
		}
		field := bucket.field
		field.Values = make([]string, 0, len(values))
		for _, item := range values {
			field.Values = append(field.Values, item.value)
		}
		result = append(result, field)
	}
	return result, nil
}

type subjectFilterBucket struct {
	field  SubjectFilterField
	counts map[string]int
}

func subjectFilterTokens(fieldType string, raw json.RawMessage) []string {
	if fieldType == "array" {
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || trimmed[0] != '[' {
			return nil
		}
		var items []json.RawMessage
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil
		}
		values := make([]string, 0, len(items))
		for _, item := range items {
			if value := subjectFilterScalarToken(item); value != "" {
				values = append(values, value)
			}
		}
		return values
	}
	if value := subjectFilterScalarToken(raw); value != "" {
		return []string{value}
	}
	return nil
}

func subjectFilterScalarToken(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	switch trimmed[0] {
	case '{', '[':
		return ""
	case '"':
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil || strings.TrimSpace(value) == "" {
			return ""
		}
		return value
	}
	return string(trimmed)
}
