// Package notice 实现站内通知、投递记录与外部渠道投递 worker。
package notice

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/mailer"
	"stacktpl/server/internal/library/sse"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

const (
	// LevelInfo 等是通知展示级别。
	LevelInfo    = "info"
	LevelSuccess = "success"
	LevelWarn    = "warn"
	LevelDanger  = "danger"

	titleMax  = 128
	bodyMax   = 2000
	pathMax   = 255
	pageLimit = 500

	statusPending    = "pending"
	statusProcessing = "processing"
	statusSent       = "sent"
	statusFailed     = "failed"
	statusCancelled  = "cancelled"

	channelInApp = "in_app"
	channelEmail = "email"
	channelSMS   = "sms"

	maxDeliveries = 5
	leaseSeconds  = 120
)

var pathPattern = regexp.MustCompile(`^/[A-Za-z0-9\-/_.[\]]*$`)

var levels = map[string]bool{LevelInfo: true, LevelSuccess: true, LevelWarn: true, LevelDanger: true}

// Row 是「我的通知」的一行。
type Row struct {
	Id         string      `json:"id"`
	Title      string      `json:"title"`
	Body       *string     `json:"body"`
	Path       *string     `json:"path"`
	Level      string      `json:"level"`
	Read       bool        `json:"read"`
	CreateTime *gtime.Time `json:"createTime"`
}

// ListResult 是通知列表 + 未读数。
type ListResult struct {
	Items  []Row `json:"items"`
	Unread int   `json:"unread"`
}

// CreateInput 是手动通知入参。
type CreateInput struct {
	UserIDs []string
	Title   string
	Body    string
	Path    string
	Level   string
}

// Recipient 是通用通知的一个收件渠道。
type Recipient struct {
	UserID  string
	Channel string
	Target  string
}

// SendInput 是业务模块创建通知的统一入参。
type SendInput struct {
	Type       string
	SourceType string
	SourceID   string
	Title      string
	Content    string
	Path       string
	Level      string
	OperatorID string
	DedupeKey  string
	Recipients []Recipient
}

// DeliveryRow 是投递记录。
type DeliveryRow struct {
	Id            string      `json:"id"`
	Title         string      `json:"title"`
	RecipientName *string     `json:"recipientName"`
	Channel       string      `json:"channel"`
	Status        string      `json:"status"`
	Attempts      int         `json:"attempts"`
	Error         *string     `json:"error"`
	CreatedAt     *gtime.Time `json:"createdAt"`
}

// AttemptRow 是单次投递尝试。
type AttemptRow struct {
	Id         string      `json:"id"`
	Number     int         `json:"number"`
	Status     string      `json:"status"`
	Provider   *string     `json:"provider"`
	Error      *string     `json:"error"`
	StartedAt  *gtime.Time `json:"startedAt"`
	FinishedAt *gtime.Time `json:"finishedAt"`
}

// List 返回当前用户最近的通知与未读数。
func List(ctx context.Context, userID string, limit int) (*ListResult, error) {
	if limit <= 0 || limit > pageLimit {
		limit = 10
	}
	cols := dao.SysNotificationDelivery.Columns()
	query := dao.SysNotificationDelivery.Ctx(ctx).
		Where(cols.RecipientId, userID).
		Where(cols.Channel, channelInApp).
		Where(cols.Status, statusSent)
	unread, err := query.Clone().WhereNull(cols.ReadAt).Count()
	if err != nil {
		return nil, err
	}
	records, err := query.OrderDesc(cols.CreatedAt).Limit(limit).All()
	if err != nil {
		return nil, err
	}
	items, err := rowsFromDeliveries(ctx, records)
	if err != nil {
		return nil, err
	}
	return &ListResult{Items: items, Unread: unread}, nil
}

// MarkRead 标记一条通知已读。
func MarkRead(ctx context.Context, userID, deliveryID string) error {
	cols := dao.SysNotificationDelivery.Columns()
	_, err := dao.SysNotificationDelivery.Ctx(ctx).
		Where(cols.Id, deliveryID).
		Where(cols.RecipientId, userID).
		Where(cols.Channel, channelInApp).
		WhereNull(cols.ReadAt).
		Data(do.SysNotificationDelivery{ReadAt: gtime.Now(), UpdatedAt: gtime.Now()}).
		Update()
	return err
}

