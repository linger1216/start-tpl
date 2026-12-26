package datasystem

import (
	"encoding/json"
	"testing"
)

// 校验治理值转展示文本会去掉字符串引号并保留数字与布尔原文。
func TestGovernedTextUnwrapsJSONValues(t *testing.T) {
	if got := governedText(json.RawMessage(`" 张三 "`)); got != " 张三 " {
		t.Fatalf("字符串应去掉引号: %q", got)
	}
	if got := governedText(json.RawMessage(` 12.5 `)); got != "12.5" {
		t.Fatalf("数字应去除首尾空白: %q", got)
	}
	if got := governedText(json.RawMessage(` true `)); got != "true" {
		t.Fatalf("布尔应保留原文: %q", got)
	}
	if got := governedText(json.RawMessage(`null`)); got != "" {
		t.Fatalf("null 应返回空串: %q", got)
	}
}

// 校验整条预览默认行数与上限收敛规则。
func TestPreviewLimitDefaultCapsFallback(t *testing.T) {
	cases := []struct {
		limit, fallback, want int
	}{
		{0, 10, 10},
		{-1, 3, 3},
		{7, 10, 7},
		{previewMaxLimit + 10, 10, previewMaxLimit},
		{0, previewMaxLimit + 10, previewMaxLimit},
	}
	for _, item := range cases {
		if got := previewLimitDefault(item.limit, item.fallback); got != item.want {
			t.Fatalf("previewLimitDefault(%d, %d) = %d, want %d", item.limit, item.fallback, got, item.want)
		}
	}
}

// 校验步骤预览按算子输入槽读取当前值并去除空白，未知算子返回 nil。
func TestCollectInputsReadsSlotsAndTrims(t *testing.T) {
	operator := OperatorDef{Inputs: []OperatorSlot{{Key: "value", Label: "值"}}}
	staged := map[string]sourceCell{
		"a": newSourceCell(" 值 ", " 值 ", ""),
	}
	step := Step{Inputs: map[string]string{"value": "a"}}
	inputs := collectInputs(staged, step, operator, true)
	if inputs["value"] != "值" {
		t.Fatalf("输入槽应读取并去除空白: %#v", inputs)
	}
	if inputs := collectInputs(staged, step, operator, false); inputs != nil {
		t.Fatalf("算子缺失时应返回 nil: %#v", inputs)
	}
	empty := collectInputs(staged, Step{Inputs: map[string]string{"value": "missing"}}, operator, true)
	if value, ok := empty["value"]; !ok || value != "" {
		t.Fatalf("缺少输入键应返回空串: %#v", empty)
	}
}
