// Package task 的提醒查询与手动发送。
//
// 模型分两层：tc_task_reminder 存「计划」，sys_notification/delivery 存实际
// 「投递」。后台 worker 负责把到点的 pending 计划抢占并发出去；本文件负责：
//   - 读取未来计划（预览/历史）；
//   - 手动提醒的幂等与冷却控制。
//
// 手动提醒幂等：dedupe_key 由 eventKeyOf("task.reminder", taskID, operator,
// requestID, recipient) 生成，同一 requestID 重试返回 reused；若 30 分钟内
// 已向同一接收人投递过手动提醒，则写一条 cooldown 事件并跳过发送。
// 权限：管理员、创建人、执行人、参与者可查看/发送；管理员旁路不改变冷却规则。
package task

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	noticesvc "stacktpl/server/internal/service/notice"
)

const (
	reminderPlanPreviewLimit = 5
	reminderHistoryPlanLimit = 3
	reminderHistoryLimit     = 200
	reminderCooldownMinutes  = 30
	reminderUnknownUserLabel = "已删除用户"
)

// ReminderPreviewItem 是即将发生的提醒。
type ReminderPreviewItem struct {
	Id            string      `json:"id"`
	Reminder      string      `json:"reminder"`
	ScheduledAt   *gtime.Time `json:"scheduledAt"`
	RecipientName string      `json:"recipientName"`
	Channels      []string    `json:"channels"`
}

// ReminderPreview 是提醒计划预览。
type ReminderPreview struct {
	Total int                   `json:"total"`
	Items []ReminderPreviewItem `json:"items"`
	Last  *gtime.Time           `json:"last"`
}

// ReminderPlanItem 是历史里的「计划」行。
type ReminderPlanItem struct {
	Kind          string      `json:"kind"`
	Id            string      `json:"id"`
	Reminder      string      `json:"reminder"`
	ScheduledAt   *gtime.Time `json:"scheduledAt"`
	RecipientId   string      `json:"recipientId"`
	RecipientName string      `json:"recipientName"`
	Channels      []string    `json:"channels"`
}

// ReminderDeliveryItem 是历史里的投递行。
type ReminderDeliveryItem struct {
	Kind          string      `json:"kind"`
	Id            string      `json:"id"`
	SenderId      string      `json:"senderId"`
	SenderName    string      `json:"senderName"`
	RecipientId   string      `json:"recipientId"`
	RecipientName string      `json:"recipientName"`
	Channel       string      `json:"channel"`
	Status        string      `json:"status"`
	Error         *string     `json:"error"`
	CreatedAt     *gtime.Time `json:"createdAt"`
}

// ReminderHistory 是计划 + 投递记录。
type ReminderHistory struct {
	Planned      []ReminderPlanItem     `json:"planned"`
	Records      []ReminderDeliveryItem `json:"records"`
	PlannedTotal int                    `json:"plannedTotal"`
}

// ManualReminderInput 是手动提醒入参。
type ManualReminderInput struct {
	RecipientIds []string
	Channels     []string
	RequestId    string
}

// ManualReminderItem 是单个接收人的处理结果。
type ManualReminderItem struct {
	RecipientId    string  `json:"recipientId"`
	Status         string  `json:"status"`
	NotificationId *string `json:"notificationId"`
}

// ManualReminderResult 是手动提醒结果。
type ManualReminderResult struct {
	Results []ManualReminderItem `json:"results"`
}

// GetTaskReminderPreview 返回未来待发提醒(前 5 条 + 总数 + 最后一次)。
// 只统计 scheduled_at 晚于当前时刻的 pending 计划；已投递/已取消的不展示。
func GetTaskReminderPreview(ctx context.Context, userID, taskID string) (*ReminderPreview, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	allowed, err := isTaskReader(ctx, nil, task.Entity, userID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权查看任务提醒计划")
	}
	upcoming, err := pendingRemindersOf(ctx, task.Entity.Id, gtime.Now())
	if err != nil {
		return nil, err
	}
	head := upcoming
	if len(head) > reminderPlanPreviewLimit {
		head = head[:reminderPlanPreviewLimit]
	}
	names, err := reminderUserNames(ctx, reminderRecipientIDsOf(head))
	if err != nil {
		return nil, err
	}
	items := make([]ReminderPreviewItem, 0, len(head))
	for _, row := range head {
		items = append(items, ReminderPreviewItem{
			Id: row.Id, Reminder: reminderKindOf(row.Kind), ScheduledAt: row.ScheduledAt,
			RecipientName: reminderNameOf(names, row.RecipientId), Channels: channelsOfJSON(row.Channels),
		})
	}
	preview := &ReminderPreview{Total: len(upcoming), Items: items}
	if len(upcoming) > 0 {
		preview.Last = upcoming[len(upcoming)-1].ScheduledAt
	}
	return preview, nil
}

