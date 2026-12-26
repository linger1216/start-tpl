package audit

import (
	"strings"
	"testing"
)

// 截断应按字符数（rune）保留边界长度，空串与 0 上限返回空串。
func TestTruncateRunesBoundaries(t *testing.T) {
	cases := []struct {
		value string
		limit int
		want  string
	}{
		{"", 5, ""},
		{"abc", 3, "abc"},
		{"abc", 0, ""},
		{"你好世界", 1, "你"},
		{"😀😀😀", 2, "😀😀"},
		{strings.Repeat("a", 10), 10, strings.Repeat("a", 10)},
	}
	for _, c := range cases {
		if got := truncateRunes(c.value, c.limit); got != c.want {
			t.Fatalf("truncateRunes(%q, %d)=%q, want %q", c.value, c.limit, got, c.want)
		}
	}
}
