package convert

import (
	"reflect"
	"testing"
)

// TestSplitIDsTrimsDropsEmptyAndDedupes 校验逗号分隔 ID 去除首尾空白、空项并按首次顺序去重
func TestSplitIDsTrimsDropsEmptyAndDedupes(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{"a, b ,,a", []string{"a", "b"}},
		{"  u1  , u2 ", []string{"u1", "u2"}},
		{"", []string{}},
		{" , ", []string{}},
		{"single", []string{"single"}},
	}
	for _, c := range cases {
		if got := SplitIDs(c.input); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("SplitIDs(%q) = %v, want %v", c.input, got, c.want)
		}
	}
}

// TestEscapeLikeEscapesWildcards 校验 LIKE 通配符与转义符按 ESCAPE '!' 约定转义
func TestEscapeLikeEscapesWildcards(t *testing.T) {
	cases := map[string]string{
		"plain":      "plain",
		"a%b":        "a!%b",
		"a_b":        "a!_b",
		"a!b":        "a!!b",
		"a%b_c!d":    "a!%b!_c!!d",
		"100%_done!": "100!%!_done!!",
		"":           "",
		"含中文_百分%":    "含中文!_百分!%",
	}
	for input, want := range cases {
		if got := EscapeLike(input); got != want {
			t.Fatalf("EscapeLike(%q) = %q, want %q", input, got, want)
		}
	}
}
