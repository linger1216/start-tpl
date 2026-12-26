package task

import "testing"

// TestLikeContainsEscapesWildcards 验证模糊搜索把用户输入当作字面量并转义 LIKE 通配符。
func TestLikeContainsEscapesWildcards(t *testing.T) {
	cases := map[string]string{
		"任务":       "%任务%",
		"100%_a!b": "%100!%!_a!!b%",
		"":         "%%",
	}
	for input, want := range cases {
		if got := likeContains(input); got != want {
			t.Fatalf("likeContains(%q) = %q, want %q", input, got, want)
		}
	}
}

// TestUniqueStringsTrimsAndDedupes 验证字符串列表去空白、去空值并保持首次出现顺序。
func TestUniqueStringsTrimsAndDedupes(t *testing.T) {
	got := uniqueStrings([]string{" b ", "a", "", "  ", "b", "a", "c"})
	if len(got) != 3 || got[0] != "b" || got[1] != "a" || got[2] != "c" {
		t.Fatalf("uniqueStrings 结果不正确: %#v", got)
	}
	if empty := uniqueStrings(nil); len(empty) != 0 || empty == nil {
		t.Fatalf("nil 输入应返回空切片: %#v", empty)
	}
}
