package task

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/model/entity"
)

// TestNormalizeReminderChannelsStrictAndLoose 验证提醒渠道写入严格校验与历史读取宽松归一。
func TestNormalizeReminderChannelsStrictAndLoose(t *testing.T) {
	got, ok := normalizeChannelsStrict([]string{" in_app ", "sms"})
	if !ok || len(got) != 2 || got[0] != "in_app" || got[1] != "sms" {
		t.Fatalf("合法渠道应 trim 并保序: %#v %v", got, ok)
	}
	for _, values := range [][]string{
		{"in_app", "in_app"},
		{"push"},
		{""},
		{"in_app", "sms", "email", "in_app"},
	} {
		if _, ok := normalizeChannelsStrict(values); ok {
			t.Fatalf("非法渠道组 %#v 应被拒绝", values)
		}
	}
	loose := normalizeReminderChannels([]string{" email ", "bad", "email", "", "sms"})
	if len(loose) != 2 || loose[0] != "email" || loose[1] != "sms" {
		t.Fatalf("宽松归一应丢弃未知与重复项: %#v", loose)
	}
	if empty := normalizeReminderChannels(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("空渠道应返回空切片: %#v", empty)
	}
	if parsed := channelsOfJSON(`["email","bad"," email ","in_app"]`); len(parsed) != 2 || parsed[0] != "email" || parsed[1] != "in_app" {
		t.Fatalf("渠道 JSON 解析不正确: %#v", parsed)
	}
	if bad := channelsOfJSON("{bad"); bad != nil {
		t.Fatalf("坏渠道 JSON 应返回 nil: %#v", bad)
	}
}

// TestEqualChannelsComparesSets 验证渠道集合比较忽略顺序但保留重复项计数。
func TestEqualChannelsComparesSets(t *testing.T) {
	if !equalChannels([]string{"email", "in_app"}, []string{"in_app", "email"}) {
		t.Fatal("渠道顺序不同应视为相等")
	}
	if equalChannels([]string{"in_app", "in_app"}, []string{"in_app"}) {
		t.Fatal("重复项不应被忽略")
	}
	if equalChannels([]string{"in_app"}, []string{"sms"}) {
		t.Fatal("不同渠道应视为不相等")
	}
}

// TestPrepareReminderConfigNormalizesChannels 验证保存提醒配置前清洗渠道并拒绝未知渠道或非法规则。
func TestPrepareReminderConfigNormalizesChannels(t *testing.T) {
	input := ReminderConfig{
		Executor: ExecutorReminderRule{
			Cadence: "daily", Time: "09:00", DaysBefore: 2, Channels: []string{" in_app ", "sms"},
		},
		Node: NodeReminderRule{AfterMinutes: func() *int { value := 30; return &value }(), Channels: []string{" email "}},
	}
	prepared, err := prepareReminderConfig(input)
	if err != nil {
		t.Fatalf("合法提醒配置不应报错: %v", err)
	}
	if len(prepared.Executor.Channels) != 2 || prepared.Executor.Channels[0] != "in_app" || prepared.Executor.Channels[1] != "sms" ||
		len(prepared.Node.Channels) != 1 || prepared.Node.Channels[0] != "email" {
		t.Fatalf("渠道未清洗: %+v", prepared)
	}
	if prepared.Executor.Cadence != "daily" || prepared.Executor.Time != "09:00" || prepared.Executor.DaysBefore != 2 ||
		prepared.Node.AfterMinutes == nil || *prepared.Node.AfterMinutes != 30 {
		t.Fatalf("提醒配置其他字段应保留: %+v", prepared)
	}

	off, err := prepareReminderConfig(ReminderConfig{
		Executor: ExecutorReminderRule{Cadence: "off", Time: "09:00", DaysBefore: 3},
		Node:     NodeReminderRule{},
	})
	if err != nil || off.Executor.Channels == nil || len(off.Executor.Channels) != 0 || off.Node.Channels == nil || len(off.Node.Channels) != 0 {
		t.Fatalf("关闭提醒应把 nil 渠道归一为空切片: %+v %v", off, err)
	}

	invalidCases := []struct {
		name  string
		input ReminderConfig
		want  string
	}{
		{"未知渠道", ReminderConfig{
			Executor: ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{"push"}},
		}, "提醒方式必须是"},
		{"重复渠道", ReminderConfig{
			Executor: ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{"sms", "sms"}},
		}, "提醒方式必须是"},
		{"规则非法", ReminderConfig{
			Executor: ExecutorReminderRule{Cadence: "daily", Time: "09:00", DaysBefore: 1, Channels: []string{}},
		}, "提醒规则不合法"},
	}
	for _, item := range invalidCases {
		_, err := prepareReminderConfig(item.input)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.want)
		}
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("%s: 错误码应为 40000: %v", item.name, gerror.Code(err).Code())
		}
	}
}

