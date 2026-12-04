// Package workday 是全站唯一的工作日口径:任务默认截止日与提醒排期共用。
package workday

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"
)

// Calendar 判断某一天是否为工作日,并声明是否覆盖给定日期区间。
type Calendar interface {
	IsWorkingDay(value time.Time) bool
	Covers(from, to time.Time) bool
}

// WeekendCalendar 只按周末判断,数据日期不受限。
type WeekendCalendar struct{}

// IsWorkingDay 判断是否不是周六 / 周日。
func (WeekendCalendar) IsWorkingDay(value time.Time) bool {
	return value.Weekday() != time.Saturday && value.Weekday() != time.Sunday
}

// Covers 没有日期数据上限,恒为 true。
func (WeekendCalendar) Covers(time.Time, time.Time) bool { return true }

//go:embed calendar.json
var calendarJSON []byte

type calendarData struct {
	Holidays       []string `json:"holidays"`
	MakeupWorkdays []string `json:"makeupWorkdays"`
}

type dataCalendar struct {
	holidays map[string]bool
	workdays map[string]bool
}

const (
	calendarMinDate = "2011-01-01"
	calendarMaxDate = "2027-12-31"
)

// DefaultCalendar 使用随代码发布的法定节假日与调休数据(2011–2027)。
var DefaultCalendar Calendar = loadCalendar()

func loadCalendar() Calendar {
	var data calendarData
	if err := json.Unmarshal(calendarJSON, &data); err != nil {
		panic(fmt.Sprintf("workday calendar invalid: %v", err))
	}
	calendar := &dataCalendar{
		holidays: make(map[string]bool, len(data.Holidays)),
		workdays: make(map[string]bool, len(data.MakeupWorkdays)),
	}
	for _, date := range data.Holidays {
		calendar.holidays[date] = true
	}
	for _, date := range data.MakeupWorkdays {
		if calendar.holidays[date] {
			panic(fmt.Sprintf("workday calendar conflict: %s is both holiday and makeup workday", date))
		}
		calendar.workdays[date] = true
	}
	return calendar
}

func (calendar *dataCalendar) IsWorkingDay(value time.Time) bool {
	key := value.Format("2006-01-02")
	if calendar.workdays[key] {
		return true
	}
	if calendar.holidays[key] {
		return false
	}
	return value.Weekday() != time.Saturday && value.Weekday() != time.Sunday
}

// Covers 只覆盖随代码发布的 2011-01-01..2027-12-31。
func (calendar *dataCalendar) Covers(from, to time.Time) bool {
	start := from.Format("2006-01-02")
	end := to.Format("2006-01-02")
	return start <= end && start >= calendarMinDate && end <= calendarMaxDate
}

// Covers 判断给定日期区间是否落在 DefaultCalendar 的数据范围内。
func Covers(from, to time.Time) bool {
	return DefaultCalendar.Covers(from, to)
}

// IsWorkingDay 判断给定时刻落在哪一天是否为工作日。
func IsWorkingDay(value time.Time) bool {
	return DefaultCalendar.IsWorkingDay(value)
}

// WorkingDaysAfter 返回 from 之后第 count 个工作日,时分秒沿用 from(不含当天)。
// count <= 0 时原样返回 from。
func WorkingDaysAfter(from time.Time, count int) time.Time {
	next := from
	for found := 0; found < count; {
		next = next.AddDate(0, 0, 1)
		if IsWorkingDay(next) {
			found++
		}
	}
	return next
}

// ShiftToWorkingDay 返回 value 之后最近的工作日,保留时分秒(最多向后找 15 天)。
func ShiftToWorkingDay(value time.Time) time.Time {
	next := value
	for i := 0; i < 15; i++ {
		next = next.AddDate(0, 0, 1)
		if IsWorkingDay(next) {
			return next
		}
	}
	return next
}

// NextWorkingDayAt 返回 after 之后最近工作日的 hour:minute(当天该时刻还没过就用当天)。
func NextWorkingDayAt(after time.Time, hour, minute int) time.Time {
	at := func(day time.Time) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, after.Location())
	}
	cursor := at(after)
	if !cursor.After(after) {
		cursor = at(after.AddDate(0, 0, 1))
	}
	for i := 0; i < 15 && !IsWorkingDay(cursor); i++ {
		cursor = at(cursor.AddDate(0, 0, 1))
	}
	return cursor
}
