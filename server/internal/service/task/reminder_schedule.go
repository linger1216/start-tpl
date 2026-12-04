package task

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/workday"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	noticesvc "stacktpl/server/internal/service/notice"
)

const (
	reminderStatusPending   = "pending"
	reminderStatusSent      = "sent"
	reminderStatusCancelled = "cancelled"

	reminderKindExecutor = "executor"
	reminderKindNode     = "node"

	reminderSourceScheduled = "task_scheduled_reminder"
	reminderSourceManual    = "task_reminder"
)

var supportedReminderChannels = map[string]bool{"in_app": true, "sms": true, "email": true}

// reminderEvent 是一次排期展开后的事件。
type reminderEvent struct {
	At     time.Time
	Offset int
}

// scheduledReminder 是待写入 tc_task_reminder 的一行(强类型,event_key 由它推导)。
type scheduledReminder struct {
	Id            string
	TaskId        string
	ActionId      string
	RecipientId   string
	Kind          string
	OffsetMinutes int
	Channels      []string
	At            time.Time
}

// eventKeyOf 生成版本化、无歧义的幂等键。
// 不再依赖 JSON 序列化细节:每个 part 带类型与长度前缀,改字段时升级 keyVersion。
const eventKeyVersion = "v1"

func eventKeyOf(prefix string, parts ...any) string {
	var body strings.Builder
	body.WriteString(prefix)
	body.WriteByte(':')
	body.WriteString(eventKeyVersion)
	for _, part := range parts {
		body.WriteByte(':')
		writeEventKeyPart(&body, part)
	}
	sum := sha256.Sum256([]byte(body.String()))
	return fmt.Sprintf("%s:%s:%x", prefix, eventKeyVersion, sum)
}

func writeEventKeyPart(body *strings.Builder, value any) {
	switch typed := value.(type) {
	case nil:
		body.WriteString("n")
	case string:
		fmt.Fprintf(body, "s%d", len(typed))
		body.WriteString(typed)
	case int:
		fmt.Fprintf(body, "i%d", typed)
	case int32:
		fmt.Fprintf(body, "i%d", typed)
	case int64:
		fmt.Fprintf(body, "i%d", typed)
	case uint:
		fmt.Fprintf(body, "i%d", typed)
	case uint32:
		fmt.Fprintf(body, "i%d", typed)
	case uint64:
		fmt.Fprintf(body, "i%d", typed)
	case []string:
		// 在编码内部排序去重,调用方无需关心顺序与重复。
		normalized := append([]string(nil), typed...)
		sort.Strings(normalized)
		unique := normalized[:0]
		for _, item := range normalized {
			if len(unique) == 0 || unique[len(unique)-1] != item {
				unique = append(unique, item)
			}
		}
		fmt.Fprintf(body, "a%d", len(unique))
		for _, item := range unique {
			fmt.Fprintf(body, "s%d", len(item))
			body.WriteString(item)
		}
	default:
		panic(fmt.Sprintf("eventKeyOf: unsupported part type %T", value))
	}
}

func (item scheduledReminder) eventKey() string {
	return eventKeyOf("task.schedule",
		item.TaskId,
		item.Kind,
		item.ActionId,
		item.RecipientId,
		item.OffsetMinutes,
		item.At.Unix(),
		item.Channels,
	)
}

func (item scheduledReminder) doRow(key string, now *gtime.Time) do.TcTaskReminder {
	body, _ := json.Marshal(item.Channels)
	var actionID any
	if item.ActionId != "" {
		actionID = item.ActionId
	}
	return do.TcTaskReminder{
		Id: item.Id, TaskId: item.TaskId, ActionId: actionID, RecipientId: item.RecipientId,
		Kind: item.Kind, OffsetMinutes: item.OffsetMinutes, Channels: string(body),
		ScheduledAt: gtime.New(item.At), ReminderStatus: reminderStatusPending, EventKey: key,
		CreatedAt: now, UpdatedAt: now, Status: 1,
	}
}