// TestReminderConfigOfPayloadReadsNestedReminders 验证从任务 payload 读取提醒配置并对脏 JSON 回落默认值。
func TestReminderConfigOfPayloadReadsNestedReminders(t *testing.T) {
	raw := `{"reminders":{"executor":{"cadence":"daily","time":"09:30","daysBefore":2,"channels":["in_app"]},"node":{"afterMinutes":45,"channels":["sms"]}}}`
	config := reminderConfigOfPayload(raw)
	if config.Executor.Cadence != "daily" || config.Executor.Time != "09:30" || config.Executor.DaysBefore != 2 ||
		len(config.Executor.Channels) != 1 || config.Executor.Channels[0] != "in_app" ||
		config.Node.AfterMinutes == nil || *config.Node.AfterMinutes != 45 ||
		len(config.Node.Channels) != 1 || config.Node.Channels[0] != "sms" {
		t.Fatalf("payload 提醒配置读取不正确: %+v", config)
	}
	fallback := reminderConfigOfPayload(`{"reminders":{"executor":{"cadence":"bad"}}}`)
	if fallback.Executor.Cadence != "off" || fallback.Node.AfterMinutes == nil || *fallback.Node.AfterMinutes != 60 {
		t.Fatalf("非法提醒配置应回落默认值: %+v", fallback)
	}
	if broken := reminderConfigOfPayload("{bad"); broken.Executor.Cadence != "off" {
		t.Fatalf("坏 payload 应回落默认值: %+v", broken)
	}
}

// TestMergePayloadRemindersPreservesOtherFields 验证写入提醒配置时保留 workflow、内容区与 report 等其他键。
func TestMergePayloadRemindersPreservesOtherFields(t *testing.T) {
	raw := `{"workflow":{"initial":"todo"},"links":[{"kind":"link","url":"/a"}],"attachments":["f1"],"report":{"reportId":"r1"}}`
	config := defaultReminderConfig()
	merged, err := mergePayloadReminders(raw, config)
	if err != nil {
		t.Fatalf("合并提醒配置不应报错: %v", err)
	}
	fields, err := decodePayloadObject(merged)
	if err != nil {
		t.Fatalf("解析合并结果: %v", err)
	}
	if string(fields["workflow"]) != `{"initial":"todo"}` || string(fields["report"]) != `{"reportId":"r1"}` ||
		string(fields["links"]) != `[{"kind":"link","url":"/a"}]` || string(fields["attachments"]) != `["f1"]` {
		t.Fatalf("其他 payload 字段应保留: %s", merged)
	}
	parsed := parseReminderConfig(fields["reminders"])
	if parsed.Executor.Cadence != "off" || parsed.Node.AfterMinutes == nil || *parsed.Node.AfterMinutes != 60 {
		t.Fatalf("合并后的提醒配置不正确: %+v", parsed)
	}
	if _, err := mergePayloadReminders("{bad", config); err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("坏 payload 应报 400: %v", err)
	}
}

