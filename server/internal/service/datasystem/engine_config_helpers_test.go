package datasystem

import (
	"strings"
	"testing"
)

// 校验链尾产出识别会排除后续步骤仍消费的中间键，并去重和跳过未知算子。
func TestTerminalOutputKeysExcludesConsumedOutputs(t *testing.T) {
	steps := []Step{
		{OperatorID: "trim", Inputs: map[string]string{"value": "src"}, Outputs: map[string]string{"value": "a"}},
		{OperatorID: "trim", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "b"}},
		{OperatorID: "trim", Inputs: map[string]string{"value": "src"}, Outputs: map[string]string{"value": "c"}},
		{OperatorID: "trim", Inputs: map[string]string{"value": "src"}, Outputs: map[string]string{"value": "c"}},
		{OperatorID: "unknown", Inputs: map[string]string{"value": "src"}, Outputs: map[string]string{"value": "d"}},
	}
	keys := terminalOutputKeys(steps)
	if len(keys) != 2 || keys[0] != "b" || keys[1] != "c" {
		t.Fatalf("链尾产出错误: %#v", keys)
	}
}

// 校验治理输出补全会把链尾产出按源字段中文名追加且不覆盖已声明字段。
func TestExpandPipelineOutputFieldsAddsTerminalFields(t *testing.T) {
	source := SourceConfig{Fields: []SourceField{{Key: "a", Label: "甲"}, {Key: "c", Label: "丙"}}}
	output := OutputSchema{Fields: []OutputField{{Key: "b", Label: "乙", Type: "number"}}}
	steps := []Step{
		{OperatorID: "trim", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "a"}},
		{OperatorID: "trim", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "b"}},
		{OperatorID: "trim", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "c"}},
	}
	expandPipelineOutputFields(source, steps, &output)
	if len(output.Fields) != 2 {
		t.Fatalf("应只追加未声明的链尾产出: %#v", output.Fields)
	}
	if output.Fields[0].Key != "b" || output.Fields[0].Type != "number" || output.Fields[0].Label != "乙" {
		t.Fatalf("已声明输出不应被改动: %+v", output.Fields[0])
	}
	if output.Fields[1].Key != "c" || output.Fields[1].Label != "丙" || output.Fields[1].Type != "text" {
		t.Fatalf("追加输出应沿用源字段中文名并默认文本类型: %+v", output.Fields[1])
	}

	// 源字段没有中文名时用业务键兜底。
	source.Fields[1].Label = ""
	output = OutputSchema{Fields: []OutputField{{Key: "b", Type: "text"}}}
	expandPipelineOutputFields(source, steps, &output)
	if len(output.Fields) != 2 || output.Fields[1].Label != "c" {
		t.Fatalf("没有源中文名应回退业务键: %+v", output.Fields)
	}
}

// 校验映射方式、未匹配处理、写入方式与存在方式的组合约束。
func TestValidateMappingModesAndPresenceOptions(t *testing.T) {
	output := OutputSchema{Fields: []OutputField{{Key: "code", Type: "text"}, {Key: "name", Type: "text"}}}
	valid := func() MappingConfig {
		return MappingConfig{
			MatchStrategies: []MatchStrategy{{Key: "按编号", Match: map[string]string{"编号": "code"}}},
			FieldMap:        map[string]FieldMap{"姓名": {From: []string{"name"}}},
		}
	}
	if err := ValidateMapping(output, valid()); err != nil {
		t.Fatalf("合法复制映射不应报错: %v", err)
	}
	cases := []struct {
		name string
		edit func(*MappingConfig)
		want string
	}{
		{"未知映射方式", func(c *MappingConfig) { c.Mode = "sync" }, "映射方式无效"},
		{"仅关联缺查找策略", func(c *MappingConfig) { c.Mode = mappingModeLink; c.MatchStrategies = nil; c.FieldMap = nil }, "至少要配置一个查找策略"},
		{"仅关联带写入属性", func(c *MappingConfig) { c.Mode = mappingModeLink }, "仅关联记录不写入字段"},
		{"仅关联不能新建", func(c *MappingConfig) { c.Mode = mappingModeLink; c.FieldMap = nil; c.OnMissing = "create" }, "仅关联记录只能跳过未匹配的行"},
		{"复制缺查找策略", func(c *MappingConfig) { c.MatchStrategies = nil }, "至少配置一个查找策略"},
		{"复制缺写入属性", func(c *MappingConfig) { c.FieldMap = nil }, "至少配置一个查找策略及一个写入属性"},
		{"非法未匹配处理", func(c *MappingConfig) { c.OnMissing = "keep" }, "未匹配时的处理方式无效"},
		{"非法写入方式", func(c *MappingConfig) {
			c.FieldMap["姓名"] = FieldMap{From: []string{"name"}, WriteMode: "upsert"}
		}, "写入方式无效"},
		{"非法存在方式", func(c *MappingConfig) {
			c.FieldMap["姓名"] = FieldMap{From: []string{"name"}, Presence: "always"}
		}, "存在方式无效"},
		{"重复查找策略名", func(c *MappingConfig) {
			c.MatchStrategies = append(c.MatchStrategies, MatchStrategy{Key: "按编号", Match: map[string]string{"编号": "name"}})
		}, "查找策略名称不能重复"},
		{"策略引用无效输出", func(c *MappingConfig) {
			c.MatchStrategies[0].Match["编号"] = "missing"
		}, "引用的治理字段无效"},
		{"保留属性键", func(c *MappingConfig) {
			c.FieldMap = map[string]FieldMap{subjectNameHistoryKey: {From: []string{"name"}}}
		}, "写入属性「subjectName」引用的治理字段无效"},
	}
	for _, item := range cases {
		config := valid()
		item.edit(&config)
		err := ValidateMapping(output, config)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Errorf("%s: 期望包含 %q，得到 %v", item.name, item.want, err)
		}
	}

	legacy := valid()
	legacy.FieldMap["姓名"] = FieldMap{From: []string{"name"}, WriteMode: writeModeCreateMissing}
	if err := ValidateMapping(output, legacy); err != nil {
		t.Fatalf("旧 create_missing 写入方式应兼容通过: %v", err)
	}
}

