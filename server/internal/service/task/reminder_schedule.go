package task

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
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

// eventKeyVersion 是 event_key 的编码版本。参与键的字段或编码规则变化时必须
// 升级版本，否则新旧规则可能生成相同摘要，导致历史计划被错误复用/覆盖。
const eventKeyVersion = "v1"

// eventKeyOf 生成版本化、无歧义的幂等键。
//
// 输入：prefix 是业务域（如 task.schedule）;parts 是参与身份的事件字段，
// 只允许 nil、字符串、整数与 []string。返回 "<prefix>:<version>:<sha256>"。
// 设计上不再依赖 JSON 序列化细节：每个 part 带类型与长度前缀，字符串/切片
// 不会因分隔符或拼接产生歧义；切片顺序与重复不影响结果。
// 失败场景：不支持的 part 类型会 panic（见 writeEventKeyPart），应在测试期暴露。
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

// writeEventKeyPart 把单个 event_key 组成部分编码成带类型与长度前缀的片段。
// 字符串带长度前缀，避免 "a"+"bc" 与 "ab"+"c" 生成相同摘要；切片在编码
// 内部排序去重，调用方无需关心渠道顺序。只接受 nil/字符串/整数/[]string，
// 其他类型（尤其 float）直接 panic：event_key 是幂等与去重的根，静默降级
// 会让两个不同事件撞键，宁可启动/测试期立即暴露。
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

// eventKey 由计划的身份字段推导去重键，包含接收人、动作、偏移与计划时刻。
// 时刻用 Unix 秒而不是格式化字符串，避免时区/精度差异；渠道顺序不影响键。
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

// doRow 把排期事件投影成插入行；action_id 为空时写 NULL，
// 避免执行人提醒占用节点提醒的关联列。channels 序列化失败时忽略错误，
// 因为值来自已校验的 []string，不会失败。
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

