package datasystem

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateMappingFieldTypesRejectsArrayForTextField(t *testing.T) {
	pipeline := Pipeline{Output: OutputSchema{Fields: []OutputField{{Key: "addr", Label: "地址", Type: "text"}}}}
	mapping := Mapping{
		Name:              "小区建档",
		TargetSubjectType: "community",
		Mapping: MappingConfig{FieldMap: map[string]FieldMap{
			"address": {From: []string{"addr"}},
		}},
	}
	row := GovernedRow{
		Row: 2,
		Values: map[string]GovernedValue{
			"addr": {Type: "array", Value: json.RawMessage(`["甲路1号","乙路2号"]`)},
		},
	}
	types := []SubjectTypeSchema{{
		Type: "community", Label: "小区",
		Fields: []SubjectFieldSchema{{Key: "address", Label: "小区地址", Type: "text"}},
	}}
	err := validateMappingFieldTypes(pipeline, []Mapping{mapping}, []GovernedRow{row}, types)
	if err == nil {
		t.Fatal("文本字段收到数组时应拒绝运行")
	}
	for _, want := range []string{"小区", "小区地址", "文本", "数组", "第 2 行"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("错误提示缺少 %q: %v", want, err)
		}
	}
	types[0].Fields[0].Type = "array"
	if err = validateMappingFieldTypes(pipeline, []Mapping{mapping}, []GovernedRow{row}, types); err != nil {
		t.Fatalf("声明为数组后应通过: %v", err)
	}
}

func TestComputeMatchUsesSubjectSchemaForMultiSourceTarget(t *testing.T) {
	pipeline := Pipeline{Output: OutputSchema{Fields: []OutputField{
		{Key: "a", Label: "A", Type: "number"},
		{Key: "b", Label: "B", Type: "number"},
	}}}
	mapping := Mapping{
		Name: "多来源合并", TargetSubjectType: "community",
		Mapping: MappingConfig{
			OnMissing: "create",
			FieldMap: map[string]FieldMap{
				"total": {From: []string{"a", "b"}},
			},
		},
	}
	row := GovernedRow{Row: 2, Values: map[string]GovernedValue{
		"a": {Type: "number", Value: json.RawMessage("3")},
		"b": {Type: "number", Value: json.RawMessage("4")},
	}}
	types := []SubjectTypeSchema{{
		Type: "community", Label: "小区",
		Fields: []SubjectFieldSchema{{Key: "total", Label: "合计", Type: "text"}},
	}}
	if err := validateMappingFieldTypes(pipeline, []Mapping{mapping}, []GovernedRow{row}, types); err != nil {
		t.Fatalf("预检应与主体字段定义一致: %v", err)
	}
	changes, _, _, _ := computeMatch("x.xlsx", Source{}, pipeline, []Mapping{mapping}, nil, []GovernedRow{row}, subjectTypeFieldTypes(types))
	if len(changes) != 1 {
		t.Fatalf("changes=%+v", changes)
	}
	if string(changes[0].Value) != `"34"` || changes[0].ValueType != "text" {
		t.Fatalf("多来源应遵循主体字段的文本类型: value=%s type=%q", changes[0].Value, changes[0].ValueType)
	}
}
