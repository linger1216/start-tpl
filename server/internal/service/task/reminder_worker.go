package task

import (
	"context"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/workday"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	noticesvc "stacktpl/server/internal/service/notice"
)

const (
	reminderBatchLimit     = 100
	reminderPathPrefix     = "/task-close/"
	reminderNotificationID = "task.schedule:"
)

var phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 -]{5,30}$`)

// ProcessDueReminders 扫描到点的待发提醒并逐个投递。
// 调度任务本身已有 claim/lease,这里不再为单行加锁;event_key 保证幂等。
func ProcessDueReminders(ctx context.Context) error {
	now := gtime.Now()
	cols := dao.TcTaskReminder.Columns()
	records, err := dao.TcTaskReminder.Ctx(ctx).
		Where(cols.ReminderStatus, reminderStatusPending).
		WhereLTE(cols.ScheduledAt, now).
		WhereNull(cols.DeletedAt).
		OrderAsc(cols.ScheduledAt).
		Limit(reminderBatchLimit).
		Fields(cols.Id).
		All()
	if err != nil {
		return err
	}
	for _, record := range records {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err = processOneReminder(ctx, record[cols.Id].String(), now.Time); err != nil {
			g.Log().Warningf(ctx, "任务提醒投递失败 reminder=%s: %v", record[cols.Id].String(), err)
		}
	}
	return nil
}

type reminderDelivery struct {
	ReminderID string
	EventKey   string
	TaskID     string
	TaskName   string
	Kind       string
	Channels   []string
	Recipient  entity.SysUser
}

func processOneReminder(ctx context.Context, reminderID string, now time.Time) error {
	inApp, shouldSend, err := prepareReminderDelivery(ctx, reminderID, now)
	if err != nil || !shouldSend {
		return err
	}
	if len(inApp) > 0 {
		noticesvc.PublishInApp(inApp)
	}
	return nil
}

// prepareReminderDelivery 在事务内锁任务与提醒,决定是否投递或取消 / 顺延；
// 以 SendTx 与状态翻转同事务提交，消除「提交后、发送前」任务被删/结束的窗口。
func prepareReminderDelivery(
	ctx context.Context, reminderID string, now time.Time,
) ([]string, bool, error) {
	inApp := make([]string, 0)
	shouldSend := false
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		inApp = inApp[:0]
		shouldSend = false
		reminderCols := dao.TcTaskReminder.Columns()
		probe, err := dao.TcTaskReminder.Ctx(ctx).TX(tx).
			Where(reminderCols.Id, reminderID).
			Fields(reminderCols.TaskId).
			One()
		if err != nil {
			return err
		}
		if probe.IsEmpty() {
			return nil
		}
		taskID := probe[reminderCols.TaskId].String()

		taskCols := dao.TcTask.Columns()
		taskRecord, err := dao.TcTask.Ctx(ctx).TX(tx).
			Where(taskCols.Id, taskID).
			LockUpdate().
			One()
		if err != nil {
			return err
		}
		reminderRecord, err := dao.TcTaskReminder.Ctx(ctx).TX(tx).
			Where(reminderCols.Id, reminderID).
			LockUpdate().
			One()
		if err != nil || reminderRecord.IsEmpty() {
			return err
		}
		var reminder entity.TcTaskReminder
		if err = reminderRecord.Struct(&reminder); err != nil {
			return err
		}
		if reminder.ReminderStatus != reminderStatusPending || reminder.ScheduledAt == nil ||
			reminder.ScheduledAt.Time.After(now) {
			return nil
		}
		if taskRecord.IsEmpty() {
			return cancelReminderRow(ctx, tx, reminderID, now)
		}
		var task entity.TcTask
		if err = taskRecord.Struct(&task); err != nil {
			return err
		}
		if terminalTask(task) || !reminderEligible(ctx, tx, task, reminder) {
			return cancelReminderRow(ctx, tx, reminderID, now)
		}
		user, err := reminderRecipient(ctx, tx, reminder.RecipientId)
		if err != nil || user == nil {
			return cancelReminderRow(ctx, tx, reminderID, now)
		}
		channels := channelsOfJSON(reminder.Channels)
		if len(channels) == 0 {
			return cancelReminderRow(ctx, tx, reminderID, now)
		}
		// 迟到投递落在非工作日:不发,挪到下一个工作日的计划时刻。
		if !workday.IsWorkingDay(now) {
			next := workday.NextWorkingDayAt(now, reminder.ScheduledAt.Time.Hour(), reminder.ScheduledAt.Time.Minute())
			_, err = dao.TcTaskReminder.Ctx(ctx).TX(tx).
				Where(reminderCols.Id, reminderID).
				Where(reminderCols.ReminderStatus, reminderStatusPending).
				Data(do.TcTaskReminder{ScheduledAt: gtime.New(next), UpdatedAt: gtime.NewFromTime(now)}).
				Update()
			return err
		}
		delivery := reminderDelivery{
			ReminderID: reminder.Id, EventKey: reminder.EventKey, TaskID: task.Id,
			TaskName: task.Name, Kind: reminder.Kind, Channels: channels, Recipient: *user,
		}
		// 旧版先发通知后改状态可能遗留「pending + 已发通知」；按 DedupeKey 幂等收口，
		// 直接标记 sent，不重复投递。
		noticeCols := dao.SysNotification.Columns()
		existingNotice, noticeErr := dao.SysNotification.Ctx(ctx).TX(tx).
			Where(noticeCols.DedupeKey, reminderNotificationID+delivery.EventKey).
			Fields(noticeCols.Id).One()
		if noticeErr != nil {
			return noticeErr
		}
		if !existingNotice.IsEmpty() {
			_, err = dao.TcTaskReminder.Ctx(ctx).TX(tx).
				Where(reminderCols.Id, reminderID).
				Where(reminderCols.ReminderStatus, reminderStatusPending).
				Data(do.TcTaskReminder{
					ReminderStatus: reminderStatusSent, UpdatedAt: gtime.NewFromTime(now),
				}).Update()
			return err
		}
		recipients := make([]noticesvc.Recipient, 0, len(delivery.Channels))
		for _, channel := range delivery.Channels {
			target := ""
			if channel != "in_app" {
				target = reminderTargetOf(channel, delivery.Recipient.Email, delivery.Recipient.Phone)
			}
			recipients = append(recipients, noticesvc.Recipient{
				UserID: delivery.Recipient.Id, Channel: channel, Target: target,
			})
			if channel == "in_app" {
				inApp = append(inApp, delivery.Recipient.Id)
			}
		}
		if _, _, err = noticesvc.SendTx(ctx, tx, noticesvc.SendInput{
			Type:       reminderNotificationType(delivery.Kind),
			SourceType: reminderSourceScheduled,
			SourceID:   delivery.ReminderID,
			Title:      reminderNotificationTitle(delivery.Kind, delivery.TaskName),
			Content:    reminderNotificationContent(delivery.Kind),
			Path:       reminderPathPrefix + delivery.TaskID,
			Level:      noticesvc.LevelWarn,
			DedupeKey:  reminderNotificationID + delivery.EventKey,
			Recipients: recipients,
		}); err != nil {
			return err
		}
		if _, err = dao.TcTaskReminder.Ctx(ctx).TX(tx).
			Where(reminderCols.Id, reminderID).
			Where(reminderCols.ReminderStatus, reminderStatusPending).
			Data(do.TcTaskReminder{
				ReminderStatus: reminderStatusSent, UpdatedAt: gtime.NewFromTime(now),
			}).Update(); err != nil {
			return err
		}
		shouldSend = true
		return nil
	})
	return inApp, shouldSend, err
}

func reminderEligible(
	ctx context.Context, tx gdb.TX, task entity.TcTask, reminder entity.TcTaskReminder,
) bool {
	if reminder.Kind == reminderKindNode {
		if reminder.ActionId == "" {
			return false
		}
		cols := dao.TcAction.Columns()
		record, err := dao.TcAction.Ctx(ctx).TX(tx).
			Where(cols.Id, reminder.ActionId).
			Where(cols.TaskId, task.Id).
			WhereNull(cols.DeletedAt).
			One()
		if err != nil || record.IsEmpty() {
			return false
		}
		return record[cols.ActionStatus].String() == actionStatusActive &&
			record[cols.ViewedAt].IsNil() &&
			record[cols.AssigneeId].String() == reminder.RecipientId
	}
	if task.DueAt == nil {
		return false
	}
	if task.ExecutorId != "" {
		return task.ExecutorId == reminder.RecipientId
	}
	return task.CreatorId == reminder.RecipientId
}

func reminderRecipient(ctx context.Context, tx gdb.TX, userID string) (*entity.SysUser, error) {
	cols := dao.SysUser.Columns()
	record, err := dao.SysUser.Ctx(ctx).TX(tx).
		Where(cols.Id, userID).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil || record.IsEmpty() {
		return nil, err
	}
	var user entity.SysUser
	if err = record.Struct(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func cancelReminderRow(ctx context.Context, tx gdb.TX, reminderID string, now time.Time) error {
	cols := dao.TcTaskReminder.Columns()
	_, err := dao.TcTaskReminder.Ctx(ctx).TX(tx).
		Where(cols.Id, reminderID).
		Where(cols.ReminderStatus, reminderStatusPending).
		Data(do.TcTaskReminder{
			ReminderStatus: reminderStatusCancelled, UpdatedAt: gtime.NewFromTime(now),
		}).Update()
	return err
}

func reminderTargetOf(channel, email, phone string) string {
	switch strings.TrimSpace(channel) {
	case "sms":
		phone = strings.TrimSpace(phone)
		if phonePattern.MatchString(phone) {
			return phone
		}
		return ""
	case "email":
		email = strings.TrimSpace(email)
		address, err := mail.ParseAddress(email)
		if err == nil && address.Address == email {
			return email
		}
		return ""
	default:
		return ""
	}
}

func reminderNotificationType(kind string) string {
	if kind == reminderKindNode {
		return "action.unviewed"
	}
	return "task.deadline"
}

func reminderNotificationTitle(kind, taskName string) string {
	if kind == reminderKindNode {
		return "待查看：" + taskName
	}
	return "截止提醒：" + taskName
}

func reminderNotificationContent(kind string) string {
	if kind == reminderKindNode {
		return "您有一项未查看的审批或征询。"
	}
	return "任务即将到达截止时间。"
}
