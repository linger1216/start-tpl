package datasystem

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"stacktpl/server/internal/consts"
)

// PreviewOperator 用几条样例输入跑一遍注册表里的算子,让用户直接看到输出效果。
// 样例按输入槽组织;不传则用算子自带样例。未知 ID 返回 400。
func PreviewOperator(id string, samples []map[string]string) ([]OperatorSample, error) {
	operator, found := FindOperator(id)
	if !found {
		return nil, gerror.NewCode(consts.CodeBadRequest, "未知的治理算子「"+id+"」")
	}
	if len(samples) == 0 {
		samples = operator.Samples
	}
	if len(samples) > 20 {
		samples = samples[:20]
	}
	results := make([]OperatorSample, 0, len(samples))
	for _, sample := range samples {
		item := OperatorSample{Inputs: sample, Outputs: map[string]string{}}
		slotInputs := make(map[string]string, len(operator.Inputs))
		for _, slot := range operator.Inputs {
			slotInputs[slot.Key] = strings.TrimSpace(sample[slot.Key])
		}
		outputs, err := operator.Run(slotInputs)
		if err != nil {
			item.Error = trimStepMessage(err.Error())
		}
		for _, slot := range operator.Outputs {
			item.Outputs[slot.Key] = outputs[slot.Key]
		}
		results = append(results, item)
	}
	return results, nil
}

// trimStepMessage 去掉治理步骤报错里的「字段「x」」前缀,让预览行只显示问题本身。
func trimStepMessage(message string) string {
	if index := strings.Index(message, "」"); strings.HasPrefix(message, "字段「") && index > 0 {
		return strings.TrimPrefix(message[index+len("」"):], "的")
	}
	return message
}