// insertScheduled 按 event_key 幂等写入;已取消的行复活为 pending,已发送的行不重复创建。
func insertScheduled(
	ctx context.Context, tx gdb.TX, values []scheduledReminder, now *gtime.Time,
) error {
	if len(values) == 0 {
		return nil
	}
	byKey := make(map[string]scheduledReminder, len(values))
	for _, value := range values {
		key := value.eventKey()
		if _, exists := byKey[key]; !exists {
			byKey[key] = value
		}
	}
	cols := dao.TcTaskReminder.Columns()
	for _, chunk := range chunkReminderKeys(byKey) {
		keys := make([]string, 0, len(chunk))
		rows := make([]do.TcTaskReminder, 0, len(chunk))
		for _, value := range chunk {
			key := value.eventKey()
			keys = append(keys, key)
			rows = append(rows, value.doRow(key, now))
		}
		records, err := dao.TcTaskReminder.Ctx(ctx).TX(tx).
			WhereIn(cols.EventKey, keys).
			Fields(cols.Id, cols.EventKey, cols.ReminderStatus).
			All()
		if err != nil {
			return err
		}
		existing := make(map[string]bool, len(records))
		restore := make([]string, 0)
		for _, record := range records {
			existing[record[cols.EventKey].String()] = true
			if record[cols.ReminderStatus].String() == reminderStatusCancelled {
				restore = append(restore, record[cols.Id].String())
			}
		}
		if len(restore) > 0 {
			if _, err = dao.TcTaskReminder.Ctx(ctx).TX(tx).
				WhereIn(cols.Id, restore).
				Where(cols.ReminderStatus, reminderStatusCancelled).
				Data(do.TcTaskReminder{ReminderStatus: reminderStatusPending, UpdatedAt: now}).
				Update(); err != nil {
				return err
			}
		}
		missing := make([]do.TcTaskReminder, 0, len(rows))
		for index, row := range rows {
			if existing[keys[index]] {
				continue
			}
			missing = append(missing, row)
		}
		if len(missing) > 0 {
			if _, err = dao.TcTaskReminder.Ctx(ctx).TX(tx).Data(missing).Insert(); err != nil {
				return err
			}
		}
	}
	return nil
}

func chunkReminderKeys(values map[string]scheduledReminder) [][]scheduledReminder {
	all := make([]scheduledReminder, 0, len(values))
	for _, value := range values {
		all = append(all, value)
	}
	chunks := make([][]scheduledReminder, 0, (len(all)+199)/200)
	for start := 0; start < len(all); start += 200 {
		end := start + 200
		if end > len(all) {
			end = len(all)
		}
		chunks = append(chunks, all[start:end])
	}
	return chunks
}

// cancelTaskReminders 取消任务已排的待发提醒,并取消对应未投递通知。
func cancelTaskReminders(
	ctx context.Context, tx gdb.TX, taskID string, now *gtime.Time, kind string,
) error {
	cols := dao.TcTaskReminder.Columns()
	query := dao.TcTaskReminder.Ctx(ctx).TX(tx).Where(cols.TaskId, taskID)
	if kind != "" {
		query = query.Where(cols.Kind, kind)
	}
	records, err := query.Fields(cols.Id).All()
	if err != nil {
		return err
	}
	idsValue := make([]string, 0, len(records))
	for _, record := range records {
		idsValue = append(idsValue, record[cols.Id].String())
	}
	updateQuery := dao.TcTaskReminder.Ctx(ctx).TX(tx).
		Where(cols.TaskId, taskID).
		Where(cols.ReminderStatus, reminderStatusPending)
	if kind != "" {
		updateQuery = updateQuery.Where(cols.Kind, kind)
	}
	if _, err = updateQuery.Data(do.TcTaskReminder{
		ReminderStatus: reminderStatusCancelled, UpdatedAt: now,
	}).Update(); err != nil {
		return err
	}
	if kind == "" {
		// 任务整体取消时,手动提醒尚未投递的外部渠道也一并取消。
		if err = noticesvc.CancelPendingBySource(ctx, tx, reminderSourceManual, []string{taskID}); err != nil {
			return err
		}
	}
	return noticesvc.CancelPendingBySource(ctx, tx, reminderSourceScheduled, idsValue)
}

