package softdelete

import "testing"

func TestTombstoneRoundTrip(t *testing.T) {
	value := Tombstone("abc", "1234567890", 64)
	if value == "abc" || FromTombstone(value) != "abc" {
		t.Fatalf("墓碑/还原: %q -> %q", value, FromTombstone(value))
	}
	if len(value) > 64 {
		t.Fatalf("墓碑超长: %d", len(value))
	}
}

func TestTombstoneRespectsMaxLength(t *testing.T) {
	value := Tombstone("abcdef", "abcdefghijklmnopqrstuvwxyz", 16)
	if len(value) > 16 {
		t.Fatalf("墓碑超长: %q", value)
	}
	if Tombstone("x", "id", 4) == "" {
		t.Fatal("墓碑不应为空")
	}
}

func TestFromTombstoneWithoutSuffix(t *testing.T) {
	if got := FromTombstone("plain"); got != "plain" {
		t.Fatalf("普通键应原样: %q", got)
	}
}
