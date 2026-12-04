package workday_test

import (
	"testing"
	"time"

	"stacktpl/server/internal/library/workday"
)

func day(year int, month time.Month, dayOfMonth int) time.Time {
	return time.Date(year, month, dayOfMonth, 10, 30, 0, 0, time.Local)
}

func TestWeekendIsNotWorkingDay(t *testing.T) {
	friday := day(2026, time.December, 4)
	saturday := day(2026, time.December, 5)
	sunday := day(2026, time.December, 6)
	monday := day(2026, time.December, 7)
	if !workday.IsWorkingDay(friday) || !workday.IsWorkingDay(monday) {
		t.Fatal("周五 / 周一应是工作日")
	}
	if workday.IsWorkingDay(saturday) || workday.IsWorkingDay(sunday) {
		t.Fatal("周末不应是工作日")
	}
}

func TestWorkingDaysAfterSkipsWeekend(t *testing.T) {
	friday := day(2026, time.December, 4)
	got := workday.WorkingDaysAfter(friday, 3)
	want := day(2026, time.December, 9)
	if !got.Equal(want) {
		t.Fatalf("周五 + 3 个工作日 = %v, want %v", got, want)
	}
	if got2 := workday.WorkingDaysAfter(friday, 1); !got2.Equal(day(2026, time.December, 7)) {
		t.Fatalf("周五 + 1 个工作日 = %v", got2)
	}
}

func TestShiftToWorkingDay(t *testing.T) {
	saturday := day(2026, time.December, 5)
	got := workday.ShiftToWorkingDay(saturday)
	want := day(2026, time.December, 7)
	if !got.Equal(want) {
		t.Fatalf("周六顺延 = %v, want %v", got, want)
	}
}

func TestNextWorkingDayAt(t *testing.T) {
	saturday := time.Date(2026, time.December, 5, 15, 0, 0, 0, time.Local)
	got := workday.NextWorkingDayAt(saturday, 9, 0)
	want := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("周末后的工作时刻 = %v, want %v", got, want)
	}
	// 当天时刻还没过 -> 用当天。
	mondayMorning := time.Date(2026, time.December, 7, 8, 0, 0, 0, time.Local)
	if got = workday.NextWorkingDayAt(mondayMorning, 9, 0); !got.Equal(want) {
		t.Fatalf("当天工作时刻 = %v, want %v", got, want)
	}
}

func TestHolidaysAndMakeupWorkdays(t *testing.T) {
	if workday.IsWorkingDay(day(2026, time.February, 17)) {
		t.Fatal("春节法定假日不应是工作日")
	}
	if !workday.IsWorkingDay(day(2026, time.February, 14)) {
		t.Fatal("春节调休周六应是工作日")
	}
	if !workday.IsWorkingDay(day(2026, time.October, 10)) {
		t.Fatal("国庆调休周六应是工作日")
	}
	if workday.IsWorkingDay(day(2026, time.October, 1)) {
		t.Fatal("国庆法定假日不应是工作日")
	}
}

func TestCalendarCoversRange(t *testing.T) {
	calendar := workday.DefaultCalendar
	if !calendar.Covers(day(2011, time.January, 1), day(2027, time.December, 31)) {
		t.Fatal("2011-2027 应完整覆盖")
	}
	if !calendar.Covers(day(2026, time.December, 31), day(2027, time.December, 31)) {
		t.Fatal("2027 年末也应视为已知范围")
	}
	if calendar.Covers(day(2027, time.December, 31), day(2028, time.January, 1)) {
		t.Fatal("跨到 2028 年时不应声称覆盖")
	}
	if calendar.Covers(day(2010, time.December, 31), day(2011, time.January, 1)) {
		t.Fatal("跨到 2010 年时不应声称覆盖")
	}
	if calendar.Covers(day(2027, time.December, 31), day(2026, time.December, 31)) {
		t.Fatal("反向区间不应声称覆盖")
	}
}
