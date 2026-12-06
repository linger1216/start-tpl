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
		if !available[step.Input] {
			return fmt.Errorf("第 %d 个治理步骤的输入「%s」不可用", index+1, step.Input)
		}
		if step.OperatorID == "" {
			return fmt.Errorf("第 %d 个治理步骤没有选择算子", index+1)
		}
		if err := validateGovernanceStep(step); err != nil {
			return fmt.Errorf("第 %d 个治理步骤：%w", index+1, err)
		}
		if step.Op == "split_contact" {
			available[step.Outputs.Name], available[step.Outputs.Phone] = true, true
			produced[step.Outputs.Name], produced[step.Outputs.Phone] = true, true
			continue
		}
		available[step.Output] = true
		produced[step.Output] = true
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

func validateGovernanceStep(step Step) error {
	switch step.Op {
	case "trim", "normalize_date":
		if !validRuleKey(step.Output) {
			return fmt.Errorf("请填写输出业务键，首尾不能有空格")
		}
		if step.Op == "normalize_date" {
			// 算子已校验过参数形态;这里兜底防止有人绕过算子直接写入步骤。
			if step.Params == nil || len(step.Params.Formats) == 0 {
				return fmt.Errorf("日期标准化缺少日期格式")
			}
			for _, format := range step.Params.Formats {
				if _, exists := dateLayouts[format]; !exists {
					return fmt.Errorf("不支持日期格式「%s」", format)
				}
			}
		}
	case "split_contact":
		if step.Outputs == nil || !validRuleKey(step.Outputs.Name) || !validRuleKey(step.Outputs.Phone) || step.Outputs.Name == step.Outputs.Phone {
			return fmt.Errorf("姓名和手机号需要两个不同的输出业务键")
		}
	default:
		return fmt.Errorf("未知治理操作「%s」", step.Op)
	}
	return nil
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
