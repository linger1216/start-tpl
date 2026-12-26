package para

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// 参数类型解析支持数字、中文与英文别名
func TestParseParaTypeAliases(t *testing.T) {
	cases := map[string]int{
		"1": TypeInt, "整数": TypeInt, "int": TypeInt,
		"2": TypeBool, "开关": TypeBool, "bool": TypeBool,
		"3": TypeString, "string": TypeString,
		"4": TypeJSON, "JSON": TypeJSON, "json": TypeJSON,
		"5": TypeEnum, "下拉选项": TypeEnum, "枚举": TypeEnum, "enum": TypeEnum,
		"": TypeString, "unknown": TypeString,
	}
	for raw, want := range cases {
		if got := parseType(raw); got != want {
			t.Fatalf("parseType(%q)=%d want=%d", raw, got, want)
		}
	}
	if got := parseType(" json "); got != TypeJSON {
		t.Fatalf("带空白应 trim: %d", got)
	}
}

// 参数键名校验只允许字母开头与字母数字下划线点
func TestValidateParaKeyFormat(t *testing.T) {
	for _, key := range []string{"a", "app.name", "A_b1.c2"} {
		if err := validateKey(key); err != nil {
			t.Fatalf("合法键 %q 被拒绝: %v", key, err)
		}
	}
	for _, key := range []string{"", "1bad", "bad-key", "bad key", "中文", strings.Repeat("a", 65)} {
		if err := validateKey(key); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("非法键 %q 应 400,得到 %v", key, err)
		}
	}
}

// 参数取值校验按类型检查整数、开关、JSON 与长度
func TestValidateParaValueByType(t *testing.T) {
	legal := []struct {
		typ   int
		value string
	}{
		{TypeInt, "0"},
		{TypeInt, " 42 "},
		{TypeBool, "true"},
		{TypeBool, "false"},
		{TypeString, ""},
		{TypeString, "任意"},
		{TypeJSON, `{"a":1}`},
		{TypeJSON, "[]"},
		{TypeEnum, "a"},
	}
	for _, item := range legal {
		if err := validateValue(item.typ, item.value); err != nil {
			t.Fatalf("类型 %d 取值 %q 不应失败: %v", item.typ, item.value, err)
		}
	}
	illegal := []struct {
		typ   int
		value string
	}{
		{TypeInt, "-1"},
		{TypeInt, "1.5"},
		{TypeInt, "abc"},
		{TypeBool, "TRUE"},
		{TypeBool, "1"},
		{TypeJSON, "{bad"},
		{TypeEnum, "  "},
		{9, "x"},
		{TypeString, strings.Repeat("长", 4001)},
	}
	for _, item := range illegal {
		if err := validateValue(item.typ, item.value); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("类型 %d 取值 %q 应 400,得到 %v", item.typ, item.value, err)
		}
	}
}

// 枚举配置校验按来源检查自定义选项并拒绝非枚举类型配置
func TestValidateParaOptionsRules(t *testing.T) {
	if _, _, err := validateOptions(context.Background(), TypeString, &Options{Source: "custom"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非枚举类型配置枚举应 400,得到 %v", err)
	}
	if normalized, allowed, err := validateOptions(context.Background(), TypeString, nil); err != nil || normalized != nil || allowed != nil {
		t.Fatalf("非枚举类型无配置应通过: %+v %v %v", normalized, allowed, err)
	}
	if _, _, err := validateOptions(context.Background(), TypeEnum, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("枚举缺配置应 400,得到 %v", err)
	}
	if _, _, err := validateOptions(context.Background(), TypeEnum, &Options{Source: "custom"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("自定义枚举空列表应 400,得到 %v", err)
	}
	if _, _, err := validateOptions(context.Background(), TypeEnum, &Options{Source: "custom", Values: []Option{{Label: "A", Value: "a"}, {Label: "B", Value: "a"}}}); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("自定义枚举重复取值应 409,得到 %v", err)
	}
	if _, _, err := validateOptions(context.Background(), TypeEnum, &Options{Source: "custom", Values: []Option{{Label: " ", Value: "a"}}}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("自定义枚举空名称应 400,得到 %v", err)
	}
	if _, _, err := validateOptions(context.Background(), TypeEnum, &Options{Source: "bad"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("未知枚举来源应 400,得到 %v", err)
	}
	if _, _, err := validateOptions(context.Background(), TypeEnum, &Options{Source: "dict"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("字典来源缺编码应 400,得到 %v", err)
	}
	normalized, allowed, err := validateOptions(context.Background(), TypeEnum, &Options{Source: " custom ", Values: []Option{
		{Label: " 开 ", Value: " true "}, {Label: "关", Value: "false"},
	}})
	if err != nil || normalized == nil || normalized.Source != "custom" || len(normalized.Values) != 2 {
		t.Fatalf("自定义枚举归一化不正确: %+v %v", normalized, err)
	}
	if normalized.Values[0].Label != "开" || normalized.Values[0].Value != "true" {
		t.Fatalf("枚举项未 trim: %+v", normalized.Values[0])
	}
	if !contains(allowed, "true") || !contains(allowed, "false") || contains(allowed, "yes") {
		t.Fatalf("允许取值集合不正确: %v", allowed)
	}
}

// 枚举配置编解码保持字段并在空值时返回 nil
func TestEncodeDecodeParaOptionsRoundTrip(t *testing.T) {
	raw, err := encodeOptions(nil)
	if err != nil || fmt.Sprint(raw) != "NULL" {
		t.Fatalf("nil 配置应写 NULL: %#v %v", raw, err)
	}
	original := &Options{Source: "dict", Code: "common_bool"}
	encoded, err := encodeOptions(original)
	if err != nil {
		t.Fatalf("编码枚举配置: %v", err)
	}
	text, ok := encoded.(string)
	if !ok {
		t.Fatalf("编码结果应为 JSON 字符串: %T", encoded)
	}
	decoded := decodeOptions(text)
	if decoded == nil || decoded.Source != "dict" || decoded.Code != "common_bool" {
		t.Fatalf("解码枚举配置不正确: %+v", decoded)
	}
	if decodeOptions("") != nil || decodeOptions("null") != nil || decodeOptions("{bad") != nil {
		t.Fatal("空值或坏 JSON 应返回 nil")
	}
}

// 参数辅助函数会 trim 空指针并按去重规则过滤空键
func TestParaHelperFunctions(t *testing.T) {
	if ptr := nonEmptyPtr("  "); ptr != nil {
		t.Fatalf("空白应返回 nil: %q", *ptr)
	}
	if ptr := nonEmptyPtr(" x "); ptr == nil || *ptr != "x" {
		t.Fatalf("非空值应 trim: %v", ptr)
	}
	got := dedupe([]string{" b ", "", "a", "b", "  ", "c"})
	want := []string{"b", "a", "c"}
	if len(got) != len(want) {
		t.Fatalf("去重长度不符: %v", got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("去重顺序不符: %v", got)
		}
	}
}
