package datasystem

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/araddon/dateparse"
)

// 数据算子是写在 Go 代码里的规则:输入槽 + 参数 → 输出槽。
// 新增算子只需在 buildOperators 里加一条,不用改 API、校验或前端分支。
// 参数在注册项里声明默认值,治理步骤可按需覆盖。

// dateTimeLayout 是「日期」类型与日期标准化算子共用的唯一格式。
const dateTimeLayout = "2006-01-02 15:04:05"

// 日期输入不维护格式清单:统一交给 dateparse 自动识别。
// 算子的「输入格式」参数仍然优先,用来解决 03/05/2024 这种月日歧义,见 dateParamLayouts。

// dateOutputLayouts 是「输出格式」参数到 Go 布局的映射;空值按完整日期时间。
var dateOutputLayouts = map[string]string{
	"年":           "2006",
	"年-月":         "2006-01",
	"年-月-日":       "2006-01-02",
	"年-月-日 时:分:秒": dateTimeLayout,
}

// dateParamTokens 是「输入格式」参数认识的中文占位符,按输入写法翻译成 Go 布局。
var dateParamTokens = []struct{ token, padded, plain string }{
	{"年", "2006", "2006"},
	{"月", "01", "1"},
	{"日", "02", "2"},
	{"时", "15", "15"},
	{"分", "04", "4"},
	{"秒", "05", "5"},
}

// dateParamLayouts 把「年-月-日」这类输入格式翻成 Go 布局,补零与不补零各一种。
func dateParamLayouts(format string) []string {
	padded, plain := format, format
	for _, item := range dateParamTokens {
		padded = strings.ReplaceAll(padded, item.token, item.padded)
		plain = strings.ReplaceAll(plain, item.token, item.plain)
	}
	if padded == plain {
		return []string{padded}
	}
	return []string{padded, plain}
}

// operatorList 是全部内置算子,按 ID 排序后只读使用。
var operatorList = buildOperators()

func buildOperators() []OperatorDef {
	defs := []OperatorDef{
		{
			ID:      "trim",
			Name:    "去除空格",
			Summary: "去掉文本首尾的空白,中间的空格保留;用于编码、姓名这类不该带首尾空格的字段。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "结果"}},
			Samples: []map[string]string{{"value": " 张三 "}},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": strings.TrimSpace(inputs["value"])}, nil
			},
		},
		{
			ID:      "clean_text",
			Name:    "去除脏字符",
			Summary: "去掉不可见字符、标点符号、常用脏字符和所有空白,只留下文字与数字。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "结果"}},
			Samples: []map[string]string{
				{"value": "张 三　"},
				{"value": "李四（13800138000）"},
				{"value": "A-001\t"},
			},
			Run: func(inputs, _ map[string]string) (map[string]string, error) {
				return map[string]string{"value": cleanText(inputs["value"])}, nil
			},
		},
		{
			ID:      "split_contact",
			Name:    "联系人拆分",
			Summary: "按分隔符把「姓名+分隔符+手机号」拆成两个字段;分隔符默认是空格。",
			Params: []OperatorParam{{
				Key: "separator", Label: "分隔符", Default: " ",
				Hint: "姓名与手机号之间的字符,例如空格、（、「,」",
			}},
			Inputs:  []OperatorSlot{{Key: "value", Label: "联系人"}},
			Outputs: []OperatorSlot{{Key: "name", Label: "姓名"}, {Key: "phone", Label: "手机号"}},
			Samples: []map[string]string{
				{"value": "张三 19988232211"},
				{"value": "李四（13800138000）"},
				{"value": "缺少手机号"},
			},
			Run: func(inputs, params map[string]string) (map[string]string, error) {
				value := strings.TrimSpace(inputs["value"])
				if value == "" {
					return map[string]string{}, nil
				}
				separator := params["separator"]
				name, phone := splitContact(value, separator)
				if phone == "" {
					return nil, fmt.Errorf("缺少分隔符「%s」后的手机号", separator)
				}
				return map[string]string{"name": name, "phone": phone}, nil
			},
		},
		{
			ID:      "normalize_date",
			Name:    "日期标准化",
			Summary: "把日期统一成 YYYY-MM-DD HH:MM:SS;只有日期没有时间的按 00:00:00 补齐。",
			Type:    "date",
			Params: []OperatorParam{{
				Key:     "format",
				Label:   "输入格式",
				Default: "",
				Hint:    "选输入里的写法;年/月/日/时/分/秒 按输入顺序组合,分隔符照抄。留空自动识别常见格式。",
				Options: []string{
					"年-月-日", "年/月/日", "年.月.日", "年月日",
					"年-月-日 时:分:秒", "年/月/日 时:分:秒",
					"月/日/年", "日/月/年",
				},
			}, {
				Key:     "output",
				Label:   "输出格式",
				Default: "年-月-日 时:分:秒",
				Hint:    "输出统一成这个格式;输入只有年或年+月时,缺失的月日按 01 补齐。",
				Options: []string{"年", "年-月", "年-月-日", "年-月-日 时:分:秒"},
			}},
			Inputs:  []OperatorSlot{{Key: "value", Label: "日期"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "日期"}},
			Samples: []map[string]string{
				{"value": "2026-12-05 13:04:05"},
				{"value": "2026-12-05"},
				{"value": "不是日期"},
			},
			Run: func(inputs, params map[string]string) (map[string]string, error) {
				value := strings.TrimSpace(inputs["value"])
				if value == "" {
					return map[string]string{}, nil
				}
				var layouts []string
				if format := strings.TrimSpace(params["format"]); format != "" {
					layouts = dateParamLayouts(format)
				}
				date, err := parseDateLayout(value, layouts)
				if err != nil {
					return nil, err
				}
				layout := dateOutputLayouts[strings.TrimSpace(params["output"])]
				if layout == "" {
					layout = dateTimeLayout
				}
				return map[string]string{"value": date.Format(layout)}, nil
			},
		},
	}
	// 文本类算子单独放在 operator_text.go,保持本文件只放通用算子。
	defs = append(defs, textOperators()...)
	defs = append(defs, addressOperators()...)
	defs = append(defs, geocodeOperators()...)
	defs = append(defs, coordinateOperators()...)
	sort.Slice(defs, func(i, j int) bool {
		return defs[i].ID < defs[j].ID
	})
	return defs
}

