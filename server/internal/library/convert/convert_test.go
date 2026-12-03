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