// cancelActionReminders 取消动作对应的待发节点提醒与未投递通知。
func cancelActionReminders(ctx context.Context, tx gdb.TX, actionIDs []string, now *gtime.Time) error {
	if len(actionIDs) == 0 {
		return nil
	}
	cols := dao.TcTaskReminder.Columns()
	idsValue := make([]string, 0, len(actionIDs))
	for start := 0; start < len(actionIDs); start += 200 {
		end := start + 200
		if end > len(actionIDs) {
			end = len(actionIDs)
		}
		records, err := dao.TcTaskReminder.Ctx(ctx).TX(tx).
			WhereIn(cols.ActionId, actionIDs[start:end]).
			Fields(cols.Id).
			All()
		if err != nil {
			return err
		}
		for _, record := range records {
			idsValue = append(idsValue, record[cols.Id].String())
		}
	}
	if len(idsValue) == 0 {
		return nil
	}
	if _, err := dao.TcTaskReminder.Ctx(ctx).TX(tx).
		WhereIn(cols.Id, idsValue).
		Where(cols.ReminderStatus, reminderStatusPending).
		Data(do.TcTaskReminder{ReminderStatus: reminderStatusCancelled, UpdatedAt: now}).
		Update(); err != nil {
		return err
	}
	return noticesvc.CancelPendingBySource(ctx, tx, reminderSourceScheduled, idsValue)
}

// scheduleNodeReminders 为刚激活的动作排节点未查看提醒。
func scheduleNodeReminders(
	ctx context.Context, tx gdb.TX, task entity.TcTask, action entity.TcAction, now *gtime.Time,
) error {
	if action.ActivatedAt == nil || terminalTask(task) {
		return nil
	}
	config := reminderConfigOfPayload(task.Payload)
	events := expandNodeReminderEvents(config.Node, action.ActivatedAt.Time, now.Time)
	values := make([]scheduledReminder, 0, len(events))
	for _, event := range events {
		values = append(values, scheduledReminder{
			Id: ids.New(), TaskId: task.Id, ActionId: action.Id, RecipientId: action.AssigneeId,
			Kind: reminderKindNode, OffsetMinutes: event.Offset, Channels: config.Node.Channels,
			At: event.At,
		})
	}
	return insertScheduled(ctx, tx, values, now)
}