// MarkAllRead 标记当前用户全部站内通知已读,返回本次更新条数。
func MarkAllRead(ctx context.Context, userID string) (int, error) {
	cols := dao.SysNotificationDelivery.Columns()
	result, err := dao.SysNotificationDelivery.Ctx(ctx).
		Where(cols.RecipientId, userID).
		Where(cols.Channel, channelInApp).
		WhereNull(cols.ReadAt).
		Data(do.SysNotificationDelivery{ReadAt: gtime.Now(), UpdatedAt: gtime.Now()}).
		Update()
	if err != nil {
		return 0, err
	}
	affected, _ := result.RowsAffected()
	return int(affected), nil
}

// Create 创建一条手动站内通知;收件人必须都存在。
func Create(ctx context.Context, actorID string, input CreateInput) (int, error) {
	recipients := dedupe(input.UserIDs)
	if len(recipients) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少要选一个收件人")
	}
	items := make([]Recipient, 0, len(recipients))
	for _, userID := range recipients {
		items = append(items, Recipient{UserID: userID, Channel: channelInApp})
	}
	_, created, err := Send(ctx, SendInput{
		Type: "notice.manual", Title: input.Title, Content: input.Body, Path: input.Path,
		Level: input.Level, OperatorID: actorID, Recipients: items,
	})
	return created, err
}

// sendResult 是一次通知写入的结果;in_app 收件人由调用方在事务提交后推送 SSE。
type sendResult struct {
	NotificationID string
	Recipients     []Recipient
}

// Send 创建通知并写入各渠道投递;同一 DedupeKey 重试返回已存在的事件。
// 外部投递只入队,SMTP / SSE 都在事务提交后处理。
func Send(ctx context.Context, input SendInput) (string, int, error) {
	result := sendResult{}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var sendErr error
		result, sendErr = sendInTx(ctx, tx, input)
		return sendErr
	})
	if err != nil {
		if dedupeKey := strings.TrimSpace(input.DedupeKey); dedupeKey != "" {
			if existing, findErr := notificationByDedupe(ctx, dedupeKey); findErr == nil && existing != "" {
				return existing, 0, nil
			}
		}
		return "", 0, err
	}
	for _, recipient := range result.Recipients {
		if recipient.Channel == channelInApp {
			PublishInApp([]string{recipient.UserID})
		}
	}
	return result.NotificationID, len(result.Recipients), nil
}

// SendTx 在调用方事务内创建通知。只写库,不推送 SSE;
// 调用方必须在事务提交后自行调用 PublishInApp。
func SendTx(ctx context.Context, tx gdb.TX, input SendInput) (string, int, error) {
	result, err := sendInTx(ctx, tx, input)
	if err != nil {
		return "", 0, err
	}
	return result.NotificationID, len(result.Recipients), nil
}

func sendInTx(ctx context.Context, tx gdb.TX, input SendInput) (sendResult, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return sendResult{}, gerror.NewCode(consts.CodeBadRequest, "标题不能为空")
	}
	title = truncateRunes(title, titleMax)
	content := truncateRunes(strings.TrimSpace(input.Content), bodyMax)
	path := safePath(input.Path)
	level := strings.TrimSpace(input.Level)
	if level == "" {
		level = LevelInfo
	}
	if !levels[level] {
		return sendResult{}, gerror.NewCode(consts.CodeBadRequest, "通知级别不合法")
	}
	kind := strings.TrimSpace(input.Type)
	if kind == "" {
		kind = "notice.manual"
	}
	dedupeKey := strings.TrimSpace(input.DedupeKey)
	if dedupeKey == "" {
		dedupeKey = ids.New()
	}
	recipients, userIDs, err := normalizeRecipients(input.Recipients)
	if err != nil {
		return sendResult{}, err
	}
	if len(recipients) == 0 {
		return sendResult{}, gerror.NewCode(consts.CodeBadRequest, "至少要选一个收件人")
	}
	if len(recipients) > pageLimit {
		return sendResult{}, gerror.NewCodef(consts.CodeBadRequest, "一次最多通知 %d 个渠道", pageLimit)
	}
	userCols := dao.SysUser.Columns()
	count, err := dao.SysUser.Ctx(ctx).TX(tx).
		WhereIn(userCols.Id, userIDs).
		WhereNull(userCols.DeletedAt).
		Count()
	if err != nil {
		return sendResult{}, err
	}
	if count != len(userIDs) {
		return sendResult{}, gerror.NewCode(
			consts.CodePreconditionFailed, "有收件人不存在(或已删除),别往不存在的人身上发通知",
		)
	}
	now := gtime.Now()
	notificationID := ids.New()
	if _, err = dao.SysNotification.Ctx(ctx).TX(tx).Data(do.SysNotification{
		Id: notificationID, Type: kind, SourceType: input.SourceType, SourceId: input.SourceID,
		Title: title, Content: content, Path: path, Level: level,
		OperatorId: input.OperatorID, DedupeKey: dedupeKey, CreatedAt: now,
	}).Insert(); err != nil {
		return sendResult{}, err
	}
	rows := make([]do.SysNotificationDelivery, 0, len(recipients))
	for _, recipient := range recipients {
		row := do.SysNotificationDelivery{
			Id: ids.New(), NotificationId: notificationID, RecipientId: recipient.UserID,
			Channel: recipient.Channel, CreatedAt: now, UpdatedAt: now,
		}
		switch recipient.Channel {
		case channelInApp:
			row.Status = statusSent
			row.SentAt = now
		case channelEmail, channelSMS:
			row.Target = recipient.Target
			if recipient.Target == "" {
				row.Status = statusFailed
				row.LastError = "未配置有效的" + channelLabel(recipient.Channel)
			} else {
				row.Status = statusPending
				row.NextAttemptAt = now
			}
		}
		rows = append(rows, row)
	}
	if _, err = dao.SysNotificationDelivery.Ctx(ctx).TX(tx).Data(rows).Insert(); err != nil {
		return sendResult{}, err
	}
	return sendResult{NotificationID: notificationID, Recipients: recipients}, nil
}

