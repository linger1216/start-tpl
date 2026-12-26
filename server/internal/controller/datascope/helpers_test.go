package datascope

import (
	"reflect"
	"testing"
)

// TestDataScopeControllerSplitCSV 验证逗号分隔参数列表的去空白与空项过滤
func TestDataScopeControllerSplitCSV(t *testing.T) {
	cases := []struct {
		raw  string
		want []string
	}{
		{"a,b,c", []string{"a", "b", "c"}},
		{" a , b,, c ,", []string{"a", "b", "c"}},
		{"", []string{}},
		{", ,", []string{}},
		{"a,a", []string{"a", "a"}},
	}
	for _, c := range cases {
		if got := splitCSV(c.raw); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("splitCSV(%q) = %#v, want %#v", c.raw, got, c.want)
		}
	}
}

// TestDataScopeControllerDeref 验证可选字符串指针在 nil 时解引用为空串
func TestDataScopeControllerDeref(t *testing.T) {
	if got := deref(nil); got != "" {
		t.Fatalf("deref(nil) = %q, want 空串", got)
	}
	value := "备注"
	if got := deref(&value); got != value {
		t.Fatalf("deref(&%q) = %q", value, got)
	}
	empty := ""
	if got := deref(&empty); got != "" {
		t.Fatalf("deref(空串指针) = %q, want 空串", got)
	}
}