// rescheduleTaskReminders 对齐任务的 future pending 排期:
// 保留仍然成立的,取消不再成立的,补齐新增的。kind 为空时同时处理两类。
func rescheduleTaskReminders(
	ctx context.Context, tx gdb.TX, task entity.TcTask, now *gtime.Time, kind string,
) error {
	if terminalTask(task) {
		return cancelTaskReminders(ctx, tx, task.Id, now, kind)
	}
	config := reminderConfigOfPayload(task.Payload)
	desired := make([]scheduledReminder, 0)

	if kind != reminderKindNode && task.DueAt != nil && task.ExecutorId != "" {
		for _, event := range expandExecutorReminderEvents(config.Executor, task.DueAt.Time, now.Time) {
			desired = append(desired, scheduledReminder{
				TaskId: task.Id, RecipientId: task.ExecutorId, Kind: reminderKindExecutor,
				OffsetMinutes: event.Offset, Channels: config.Executor.Channels, At: event.At,
			})
		}
	}
	if kind != reminderKindExecutor {
		actions, err := pendingNodeActions(ctx, tx, task.Id)
		if err != nil {
			return err
		}
		for _, action := range actions {
			if action.ActivatedAt == nil {
				continue
			}
			for _, event := range expandNodeReminderEvents(config.Node, action.ActivatedAt.Time, now.Time) {
				desired = append(desired, scheduledReminder{
					TaskId: task.Id, ActionId: action.Id, RecipientId: action.AssigneeId,
					Kind: reminderKindNode, OffsetMinutes: event.Offset, Channels: config.Node.Channels,
					At: event.At,
				})
			}
		}
	}

	cols := dao.TcTaskReminder.Columns()
	pendingQuery := dao.TcTaskReminder.Ctx(ctx).TX(tx).
		Where(cols.TaskId, task.Id).
		Where(cols.ReminderStatus, reminderStatusPending)
	if kind != "" {
		pendingQuery = pendingQuery.Where(cols.Kind, kind)
	}
	records, err := pendingQuery.All()
	if err != nil {
		return err
	}
	existing := make([]entity.TcTaskReminder, 0, len(records))
	for _, record := range records {
		var row entity.TcTaskReminder
		if err = record.Struct(&row); err != nil {
			return err
		}
		existing = append(existing, row)
	}

	sentQuery := dao.TcTaskReminder.Ctx(ctx).TX(tx).
		Where(cols.TaskId, task.Id).
		Where(cols.ReminderStatus, reminderStatusSent)
	if kind != "" {
		sentQuery = sentQuery.Where(cols.Kind, kind)
	}
	sentRecords, err := sentQuery.All()
	if err != nil {
		return err
	}
	sentIDs := make([]string, 0)
	for _, record := range sentRecords {
		var row entity.TcTaskReminder
		if err = record.Struct(&row); err != nil {
			return err
		}
		if !desiredMatchesRow(row, desired) {
			sentIDs = append(sentIDs, row.Id)
		}
	}
	if err = noticesvc.CancelPendingBySource(ctx, tx, reminderSourceScheduled, sentIDs); err != nil {
		return err
	}

	invalidIDs := make([]string, 0)
	for _, row := range existing {
		if !desiredMatchesRow(row, desired) {
			invalidIDs = append(invalidIDs, row.Id)
		}
	}
	if len(invalidIDs) > 0 {
		if _, err = dao.TcTaskReminder.Ctx(ctx).TX(tx).
			WhereIn(cols.Id, invalidIDs).
			Where(cols.ReminderStatus, reminderStatusPending).
			Data(do.TcTaskReminder{ReminderStatus: reminderStatusCancelled, UpdatedAt: now}).
			Update(); err != nil {
			return err
		}
		if err = noticesvc.CancelPendingBySource(ctx, tx, reminderSourceScheduled, invalidIDs); err != nil {
			return err
		}
	}

	additions := make([]scheduledReminder, 0)
	for _, item := range desired {
		if !item.At.After(now.Time) || desiredMatchesExisting(item, existing) {
			continue
		}
		item.Id = ids.New()
		additions = append(additions, item)
	}
	return insertScheduled(ctx, tx, additions, now)
}

