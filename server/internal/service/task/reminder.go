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
func GetTaskReminderPreview(ctx context.Context, userID, taskID string) (*ReminderPreview, error) {
	task, err := loadReminderTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	allowed, err := canRemindTask(ctx, userID, task)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权查看任务提醒计划")
	}
	upcoming, err := pendingRemindersOf(ctx, task.Id, gtime.Now())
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
func GetTaskReminderHistory(ctx context.Context, userID, taskID string) (*ReminderHistory, error) {
	task, err := loadReminderTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	allowed, err := canRemindTask(ctx, userID, task)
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
	upcoming, err := pendingRemindersOf(ctx, task.Id, gtime.Now())
	if err != nil {
		return nil, err
	}
	plannedRows := upcoming
	if len(plannedRows) > reminderHistoryPlanLimit {
		plannedRows = plannedRows[:reminderHistoryPlanLimit]
	}
	actions, err := reminderActionIDs(ctx, task.Id)
	if err != nil {
		return nil, err
	}
	reminderIDs, err := reminderIDsOfTask(ctx, task.Id)
	if err != nil {
		return nil, err
	}
	events, err := reminderHistoryNotifications(ctx, task.Id, actions, reminderIDs)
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
func SendManualReminder(
	ctx context.Context, userID, taskID string, input ManualReminderInput,
) (*ManualReminderResult, error) {
	recipientIDs, err := normalizeManualRecipients(input.RecipientIds)
	if err != nil {
		return nil, err
	}
	channels := normalizeReminderChannels(input.Channels)
	if len(channels) == 0 || len(channels) != len(input.Channels) {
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
		task, err := lockReminderTask(ctx, tx, taskID)
		if err != nil {
			return err
		}
		allowed, err := canRemindTaskTx(ctx, tx, userID, task)
		if err != nil {
			return err
		}
		if !allowed {
			return gerror.NewCode(consts.CodeForbidden, "无权发送任务提醒")
		}
		candidates, err := reminderCandidateUsers(ctx, tx, task)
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
			key := eventKeyOf("task.reminder", task.Id, userID, requestID, recipientID)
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
			recent, err := recentManualReminder(ctx, tx, task.Id, recipientID, now.Time)
			if err != nil {
				return err
			}
			if recent {
				if _, err = dao.SysNotification.Ctx(ctx).TX(tx).Data(do.SysNotification{
					Id: ids.New(), Type: "task.reminder.cooldown",
					SourceType: reminderSourceManual, SourceId: task.Id,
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
				Type: "task.reminder.manual", SourceType: reminderSourceManual, SourceID: task.Id,
				Title: "任务提醒：" + task.Name, Content: "请及时查看并处理任务。",
				Path: reminderPathPrefix + task.Id, OperatorID: userID, DedupeKey: key,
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

func loadReminderTask(ctx context.Context, taskID string) (entity.TcTask, error) {
	cols := dao.TcTask.Columns()
	record, err := dao.TcTask.Ctx(ctx).
		Where(cols.Id, taskID).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil {
		return entity.TcTask{}, err
	}
	if record.IsEmpty() {
		return entity.TcTask{}, gerror.NewCode(consts.CodeNotFound, "任务不存在")
	}
	var task entity.TcTask
	if err = record.Struct(&task); err != nil {
		return entity.TcTask{}, err
	}
	return task, nil
}

func lockReminderTask(ctx context.Context, tx gdb.TX, taskID string) (entity.TcTask, error) {
	cols := dao.TcTask.Columns()
	record, err := dao.TcTask.Ctx(ctx).TX(tx).
		Where(cols.Id, taskID).
		WhereNull(cols.DeletedAt).
		LockUpdate().
		One()
	if err != nil {
		return entity.TcTask{}, err
	}
	if record.IsEmpty() {
		return entity.TcTask{}, gerror.NewCode(consts.CodeNotFound, "任务不存在")
	}
	var task entity.TcTask
	if err = record.Struct(&task); err != nil {
		return entity.TcTask{}, err
	}
	return task, nil
}

func canRemindTask(ctx context.Context, userID string, task entity.TcTask) (bool, error) {
	admin, err := IsAdmin(ctx, userID)
	if err != nil || admin {
		return admin, err
	}
	if task.CreatorId == userID || task.ExecutorId == userID {
		return true, nil
	}
	return IsParticipant(ctx, task.Id, userID)
}

func canRemindTaskTx(ctx context.Context, tx gdb.TX, userID string, task entity.TcTask) (bool, error) {
	admin, err := IsAdmin(ctx, userID)
	if err != nil || admin {
		return admin, err
	}
	if task.CreatorId == userID || task.ExecutorId == userID {
		return true, nil
	}
	cols := dao.TcMember.Columns()
	count, err := dao.TcMember.Ctx(ctx).TX(tx).
		Where(cols.TaskId, task.Id).
		Where(cols.UserId, userID).
		WhereNull(cols.DeletedAt).
		Count()
	return count > 0, err
}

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

func reminderActionIDs(ctx context.Context, taskID string) ([]string, error) {
	cols := dao.TcAction.Columns()
	records, err := dao.TcAction.Ctx(ctx).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		Fields(cols.Id).
		All()
	if err != nil {
		return nil, err
	}
	idsValue := make([]string, 0, len(records))
	for _, record := range records {
		idsValue = append(idsValue, record[cols.Id].String())
	}
	return idsValue, nil
}

func reminderIDsOfTask(ctx context.Context, taskID string) ([]string, error) {
	cols := dao.TcTaskReminder.Columns()
	records, err := dao.TcTaskReminder.Ctx(ctx).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		Fields(cols.Id).
		All()
	if err != nil {
		return nil, err
	}
	idsValue := make([]string, 0, len(records))
	for _, record := range records {
		idsValue = append(idsValue, record[cols.Id].String())
	}
	return idsValue, nil
}

func reminderHistoryNotifications(
	ctx context.Context, taskID string, actionIDs, reminderIDs []string,
) ([]entity.SysNotification, error) {
	all := make([]entity.SysNotification, 0)
	manual, err := reminderNotificationsBySource(ctx, reminderSourceManual, []string{taskID}, "task.reminder.manual")
	if err != nil {
		return nil, err
	}
	all = append(all, manual...)
	actionEvents, err := reminderNotificationsBySource(ctx, "task_action", actionIDs, "action.unviewed")
	if err != nil {
		return nil, err
	}
	all = append(all, actionEvents...)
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

func reminderUserNames(ctx context.Context, userIDs []string) (map[string]string, error) {
	names := map[string]string{}
	userIDs = uniqueStrings(userIDs)
	if len(userIDs) == 0 {
		return names, nil
	}
	cols := dao.SysUser.Columns()
	for start := 0; start < len(userIDs); start += 200 {
		end := start + 200
		if end > len(userIDs) {
			end = len(userIDs)
		}
		records, err := dao.SysUser.Ctx(ctx).
			WhereIn(cols.Id, userIDs[start:end]).
			Fields(cols.Id, cols.Name).
			All()
		if err != nil {
			return nil, err
		}
		for _, record := range records {
			names[record[cols.Id].String()] = record[cols.Name].String()
		}
	}
	return names, nil
}

func reminderRecipientIDsOf(rows []entity.TcTaskReminder) []string {
	idsValue := make([]string, 0, len(rows))
	for _, row := range rows {
		idsValue = append(idsValue, row.RecipientId)
	}
	return idsValue
}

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

func reminderNotificationIDsOf(events []entity.SysNotification) []string {
	idsValue := make([]string, 0, len(events))
	for _, event := range events {
		idsValue = append(idsValue, event.Id)
	}
	return idsValue
}

func reminderKindOf(value string) string {
	if value == reminderKindNode {
		return reminderKindNode
	}
	return reminderKindExecutor
}

func reminderNameOf(names map[string]string, userID string) string {
	if name, ok := names[userID]; ok && name != "" {
		return name
	}
	return reminderUnknownUserLabel
}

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

func eventTime(event entity.SysNotification) time.Time {
	if event.CreatedAt == nil {
		return time.Time{}
	}
	return event.CreatedAt.Time
}

func deliveryTime(delivery entity.SysNotificationDelivery) time.Time {
	if delivery.CreatedAt == nil {
		return time.Time{}
	}
	return delivery.CreatedAt.Time
}