// TestReminderMatchesComparesIdentity 验证已排期提醒的等价比较覆盖类型、接收人、偏移、时刻与渠道集合。
func TestReminderMatchesComparesIdentity(t *testing.T) {
	at := reminderTestTime(2026, time.December, 14, 9, 0)
	row := entity.TcTaskReminder{
		Kind: "EXECUTOR", RecipientId: "u1", OffsetMinutes: 30,
		ScheduledAt: gtime.New(at), Channels: `["email","in_app"]`,
	}
	base := scheduledReminder{
		Kind: reminderKindExecutor, RecipientId: "u1", OffsetMinutes: 30, At: at,
		Channels: []string{"in_app", "email"},
	}
	if !reminderMatches(row, base) {
		t.Fatal("类型大小写、渠道顺序不同但身份相同应匹配")
	}
	otherAt := scheduledReminder{
		Kind: reminderKindExecutor, RecipientId: "u1", OffsetMinutes: 30, At: at.Add(time.Minute),
		Channels: []string{"in_app", "email"},
	}
	if reminderMatches(row, otherAt) {
		t.Fatal("提醒时刻不同不应匹配")
	}
	cases := []scheduledReminder{
		{Kind: reminderKindNode, RecipientId: "u1", OffsetMinutes: 30, At: at, Channels: []string{"in_app", "email"}},
		{Kind: reminderKindExecutor, RecipientId: "u2", OffsetMinutes: 30, At: at, Channels: []string{"in_app", "email"}},
		{Kind: reminderKindExecutor, RecipientId: "u1", OffsetMinutes: 31, At: at, Channels: []string{"in_app", "email"}},
		{Kind: reminderKindExecutor, RecipientId: "u1", OffsetMinutes: 30, At: at, Channels: []string{"in_app"}},
	}
	for index, desired := range cases {
		if reminderMatches(row, desired) {
			t.Fatalf("第 %d 个差异事件不应匹配", index)
		}
	}
	row.ActionId = "action-1"
	if reminderMatches(row, base) {
		t.Fatal("ActionId 不同不应匹配")
	}
	row.ScheduledAt = nil
	if reminderMatches(row, base) {
		t.Fatal("缺少计划时间不应匹配")
	}
}

// TestTerminalTaskDetectsDeletedAndTerminal 验证终态任务判定同时识别软删与流程终态。
func TestTerminalTaskDetectsDeletedAndTerminal(t *testing.T) {
	payload := `{"workflow":{"statuses":[{"value":"todo"},{"value":"done","terminal":true}]}}`
	if terminalTask(entity.TcTask{FlowStatus: "todo", Payload: payload}) {
		t.Fatal("非终态未删任务不应视为终态")
	}
	if !terminalTask(entity.TcTask{FlowStatus: "done", Payload: payload}) {
		t.Fatal("流程终态应视为终态")
	}
	if !terminalTask(entity.TcTask{FlowStatus: "todo", Payload: payload, DeletedAt: gtime.Now()}) {
		t.Fatal("软删任务应视为终态")
	}
	zeroDeleted := gtime.NewFromTime(time.Time{})
	if terminalTask(entity.TcTask{FlowStatus: "todo", Payload: payload, DeletedAt: zeroDeleted}) {
		t.Fatal("零值删除时间不应视为终态")
	}
}

// TestParseReminderClockAndOffset 验证提醒时刻 HH:MM 解析与分钟偏移计算。
func TestParseReminderClockAndOffset(t *testing.T) {
	cases := []struct {
		value     string
		hour, min int
		ok        bool
	}{
		{"09:30", 9, 30, true},
		{" 23:59 ", 23, 59, true},
		{"00:00", 0, 0, true},
		{"24:00", 0, 0, false},
		{"9:30", 9, 30, true},
		{"09:60", 0, 0, false},
		{"", 0, 0, false},
	}
	for _, item := range cases {
		hour, minute, ok := parseReminderClock(item.value)
		if ok != item.ok || (ok && (hour != item.hour || minute != item.min)) {
			t.Fatalf("parseReminderClock(%q) = %d,%d,%v; want %d,%d,%v",
				item.value, hour, minute, ok, item.hour, item.min, item.ok)
		}
	}
	day := reminderTestTime(2026, time.December, 14, 0, 0)
	at := reminderAt(day, 9, 30)
	if at.Hour() != 9 || at.Minute() != 30 || at.Second() != 0 || at.Location() != time.Local {
		t.Fatalf("reminderAt 结果不正确: %v", at)
	}
	due := reminderTestTime(2026, time.December, 14, 18, 0)
	if got := offsetMinutes(due, at); got != 510 {
		t.Fatalf("offsetMinutes = %d, want 510", got)
	}
}

