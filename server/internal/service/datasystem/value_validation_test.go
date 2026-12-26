package datasystem

import (
	"encoding/json"
	"strings"
	"testing"
)

// 校验字段值类型校验覆盖文本、日期、数字、布尔与数组的合法和非法输入。
func TestValidateValueChecksTypesAndDateFormats(t *testing.T) {
	valid := []struct {
		valueType string
		raw       string
	}{
		{"text", `"张三"`},
		{"text", `null`},
		{"text", ``},
		{"date", `"2024-03-05 00:00:00"`},
		{"number", `12.5`},
		{"number", `0.1`},
		{"boolean", `true`},
		{"boolean", `false`},
		{"array", `["甲","乙"]`},
		{"array", `[]`},
	}
	for _, item := range valid {
		if err := ValidateValue(item.valueType, json.RawMessage(item.raw)); err != nil {
			t.Fatalf("合法 %s=%s 不应报错: %v", item.valueType, item.raw, err)
		}
	}
	invalid := []struct {
		valueType string
		raw       string
		want      string
	}{
		{"text", `123`, "值必须为文本"},
		{"date", `"2024/03/05"`, "日期必须为"},
		{"date", `"2024-03-05"`, "日期必须为"},
		{"number", `"12"`, "值必须为有效数字"},
		{"number", `NaN`, "值必须为有效数字"},
		{"boolean", `"true"`, "值必须为布尔值"},
		{"array", `{"a":1}`, "值必须是 JSON 数组"},
		{"blob", `"x"`, "不支持字段类型"},
	}
	for _, item := range invalid {
		err := ValidateValue(item.valueType, json.RawMessage(item.raw))
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("非法 %s=%s 应包含 %q，得到 %v", item.valueType, item.raw, item.want, err)
		}
	}
}

// 校验文本解析会把各类输入归一化并拒绝未知类型或无数组括号的值。
func TestParseValueNormalizesScalarAndArray(t *testing.T) {
	cases := []struct {
		valueType string
		input     string
		want      string
	}{
		{"text", " a ", `" a "`},
		{"boolean", " TRUE ", `true`},
		{"number", " 12.50 ", `12.50`},
		{"date", "2024/3/5", `"2024-03-05 00:00:00"`},
		{"date", "2024-03-05 09:30:00", `"2024-03-05 09:30:00"`},
		{"array", " [1,2] ", `[1,2]`},
	}
	for _, item := range cases {
		got, err := ParseValue(item.valueType, item.input)
		if err != nil {
			t.Fatalf("ParseValue(%s, %q) 失败: %v", item.valueType, item.input, err)
		}
		if string(got) != item.want {
			t.Fatalf("ParseValue(%s, %q) = %s, want %s", item.valueType, item.input, got, item.want)
		}
	}
	if _, err := ParseValue("array", `{"a":1}`); err == nil || !strings.Contains(err.Error(), "JSON 数组") {
		t.Fatalf("非数组文本应报错: %v", err)
	}
	if _, err := ParseValue("date", "不是日期"); err == nil {
		t.Fatal("非法日期应报错")
	}
	if _, err := ParseValue("blob", "x"); err == nil || !strings.Contains(err.Error(), "不支持字段类型") {
		t.Fatalf("未知类型应报错: %v", err)
	}
}

// 校验空值判断覆盖空串、空白文本与 null，并拒绝丢失精度的大整数。
func TestEmptyValueAndNumericPrecisionValidation(t *testing.T) {
	empty := []json.RawMessage{nil, {}, json.RawMessage(`null`), json.RawMessage(`"   "`)}
	for _, value := range empty {
		if !EmptyValue(value) {
			t.Fatalf("%s 应判为空值", value)
		}
	}
	for _, value := range []json.RawMessage{json.RawMessage(`"x"`), json.RawMessage(`0`), json.RawMessage(`false`), json.RawMessage(`[]`)} {
		if EmptyValue(value) {
			t.Fatalf("%s 不应判为空值", value)
		}
	}
	err := ValidateValue("number", json.RawMessage(`9007199254740993`))
	if err == nil || !strings.Contains(err.Error(), "精度") {
		t.Fatalf("超出安全整数精度应报错，得到 %v", err)
	}
	if err = ValidateValue("number", json.RawMessage(`9007199254740991`)); err != nil {
		t.Fatalf("最大安全整数应合法: %v", err)
	}
}

// 校验值相等判断区分字符串与数字，但忽略数字写法差异。
func TestEqualValueComparesScalarsAndArrays(t *testing.T) {
	cases := []struct {
		left, right string
		want        bool
	}{
		{`"张三"`, `"张三"`, true},
		{`"张三"`, `"李四"`, false},
		{`1`, `1.00`, true},
		{`"1"`, `1`, false},
		{`true`, `true`, true},
		{`null`, `null`, true},
		{`[1, 2]`, `[1.0,2]`, true},
		{`[1,2]`, `[2,1]`, false},
		{`[1,2]`, `[1,2,3]`, false},
		{`" "`, `null`, false},
	}
	for _, item := range cases {
		if got := EqualValue(json.RawMessage(item.left), json.RawMessage(item.right)); got != item.want {
			t.Fatalf("EqualValue(%s, %s) = %v, want %v", item.left, item.right, got, item.want)
		}
	}
}
