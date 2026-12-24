package datasystem

import "fmt"

var subjectValueTypeLabels = map[string]string{
	"text":    "文本",
	"date":    "日期",
	"number":  "数字",
	"boolean": "布尔",
	"array":   "数组",
}

func subjectValueTypeLabel(valueType string) string {
	if label, ok := subjectValueTypeLabels[valueType]; ok {
		return label
	}
	return valueType
}

func subjectTypeFieldTypes(types []SubjectTypeSchema) map[string]map[string]string {
	result := make(map[string]map[string]string, len(types))
	for _, item := range types {
		fields := make(map[string]string, len(item.Fields))
		for _, field := range item.Fields {
			fields[field.Key] = field.Type
		}
		result[item.Type] = fields
	}
	return result
}

// validateMappingFieldTypes 在写入档案前把实际治理产出的值类型与主体类型字段定义对齐。
// 例如主体类型把字段声明为文本，而映射实际产出了 JSON 数组时，直接拒绝本次运行，
// 由用户去主体类型里修正字段类型，避免档案属性与字段定义长期不一致。
func validateMappingFieldTypes(pipeline Pipeline, mappings []Mapping, rows []GovernedRow, types []SubjectTypeSchema) error {
	schemas := make(map[string]map[string]SubjectFieldSchema, len(types))
	typeLabels := make(map[string]string, len(types))
	for _, item := range types {
		fields := make(map[string]SubjectFieldSchema, len(item.Fields))
		for _, field := range item.Fields {
			fields[field.Key] = field
		}
		schemas[item.Type] = fields
		typeLabels[item.Type] = item.Label
	}
	for _, mapping := range mappings {
		if err := validateSpatialMappingTargets(mapping.TargetSubjectType, mapping.Mapping, types); err != nil {
			return err
		}
		if mappingMode(mapping.Mapping) == mappingModeLink {
			continue
		}
		fields, ok := schemas[mapping.TargetSubjectType]
		if !ok || len(fields) == 0 {
			continue
		}
		keys := sortedRuleKeys(mapping.Mapping.FieldMap)
		for _, row := range rows {
			for _, key := range keys {
				field, ok := fields[key]
				if !ok {
					continue
				}
				fieldMap := mapping.Mapping.FieldMap[key]
				value, issueCode, _ := combineFieldValue(fieldMap.From, row, pipeline.Output, field.Type)
				if issueCode != "" || EmptyValue(value.Value) || value.Type == "" || field.Type == value.Type {
					continue
				}
				typeName := typeLabels[mapping.TargetSubjectType]
				if typeName == "" {
					typeName = mapping.TargetSubjectType
				}
				fieldName := field.Label
				if fieldName == "" {
					fieldName = key
				}
				mappingName := mapping.Name
				if mappingName == "" {
					mappingName = "映射"
				}
				return configError(fmt.Errorf(
					"主体类型「%s」的字段「%s」定义为%s，但映射「%s」第 %d 行实际产出%s；请先把主体类型里的该字段类型改为%s后再运行",
					typeName, fieldName, subjectValueTypeLabel(field.Type), mappingName, row.Row,
					subjectValueTypeLabel(value.Type), subjectValueTypeLabel(value.Type),
				))
			}
		}
	}
	return nil
}