// PublishInApp 在事务提交后推送给站内通知订阅者。
func PublishInApp(userIDs []string) {
	for _, userID := range dedupe(userIDs) {
		sse.Default.Publish("notice:" + userID)
	}
}

// CancelPendingBySource 取消来源事件下尚未投递的通知投递(事务内只改库)。
func CancelPendingBySource(ctx context.Context, tx gdb.TX, sourceType string, sourceIDs []string) error {
	if len(sourceIDs) == 0 {
		return nil
	}
	now := gtime.Now()
	notificationCols := dao.SysNotification.Columns()
	deliveryCols := dao.SysNotificationDelivery.Columns()
	for _, chunk := range chunksOf(sourceIDs, 200) {
		records, err := dao.SysNotification.Ctx(ctx).TX(tx).
			Where(notificationCols.SourceType, sourceType).
			WhereIn(notificationCols.SourceId, chunk).
			Fields(notificationCols.Id).
			All()
		if err != nil {
			return err
		}
		if len(records) == 0 {
			continue
		}
		notificationIDs := make([]string, 0, len(records))
		for _, record := range records {
			notificationIDs = append(notificationIDs, record[notificationCols.Id].String())
		}
		_, err = dao.SysNotificationDelivery.Ctx(ctx).TX(tx).
			WhereIn(deliveryCols.NotificationId, notificationIDs).
			Where(
				"(("+deliveryCols.Status+" = ?) OR ("+deliveryCols.Status+" = ? AND ("+
					deliveryCols.LockedUntil+" IS NULL OR "+deliveryCols.LockedUntil+" <= ?)))",
				statusPending, statusProcessing, now,
			).
			Data(g.Map{
				deliveryCols.Status:        statusCancelled,
				deliveryCols.NextAttemptAt: gdb.Raw("NULL"),
				deliveryCols.LockedUntil:   gdb.Raw("NULL"),
				deliveryCols.LockToken:     "",
				deliveryCols.UpdatedAt:     now,
			}).Update()
		if err != nil {
			return err
		}
	}
	return nil
}

func chunksOf(values []string, size int) [][]string {
	if size <= 0 {
		size = 200
	}
	chunks := make([][]string, 0, (len(values)+size-1)/size)
	for start := 0; start < len(values); start += size {
		end := start + size
		if end > len(values) {
			end = len(values)
		}
		chunks = append(chunks, values[start:end])
	}
	return chunks
}

func normalizeRecipients(items []Recipient) ([]Recipient, []string, error) {
	seen := map[string]bool{}
	recipients := make([]Recipient, 0, len(items))
	userIDs := make([]string, 0, len(items))
	seenUser := map[string]bool{}
	for _, item := range items {
		item.UserID = strings.TrimSpace(item.UserID)
		item.Channel = strings.TrimSpace(item.Channel)
		item.Target = strings.TrimSpace(item.Target)
		if item.UserID == "" {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "收件人不能为空")
		}
		if item.Channel != channelInApp && item.Channel != channelEmail && item.Channel != channelSMS {
			return nil, nil, gerror.NewCodef(consts.CodeBadRequest, "不支持的投递渠道: %s", item.Channel)
		}
		key := item.UserID + ":" + item.Channel
		if seen[key] {
			continue
		}
		seen[key] = true
		recipients = append(recipients, item)
		if !seenUser[item.UserID] {
			seenUser[item.UserID] = true
			userIDs = append(userIDs, item.UserID)
		}
	}
	return recipients, userIDs, nil
}