// 校验同一算子两个输出槽绑定同一业务键会被步骤校验拒绝。
func TestValidateGovernanceStepRejectsDuplicateOutput(t *testing.T) {
	split, found := FindOperator("split_contact")
	if !found {
		t.Fatal("缺少 split_contact 算子")
	}
	if err := validateGovernanceStep(Step{Outputs: map[string]string{"name": "x", "phone": "x"}}, split); err == nil || !strings.Contains(err.Error(), "输出「x」重复") {
		t.Fatalf("重复输出应被拒绝: %v", err)
	}
	if err := validateGovernanceStep(Step{Outputs: map[string]string{"name": "x", "phone": "y"}}, split); err != nil {
		t.Fatalf("不同输出应通过: %v", err)
	}
	if err := validateGovernanceStep(Step{Outputs: map[string]string{"name": "x"}}, split); err != nil {
		t.Fatalf("多输出算子只绑定一个槽也应通过: %v", err)
	}
	if !stepUsesInput(Step{Inputs: map[string]string{"value": "a"}}, "a") || stepUsesInput(Step{Inputs: map[string]string{"value": "a"}}, "b") {
		t.Fatal("stepUsesInput 判断错误")
	}
}

// 校验映射方式默认值、旧存在方式折算以及规则键合法性。
func TestMappingModePresenceAndRuleKeys(t *testing.T) {
	if mappingMode(MappingConfig{}) != mappingModeCopy || mappingMode(MappingConfig{Mode: " copy "}) != mappingModeCopy {
		t.Fatal("空或空白映射方式应视为复制")
	}
	if mappingMode(MappingConfig{Mode: mappingModeLink}) != mappingModeLink || mappingMode(MappingConfig{Mode: "custom"}) != "custom" {
		t.Fatal("映射方式应去除空白后返回")
	}
	legacy := FieldMap{WriteMode: writeModeCreateMissing, Presence: presenceExisting}
	normalizePresence(&legacy)
	if legacy.WriteMode != writeModeUpdate || legacy.Presence != presenceMissing {
		t.Fatalf("旧 create_missing 应折算为更新且仅缺失: %+v", legacy)
	}
	current := FieldMap{WriteMode: writeModeFillEmpty, Presence: presenceExisting}
	normalizePresence(&current)
	if current.WriteMode != writeModeFillEmpty || current.Presence != presenceExisting {
		t.Fatalf("非旧配置不应改动: %+v", current)
	}
	if !validRuleKey("业务键") || validRuleKey("") || validRuleKey(" 业务键") || validRuleKey("业务键 ") {
		t.Fatal("规则键应非空且不含首尾空格")
	}
	if validAttributeRuleKey(subjectNameHistoryKey) || validAttributeRuleKey(" name") || !validAttributeRuleKey("name") {
		t.Fatal("属性规则键应拒绝保留名与首尾空格")
	}
}

// 校验同步窗口分钟数允许 0、下限与上限，拒绝越界值。
func TestValidateWindowMinutesBounds(t *testing.T) {
	for _, minutes := range []int{0, minWindowMinutes, maxWindowMinutes} {
		if err := validateWindowMinutes(minutes); err != nil {
			t.Fatalf("%d 分钟应合法: %v", minutes, err)
		}
	}
	for _, minutes := range []int{-1, minWindowMinutes - 1, maxWindowMinutes + 1} {
		if err := validateWindowMinutes(minutes); err == nil || !strings.Contains(err.Error(), "同步窗口") {
			t.Fatalf("%d 分钟应越界报错，得到 %v", minutes, err)
		}
	}
}
