package role

import (
	"slices"
	"testing"
)

// TestRoleDedupeStrings 验证角色授权与删除参数去重并丢弃空项
func TestRoleDedupeStrings(t *testing.T) {
	cases := []struct {
		label string
		in    []string
		want  []string
	}{
		{"去重并保持顺序", []string{"m1", "m2", "m1", "m3", "m2"}, []string{"m1", "m2", "m3"}},
		{"丢弃空项", []string{"", "m1", "", "m2", "m1"}, []string{"m1", "m2"}},
		{"全空输入", []string{"", ""}, []string{}},
		{"nil 输入", nil, []string{}},
	}
	for _, c := range cases {
		got := dedupeStrings(c.in)
		if !slices.Equal(got, c.want) {
			t.Fatalf("%s: dedupeStrings(%v) = %v, want %v", c.label, c.in, got, c.want)
		}
		if len(c.want) == 0 && got == nil {
			t.Fatalf("%s: 空结果应为非 nil 空切片", c.label)
		}
	}
}