func channelLabel(channel string) string {
	if channel == channelEmail {
		return "邮箱"
	}
	return "联系电话"
}

// History 返回投递记录。
func History(ctx context.Context, limit int) ([]DeliveryRow, error) {
	if limit <= 0 || limit > pageLimit {
		limit = 100
	}
	cols := dao.SysNotificationDelivery.Columns()
	records, err := dao.SysNotificationDelivery.Ctx(ctx).
		OrderDesc(cols.CreatedAt).Limit(limit).All()
	if err != nil {
		return nil, err
	}
	notifications, err := notificationsByIDs(ctx, columnValues(records, cols.NotificationId))
	if err != nil {
		return nil, err
	}
	users, err := usersByIDs(ctx, columnValues(records, cols.RecipientId))
	if err != nil {
		return nil, err
	}
	rows := make([]DeliveryRow, 0, len(records))
	for _, record := range records {
		var delivery entity.SysNotificationDelivery
		if err = record.Struct(&delivery); err != nil {
			return nil, err
		}
		item := DeliveryRow{
			Id: delivery.Id, Channel: delivery.Channel, Status: delivery.Status,
			Attempts: delivery.Attempts, CreatedAt: delivery.CreatedAt,
		}
		if n := notifications[delivery.NotificationId]; n != nil {
			item.Title = n.Title
		}
		if name, ok := users[delivery.RecipientId]; ok && name != "" {
			item.RecipientName = &name
		}
		if delivery.LastError != "" {
			errorText := delivery.LastError
			item.Error = &errorText
		}
		rows = append(rows, item)
	}
	return rows, nil
}

// Attempts 返回某条投递的尝试记录。
func Attempts(ctx context.Context, deliveryID string) ([]AttemptRow, error) {
	cols := dao.SysNotificationAttempt.Columns()
	records, err := dao.SysNotificationAttempt.Ctx(ctx).
		Where(cols.DeliveryId, deliveryID).
		OrderDesc(cols.AttemptNo).All()
	if err != nil {
		return nil, err
	}
	rows := make([]AttemptRow, 0, len(records))
	for _, record := range records {
		var attempt entity.SysNotificationAttempt
		if err = record.Struct(&attempt); err != nil {
			return nil, err
		}
		item := AttemptRow{
			Id: attempt.Id, Number: attempt.AttemptNo, Status: attempt.Status,
			StartedAt: attempt.StartedAt, FinishedAt: attempt.FinishedAt,
		}
		if attempt.Provider != "" {
			provider := attempt.Provider
			item.Provider = &provider
		}
		if attempt.Error != "" {
			message := attempt.Error
			item.Error = &message
		}
		rows = append(rows, item)
	}
	return rows, nil
}

// ProcessDue 扫描并处理到期投递;单条失败只记录日志,返回查询级错误。
func ProcessDue(ctx context.Context) error {
	cols := dao.SysNotificationDelivery.Columns()
	now := gtime.Now()
	records, err := dao.SysNotificationDelivery.Ctx(ctx).
		Where(
			"(("+cols.Status+" = ? AND ("+cols.NextAttemptAt+" IS NULL OR "+cols.NextAttemptAt+" <= ?)) OR ("+
				cols.Status+" = ? AND "+cols.LockedUntil+" <= ?))",
			statusPending, now, statusProcessing, now,
		).
		OrderAsc(cols.CreatedAt).
		Limit(20).
		Fields(cols.Id).
		All()
	if err != nil {
		return err
	}
	for _, record := range records {
		if err = processOne(ctx, record[cols.Id].String()); err != nil {
			g.Log().Warningf(ctx, "通知投递失败 delivery=%s: %v", record[cols.Id].String(), err)
		}
	}
	return nil
}

