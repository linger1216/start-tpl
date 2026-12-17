package datasystem

import (
	"encoding/json"
	"testing"
)

func TestFieldMapUnmarshalAcceptsLegacyStringAndArray(t *testing.T) {
	var legacy FieldMap
	if err := json.Unmarshal([]byte(`{"from":"a","writeMode":"fill_empty"}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if len(legacy.From) != 1 || legacy.From[0] != "a" || legacy.WriteMode != "fill_empty" {
		t.Fatalf("legacy=%+v", legacy)
	}
	var list FieldMap
	if err := json.Unmarshal([]byte(`{"from":["a","b"]}`), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.From) != 2 || list.From[0] != "a" || list.From[1] != "b" {
		t.Fatalf("list=%+v", list)
	}
	encoded, err := json.Marshal(list)
	if err != nil || string(encoded) != `{"from":["a","b"]}` {
		t.Fatalf("encoded=%s err=%v", encoded, err)
	}
}

func TestValidateMappingAcceptsMultipleSourcesAndRejectsDuplicates(t *testing.T) {
	output := OutputSchema{Fields: []OutputField{
		{Key: "a", Label: "A", Type: "text"},
		{Key: "b", Label: "B", Type: "number"},
	}}
	valid := MappingConfig{
		MatchStrategies: []MatchStrategy{{Key: "A", Match: map[string]string{"code": "a"}}},
		FieldMap:        map[string]FieldMap{"title": {From: []string{"a", "b"}}},
	}
	if err := ValidateMapping(output, valid); err != nil {
		t.Fatal(err)
	}
	duplicate := valid
	duplicate.FieldMap = map[string]FieldMap{"title": {From: []string{"a", "a"}}}
	if err := ValidateMapping(output, duplicate); err == nil {
		t.Fatal("duplicate source fields should be rejected")
	}
	empty := valid
	empty.FieldMap = map[string]FieldMap{"title": {From: []string{}}}
	if err := ValidateMapping(output, empty); err == nil {
		t.Fatal("empty source list should be rejected")
	}
	missing := valid
	missing.FieldMap = map[string]FieldMap{"title": {From: []string{"a", "missing"}}}
	if err := ValidateMapping(output, missing); err == nil {
		t.Fatal("unknown source field should be rejected")
	}
}

func TestMappingSubjectFieldsInfersCombinedTypeAndLabel(t *testing.T) {
	output := OutputSchema{Fields: []OutputField{
		{Key: "a", Label: "金额A", Type: "number"},
		{Key: "b", Label: "金额B", Type: "number"},
		{Key: "c", Label: "备注", Type: "text"},
	}}
	fields := mappingSubjectFields(output, MappingConfig{
		FieldMap: map[string]FieldMap{
			"total": {From: []string{"a", "b"}},
			"note":  {From: []string{"a", "c"}},
		},
	})
	byKey := map[string]SubjectFieldSchema{}
	for _, field := range fields {
		byKey[field.Key] = field
	}
	if byKey["total"].Type != "number" || byKey["total"].Label != "金额A + 金额B" {
		t.Fatalf("total=%+v", byKey["total"])
	}
	if byKey["note"].Type != "text" || byKey["note"].Label != "金额A + 备注" {
		t.Fatalf("note=%+v", byKey["note"])
	}
}

func TestComputePreviewCombinesMultipleSourceFields(t *testing.T) {
	mapping := Mapping{
		ID: "m", TargetSubjectType: "house",
		Mapping: MappingConfig{
			MatchStrategies: []MatchStrategy{{Key: "code", Match: map[string]string{"code": "code"}}},
			FieldMap: map[string]FieldMap{
				"address": {From: []string{"province", "city"}},
				"total":   {From: []string{"amountA", "amountB"}},
			},
		},
	}
	subject := Subject{
		ID: "s", SubjectType: "house", Status: 1,
		Attrs: map[string]Attribute{
			"code":    {Type: "text", Value: json.RawMessage(`"H001"`)},
			"address": {Type: "text", Value: json.RawMessage(`"旧地址"`)},
			"total":   {Type: "number", Value: json.RawMessage(`0`)},
		},
	}
	row := GovernedRow{Row: 2, Values: map[string]GovernedValue{
		"code":     {Type: "text", Value: json.RawMessage(`"H001"`)},
		"province": {Type: "text", Value: json.RawMessage(`"上海市"`)},
		"city":     {Type: "text", Value: json.RawMessage(`"闵行区"`)},
		"amountA":  {Type: "number", Value: json.RawMessage(`2.5`)},
		"amountB":  {Type: "number", Value: json.RawMessage(`3`)},
	}}
	output := OutputSchema{Fields: []OutputField{
		{Key: "code", Type: "text"},
		{Key: "province", Type: "text"},
		{Key: "city", Type: "text"},
		{Key: "amountA", Type: "number"},
		{Key: "amountB", Type: "number"},
	}}
	changes, issues, _ := ComputePreview("房屋.xlsx", Source{}, Pipeline{Output: output}, []Mapping{mapping}, []Subject{subject}, []GovernedRow{row})
	if len(issues) != 0 {
		t.Fatalf("issues=%+v", issues)
	}
	byKey := map[string]Change{}
	for _, change := range changes {
		byKey[change.FieldKey] = change
	}
	if string(byKey["address"].Value) != `"上海市闵行区"` || byKey["address"].ValueType != "text" {
		t.Fatalf("address=%+v", byKey["address"])
	}
	if string(byKey["total"].Value) != "5.5" || byKey["total"].ValueType != "number" {
		t.Fatalf("total=%+v", byKey["total"])
	}
}

func TestCombineFieldValueSkipsEmptyAndRejectsNonNumeric(t *testing.T) {
	row := GovernedRow{Row: 2, Values: map[string]GovernedValue{
		"a": {Type: "number", Value: json.RawMessage(`4`)},
		"b": {Type: "number", Value: json.RawMessage(`"bad"`)},
		"c": {Type: "text", Value: json.RawMessage(`""`)},
	}}
	if _, code, _ := combineFieldValue([]string{"a", "c"}, row, OutputSchema{}, "number"); code != "" {
		t.Fatalf("empty text source should be skipped, code=%s", code)
	}
	if value, code, _ := combineFieldValue([]string{"a"}, row, OutputSchema{}, "number"); code != "" || string(value.Value) != "4" {
		t.Fatalf("value=%+v code=%s", value, code)
	}
	if _, code, _ := combineFieldValue([]string{"a", "b"}, row, OutputSchema{}, "number"); code != "invalid_input" {
		t.Fatalf("code=%s", code)
	}
	if _, code, _ := combineFieldValue([]string{"c"}, row, OutputSchema{}, "text"); code != "empty_input" {
		t.Fatalf("code=%s", code)
	}
}
