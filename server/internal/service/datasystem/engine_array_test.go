package datasystem

import (
	"encoding/json"
	"testing"
)

func TestGovernSourceRowKeepsSingleOutputArray(t *testing.T) {
	raw := map[string]sourceCell{
		"地址": newSourceCell(`[" 甲路1号 ","乙路2号"]`, `[" 甲路1号 ","乙路2号"]`, "地址"),
	}
	steps := []Step{{
		OperatorID: "trim",
		Inputs:     map[string]string{"value": "地址"},
		Outputs:    map[string]string{"value": "地址"},
	}}
	row, issues := governSourceRow(1, raw, []SourceField{{Key: "地址", Label: "地址"}}, steps, []OutputField{{Key: "地址", Type: "text"}})
	if len(issues) != 0 {
		t.Fatalf("issues=%+v", issues)
	}
	if got := string(row.Values["地址"].Value); got != `["甲路1号","乙路2号"]` {
		t.Fatalf("数组输出 = %s", got)
	}
}

func TestGovernSourceRowMapsMultiOutputOperatorElementwise(t *testing.T) {
	raw := map[string]sourceCell{
		"联系人": newSourceCell(`["张三 13800138000","李四 13900139000"]`, `["张三 13800138000","李四 13900139000"]`, "联系人"),
	}
	steps := []Step{{
		OperatorID: "split_contact",
		Inputs:     map[string]string{"value": "联系人"},
		Outputs:    map[string]string{"name": "姓名", "phone": "手机号"},
	}}
	row, issues := governSourceRow(1, raw, []SourceField{{Key: "联系人", Label: "联系人"}}, steps, []OutputField{
		{Key: "姓名", Type: "text"},
		{Key: "手机号", Type: "text"},
	})
	if len(issues) != 0 {
		t.Fatalf("issues=%+v", issues)
	}
	if got := string(row.Values["姓名"].Value); got != `["张三","李四"]` {
		t.Fatalf("姓名数组 = %s", got)
	}
	if got := string(row.Values["手机号"].Value); got != `["13800138000","13900139000"]` {
		t.Fatalf("手机号数组 = %s", got)
	}
}

func TestGovernSourceRowLeavesScalarInputAlone(t *testing.T) {
	raw := map[string]sourceCell{
		"姓名": newSourceCell(" 张三 ", " 张三 ", "姓名"),
	}
	steps := []Step{{
		OperatorID: "trim",
		Inputs:     map[string]string{"value": "姓名"},
		Outputs:    map[string]string{"value": "姓名"},
	}}
	row, issues := governSourceRow(1, raw, []SourceField{{Key: "姓名", Label: "姓名"}}, steps, []OutputField{{Key: "姓名", Type: "text"}})
	if len(issues) != 0 || string(row.Values["姓名"].Value) != `"张三"` {
		t.Fatalf("标量输出 = %+v issues=%+v", row.Values["姓名"], issues)
	}
}

func TestGovernSourceRowEmptyArrayStaysArray(t *testing.T) {
	raw := map[string]sourceCell{
		"姓名": newSourceCell(`[]`, `[]`, "姓名"),
	}
	steps := []Step{{
		OperatorID: "trim",
		Inputs:     map[string]string{"value": "姓名"},
		Outputs:    map[string]string{"value": "姓名"},
	}}
	row, issues := governSourceRow(1, raw, []SourceField{{Key: "姓名", Label: "姓名"}}, steps, []OutputField{{Key: "姓名", Type: "text"}})
	if len(issues) != 0 || string(row.Values["姓名"].Value) != `[]` {
		t.Fatalf("空数组输出 = %+v issues=%+v", row.Values["姓名"], issues)
	}
}

func TestParseArrayValue(t *testing.T) {
	value, err := ParseValue("array", `["甲","乙"]`)
	if err != nil || string(value) != `["甲","乙"]` {
		t.Fatalf("value=%s err=%v", value, err)
	}
	if _, err = ParseValue("array", `"甲"`); err == nil {
		t.Fatal("标量不应被接受为数组")
	}
}