// GetTaskReminderHistory 返回未来计划(最近 3 条)与投递记录(最多 200 条)。
//
// 两类事件合并后按时间倒序：手动提醒、计划提醒投递。
// 非管理员看到的投递错误被脱敏，只保留「未配置联系方式」这类可行动提示，
// 避免把短信/邮件网关的内部错误暴露给普通成员。
func GetTaskReminderHistory(ctx context.Context, userID, taskID string) (*ReminderHistory, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	allowed, err := isTaskReader(ctx, nil, task.Entity, userID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权查看任务提醒记录")
	}
	admin, err := IsAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	upcoming, err := pendingRemindersOf(ctx, task.Entity.Id, gtime.Now())
	if err != nil {
		return nil, err
	}
	plannedRows := upcoming
	if len(plannedRows) > reminderHistoryPlanLimit {
		plannedRows = plannedRows[:reminderHistoryPlanLimit]
	}
	reminderIDs, err := reminderIDsOfTask(ctx, task.Entity.Id)
	if err != nil {
		return nil, err
	}
	events, err := reminderHistoryNotifications(ctx, task.Entity.Id, reminderIDs)
	if err != nil {
		return nil, err
	}
	deliveries, err := reminderDeliveriesOf(ctx, reminderNotificationIDsOf(events))
	if err != nil {
		return nil, err
	}
	names, err := reminderUserNames(ctx, reminderHistoryUserIDs(events, deliveries, plannedRows))
	if err != nil {
		return nil, err
	}
	planned := make([]ReminderPlanItem, 0, len(plannedRows))
	for _, row := range plannedRows {
		planned = append(planned, ReminderPlanItem{
			Kind: "planned", Id: row.Id, Reminder: reminderKindOf(row.Kind),
			ScheduledAt: row.ScheduledAt, RecipientId: row.RecipientId,
			RecipientName: reminderNameOf(names, row.RecipientId),
			Channels:      channelsOfJSON(row.Channels),
		})
	}
	eventByID := make(map[string]entity.SysNotification, len(events))
	for _, event := range events {
		eventByID[event.Id] = event
	}
	records := make([]ReminderDeliveryItem, 0, len(deliveries))
	for _, delivery := range deliveries {
		event := eventByID[delivery.NotificationId]
		senderID := event.OperatorId
		senderName := "系统"
		if name, ok := names[senderID]; ok && name != "" {
			senderName = name
		}
		item := ReminderDeliveryItem{
			Kind: "delivery", Id: delivery.Id, SenderId: senderID, SenderName: senderName,
			RecipientId:   delivery.RecipientId,
			RecipientName: reminderNameOf(names, delivery.RecipientId),
			Channel:       delivery.Channel, Status: delivery.Status, CreatedAt: delivery.CreatedAt,
		}
		item.Error = redactReminderDeliveryError(delivery.LastError, admin)
		records = append(records, item)
	}
	return &ReminderHistory{Planned: planned, Records: records, PlannedTotal: len(upcoming)}, nil
}

