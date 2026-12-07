package datasystem

import (
	"fmt"
	"strings"

	"stacktpl/server/internal/library/xlsx"
)

func ValidateSource(config SourceConfig) error {
	if strings.TrimSpace(config.Sheet) == "" {
		return fmt.Errorf("请选择工作表")
	}
	if config.HeaderRow < 1 || config.DataStartRow <= config.HeaderRow || config.DataStartRow > xlsx.MaxRows {
		return fmt.Errorf("数据起始行应在表头之后，且不超过 %d 行", xlsx.MaxRows)
	}
	if len(config.Fields) == 0 || len(config.Fields) > xlsx.MaxColumns {
		return fmt.Errorf("请选择 1 至 %d 列作为有效字段", xlsx.MaxColumns)
	}
	keys := make(map[string]bool, len(config.Fields))
	headers := make(map[string]bool, len(config.Fields))
	for _, field := range config.Fields {
		header := strings.TrimSpace(field.Header)
		if !validRuleKey(field.Key) || header == "" {
			return fmt.Errorf("有效列必须填写表头及业务键，业务键首尾不能有空格")
		}
		if keys[field.Key] || headers[header] {
			return fmt.Errorf("业务键「%s」或表头「%s」重复", field.Key, header)
		}
		keys[field.Key] = true
		headers[header] = true
	}
	return nil
}

func ValidatePipeline(config SourceConfig, steps []Step, output OutputSchema) error {
	raw := make(map[string]bool, len(config.Fields))
	available := make(map[string]bool, len(config.Fields))
	for _, field := range config.Fields {
		raw[field.Key] = true
		available[field.Key] = true
	}
	produced := make(map[string]bool)
	for index, step := range steps {
		if step.OperatorID == "" {
			return fmt.Errorf("第 %d 个治理步骤没有选择算子", index+1)
		}
		operator, exists := FindOperator(step.OperatorID)
		if !exists {
			return fmt.Errorf("第 %d 个治理步骤引用了未知的治理算子「%s」", index+1, step.OperatorID)
		}
		if err := validateGovernanceStep(step, operator); err != nil {
			return fmt.Errorf("第 %d 个治理步骤：%w", index+1, err)
		}
		if err := ValidateOperatorParams(operator, step.Params); err != nil {
			return fmt.Errorf("第 %d 个治理步骤：%w", index+1, err)
		}
		for _, slot := range operator.Inputs {
			key, bound := step.Inputs[slot.Key]
			if !bound || !validRuleKey(key) {
				return fmt.Errorf("第 %d 个治理步骤缺少输入「%s」", index+1, slot.Label)
			}
			if !available[key] {
				return fmt.Errorf("第 %d 个治理步骤的输入「%s」不可用", index+1, key)
			}
		}
		for _, slot := range operator.Outputs {
			key, bound := step.Outputs[slot.Key]
			if !bound || !validRuleKey(key) {
				return fmt.Errorf("第 %d 个治理步骤缺少输出「%s」", index+1, slot.Label)
			}
			// 允许「原地修改」:输出键就是本步的某个输入键;否则不能与已有字段重名。
			if available[key] && !stepUsesInput(step, key) {
				return fmt.Errorf("第 %d 个治理步骤的输出「%s」与已有字段重名", index+1, key)
			}
			available[key] = true
			produced[key] = true
		}
	}
	if len(output.Fields) == 0 {
		return fmt.Errorf("请声明至少一个治理输出字段")
	}
	declared := make(map[string]bool, len(output.Fields))
	for _, field := range output.Fields {
		if !validRuleKey(field.Key) || declared[field.Key] {
			return fmt.Errorf("输出业务键「%s」为空、重复或含首尾空格", field.Key)
		}
		declared[field.Key] = true
		if !validValueType(field.Type) {
			return fmt.Errorf("输出「%s」的类型无效", field.Key)
		}
		if field.FromRaw != "" {
			if !raw[field.FromRaw] {
				return fmt.Errorf("输出「%s」引用了不存在的原始字段「%s」", field.Key, field.FromRaw)
			}
			continue
		}
		if !produced[field.Key] {
			return fmt.Errorf("输出「%s」需要关联治理步骤或选择原始字段", field.Key)
		}
	}
	return nil
}

func validateGovernanceStep(step Step, operator OperatorDef) error {
	seen := make(map[string]bool, len(operator.Outputs))
	for _, slot := range operator.Outputs {
		key := step.Outputs[slot.Key]
		if seen[key] {
			return fmt.Errorf("输出「%s」重复", key)
		}
		seen[key] = true
	}
	return nil
}

func stepUsesInput(step Step, key string) bool {
	for _, bound := range step.Inputs {
		if bound == key {
			return true
		}
	}
	return false
}

func ValidateMapping(output OutputSchema, mapping MappingConfig) error {
	fields := make(map[string]bool, len(output.Fields))
	for _, field := range output.Fields {
		fields[field.Key] = true
	}
	if len(mapping.MatchStrategies) == 0 || len(mapping.FieldMap) == 0 {
		return fmt.Errorf("至少配置一个查找策略及一个写入属性")
	}
	strategyKeys := make(map[string]bool, len(mapping.MatchStrategies))
	for index, strategy := range mapping.MatchStrategies {
		if !validRuleKey(strategy.Key) || strategyKeys[strategy.Key] || len(strategy.Match) == 0 {
			return fmt.Errorf("查找策略名称不能重复，每个策略至少需要一个条件")
		}
		if strategy.Primary && index != 0 {
			return fmt.Errorf("主查找策略需要排在首位")
		}
		strategyKeys[strategy.Key] = true
		for _, fieldKey := range sortedRuleKeys(strategy.Match) {
			if !validAttributeRuleKey(fieldKey) || !fields[strategy.Match[fieldKey]] {
				return fmt.Errorf("策略「%s」中属性「%s」引用的治理字段无效", strategy.Key, fieldKey)
			}
		}
	}
	for _, key := range sortedRuleKeys(mapping.FieldMap) {
		field := mapping.FieldMap[key]
		if !validAttributeRuleKey(key) || !fields[field.From] {
			return fmt.Errorf("写入属性「%s」引用的治理字段无效", key)
		}
		if field.WriteMode != "" && field.WriteMode != "update" && field.WriteMode != "fill_empty" {
			return fmt.Errorf("写入属性「%s」的写入方式无效", key)
		}
	}
	return nil
}

func validAttributeRuleKey(key string) bool {
	return key != subjectNameHistoryKey && validSubjectFieldKey(key)
}

func validRuleKey(key string) bool {
	return key != "" && strings.TrimSpace(key) == key
}
