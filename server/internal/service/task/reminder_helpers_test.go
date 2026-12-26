package task

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/model/entity"
)

// TestNormalizeManualRecipientsValidatesBounds 验证手动提醒接收人数量、空白与重复校验。
func TestNormalizeManualRecipientsValidatesBounds(t *testing.T) {
	got, err := normalizeManualRecipients([]string{" u1 ", "u2"})
	if err != nil || len(got) != 2 || got[0] != "u1" || got[1] != "u2" {
		t.Fatalf("合法接收人应去空白: %#v %v", got, err)
	}
	many := make([]string, 0, 101)
	for index := 0; index < 101; index++ {
		many = append(many, fmt.Sprintf("u%d", index))
	}
	cases := []struct {
		name   string
		values []string
		want   string
	}{
		{"空列表", nil, "提醒对象数量必须在 1 到 100 之间"},
		{"超过 100 个", many, "提醒对象数量必须在 1 到 100 之间"},
		{"空白对象", []string{" "}, "提醒对象不能为空"},
		{"重复对象", []string{"u1", " u1 "}, "提醒对象不能重复"},
	}
	for _, item := range cases {
		_, err := normalizeManualRecipients(item.values)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.want)
		}
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("%s: 错误码应为 40000: %v", item.name, gerror.Code(err).Code())
		}
	}
}

// TestRedactReminderDeliveryErrorKeepsActionableHints 验证非管理员投递错误脱敏但保留可行动配置提示。
func TestRedactReminderDeliveryErrorKeepsActionableHints(t *testing.T) {
	for _, message := range []string{"", "   "} {
		if got := redactReminderDeliveryError(message, false); got != nil {
			t.Fatalf("空白错误应返回 nil: %v", *got)
		}
	}
	raw := "网关返回 500 内部地址"
	if got := redactReminderDeliveryError(raw, true); got == nil || *got != raw {
		t.Fatalf("管理员应看到原始错误: %v", got)
	}
	for _, message := range []string{"未配置有效的联系电话", "未配置有效的邮箱"} {
		if got := redactReminderDeliveryError(message, false); got == nil || *got != message {
			t.Fatalf("可行动提示 %q 应原样保留: %v", message, got)
		}
	}
	redacted := redactReminderDeliveryError(raw, false)
	if redacted == nil || *redacted != "投递失败，请联系管理员" {
		t.Fatalf("非管理员普通错误应脱敏: %v", redacted)
	}
}

// TestReminderKindAndNameFallback 验证提醒类型归一与缺失姓名回退文案。
func TestReminderKindAndNameFallback(t *testing.T) {
	if reminderKindOf(reminderKindNode) != reminderKindNode {
		t.Fatal("node 类型应保留")
	}
	for _, value := range []string{reminderKindExecutor, "", "NODE", "unknown"} {
		if got := reminderKindOf(value); got != reminderKindExecutor {
			t.Fatalf("类型 %q 应归一为 executor: %q", value, got)
		}
	}
	names := map[string]string{"u1": "张三", "u2": ""}
	if got := reminderNameOf(names, "u1"); got != "张三" {
		t.Fatalf("已有姓名 = %q", got)
	}
	if got := reminderNameOf(names, "u2"); got != reminderUnknownUserLabel {
		t.Fatalf("空姓名应回退删除用户: %q", got)
	}
	if got := reminderNameOf(names, "missing"); got != reminderUnknownUserLabel {
		t.Fatalf("缺失用户应回退删除用户: %q", got)
	}
}

// TestReminderNotificationCopyAndType 验证提醒通知类型、标题与正文按节点或执行人类型生成。
func TestReminderNotificationCopyAndType(t *testing.T) {
	if reminderNotificationType(reminderKindNode) != "action.unviewed" ||
		reminderNotificationType(reminderKindExecutor) != "task.deadline" ||
		reminderNotificationType("other") != "task.deadline" {
		t.Fatal("通知类型生成不正确")
	}
	if reminderNotificationTitle(reminderKindNode, "审批") != "待查看：审批" ||
		reminderNotificationTitle(reminderKindExecutor, "交付") != "截止提醒：交付" {
		t.Fatal("通知标题生成不正确")
	}
	if reminderNotificationContent(reminderKindNode) != "您有一项未查看的审批或征询。" ||
		reminderNotificationContent(reminderKindExecutor) != "任务即将到达截止时间。" {
		t.Fatal("通知正文生成不正确")
	}
}