// SendManualReminder 发送手动提醒;同 requestId 幂等,同一接收人 30 分钟内冷却。
//
// 事务内先锁任务，再校验候选接收人（创建人/执行人/成员/active 动作处理人），
// 然后逐个接收人查 dedupe_key 与冷却窗口，最后通过 noticesvc.SendTx 落通知与
// 投递行。in_app 的实时推送在事务提交后统一 PublishInApp，避免回滚后误推。
func SendManualReminder(
	ctx context.Context, userID, taskID string, input ManualReminderInput,
) (*ManualReminderResult, error) {
	recipientIDs, err := normalizeManualRecipients(input.RecipientIds)
	if err != nil {
		return nil, err
	}
	channels, channelsOK := normalizeChannelsStrict(input.Channels)
	if !channelsOK || len(channels) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "提醒方式必须是 in_app / sms / email 且不重复")
	}
	requestID := strings.TrimSpace(input.RequestId)
	if requestID == "" || len(requestID) > 64 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "requestId 长度必须在 1 到 64 之间")
	}

	results := make([]ManualReminderItem, 0, len(recipientIDs))
	inAppRecipients := make([]string, 0)
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		results = results[:0]
		inAppRecipients = inAppRecipients[:0]
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		allowed, err := isTaskReader(ctx, tx, task.Entity, userID)
		if err != nil {
			return err
		}
		if !allowed {
			return gerror.NewCode(consts.CodeForbidden, "无权发送任务提醒")
		}
		candidates, err := reminderCandidateUsers(ctx, tx, task.Entity)
		if err != nil {
			return err
		}
		for _, recipientID := range recipientIDs {
			if _, ok := candidates[recipientID]; !ok {
				return gerror.NewCode(consts.CodeBadRequest, "提醒对象必须是任务相关人员")
			}
		}
		now := gtime.Now()
		for _, recipientID := range recipientIDs {
			key := eventKeyOf("task.reminder", task.Entity.Id, userID, requestID, recipientID)
			existing, err := reminderNotificationByDedupe(ctx, tx, key)
			if err != nil {
				return err
			}
			if existing != nil {
				item := ManualReminderItem{RecipientId: recipientID, Status: "reused"}
				if existing.Type == "task.reminder.cooldown" {
					item.Status = "cooldown"
				} else {
					id := existing.Id
					item.NotificationId = &id
				}
				results = append(results, item)
				continue
			}
			recent, err := recentManualReminder(ctx, tx, task.Entity.Id, recipientID, now.Time)
			if err != nil {
				return err
			}
			if recent {
				if _, err = dao.SysNotification.Ctx(ctx).TX(tx).Data(do.SysNotification{
					Id: ids.New(), Type: "task.reminder.cooldown",
					SourceType: reminderSourceManual, SourceId: task.Entity.Id,
					Title: "任务提醒已跳过", Content: "", Path: "", Level: noticesvc.LevelInfo,
					OperatorId: userID, DedupeKey: key, CreatedAt: now,
				}).Insert(); err != nil {
					return err
				}
				results = append(results, ManualReminderItem{RecipientId: recipientID, Status: "cooldown"})
				continue
			}
			user := candidates[recipientID]
			recipients := make([]noticesvc.Recipient, 0, len(channels))
			for _, channel := range channels {
				target := ""
				if channel != "in_app" {
					target = reminderTargetOf(channel, user.Email, user.Phone)
				}
				recipients = append(recipients, noticesvc.Recipient{
					UserID: recipientID, Channel: channel, Target: target,
				})
			}
			notificationID, _, err := noticesvc.SendTx(ctx, tx, noticesvc.SendInput{
				Type: "task.reminder.manual", SourceType: reminderSourceManual, SourceID: task.Entity.Id,
				Title: "任务提醒：" + task.Entity.Name, Content: "请及时查看并处理任务。",
				Path: reminderPathPrefix + task.Entity.Id, OperatorID: userID, DedupeKey: key,
				Recipients: recipients,
			})
			if err != nil {
				return err
			}
			for _, channel := range channels {
				if channel == "in_app" {
					inAppRecipients = append(inAppRecipients, recipientID)
					break
				}
			}
			id := notificationID
			results = append(results, ManualReminderItem{
				RecipientId: recipientID, Status: "sent", NotificationId: &id,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	noticesvc.PublishInApp(inAppRecipients)
	return &ManualReminderResult{Results: results}, nil
}

// normalizeManualRecipients 校验手动提醒接收人：1..100 个、非空、不重复。
func normalizeManualRecipients(values []string) ([]string, error) {
	if len(values) < 1 || len(values) > 100 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "提醒对象数量必须在 1 到 100 之间")
	}
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			return nil, gerror.NewCode(consts.CodeBadRequest, "提醒对象不能为空")
		}
		if seen[value] {
			return nil, gerror.NewCode(consts.CodeBadRequest, "提醒对象不能重复")
		}
		seen[value] = true
		out = append(out, value)
	}
	return out, nil
}

