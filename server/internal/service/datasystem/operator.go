package datasystem

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// 治理算子的操作类型。算子把「操作 + 参数」固化成可复用的规则模板,
// 治理步骤只负责绑定输入/输出字段并引用算子。
const (
	OperatorTrim          = "trim"
	OperatorNormalizeDate = "normalize_date"
	OperatorSplitContact  = "split_contact"
)

// OperatorOps 是所有支持的算子操作(前端下拉与服务端校验共用同一集合)。
var OperatorOps = []string{OperatorTrim, OperatorNormalizeDate, OperatorSplitContact}

// SplitOperator 判断算子是否产出两个字段(姓名 + 手机号),这决定步骤的输出绑定形态。
func SplitOperator(op string) bool { return op == OperatorSplitContact }

func validOperatorOp(op string) bool { return slices.Contains(OperatorOps, op) }

// ValidateOperator 校验算子本身:操作合法,且参数与该操作匹配。
// 日期标准化必须至少给出一种可识别的日期格式;其余操作不接受参数。
func ValidateOperator(op string, params StepParams) error {
	if !validOperatorOp(op) {
		return fmt.Errorf("未知的治理操作「%s」", op)
	}
	switch op {
	case OperatorNormalizeDate:
		if len(params.Formats) == 0 {
			return errors.New("日期标准化需要至少一种日期格式")
		}
		for _, format := range params.Formats {
			if _, exists := dateLayouts[strings.TrimSpace(format)]; !exists {
				return fmt.Errorf("不支持日期格式「%s」", format)
			}
		}
	default:
		if len(params.Formats) > 0 {
			return fmt.Errorf("「%s」不需要日期格式参数", op)
		}
	}
	return nil
}
