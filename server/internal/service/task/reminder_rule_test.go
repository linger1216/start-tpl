package task

import (
	"context"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

func reminderTestTime(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.Local)
}

func TestExpandExecutorReminderEventsSkipsWeekend(t *testing.T) {
	due := reminderTestTime(2026, time.December, 14, 18, 0) // 周一
	now := reminderTestTime(2026, time.December, 11, 0, 0)  // 周五
	events := expandExecutorReminderEvents(ExecutorReminderRule{
		Cadence: "daily", Time: "09:00", DaysBefore: 2, Channels: []string{"in_app"},
	}, due, now)
	if len(events) != 1 {
		t.Fatalf("周末应跳过,只留周一一条: %+v", events)
	}
	want := reminderTestTime(2026, time.December, 14, 9, 0)
	if !events[0].At.Equal(want) || events[0].Offset != 9*60 {
		t.Fatalf("事件不正确: at=%v offset=%d", events[0].At, events[0].Offset)
	}
}

func TestExpandExecutorReminderEventsWeeklyShiftsToWorkday(t *testing.T) {
	due := reminderTestTime(2026, time.December, 14, 18, 0)
	now := reminderTestTime(2026, time.December, 11, 0, 0)
	events := expandExecutorReminderEvents(ExecutorReminderRule{
		Cadence: "weekly", Time: "09:00", DaysBefore: 2, Channels: []string{"in_app"},
	}, due, now)
	if len(events) != 1 {
		t.Fatalf("每周提醒应顺延到周一: %+v", events)
	}
	want := reminderTestTime(2026, time.December, 14, 9, 0)
	if !events[0].At.Equal(want) {
		t.Fatalf("每周提醒时刻 = %v, want %v", events[0].At, want)
	}
}

func TestExpandExecutorReminderEventsOnlyFuture(t *testing.T) {
	due := reminderTestTime(2026, time.December, 14, 18, 0)
	now := reminderTestTime(2026, time.December, 14, 10, 0)
	events := expandExecutorReminderEvents(ExecutorReminderRule{
		Cadence: "daily", Time: "09:00", DaysBefore: 2, Channels: []string{"in_app"},
	}, due, now)
	if len(events) != 0 {
		t.Fatalf("已过去的时刻不应排期: %+v", events)
	}
}

func TestPreviewExecutorReminderRule(t *testing.T) {
	due := reminderTestTime(2026, time.December, 21, 18, 0)
	now := reminderTestTime(2026, time.December, 4, 0, 0)
	preview := previewExecutorReminderRule(ExecutorReminderRule{
		Cadence: "daily", Time: "09:00", DaysBefore: 10, Channels: []string{"in_app"},
	}, due, now)
	// 12/11(五)、14~18、21 共 7 个工作日。
	if preview.Total != 7 || len(preview.Times) != 5 {
		t.Fatalf("预览数量不正确: total=%d times=%v", preview.Total, preview.Times)
	}
	if !preview.Known {
		t.Fatal("2026 年仍在工作日数据覆盖范围内,known 应为 true")
	}
	if preview.Last == nil || !preview.Last.Equal(reminderTestTime(2026, time.December, 21, 9, 0)) {
		t.Fatalf("最后一次提醒 = %v", preview.Last)
	}
	for index, at := range preview.Times {
		if at.Hour() != 9 {
			t.Fatalf("提醒时刻应为 09:00: %v", at)
		}
		if index > 0 && at.Before(preview.Times[index-1]) {
			t.Fatalf("提醒应升序: %v", preview.Times)
		}
	}
}

func TestPreviewExecutorReminderRuleKnownUsesCalendarCoverage(t *testing.T) {
	rule := ExecutorReminderRule{
		Cadence: "daily", Time: "09:00", DaysBefore: 10, Channels: []string{"in_app"},
	}
	now := reminderTestTime(2026, time.December, 4, 0, 0)

	inRange := previewExecutorReminderRule(rule, reminderTestTime(2027, time.December, 21, 18, 0), now)
	if !inRange.Known {
		t.Fatal("预览窗口落在 2027 年内时 known 应为 true")
	}

	outOfRange := previewExecutorReminderRule(rule, reminderTestTime(2028, time.December, 21, 18, 0), now)
	if outOfRange.Known {
		t.Fatal("预览窗口超出工作日数据范围时 known 应为 false")
	}

	crossing := previewExecutorReminderRule(rule, reminderTestTime(2028, time.January, 2, 18, 0), now)
	if crossing.Known {
		t.Fatal("预览窗口跨到 2028 年时 known 应为 false")
	}
}

func TestPreviewReminderRuleRejectsInvalidDueAt(t *testing.T) {
	_, err := PreviewReminderRule(context.Background(), ExecutorReminderRule{
		Cadence: "daily", Time: "09:00", DaysBefore: 10, Channels: []string{"in_app"},
	}, "不是日期")
	if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法截止时间应 400: %v", err)
	}
	if _, err = PreviewReminderRule(context.Background(), ExecutorReminderRule{
		Cadence: "daily", Time: "25:00", DaysBefore: 10, Channels: []string{"in_app"},
	}, "2026-12-21T18:00:00+08:00"); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法规则应 400: %v", err)
	}
}

func TestExpandNodeReminderEventsShiftsWeekend(t *testing.T) {
	activated := reminderTestTime(2026, time.December, 11, 18, 0) // 周五 18:00
	now := reminderTestTime(2026, time.December, 11, 19, 0)
	after := 1440
	events := expandNodeReminderEvents(NodeReminderRule{
		AfterMinutes: &after, Channels: []string{"in_app"},
	}, activated, now)
	if len(events) != 1 {
		t.Fatalf("节点提醒应顺延到下一工作日: %+v", events)
	}
	want := reminderTestTime(2026, time.December, 14, 18, 0) // 周一 18:00
	if !events[0].At.Equal(want) || events[0].Offset != 1440 {
		t.Fatalf("节点提醒 = %v offset=%d, want %v", events[0].At, events[0].Offset, want)
	}
}