// reminderCandidateUsers 收集手动提醒的合法接收人：创建人、执行人、成员、
// 当前 active 动作处理人，并只保留未删除用户。返回 map 同时携带发送所需邮箱/手机号。
func reminderCandidateUsers(
	ctx context.Context, tx gdb.TX, task entity.TcTask,
) (map[string]entity.SysUser, error) {
	idsValue := []string{task.CreatorId}
	if task.ExecutorId != "" {
		idsValue = append(idsValue, task.ExecutorId)
	}
	memberCols := dao.TcMember.Columns()
	members, err := dao.TcMember.Ctx(ctx).TX(tx).
		Where(memberCols.TaskId, task.Id).
		WhereNull(memberCols.DeletedAt).
		Array(memberCols.UserId)
	if err != nil {
		return nil, err
	}
	for _, value := range members {
		idsValue = append(idsValue, value.String())
	}
	actionCols := dao.TcAction.Columns()
	assignees, err := dao.TcAction.Ctx(ctx).TX(tx).
		Where(actionCols.TaskId, task.Id).
		Where(actionCols.ActionStatus, actionStatusActive).
		WhereNull(actionCols.DeletedAt).
		Array(actionCols.AssigneeId)
	if err != nil {
		return nil, err
	}
	for _, value := range assignees {
		idsValue = append(idsValue, value.String())
	}
	idsValue = uniqueStrings(idsValue)
	userCols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).TX(tx).
		WhereIn(userCols.Id, idsValue).
		WhereNull(userCols.DeletedAt).
		All()
	if err != nil {
		return nil, err
	}
	users := make(map[string]entity.SysUser, len(records))
	for _, record := range records {
		var user entity.SysUser
		if err = record.Struct(&user); err != nil {
			return nil, err
		}
		users[user.Id] = user
	}
	return users, nil
}