func TestValidatePipelineAllowsMultiOutputOperatorAtTail(t *testing.T) {
	address, found := FindOperator("normalize_address")
	if !found {
		t.Fatal("缺少地址标准化算子")
	}
	outputs := make(map[string]string, len(address.Outputs))
	fields := make([]OutputField, 0, len(address.Outputs))
	for _, slot := range address.Outputs {
		key := "out_" + slot.Key
		outputs[slot.Key] = key
		fields = append(fields, OutputField{Key: key, Type: "text"})
	}
	config := SourceConfig{Fields: []SourceField{{Key: "地址", Label: "地址"}}}
	steps := []Step{
		{OperatorID: "normalize_text", Inputs: map[string]string{"value": "地址"}, Outputs: map[string]string{"value": "地址__chain_1"}},
		{OperatorID: "normalize_address", Inputs: map[string]string{"value": "地址__chain_1"}, Outputs: outputs},
	}
	if err := ValidatePipeline(config, steps, OutputSchema{Fields: fields}); err != nil {
		t.Fatalf("多输出算子放在链尾应通过校验: %v", err)
	}
}

func TestValidatePipelineAllowsSubsetOfMultiOutputs(t *testing.T) {
	config := SourceConfig{Fields: []SourceField{{Key: "地址", Label: "地址"}}}
	steps := []Step{
		{OperatorID: "normalize_text", Inputs: map[string]string{"value": "地址"}, Outputs: map[string]string{"value": "地址__chain_1"}},
		{
			OperatorID: "normalize_address",
			Inputs:     map[string]string{"value": "地址__chain_1"},
			Outputs:    map[string]string{"std": "标准地址", "district": "区县"},
		},
	}
	output := OutputSchema{Fields: []OutputField{{Key: "标准地址", Type: "text"}, {Key: "区县", Type: "text"}}}
	if err := ValidatePipeline(config, steps, output); err != nil {
		t.Fatalf("只保留部分输出槽应通过校验: %v", err)
	}
}

func TestGovernSourceRowOnlyWritesSelectedOutputSlot(t *testing.T) {
	raw := map[string]sourceCell{
		"联系人": newSourceCell("张三 13800138000", "张三 13800138000", "联系人"),
	}
	steps := []Step{{
		OperatorID: "split_contact",
		Inputs:     map[string]string{"value": "联系人"},
		Outputs:    map[string]string{"name": "姓名"},
	}}
	row, issues := governSourceRow(1, raw, []SourceField{{Key: "联系人", Label: "联系人"}}, steps, []OutputField{{Key: "姓名", Type: "text"}})
	if len(issues) != 0 || string(row.Values["姓名"].Value) != `"张三"` {
		t.Fatalf("选中槽输出 = %+v issues=%+v", row.Values, issues)
	}
	if _, exists := row.Values["手机号"]; exists {
		t.Fatal("未选中的输出槽不应写入")
	}
}

func TestValidatePipelineAllowsInPlaceChainWriteBack(t *testing.T) {
	config := SourceConfig{Fields: []SourceField{{Key: "jiedao", Label: "街镇"}}}
	steps := []Step{
		{OperatorID: "normalize_text", Group: "g", Inputs: map[string]string{"value": "jiedao"}, Outputs: map[string]string{"value": "jiedao__chain_1"}},
		{OperatorID: "normalize_street", Group: "g", Inputs: map[string]string{"value": "jiedao__chain_1"}, Outputs: map[string]string{"value": "jiedao"}},
	}
	output := OutputSchema{Fields: []OutputField{{Key: "jiedao", Type: "text"}}}
	if err := ValidatePipeline(config, steps, output); err != nil {
		t.Fatalf("原地链写回源字段应通过校验: %v", err)
	}
}