// TestChunkReminderKeysBatchesBy200 验证提醒排期按每批 200 条切分。
func TestChunkReminderKeysBatchesBy200(t *testing.T) {
	if chunks := chunkReminderKeys(map[string]scheduledReminder{}); len(chunks) != 0 {
		t.Fatalf("空排期应无批次: %d", len(chunks))
	}
	for _, count := range []int{1, 200, 201, 401} {
		values := make(map[string]scheduledReminder, count)
		for index := 0; index < count; index++ {
			values[fmt.Sprintf("k%d", index)] = scheduledReminder{RecipientId: fmt.Sprintf("u%d", index)}
		}
		chunks := chunkReminderKeys(values)
		total := 0
		wantChunks := (count + 199) / 200
		if len(chunks) != wantChunks {
			t.Fatalf("count=%d: 批次数 = %d, want %d", count, len(chunks), wantChunks)
		}
		for _, chunk := range chunks {
			if len(chunk) > 200 {
				t.Fatalf("count=%d: 单批超过 200: %d", count, len(chunk))
			}
			total += len(chunk)
		}
		if total != count {
			t.Fatalf("count=%d: 总条数 = %d", count, total)
		}
	}
}

// TestExpandReminderEventsRejectsDisabledOrPastRules 验证提醒展开对关闭频率、非法时刻、缺规则与已过期时刻的边界处理。
func TestExpandReminderEventsRejectsDisabledOrPastRules(t *testing.T) {
	due := reminderTestTime(2026, time.December, 14, 18, 0)
	now := reminderTestTime(2026, time.December, 11, 0, 0)
	if events := expandExecutorReminderEvents(ExecutorReminderRule{
		Cadence: "off", Time: "09:00", DaysBefore: 2, Channels: []string{"in_app"},
	}, due, now); len(events) != 0 {
		t.Fatalf("关闭频率不应产生事件: %+v", events)
	}
	if events := expandExecutorReminderEvents(ExecutorReminderRule{
		Cadence: "daily", Time: "25:00", DaysBefore: 2, Channels: []string{"in_app"},
	}, due, now); len(events) != 0 {
		t.Fatalf("非法时刻不应产生事件: %+v", events)
	}

	activated := reminderTestTime(2026, time.December, 14, 10, 0)
	after := 60
	if events := expandNodeReminderEvents(NodeReminderRule{}, activated, now); len(events) != 0 {
		t.Fatalf("缺少分钟数不应产生节点提醒: %+v", events)
	}
	zero := 0
	if events := expandNodeReminderEvents(NodeReminderRule{AfterMinutes: &zero}, activated, now); len(events) != 0 {
		t.Fatalf("零分钟不应产生节点提醒: %+v", events)
	}
	future := expandNodeReminderEvents(NodeReminderRule{AfterMinutes: &after}, activated, reminderTestTime(2026, time.December, 14, 10, 30))
	if len(future) != 1 || !future[0].At.Equal(reminderTestTime(2026, time.December, 14, 11, 0)) || future[0].Offset != 60 {
		t.Fatalf("未来节点提醒不正确: %+v", future)
	}
	if events := expandNodeReminderEvents(NodeReminderRule{AfterMinutes: &after}, activated, reminderTestTime(2026, time.December, 14, 11, 0)); len(events) != 0 {
		t.Fatalf("已到点的节点提醒不应再展开: %+v", events)
	}
}

// TestScheduleHelpersSkipInactiveInputs 验证提醒取消与节点排期对空输入和未激活动作直接跳过。
func TestScheduleHelpersSkipInactiveInputs(t *testing.T) {
	if err := cancelActionReminders(context.Background(), nil, nil, nil); err != nil {
		t.Fatalf("空动作 ID 应直接返回: %v", err)
	}
	if err := scheduleNodeReminders(context.Background(), nil, entity.TcTask{}, entity.TcAction{}, nil); err != nil {
		t.Fatalf("未激活动作应跳过节点排期: %v", err)
	}
}