// insertScheduled 按 event_key 幂等写入计划。
//
// 同一批内先按 key 去重（保留首次出现）。event_key 唯一键包含已软删行，
// 所以查询必须 Unscoped 覆盖全部行。已取消或已软删的行复活为 pending，
// 已发送的行保持 sent 不重复创建，其余已存在行保持原状。
// tx 必须非 nil，调用方处于事务中；每批 200 个 key。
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
		records, err := dao.TcTaskReminder.Ctx(ctx).TX(tx).Unscoped().
			WhereIn(cols.EventKey, keys).
			Fields(cols.Id, cols.EventKey, cols.ReminderStatus, cols.DeletedAt).
			All()
		if err != nil {
			return err
		}
		existing := make(map[string]bool, len(records))
		restore := make([]string, 0)
		for _, record := range records {
			existing[record[cols.EventKey].String()] = true
			status := record[cols.ReminderStatus].String()
			if status == reminderStatusSent {
				// 已发送的历史事件即使被软删也不再复活为 pending。
				continue
			}
			deleted := !record[cols.DeletedAt].IsNil()
			if deleted || status == reminderStatusCancelled {
				restore = append(restore, record[cols.Id].String())
			}
		}
		if len(restore) > 0 {
			if _, err = dao.TcTaskReminder.Ctx(ctx).TX(tx).Unscoped().
				WhereIn(cols.Id, restore).
				Data(map[string]any{
					cols.ReminderStatus: reminderStatusPending,
					cols.UpdatedAt:      now,
					cols.DeletedAt:      gdb.Raw("NULL"),
				}).Update(); err != nil {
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

// chunkReminderKeys 把去重后的排期切成每批 200 条，控制 IN 查询规模。
// map 遍历无序，但同批内顺序不影响幂等结果（每行自带唯一 event_key）。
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
// kind 为空时同时取消执行人/节点两类；非空时只取消该类（转交执行人时用）。
// 只把 pending 置为 cancelled，已发送行保留历史；通知按提醒 ID 取消，
// 已投递的通知不会被撤回。tx 必须非 nil。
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
// actionIDs 分批查询，空集合直接返回。只处理 pending，不改变已发送历史；
// 动作结算/撤回/取消时调用，保证处理人不会在动作结束后再收到节点提醒。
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
// 动作无激活时间或任务已终态时跳过：终态任务不应再产生待办提醒。
// 规则来自任务 payload 的提醒快照，排期基于激活时刻 + afterMinutes；
// 非工作日的提醒在 expandNodeReminderEvents 内顺延。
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
		if !reminderMatches(row, desired...) {
			sentIDs = append(sentIDs, row.Id)
		}
	}
	if err = noticesvc.CancelPendingBySource(ctx, tx, reminderSourceScheduled, sentIDs); err != nil {
		return err
	}

	invalidIDs := make([]string, 0)
	for _, row := range existing {
		if !reminderMatches(row, desired...) {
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
		matched := slices.ContainsFunc(existing, func(row entity.TcTaskReminder) bool {
			return reminderMatches(row, item)
		})
		if !item.At.After(now.Time) || matched {
			continue
		}
		item.Id = ids.New()
		additions = append(additions, item)
	}
	return insertScheduled(ctx, tx, additions, now)
}

// pendingNodeActions 返回仍会触发节点提醒的动作：active 且未被查看、未删除。
// queued 尚未轮到处理，不排提醒；已查看（ViewedAt 非空）说明处理人已知晓，
// 计划已被 ViewAction 取消，重排时也不应再补回。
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

// reminderMatches 判断已有行是否与任一期望事件等价;Kind 不区分大小写。
func reminderMatches(row entity.TcTaskReminder, desired ...scheduledReminder) bool {
	for _, item := range desired {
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

// equalChannels 顺序无关地比较渠道集合；重复项不在此处去重，
// 调用方传入的渠道通常已经过 normalizeChannelsStrict。
func equalChannels(left, right []string) bool {
	leftCopy := append([]string(nil), left...)
	rightCopy := append([]string(nil), right...)
	sort.Strings(leftCopy)
	sort.Strings(rightCopy)
	return slices.Equal(leftCopy, rightCopy)
}

// channelsOfJSON 解析数据库中的渠道 JSON；坏数据返回 nil（视为无渠道），
// 未知渠道被 normalizeReminderChannels 丢弃，确保历史脏数据不会触发投递。
func channelsOfJSON(raw string) []string {
	var values []string
	if json.Unmarshal([]byte(raw), &values) != nil {
		return nil
	}
	return normalizeReminderChannels(values)
}

// normalizeChannelsStrict 校验并规范化提醒渠道。
//
// 输入：任意渠道字符串列表（可能来自 query 的逗号拆分）。
// 返回：trim 后的有效渠道；ok=false 表示整组非法，调用方应返回 400。
// 规则：只支持 in_app/sms/email；空串、未知渠道、重复值、超过 3 个都直接
// 拒绝，而不是静默丢弃——保存提醒配置时静默降级会让用户以为配置成功，
// 实际收不到通知。
func normalizeChannelsStrict(values []string) ([]string, bool) {
	if len(values) > 3 {
		return nil, false
	}
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] || !supportedReminderChannels[value] {
			return nil, false
		}
		seen[value] = true
		out = append(out, value)
	}
	return out, true
}

// normalizeReminderChannels 是读取历史数据时的宽松归一：丢弃未知/重复项，
// 保留顺序，不报错。写入路径必须用 normalizeChannelsStrict。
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

// reminderConfigOfPayload 从任务 payload 读取提醒配置；缺失/损坏时回落默认。
// 这是后台排期与手动发送共用的唯一入口，保证两条路径对默认值理解一致。
func reminderConfigOfPayload(raw string) ReminderConfig {
	return parseReminderConfig(parsePayload(raw).Reminders)
}

// prepareReminderConfig 校验并规范化入参;不支持的渠道直接拒绝,不做静默丢弃。
func prepareReminderConfig(input ReminderConfig) (ReminderConfig, error) {
	executorChannels, executorOK := normalizeChannelsStrict(input.Executor.Channels)
	nodeChannels, nodeOK := normalizeChannelsStrict(input.Node.Channels)
	if !executorOK || !nodeOK {
		return ReminderConfig{}, gerror.NewCode(
			consts.CodeBadRequest, "提醒方式必须是 in_app / sms / email 且不重复",
		)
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
	fields, err := decodePayloadObject(raw)
	if err != nil {
		return "", err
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

// terminalTask 判断任务是否已结束：软删或处于终态。
// 删除中的任务也视为终态，避免删除事务尚未提交时重排提醒又写回计划。
// 终态判定读任务自己的 workflow 快照（status.Terminal），不看状态文本。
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
	if parsed, ok := convert.ParseTime(value); ok {
		return parsed, nil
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