func processOne(ctx context.Context, deliveryID string) error {
	cols := dao.SysNotificationDelivery.Columns()
	token := ids.New()
	now := gtime.Now()
	lockedUntil := gtime.New(now.Add(leaseSeconds * time.Second))
	result, err := dao.SysNotificationDelivery.Ctx(ctx).
		Where(cols.Id, deliveryID).
		Where(
			"(("+cols.Status+" = ? AND ("+cols.NextAttemptAt+" IS NULL OR "+cols.NextAttemptAt+" <= ?)) OR ("+
				cols.Status+" = ? AND "+cols.LockedUntil+" <= ?))",
			statusPending, now, statusProcessing, now,
		).
		Data(do.SysNotificationDelivery{
			Status: statusProcessing, LockToken: token, LockedUntil: lockedUntil,
			Attempts: gdb.Raw(cols.Attempts + " + 1"), UpdatedAt: now,
		}).Update()
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected != 1 {
		return nil
	}
	record, err := dao.SysNotificationDelivery.Ctx(ctx).Where(cols.Id, deliveryID).Where(cols.LockToken, token).One()
	if err != nil || record.IsEmpty() {
		return err
	}
	var delivery entity.SysNotificationDelivery
	if err = record.Struct(&delivery); err != nil {
		return err
	}
	if delivery.Attempts > maxDeliveries {
		message := "重试次数已用尽,上次投递结果未知"
		_, _ = dao.SysNotificationAttempt.Ctx(ctx).Data(do.SysNotificationAttempt{
			Id: ids.New(), DeliveryId: deliveryID, AttemptNo: delivery.Attempts,
			Status: statusFailed, Error: message, StartedAt: now, FinishedAt: gtime.Now(),
		}).Insert()
		return finishDelivery(ctx, delivery, token, message)
	}
	notification, err := notificationByID(ctx, delivery.NotificationId)
	if err != nil {
		return err
	}
	if notification == nil {
		return finishDelivery(ctx, delivery, token, "通知主体不存在")
	}
	attemptID := ids.New()
	if _, err = dao.SysNotificationAttempt.Ctx(ctx).Data(do.SysNotificationAttempt{
		Id: attemptID, DeliveryId: deliveryID, AttemptNo: delivery.Attempts,
		Status: statusProcessing, StartedAt: now,
	}).Insert(); err != nil {
		return err
	}
	provider, messageID, sendErr := sendExternal(ctx, delivery, *notification)
	errorText := ""
	if sendErr != nil {
		errorText = truncateRunes(sendErr.Error(), 2000)
	}
	finished := gtime.Now()
	status := statusSent
	nextAttempt := (*gtime.Time)(nil)
	if sendErr != nil {
		status = statusPending
		if delivery.Attempts >= maxDeliveries {
			status = statusFailed
		} else {
			delay := 30 * time.Second * time.Duration(1<<(delivery.Attempts-1))
			if delay > time.Hour {
				delay = time.Hour
			}
			nextAttempt = gtime.New(finished.Add(delay))
		}
	}
	data := g.Map{
		cols.Status: status, cols.ProviderMessageId: messageID, cols.LastError: errorText,
		cols.NextAttemptAt: nextAttempt, cols.LockedUntil: gdb.Raw("NULL"), cols.LockToken: "",
		cols.UpdatedAt: finished,
	}
	if sendErr == nil {
		data[cols.SentAt] = finished
	}
	if _, err = dao.SysNotificationDelivery.Ctx(ctx).
		Where(cols.Id, deliveryID).Where(cols.Status, statusProcessing).Where(cols.LockToken, token).
		Data(data).Update(); err != nil {
		return err
	}
	attemptStatus := statusSent
	if sendErr != nil {
		attemptStatus = statusFailed
	}
	_, err = dao.SysNotificationAttempt.Ctx(ctx).Where(dao.SysNotificationAttempt.Columns().Id, attemptID).Data(do.SysNotificationAttempt{
		Status: attemptStatus, Provider: provider, Error: errorText, FinishedAt: finished,
	}).Update()
	return err
}

func finishDelivery(ctx context.Context, delivery entity.SysNotificationDelivery, token, message string) error {
	cols := dao.SysNotificationDelivery.Columns()
	_, err := dao.SysNotificationDelivery.Ctx(ctx).
		Where(cols.Id, delivery.Id).Where(cols.Status, statusProcessing).Where(cols.LockToken, token).
		Data(g.Map{
			cols.Status: statusFailed, cols.LastError: message, cols.LockedUntil: gdb.Raw("NULL"),
			cols.LockToken: "", cols.UpdatedAt: gtime.Now(),
		}).Update()
	return err
}

