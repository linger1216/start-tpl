package convert

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
)

func TestOptional(t *testing.T) {
	if Optional("") != nil {
		t.Fatal("空串应为 nil")
	}
	if value := Optional("x"); value == nil || *value != "x" {
		t.Fatalf("非空串: %v", value)
	}
}

func TestNonNilStrings(t *testing.T) {
	if got := NonNilStrings(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil 应为空切片: %v", got)
	}
	values := []string{"a"}
	if got := NonNilStrings(values); len(got) != 1 || got[0] != "a" {
		t.Fatalf("非空切片应原样返回: %v", got)
	}
}

func TestTimeString(t *testing.T) {
	if TimeString(nil) != nil {
		t.Fatal("nil 时间应为 nil")
	}
	value := gtime.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	text := TimeString(value)
	if text == nil || *text != "2026-01-02T03:04:05Z" {
		t.Fatalf("时间格式: %v", text)
	}
}

func TestParseTime(t *testing.T) {
	if _, ok := ParseTime(" "); ok {
		t.Fatal("空白应解析失败")
	}
	instant, ok := ParseTime("2026-01-02T03:04:05Z")
	if !ok || !instant.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatalf("RFC3339: %v %v", instant, ok)
	}
	local, ok := ParseTime("2026-01-02 03:04:05")
	if !ok || !local.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local)) {
		t.Fatalf("日期时间: %v %v", local, ok)
	}
	day, ok := ParseTime("2026-01-02")
	if !ok || !day.Equal(time.Date(2026, 1, 2, 0, 0, 0, 0, time.Local)) {
		t.Fatalf("日期: %v %v", day, ok)
	}
}

func TestNullable(t *testing.T) {
	if Nullable(nil) != nil {
		t.Fatal("nil 应为 NULL")
	}
	empty := " "
	if Nullable(&empty) != nil {
		t.Fatal("空白应为 NULL")
	}
	value := " x "
	if got := Nullable(&value); got != "x" {
		t.Fatalf("应 trim: %v", got)
	}
}

func TestNullableString(t *testing.T) {
	if _, ok := NullableString(nil).(gdb.Raw); !ok {
		t.Fatal("nil 应写 Raw NULL")
	}
	value := " x "
	if got := NullableString(&value); got != "x" {
		t.Fatalf("应 trim: %v", got)
	}
}

func TestNullableActor(t *testing.T) {
	if NullableActor("") != nil {
		t.Fatal("空操作人应为 nil")
	}
	if got := NullableActor("u1"); got != "u1" {
		t.Fatalf("操作人: %v", got)
	}
}