func TestGovernSourceRowKeepsBadValueAsRowIssue(t *testing.T) {
	raw := map[string]sourceCell{
		"手机号": newSourceCell("12345", "12345", "手机号"),
		"姓名":  newSourceCell("张三", "张三", "姓名"),
	}
	steps := []Step{{
		OperatorID: "normalize_mobile",
		Inputs:     map[string]string{"value": "手机号"},
		Outputs:    map[string]string{"value": "手机号"},
	}}
	row, issues := governSourceRow(1, raw, []SourceField{{Key: "手机号"}, {Key: "姓名"}}, steps, []OutputField{
		{Key: "手机号", Type: "text"},
		{Key: "姓名", Type: "text"},
	})
	if len(issues) != 1 || issues[0].Code != "invalid_input" || issues[0].Blocking {
		t.Fatalf("坏号码应只记行级问题: %+v", issues)
	}
	if string(row.Values["姓名"].Value) != `"张三"` {
		t.Fatalf("同行的其他字段仍要写入: %+v", row.Values)
	}
}

func TestValidatePipelineAllowsUndeclaredStepOutputs(t *testing.T) {
	config := SourceConfig{Fields: []SourceField{{Key: "description"}, {Key: "streetname"}}}
	steps := []Step{
		{OperatorID: "normalize_text", Inputs: map[string]string{"value": "description"}, Outputs: map[string]string{"value": "description"}},
		{OperatorID: "normalize_text", Inputs: map[string]string{"value": "streetname"}, Outputs: map[string]string{"value": "streetname"}},
	}
	output := OutputSchema{Fields: []OutputField{{Key: "streetname", Type: "text"}}}
	if err := ValidatePipeline(config, steps, output); err != nil {
		t.Fatalf("只选部分字段作为治理输出时应允许保存, err=%v", err)
	}
}

func TestMappingSubjectFieldsCopiesBusinessKeyAndLabel(t *testing.T) {
	output := OutputSchema{Fields: []OutputField{
		{Key: "description", Label: "投诉内容", Type: "text"},
		{Key: "contactinfo", Label: "投诉人手机号", Type: "text"},
	}}
	mapping := MappingConfig{
		FieldMap: map[string]FieldMap{
			"description":    {From: []string{"description"}},
			"shou_ji_hao_ma": {From: []string{"contactinfo"}},
		},
		MatchStrategies: []MatchStrategy{{Key: "策略1", Match: map[string]string{"shou_ji_hao_ma": "contactinfo"}}},
	}
	fields := mappingSubjectFields(output, mapping)
	if len(fields) != 2 {
		t.Fatalf("fields=%+v", fields)
	}
	byKey := map[string]SubjectFieldSchema{}
	for _, field := range fields {
		byKey[field.Key] = field
	}
	if byKey["description"].Label != "投诉内容" || !byKey["description"].Fixed {
		t.Fatalf("description=%+v", byKey["description"])
	}
	if byKey["shou_ji_hao_ma"].Label != "投诉人手机号" {
		t.Fatalf("shou_ji_hao_ma=%+v", byKey["shou_ji_hao_ma"])
	}
}

func TestMatchStrategyArrayScalarOperators(t *testing.T) {
	cases := []struct {
		name         string
		subjectValue string
		subjectType  string
		rowValue     string
		rowType      string
		wantMatched  bool
	}{
		{"数组归属", `"138"`, "text", `["138","139"]`, "array", true},
		{"数组包含", `["138","139"]`, "array", `"138"`, "text", true},
		{"数组无交集", `["a","b"]`, "array", `["c","d"]`, "array", false},
		{"数组任意相等", `["a","b"]`, "array", `["b","c"]`, "array", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			subject := Subject{ID: "s1", SubjectType: "people", Status: 1, Attrs: map[string]Attribute{
				"phones": {Type: tc.subjectType, Value: json.RawMessage(tc.subjectValue)},
			}}
			mapping := Mapping{ID: "m1", TargetSubjectType: "people", Mapping: MappingConfig{
				MatchStrategies: []MatchStrategy{{Key: "手机", Match: map[string]string{"phones": "phone"}}},
			}}
			rows := []GovernedRow{{Row: 2, Values: map[string]GovernedValue{
				"phone": {Type: tc.rowType, Value: json.RawMessage(tc.rowValue)},
			}}}
			_, _, matched := ComputePreview("x.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, []Subject{subject}, rows)
			if (len(matched) == 1) != tc.wantMatched {
				t.Fatalf("matched=%v, want %v", matched, tc.wantMatched)
			}
		})
	}
}
