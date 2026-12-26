package file

import (
	"strings"
	"testing"
)

// TestIsHexValidation 验证十六进制校验的合法与非法输入
func TestIsHexValidation(t *testing.T) {
	if !isHex(strings.Repeat("a1", 32)) {
		t.Fatal("合法小写十六进制应通过")
	}
	if !isHex("deadbeef") {
		t.Fatal("小写十六进制应通过")
	}
	for _, value := range []string{"G", "A", "12 3", "-1", "0x12"} {
		if isHex(value) {
			t.Fatalf("%q 不应判定为十六进制", value)
		}
	}
}

// TestContainsValue 验证切片包含判断
func TestContainsValue(t *testing.T) {
	values := []string{"png", "jpg"}
	if !contains(values, "png") || contains(values, "pdf") {
		t.Fatal("包含判断错误")
	}
	if contains(nil, "png") {
		t.Fatal("空切片不应包含任何值")
	}
}

// TestDedupePreservesOrder 验证去重会 Trim 空白、忽略空项并保持首次出现顺序
func TestDedupePreservesOrder(t *testing.T) {
	got := dedupe([]string{" a ", "b", "a", "", "  ", "a", "c"})
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("去重结果数量错误: %#v", got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("去重顺序错误: %#v", got)
		}
	}
	if out := dedupe(nil); out == nil || len(out) != 0 {
		t.Fatalf("nil 输入应返回空切片: %#v", out)
	}
}
