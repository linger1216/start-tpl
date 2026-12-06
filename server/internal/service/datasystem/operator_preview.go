package datasystem

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"stacktpl/server/internal/consts"
)

// PreviewOperator 用几条样例输入跑一遍算子,让用户直接看到输出效果。
// 样例由前端传入(或给默认样例);这里只做纯函数式的治理,不碰任何配置。
func PreviewOperator(operator Operator, samples []string) ([]OperatorSample, error) {
	if err := ValidateOperator(operator.Op, operator.Params); err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	if len(samples) == 0 {
		samples = defaultOperatorSamples(operator.Op)
	}
	if len(samples) > 20 {
		samples = samples[:20]
	}
	params := operator.Params
	results := make([]OperatorSample, 0, len(samples))
	for _, raw := range samples {
		item := OperatorSample{Input: raw, Outputs: map[string]string{}}
		values := map[string]sourceCell{"input": {text: raw, raw: raw, header: "输入"}}
		step := Step{Op: operator.Op, Input: "input", Output: "output"}
		if operator.Op == OperatorSplitContact {
			step.Output = ""
			step.Outputs = &SplitOutputs{Name: "name", Phone: "phone"}
		}
		step.Params = &params
		if err := governStep(values, step); err != nil {
			item.Error = trimStepMessage(err.Error())
		}
		switch operator.Op {
		case OperatorSplitContact:
			item.Outputs["姓名"] = values["name"].text
			item.Outputs["手机号"] = values["phone"].text
		default:
			item.Outputs["输出"] = values["output"].text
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

// defaultOperatorSamples 给每类算子一组有代表性的样例,预览可以直接点开看。
func defaultOperatorSamples(op string) []string {
	switch op {
	case OperatorTrim:
		return []string{" 张三 ", "  H-001  ", "12号A"}
	case OperatorNormalizeDate:
		return []string{"05/12/2026", "2026-12-05", "2026年1月2日", "不是日期"}
	case OperatorSplitContact:
		return []string{"张三（19988232211）", "李四(138 0013 8000)", "缺少手机号"}
	default:
		return []string{""}
	}
}