func sendExternal(ctx context.Context, delivery entity.SysNotificationDelivery, notification entity.SysNotification) (string, string, error) {
	target := strings.TrimSpace(delivery.Target)
	if target == "" {
		return "", "", fmt.Errorf("缺少投递目标")
	}
	switch delivery.Channel {
	case channelEmail:
		if strings.TrimSpace(os.Getenv("SMTP_HOST")) == "" {
			return "smtp", "", fmt.Errorf("邮件未配置 SMTP,未投递")
		}
		if err := mailer.SendNotice(ctx, target, notification.Title, notification.Content); err != nil {
			return "smtp", "", err
		}
		return "smtp", "", nil
	case channelSMS:
		return "unconfigured", "", fmt.Errorf("短信服务商未配置,未投递")
	default:
		return "", "", fmt.Errorf("不支持的外部投递渠道: %s", delivery.Channel)
	}
}

func rowsFromDeliveries(ctx context.Context, records gdb.Result) ([]Row, error) {
	cols := dao.SysNotificationDelivery.Columns()
	notifications, err := notificationsByIDs(ctx, columnValues(records, cols.NotificationId))
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		var delivery entity.SysNotificationDelivery
		if err = record.Struct(&delivery); err != nil {
			return nil, err
		}
		notification := notifications[delivery.NotificationId]
		if notification == nil {
			continue
		}
		item := Row{
			Id: delivery.Id, Title: notification.Title, Level: notification.Level,
			Read: delivery.ReadAt != nil, CreateTime: delivery.CreatedAt,
		}
		if notification.Content != "" {
			body := notification.Content
			item.Body = &body
		}
		if notification.Path != "" {
			path := notification.Path
			item.Path = &path
		}
		rows = append(rows, item)
	}
	return rows, nil
}

func notificationsByIDs(ctx context.Context, idsValue []string) (map[string]*entity.SysNotification, error) {
	out := map[string]*entity.SysNotification{}
	if len(idsValue) == 0 {
		return out, nil
	}
	cols := dao.SysNotification.Columns()
	records, err := dao.SysNotification.Ctx(ctx).WhereIn(cols.Id, idsValue).All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		var notification entity.SysNotification
		if err = record.Struct(&notification); err != nil {
			return nil, err
		}
		out[notification.Id] = &notification
	}
	return out, nil
}

func notificationByDedupe(ctx context.Context, dedupeKey string) (string, error) {
	cols := dao.SysNotification.Columns()
	value, err := dao.SysNotification.Ctx(ctx).Where(cols.DedupeKey, dedupeKey).Value(cols.Id)
	if err != nil || value.IsNil() {
		return "", err
	}
	return value.String(), nil
}

func notificationByID(ctx context.Context, id string) (*entity.SysNotification, error) {
	cols := dao.SysNotification.Columns()
	record, err := dao.SysNotification.Ctx(ctx).Where(cols.Id, id).One()
	if err != nil || record.IsEmpty() {
		return nil, err
	}
	var notification entity.SysNotification
	if err = record.Struct(&notification); err != nil {
		return nil, err
	}
	return &notification, nil
}

func usersByIDs(ctx context.Context, idsValue []string) (map[string]string, error) {
	out := map[string]string{}
	if len(idsValue) == 0 {
		return out, nil
	}
	cols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).WhereIn(cols.Id, idsValue).Fields(cols.Id, cols.Name).All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		out[record[cols.Id].String()] = record[cols.Name].String()
	}
	return out, nil
}

func columnValues(records gdb.Result, column string) []string {
	values := make([]string, 0, len(records))
	for _, record := range records {
		if value := record[column].String(); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func safePath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > pathMax || strings.HasPrefix(value, "//") || !pathPattern.MatchString(value) {
		return ""
	}
	return value
}

func truncateRunes(value string, max int) string {
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	runes := []rune(value)
	return string(runes[:max])
}

func dedupe(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

// TaskUnreadCount 返回当前用户未读的站内任务通知数,供侧栏红点使用。
func TaskUnreadCount(ctx context.Context, userID string) (int, error) {
	count, err := g.DB().Model("sys_notification_delivery d").
		InnerJoin("sys_notification n", "n.id = d.notification_id").
		Where("d.recipient_id", userID).
		Where("d.channel", channelInApp).
		Where("d.status", statusSent).
		WhereNull("d.read_at").
		WhereIn("n.source_type", []string{"task", "task_action"}).
		Count()
	if err != nil {
		return 0, err
	}
	return count, nil
}