// TestReminderTargetOfValidatesPhoneAndEmail 验证短信与邮件外部渠道目标格式校验。
func TestReminderTargetOfValidatesPhoneAndEmail(t *testing.T) {
	if got := reminderTargetOf("sms", "", " 13800138000 "); got != "13800138000" {
		t.Fatalf("合法手机号 = %q", got)
	}
	if got := reminderTargetOf("sms", "", "+86138 0013 8000"); got != "+86138 0013 8000" {
		t.Fatalf("带国际区号手机号 = %q", got)
	}
	for _, phone := range []string{"", "123", "1380013800a", "  "} {
		if got := reminderTargetOf("sms", "", phone); got != "" {
			t.Fatalf("非法手机号 %q 应返回空串: %q", phone, got)
		}
	}
	if got := reminderTargetOf("email", " a@b.com ", ""); got != "a@b.com" {
		t.Fatalf("合法邮箱 = %q", got)
	}
	for _, email := range []string{"", "not-an-email", "张三 <a@b.com>"} {
		if got := reminderTargetOf("email", email, ""); got != "" {
			t.Fatalf("非法邮箱 %q 应返回空串: %q", email, got)
		}
	}
	for _, channel := range []string{"in_app", "SMS", ""} {
		if got := reminderTargetOf(channel, "a@b.com", "13800138000"); got != "" {
			t.Fatalf("渠道 %q 不应产生外部目标: %q", channel, got)
		}
	}
}

// TestReminderIDExtractorsPreserveOrder 验证提醒计划、历史用户与通知 ID 提取保持输入顺序。
func TestReminderIDExtractorsPreserveOrder(t *testing.T) {
	planned := []entity.TcTaskReminder{{RecipientId: "p1"}, {RecipientId: "p2"}}
	if got := reminderRecipientIDsOf(planned); len(got) != 2 || got[0] != "p1" || got[1] != "p2" {
		t.Fatalf("计划接收人提取不正确: %#v", got)
	}
	if got := reminderRecipientIDsOf(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil 输入应返回空切片: %#v", got)
	}
	events := []entity.SysNotification{{Id: "n1", OperatorId: "op1"}, {Id: "n2", OperatorId: "op2"}}
	deliveries := []entity.SysNotificationDelivery{{RecipientId: "d1"}}
	history := reminderHistoryUserIDs(events, deliveries, planned)
	if len(history) != 5 || history[0] != "op1" || history[1] != "op2" ||
		history[2] != "d1" || history[3] != "p1" || history[4] != "p2" {
		t.Fatalf("历史用户 ID 汇总不正确: %#v", history)
	}
	if got := reminderNotificationIDsOf(events); len(got) != 2 || got[0] != "n1" || got[1] != "n2" {
		t.Fatalf("通知 ID 提取不正确: %#v", got)
	}
}

// TestEventAndDeliveryTimeHandleNil 验证通知与投递时间提取对 nil 创建时间返回零值。
func TestEventAndDeliveryTimeHandleNil(t *testing.T) {
	if !eventTime(entity.SysNotification{}).IsZero() || !deliveryTime(entity.SysNotificationDelivery{}).IsZero() {
		t.Fatal("nil 创建时间应返回零值")
	}
	at := time.Date(2026, 12, 4, 8, 30, 0, 0, time.Local)
	if got := eventTime(entity.SysNotification{CreatedAt: gtime.New(at)}); !got.Equal(at) {
		t.Fatalf("通知时间 = %v", got)
	}
	if got := deliveryTime(entity.SysNotificationDelivery{CreatedAt: gtime.New(at)}); !got.Equal(at) {
		t.Fatalf("投递时间 = %v", got)
	}
}
