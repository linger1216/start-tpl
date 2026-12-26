package demo

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

func TestConvertTime(t *testing.T) {
	if got := convertTime(nil); got != "" {
		t.Fatalf("nil 时间应返回空串: %q", got)
	}
	at := gtime.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	if got := convertTime(at); got != at.String() || got == "" {
		t.Fatalf("非空时间应返回格式化文本: %q != %q", got, at.String())
	}
}
