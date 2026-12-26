package datasystem

import (
	"strings"
	"testing"
)

// 校验算子参数默认值合并、空覆盖回落与未知参数/必填参数校验。
func TestOperatorParamsMergesDefaultsAndValidates(t *testing.T) {
	operator := OperatorDef{
		ID: "demo",
		Params: []OperatorParam{
			{Key: "separator", Label: "分隔符", Default: " "},
			{Key: "format", Label: "格式", Default: "auto"},
			{Key: "need", Label: "必填项", Required: true},
		},
	}
	params := OperatorParams(operator, map[string]string{"separator": ",", "need": "v", "unknown": "ignored"})
	if params["separator"] != "," || params["format"] != "auto" || params["need"] != "v" {
		t.Fatalf("参数合并结果错误: %#v", params)
	}
	if _, ok := params["unknown"]; ok {
		t.Fatalf("未知参数不应进入结果: %#v", params)
	}
	if empty := OperatorParams(operator, map[string]string{"separator": ""}); empty["separator"] != " " {
		t.Fatalf("空覆盖应回落到默认值: %#v", empty)
	}
	if err := ValidateOperatorParams(operator, map[string]string{"separator": ","}); err == nil || !strings.Contains(err.Error(), "必填项") || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("缺少必填参数应报错: %v", err)
	}
	if err := ValidateOperatorParams(operator, map[string]string{"need": "v", "nope": "1"}); err == nil || !strings.Contains(err.Error(), "未知的参数「nope」") {
		t.Fatalf("未知参数应报错: %v", err)
	}
	if err := ValidateOperatorParams(operator, map[string]string{"need": "v"}); err != nil {
		t.Fatalf("合法参数不应报错: %v", err)
	}
	requiredWithDefault := OperatorDef{Params: []OperatorParam{{Key: "need", Label: "必填项", Required: true, Default: "x"}}}
	if err := ValidateOperatorParams(requiredWithDefault, map[string]string{}); err != nil {
		t.Fatalf("必填参数有默认值时应通过: %v", err)
	}
}

// 校验参数默认值可读展示与参数摘要拼装。
func TestParamDisplayReadableDefaults(t *testing.T) {
	cases := map[string]string{"": "空", " ": "空格", "\t": "制表符", "abc": "abc", ",": ","}
	for input, want := range cases {
		if got := paramDisplay(input); got != want {
			t.Fatalf("paramDisplay(%q)=%q, want %q", input, got, want)
		}
	}
	operator := OperatorDef{Params: []OperatorParam{
		{Label: "分隔符", Default: " "},
		{Label: "输出", Default: ""},
	}}
	if got := paramSummary(operator); got != "分隔符：空格、输出：空" {
		t.Fatalf("参数摘要错误: %q", got)
	}
	if got := paramSummary(OperatorDef{}); got != "" {
		t.Fatalf("无参数摘要应为空: %q", got)
	}
}

// 校验联系人拆分优先使用自定义分隔符，失败时回退到括号手机号写法。
func TestSplitContactSeparatorAndBracketFallback(t *testing.T) {
	cases := []struct {
		value, separator, name, phone string
	}{
		{"张三,138-0013-8000", ",", "张三", "13800138000"},
		{"王五 13900139000", " ", "王五", "13900139000"},
		{"李四（13700000000）", ",", "李四", "13700000000"},
		{"赵六(13600000000)", "", "赵六", "13600000000"},
		{"无手机号", ",", "", ""},
		{"张三,", ",", "", ""},
	}
	for _, item := range cases {
		name, phone := splitContact(item.value, item.separator)
		if name != item.name || phone != item.phone {
			t.Fatalf("splitContact(%q, %q) = (%q, %q), want (%q, %q)",
				item.value, item.separator, name, phone, item.name, item.phone)
		}
	}
}

// 校验日期文本预处理还原中文日期写法和被清洗掉的空白与时区偏移。
func TestNormalizeDateTextRepairsCleanedFormats(t *testing.T) {
	cases := map[string]string{
		"2024-11-1909:30":          "2024-11-19 09:30",
		"2023-11-27T09:30:0008:00": "2023-11-27T09:30:00+08:00",
		"2024年3月8日":                "2024-3-8",
		"2024-11-19 09:30":         "2024-11-19 09:30",
	}
	for input, want := range cases {
		if got := normalizeDateText(input); got != want {
			t.Fatalf("normalizeDateText(%q)=%q, want %q", input, got, want)
		}
	}
}
