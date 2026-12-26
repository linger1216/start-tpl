package softdelete

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// 校验墓碑值保留来源 ID 尾段并可由前缀还原原业务键。
func TestTombstoneKeepsTailAndRestoresPrefix(t *testing.T) {
	id := "123456789012345678901234567890"
	value := Tombstone("abc", id, 64)
	if !strings.HasSuffix(value, Suffix+id[len(id)-idTail:]) {
		t.Fatalf("墓碑应带后缀与 ID 尾段: %q", value)
	}
	if FromTombstone(value) != "abc" {
		t.Fatalf("还原结果错误: %q", FromTombstone(value))
	}
}

// 校验超长多字节业务键按字符截断且墓碑总字符数不超过上限。
func TestTombstoneTruncatesLongRunesWithinLimit(t *testing.T) {
	key := strings.Repeat("字", 100)
	value := Tombstone(key, "abcde", 64)
	suffix := Suffix + "abcde"
	wantPrefix := strings.Repeat("字", 64-len(suffix))
	if utf8.RuneCountInString(value) != 64 {
		t.Fatalf("墓碑字符数应为 64: %d", utf8.RuneCountInString(value))
	}
	if FromTombstone(value) != wantPrefix {
		t.Fatalf("超长键前缀截断错误: %q", FromTombstone(value))
	}
	if got := Tombstone("long", "abcdef", 5); got != "#d#ab" {
		t.Fatalf("上限过小时应直接截断墓碑后缀: %q", got)
	}
}

// 校验墓碑还原以最后一个后缀为界，避免前缀里自带后缀时被提前截断。
func TestFromTombstoneUsesLastSuffix(t *testing.T) {
	if got := FromTombstone("a#d#b#d#tail"); got != "a#d#b" {
		t.Fatalf("应按最后一个后缀还原: %q", got)
	}
}