// pendingRemindersOf 读取未来 pending 计划并按时间升序。
// 数据库条件只筛状态，时间过滤在内存完成，便于精确使用传入的 now（测试可控）。
func pendingRemindersOf(ctx context.Context, taskID string, now *gtime.Time) ([]entity.TcTaskReminder, error) {
	cols := dao.TcTaskReminder.Columns()
	records, err := dao.TcTaskReminder.Ctx(ctx).
		Where(cols.TaskId, taskID).
		Where(cols.ReminderStatus, reminderStatusPending).
		WhereNull(cols.DeletedAt).
		OrderAsc(cols.ScheduledAt).
		All()
	if err != nil {
		return nil, err
	}
	rows := make([]entity.TcTaskReminder, 0, len(records))
	for _, record := range records {
		var row entity.TcTaskReminder
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		if row.ScheduledAt != nil && row.ScheduledAt.Time.After(now.Time) {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

// taskOwnedIDs 返回指定任务下所有未删除记录的 ID，用于反查提醒相关事件。
func taskOwnedIDs(ctx context.Context, model *gdb.Model, taskIDColumn, idColumn, taskID string) ([]string, error) {
	records, err := model.Ctx(ctx).
		Where(taskIDColumn, taskID).
		WhereNull("deleted_at").
		Fields(idColumn).
		All()
	if err != nil {
		return nil, err
	}
	idsValue := make([]string, 0, len(records))
	for _, record := range records {
		idsValue = append(idsValue, record[idColumn].String())
	}
	return idsValue, nil
}

// reminderIDsOfTask 返回任务下所有未删除提醒计划 ID，用于反查投递事件。
func reminderIDsOfTask(ctx context.Context, taskID string) ([]string, error) {
	cols := dao.TcTaskReminder.Columns()
	return taskOwnedIDs(ctx, dao.TcTaskReminder.Ctx(ctx), cols.TaskId, cols.Id, taskID)
}

// reminderHistoryNotifications 汇总两类提醒事件并按创建时间倒序、去重、截断。
// 分批查询（每批 200）避免 IN 列表过长；最终上限 200 条控制响应体积。
func reminderHistoryNotifications(
	ctx context.Context, taskID string, reminderIDs []string,
) ([]entity.SysNotification, error) {
	all := make([]entity.SysNotification, 0)
	manual, err := reminderNotificationsBySource(ctx, reminderSourceManual, []string{taskID}, "task.reminder.manual")
	if err != nil {
		return nil, err
	}
	all = append(all, manual...)
	scheduledEvents, err := reminderNotificationsBySource(ctx, reminderSourceScheduled, reminderIDs, "")
	if err != nil {
		return nil, err
	}
	all = append(all, scheduledEvents...)
	seen := map[string]bool{}
	events := make([]entity.SysNotification, 0, len(all))
	for _, event := range all {
		if seen[event.Id] {
			continue
		}
		seen[event.Id] = true
		events = append(events, event)
	}
	sort.Slice(events, func(i, j int) bool {
		return eventTime(events[i]).After(eventTime(events[j]))
	})
	if len(events) > reminderHistoryLimit {
		events = events[:reminderHistoryLimit]
	}
	return events, nil
}

// reminderNotificationsBySource 按来源分批查询通知事件。
// notificationType 为空表示不限定类型（计划提醒有多种渠道事件）。
func reminderNotificationsBySource(
	ctx context.Context, sourceType string, sourceIDs []string, notificationType string,
) ([]entity.SysNotification, error) {
	if len(sourceIDs) == 0 {
		return nil, nil
	}
	cols := dao.SysNotification.Columns()
	out := make([]entity.SysNotification, 0)
	for start := 0; start < len(sourceIDs); start += 200 {
		end := start + 200
		if end > len(sourceIDs) {
			end = len(sourceIDs)
		}
		query := dao.SysNotification.Ctx(ctx).
			Where(cols.SourceType, sourceType).
			WhereIn(cols.SourceId, sourceIDs[start:end])
		if notificationType != "" {
			query = query.Where(cols.Type, notificationType)
		}
		records, err := query.OrderDesc(cols.CreatedAt).Limit(reminderHistoryLimit).All()
		if err != nil {
			return nil, err
		}
		for _, record := range records {
			var event entity.SysNotification
			if err = record.Struct(&event); err != nil {
				return nil, err
			}
			out = append(out, event)
		}
	}
	return out, nil
}

// reminderDeliveriesOf 按通知 ID 分批读取投递行，并按创建时间倒序。
func reminderDeliveriesOf(
	ctx context.Context, notificationIDs []string,
) ([]entity.SysNotificationDelivery, error) {
	if len(notificationIDs) == 0 {
		return nil, nil
	}
	cols := dao.SysNotificationDelivery.Columns()
	out := make([]entity.SysNotificationDelivery, 0)
	for start := 0; start < len(notificationIDs); start += 200 {
		end := start + 200
		if end > len(notificationIDs) {
			end = len(notificationIDs)
		}
		records, err := dao.SysNotificationDelivery.Ctx(ctx).
			WhereIn(cols.NotificationId, notificationIDs[start:end]).
			OrderDesc(cols.CreatedAt).
			All()
		if err != nil {
			return nil, err
		}
		for _, record := range records {
			var delivery entity.SysNotificationDelivery
			if err = record.Struct(&delivery); err != nil {
				return nil, err
			}
			out = append(out, delivery)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return deliveryTime(out[i]).After(deliveryTime(out[j]))
	})
	return out, nil
}

// reminderUserNames 复用 userNames 的分批查询，并把可空姓名转成字符串视图；
// 已删除用户不在 map 中，调用方回退显示占位名。
func reminderUserNames(ctx context.Context, userIDs []string) (map[string]string, error) {
	names, err := userNames(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(names))
	for id, name := range names {
		if name != nil {
			out[id] = *name
		}
	}
	return out, nil
}

// reminderRecipientIDsOf 提取计划行的接收人 ID。
func reminderRecipientIDsOf(rows []entity.TcTaskReminder) []string {
	idsValue := make([]string, 0, len(rows))
	for _, row := range rows {
		idsValue = append(idsValue, row.RecipientId)
	}
	return idsValue
}

// reminderHistoryUserIDs 汇总历史展示需要解析姓名的用户 ID（操作人、接收人、计划接收人）。
func reminderHistoryUserIDs(
	events []entity.SysNotification,
	deliveries []entity.SysNotificationDelivery,
	planned []entity.TcTaskReminder,
) []string {
	idsValue := make([]string, 0, len(events)+len(deliveries)+len(planned))
	for _, event := range events {
		idsValue = append(idsValue, event.OperatorId)
	}
	for _, delivery := range deliveries {
		idsValue = append(idsValue, delivery.RecipientId)
	}
	idsValue = append(idsValue, reminderRecipientIDsOf(planned)...)
	return idsValue
}

// reminderNotificationIDsOf 提取事件 ID，用于批量查投递行。
func reminderNotificationIDsOf(events []entity.SysNotification) []string {
	idsValue := make([]string, 0, len(events))
	for _, event := range events {
		idsValue = append(idsValue, event.Id)
	}
	return idsValue
}

// reminderKindOf 归一化提醒类型；未知值按执行人提醒展示。
func reminderKindOf(value string) string {
	if value == reminderKindNode {
		return reminderKindNode
	}
	return reminderKindExecutor
}

// reminderNameOf 取用户姓名；查不到时回退「已删除用户」，保证历史可读。
func reminderNameOf(names map[string]string, userID string) string {
	if name, ok := names[userID]; ok && name != "" {
		return name
	}
	return reminderUnknownUserLabel
}

// reminderNotificationByDedupe 按 dedupe_key 查已有通知；不存在返回 (nil,nil)。
// 这是手动提醒幂等的判定点，包含 cooldown 占位事件。
func reminderNotificationByDedupe(
	ctx context.Context, tx gdb.TX, dedupeKey string,
) (*entity.SysNotification, error) {
	cols := dao.SysNotification.Columns()
	record, err := dao.SysNotification.Ctx(ctx).TX(tx).
		Where(cols.DedupeKey, dedupeKey).
		One()
	if err != nil || record.IsEmpty() {
		return nil, err
	}
	var notification entity.SysNotification
	if err = record.Struct(&notification); err != nil {
		return nil, err
	}
	return &notification, nil
}

// recentManualReminder 判断接收人在冷却窗口内是否已收到过手动提醒。
// 只统计类型为 task.reminder.manual 的实际投递，cooldown 占位事件不参与，
// 否则连续重试会被自身写下的跳过记录永久拦截。
func recentManualReminder(
	ctx context.Context, tx gdb.TX, taskID, recipientID string, now time.Time,
) (bool, error) {
	cutoff := now.Add(-reminderCooldownMinutes * time.Minute)
	value, err := g.DB().Model("sys_notification n").TX(tx).
		InnerJoin("sys_notification_delivery d", "d.notification_id = n.id").
		Where("n.source_type", reminderSourceManual).
		Where("n.source_id", taskID).
		Where("n.type", "task.reminder.manual").
		Where("d.recipient_id", recipientID).
		WhereGTE("n.created_at", gtime.New(cutoff)).
		Fields("n.id").
		One()
	if err != nil {
		return false, err
	}
	return !value.IsEmpty(), nil
}

// redactReminderDeliveryError 对非管理员脱敏投递错误。
// 仅放行可行动的两类配置提示，其余统一为通用文案，避免泄露网关细节。
func redactReminderDeliveryError(message string, admin bool) *string {
	message = strings.TrimSpace(message)
	if message == "" {
		return nil
	}
	if admin || message == "未配置有效的联系电话" || message == "未配置有效的邮箱" {
		return &message
	}
	redacted := "投递失败，请联系管理员"
	return &redacted
}

// eventTime 取通知创建时间；nil 返回零值，排序时自然沉底。
func eventTime(event entity.SysNotification) time.Time {
	if event.CreatedAt == nil {
		return time.Time{}
	}
	return event.CreatedAt.Time
}

// deliveryTime 取投递创建时间；nil 返回零值。
func deliveryTime(delivery entity.SysNotificationDelivery) time.Time {
	if delivery.CreatedAt == nil {
		return time.Time{}
	}
	return delivery.CreatedAt.Time
}