// ListOperators 返回匹配关键字的算子目录,按 ID 排序。
func ListOperators(keyword string) []OperatorDef {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	results := make([]OperatorDef, 0, len(operatorList))
	for _, def := range operatorList {
		haystack := strings.Join([]string{def.ID, def.Name, def.Summary, paramSummary(def)}, " ")
		if keyword != "" && !strings.Contains(strings.ToLower(haystack), keyword) {
			continue
		}
		results = append(results, def)
	}
	return results
}

// FindOperator 按稳定 ID 查注册表。
func FindOperator(id string) (OperatorDef, bool) {
	for _, def := range operatorList {
		if def.ID == id {
			return def, true
		}
	}
	return OperatorDef{}, false
}

// OperatorParams 把步骤参数与注册项默认值合并:步骤给了非空值就覆盖,否则用默认。
func OperatorParams(operator OperatorDef, overrides map[string]string) map[string]string {
	params := make(map[string]string, len(operator.Params))
	for _, param := range operator.Params {
		params[param.Key] = param.Default
		if value, ok := overrides[param.Key]; ok && value != "" {
			params[param.Key] = value
		}
	}
	return params
}

// ValidateOperatorParams 校验步骤参数:必须是已知参数,必填参数不能为空。
func ValidateOperatorParams(operator OperatorDef, overrides map[string]string) error {
	known := make(map[string]OperatorParam, len(operator.Params))
	for _, param := range operator.Params {
		known[param.Key] = param
	}
	for key := range overrides {
		if _, ok := known[key]; !ok {
			return fmt.Errorf("未知的参数「%s」", key)
		}
	}
	for _, param := range operator.Params {
		if param.Required && strings.TrimSpace(overrides[param.Key]) == "" &&
			strings.TrimSpace(param.Default) == "" {
			return fmt.Errorf("参数「%s」不能为空", param.Label)
		}
	}
	return nil
}

// paramSummary 把参数默认值拼成一行摘要,供列表与搜索使用。
func paramSummary(operator OperatorDef) string {
	parts := make([]string, 0, len(operator.Params))
	for _, param := range operator.Params {
		parts = append(parts, param.Label+"："+paramDisplay(param.Default))
	}
	return strings.Join(parts, "、")
}

