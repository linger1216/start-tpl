package workday_test

import (
	"testing"
	"time"

	"stacktpl/server/internal/library/workday"
)

// TestWorkingDaysAfterNonPositiveCount 验证非正数工作日天数时原样返回起始时刻
func TestWorkingDaysAfterNonPositiveCount(t *testing.T) {
	from := time.Date(2026, 12, 4, 10, 30, 0, 0, time.Local)
	if got := workday.WorkingDaysAfter(from, 0); !got.Equal(from) {
		t.Fatalf("count=0 应原样返回: %v", got)
	}
	if got := workday.WorkingDaysAfter(from, -2); !got.Equal(from) {
		t.Fatalf("count<0 应原样返回: %v", got)
	}
}

// TestNextWorkingDayAtSkipsHoliday 验证跨法定节假日后返回最近工作日的指定时刻并尊重调休
func TestNextWorkingDayAtSkipsHoliday(t *testing.T) {
	// 2026-02-15 至 2026-02-23 为春节假期，2026-02-14 为调休工作日。
	from := time.Date(2026, 2, 14, 15, 0, 0, 0, time.Local)
	got := workday.NextWorkingDayAt(from, 9, 0)
	want := time.Date(2026, 2, 24, 9, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("春节假期后工作时刻 = %v, want %v", got, want)
	}
	makeupMorning := time.Date(2026, 2, 14, 8, 0, 0, 0, time.Local)
	if got := workday.NextWorkingDayAt(makeupMorning, 9, 0); !got.Equal(time.Date(2026, 2, 14, 9, 0, 0, 0, time.Local)) {
		t.Fatalf("调休工作日当天工作时刻 = %v", got)
	}
}