func pendingNodeActions(ctx context.Context, tx gdb.TX, taskID string) ([]entity.TcAction, error) {
	cols := dao.TcAction.Columns()
	records, err := dao.TcAction.Ctx(ctx).TX(tx).
		Where(cols.TaskId, taskID).
		Where(cols.ActionStatus, actionStatusActive).
		WhereNull(cols.ViewedAt).
		WhereNull(cols.DeletedAt).
		All()
	if err != nil {
		return nil, err
	}
	rows := make([]entity.TcAction, 0, len(records))
	for _, record := range records {
		var row entity.TcAction
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func desiredMatchesExisting(item scheduledReminder, rows []entity.TcTaskReminder) bool {
	for _, row := range rows {
		if strings.EqualFold(row.Kind, item.Kind) &&
			row.ActionId == item.ActionId &&
			row.RecipientId == item.RecipientId &&
			row.OffsetMinutes == item.OffsetMinutes &&
			row.ScheduledAt != nil && row.ScheduledAt.Unix() == item.At.Unix() &&
			equalChannels(channelsOfJSON(row.Channels), item.Channels) {
			return true
		}
	}
	return false
}

func desiredMatchesRow(row entity.TcTaskReminder, desired []scheduledReminder) bool {
	for _, item := range desired {
		if row.Kind == item.Kind &&
			row.ActionId == item.ActionId &&
			row.RecipientId == item.RecipientId &&
			row.OffsetMinutes == item.OffsetMinutes &&
			row.ScheduledAt != nil && row.ScheduledAt.Unix() == item.At.Unix() &&
			equalChannels(channelsOfJSON(row.Channels), item.Channels) {
			return true
		}
	}
	return false
}

func equalChannels(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	leftCopy := append([]string(nil), left...)
	rightCopy := append([]string(nil), right...)
	sort.Strings(leftCopy)
	sort.Strings(rightCopy)
	for index := range leftCopy {
		if leftCopy[index] != rightCopy[index] {
			return false
		}
	}
	return true
}

func channelsOfJSON(raw string) []string {
	var values []string
	if json.Unmarshal([]byte(raw), &values) != nil {
		return nil
	}
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if !supportedReminderChannels[value] || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func normalizeReminderChannels(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if !supportedReminderChannels[value] || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func reminderConfigOfPayload(raw string) ReminderConfig {
	return parseReminderConfig(parsePayload(raw).Reminders)
}

// prepareReminderConfig 校验并规范化入参;不支持的渠道直接拒绝,不做静默丢弃。
func prepareReminderConfig(input ReminderConfig) (ReminderConfig, error) {
	executorChannels := normalizeReminderChannels(input.Executor.Channels)
	nodeChannels := normalizeReminderChannels(input.Node.Channels)
	if len(executorChannels) != len(input.Executor.Channels) ||
		len(nodeChannels) != len(input.Node.Channels) {
		return ReminderConfig{}, gerror.NewCode(
			consts.CodeBadRequest, "提醒方式必须是 in_app / sms / email 且不重复",
		)
	}
	if executorChannels == nil {
		executorChannels = []string{}
	}
	if nodeChannels == nil {
		nodeChannels = []string{}
	}
	config := ReminderConfig{
		Executor: ExecutorReminderRule{
			Cadence: input.Executor.Cadence, Time: input.Executor.Time,
			DaysBefore: input.Executor.DaysBefore, Channels: executorChannels,
		},
		Node: NodeReminderRule{AfterMinutes: input.Node.AfterMinutes, Channels: nodeChannels},
	}
	if !validReminderConfig(config) {
		return ReminderConfig{}, gerror.NewCode(consts.CodeBadRequest, "提醒规则不合法")
	}
	return config, nil
}

// mergePayloadReminders 把提醒配置并进完整 payload,保留 workflow / 内容区 / report。
func mergePayloadReminders(raw string, config ReminderConfig) (string, error) {
	fields := map[string]json.RawMessage{}
	if strings.TrimSpace(raw) != "" {
		if json.Unmarshal([]byte(raw), &fields) != nil {
			return "", gerror.NewCode(consts.CodeBadRequest, "任务内容格式不正确")
		}
	}
	body, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	fields["reminders"] = body
	merged, err := json.Marshal(fields)
	if err != nil {
		return "", err
	}
	return string(merged), nil
}

func sameReminderConfig(left, right any) bool {
	leftBody, leftErr := json.Marshal(left)
	rightBody, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && string(leftBody) == string(rightBody)
}

func terminalTask(task entity.TcTask) bool {
	if task.DeletedAt != nil && !task.DeletedAt.IsZero() {
		return true
	}
	return taskStatusTerminal(parsePayload(task.Payload).Workflow, task.FlowStatus)
}

// ReminderRulePreview 是截止提醒规则的前 5 次预览。
type ReminderRulePreview struct {
	Times []time.Time
	Total int
	Last  *time.Time
	Known bool
}

// PreviewReminderRule 校验执行人规则与截止时间,复用排期纯函数算出提醒时刻。
func PreviewReminderRule(
	ctx context.Context, rule ExecutorReminderRule, dueAtText string,
) (*ReminderRulePreview, error) {
	if !validExecutorReminderRule(rule) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "提醒规则不合法")
	}
	dueAt, err := parseReminderDueAt(dueAtText)
	if err != nil {
		return nil, err
	}
	return previewExecutorReminderRule(rule, dueAt, time.Now()), nil
}

func previewExecutorReminderRule(
	rule ExecutorReminderRule, dueAt, now time.Time,
) *ReminderRulePreview {
	events := expandExecutorReminderEvents(rule, dueAt, now)
	preview := &ReminderRulePreview{
		Times: make([]time.Time, 0, 5),
		Total: len(events),
		Known: workday.Covers(dueAt.AddDate(0, 0, -rule.DaysBefore), dueAt),
	}
	for index, event := range events {
		if index >= 5 {
			break
		}
		preview.Times = append(preview.Times, event.At)
	}
	if len(events) > 0 {
		last := events[len(events)-1].At
		preview.Last = &last
	}
	return preview
}

func parseReminderDueAt(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, gerror.NewCode(consts.CodeBadRequest, "截止时间写成了一段没法解析的日期")
}

// expandExecutorReminderEvents 展开截止提醒:截止前 daysBefore 天起,每天 / 每 7 天在 time 提醒。
// 只保留工作日、未来且不晚于截止的时刻;每周那次落在非工作日时顺延到下一个工作日。
func expandExecutorReminderEvents(rule ExecutorReminderRule, dueAt, now time.Time) []reminderEvent {
	if rule.Cadence == "off" {
		return nil
	}
	hour, minute, ok := parseReminderClock(rule.Time)
	if !ok {
		return nil
	}
	step := 1
	if rule.Cadence == "weekly" {
		step = 7
	}
	location := dueAt.Location()
	start := reminderAt(
		time.Date(dueAt.Year(), dueAt.Month(), dueAt.Day()-rule.DaysBefore, 0, 0, 0, 0, location),
		hour, minute,
	)
	events := make([]reminderEvent, 0)
	for cursor := start; !cursor.After(dueAt); {
		at := cursor
		if !workday.IsWorkingDay(cursor) && step == 7 {
			at = workday.ShiftToWorkingDay(cursor)
		}
		if workday.IsWorkingDay(at) && !at.After(dueAt) && at.After(now) {
			events = append(events, reminderEvent{At: at, Offset: offsetMinutes(dueAt, at)})
		}
		nextDay := time.Date(cursor.Year(), cursor.Month(), cursor.Day()+step, 0, 0, 0, 0, location)
		cursor = reminderAt(nextDay, hour, minute)
	}
	return events
}

// expandNodeReminderEvents 展开节点未查看提醒:激活后 afterMinutes 一次,落在非工作日顺延。
func expandNodeReminderEvents(rule NodeReminderRule, activatedAt, now time.Time) []reminderEvent {
	if rule.AfterMinutes == nil || *rule.AfterMinutes < 1 {
		return nil
	}
	after := activatedAt.Add(time.Duration(*rule.AfterMinutes) * time.Minute)
	at := after
	if !workday.IsWorkingDay(at) {
		at = workday.ShiftToWorkingDay(at)
	}
	if !at.After(now) {
		return nil
	}
	return []reminderEvent{{At: at, Offset: *rule.AfterMinutes}}
}

func parseReminderClock(value string) (int, int, bool) {
	parsed, err := time.Parse("15:04", strings.TrimSpace(value))
	if err != nil {
		return 0, 0, false
	}
	return parsed.Hour(), parsed.Minute(), true
}

func reminderAt(day time.Time, hour, minute int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, day.Location())
}

func offsetMinutes(from, to time.Time) int {
	return int(from.Sub(to).Round(time.Minute) / time.Minute)
}