// paramDisplay 给参数默认值一个可读形式:空格这种看不见的值要写明。
func paramDisplay(value string) string {
	switch value {
	case "":
		return "空"
	case " ":
		return "空格"
	case "\t":
		return "制表符"
	}
	return value
}

// splitContact 按分隔符切出姓名与手机号。
// 分隔符为空或找不到时,退回「姓名（手机号）」这种括号写法。
func splitContact(value, separator string) (string, string) {
	if separator != "" {
		if name, phone, ok := strings.Cut(value, separator); ok {
			name = strings.TrimSpace(name)
			phone = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(phone))
			if name != "" && phone != "" {
				return name, phone
			}
		}
	}
	match := contactPattern.FindStringSubmatch(value)
	if len(match) != 3 {
		return "", ""
	}
	return strings.TrimSpace(match[1]), strings.NewReplacer(" ", "", "-", "").Replace(match[2])
}

// cleanText 只保留文字、数字与组合记号(如重音);不可见字符、标点、符号、空白全部去掉。
func cleanText(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// normalizeDate 把日期文本统一成 dateTimeLayout;只给日期时补 00:00:00。
func normalizeDate(value string) (string, error) {
	return normalizeDateLayout(value, nil)
}

// parseDateLayout 解析日期:显式选定的输入格式优先(解决 03/05/2024 的月日歧义),
// 其余交给 dateparse 自动识别。
func parseDateLayout(value string, layouts []string) (time.Time, error) {
	value = normalizeDateText(value)
	for _, layout := range layouts {
		date, err := time.ParseInLocation(layout, value, time.Local)
		if err == nil && date.Year() > 0 {
			return date, nil
		}
	}
	date, err := dateparse.ParseIn(value, time.Local)
	if err != nil || date.Year() < 1 {
		return time.Time{}, fmt.Errorf("日期与格式 YYYY-MM-DD HH:MM:SS 不符")
	}
	return date, nil
}

// normalizeDateLayout 按给定布局解析,统一输出 dateTimeLayout。
func normalizeDateLayout(value string, layouts []string) (string, error) {
	date, err := parseDateLayout(value, layouts)
	if err != nil {
		return "", err
	}
	return date.Format(dateTimeLayout), nil
}

// 前置「通用清洗」会删掉空白和符号,日期因此变形:
// `2024-11-19 09:30` → `2024-11-1909:30`,`...+08:00` → `...0008:00`。
// 解析前把这两处补回来,链上先清洗再标准化也能用。
var (
	dateSplitPattern      = regexp.MustCompile(`^(\d{4}[-/]\d{1,2}[-/])(.+)$`)
	timeOnlyPattern       = regexp.MustCompile(`^\d{1,2}:\d{2}(?::\d{2})?(?:\.\d+)?$`)
	dateLostOffsetPattern = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(\d{2}:\d{2})$`)
	chineseDatePattern    = strings.NewReplacer("年", "-", "月", "-", "日", "")
)

func repairDateFormat(value string) string {
	// 日期和被删掉空白的时分秒粘在一起:按 2 位/1 位日号各试一次,能解析才算。
	if match := dateSplitPattern.FindStringSubmatch(value); match != nil {
		rest := match[2]
		for _, dayLen := range []int{2, 1} {
			if len(rest) <= dayLen {
				continue
			}
			day, tail := rest[:dayLen], rest[dayLen:]
			if !timeOnlyPattern.MatchString(tail) {
				continue
			}
			candidate := match[1] + day + " " + tail
			if _, err := dateparse.ParseIn(candidate, time.Local); err == nil {
				value = candidate
				break
			}
		}
	}
	if match := dateLostOffsetPattern.FindStringSubmatch(value); match != nil {
		value = match[1] + "+" + match[2]
	}
	return value
}

// normalizeDateText 把中文写法(`2024年3月8日`)和清洗后的变形还原成 dateparse 认得的写法。
func normalizeDateText(value string) string {
	if strings.ContainsAny(value, "年月日") {
		value = strings.Trim(chineseDatePattern.Replace(value), "- ")
	}
	return repairDateFormat(value)
}
