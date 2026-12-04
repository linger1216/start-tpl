package task

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

// DetailTask 是任务详情中的任务本体。
type DetailTask struct {
	Id             string          `json:"id"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	Status         string          `json:"status"`
	StatusLabel    string          `json:"statusLabel"`
	CreatorId      string          `json:"creatorId"`
	CreatorName    *string         `json:"creatorName"`
	ExecutorId     *string         `json:"executorId"`
	ExecutorName   *string         `json:"executorName"`
	ParentId       *string         `json:"parentId"`
	DueAt          *gtime.Time     `json:"dueAt"`
	CreatedAt      *gtime.Time     `json:"createdAt"`
	UpdatedAt      *gtime.Time     `json:"updatedAt"`
	Priority       *int            `json:"priority"`
	Terminal       bool            `json:"terminal"`
	Payload        json.RawMessage `json:"payload"`
	Workflow       Workflow        `json:"workflow"`
	ReportSchema   json.RawMessage `json:"reportSchema"`
	ReminderConfig ReminderConfig  `json:"reminderConfig"`
}

// DetailAttachment 是任务附件元数据。
type DetailAttachment struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Size        int64   `json:"size"`
	ContentType *string `json:"contentType"`
}

// OwnContent 是当前任务自己的内容区(编辑弹窗回存用)。
type OwnContent struct {
	Links         []LinkBlock        `json:"links"`
	Attachments   []DetailAttachment `json:"attachments"`
	AttachmentIds []string           `json:"attachmentIds"`
}

// ChildItem 是直属子任务卡片。
type ChildItem struct {
	Id           string      `json:"id"`
	Name         string      `json:"name"`
	Description  string      `json:"description"`
	Status       string      `json:"status"`
	StatusLabel  string      `json:"statusLabel"`
	CreatorId    string      `json:"creatorId"`
	CreatorName  *string     `json:"creatorName"`
	ExecutorId   *string     `json:"executorId,omitempty"`
	ExecutorName *string     `json:"executorName"`
	DueAt        *gtime.Time `json:"dueAt"`
	CreatedAt    *gtime.Time `json:"createdAt"`
	Priority     *int        `json:"priority"`
	Terminal     bool        `json:"terminal"`
	ChildCount   int         `json:"childCount"`
}

// MemberItem 是任务参与者。
type MemberItem struct {
	UserId string  `json:"userId"`
	Name   *string `json:"name"`
}

// ActionItem 是任务动作流中的一条动作。
type ActionItem struct {
	Id           string  `json:"id"`
	RootActionId string  `json:"rootActionId"`
	IsLocking    bool    `json:"isLocking"`
	FromStatus   *string `json:"fromStatus"`
	ToStatus     *string `json:"toStatus"`
	CreatorId    string  `json:"creatorId"`
	CreatorName  *string `json:"creatorName"`
	AssigneeId   string  `json:"assigneeId"`
	AssigneeName *string `json:"assigneeName"`
	Status       string  `json:"status"`
}

// ReachedItem 是流程状态首次到达时间。
type ReachedItem struct {
	Status string      `json:"status"`
	At     *gtime.Time `json:"at"`
}

// TaskPermissions 是服务端算好的「我能做什么」。
type TaskPermissions struct {
	IsAdmin            bool     `json:"isAdmin"`
	Locked             bool     `json:"locked"`
	Transitions        []string `json:"transitions"`
	ActionTargets      []string `json:"actionTargets"`
	IsParticipant      bool     `json:"isParticipant"`
	CanInitiateConsult bool     `json:"canInitiateConsult"`
	CanDispatch        bool     `json:"canDispatch"`
	CanManage          bool     `json:"canManage"`
	CanRemoveChildren  bool     `json:"canRemoveChildren"`
	CanTransfer        bool     `json:"canTransfer"`
}

// Detail 是任务详情结果。
type Detail struct {
	Task          DetailTask         `json:"task"`
	Links         []LinkBlock        `json:"links"`
	Attachments   []DetailAttachment `json:"attachments"`
	Own           OwnContent         `json:"own"`
	Children      []ChildItem        `json:"children"`
	ChildrenCount int                `json:"childrenCount"`
	Members       []MemberItem       `json:"members"`
	Actions       []ActionItem       `json:"actions"`
	Reached       []ReachedItem      `json:"reached"`
	Permissions   TaskPermissions    `json:"permissions"`
	MeId          string             `json:"meId"`
}

// ChildrenFilter 是子任务列表筛选。
type ChildrenFilter struct {
	Keyword  string
	Page     int
	PageSize int
}

// ChildrenResult 是子任务分页结果。
type ChildrenResult struct {
	Items    []ChildItem
	Total    int
	Page     int
	PageSize int
}

type taskRecord struct {
	Entity   entity.TcTask
	Priority *int
}

// GetTaskDetail 读取任务详情:本体、整树内容并集、直属子任务、成员、动作与权限。
func GetTaskDetail(ctx context.Context, userID, taskID string) (*Detail, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	readable, err := CanRead(ctx, task.Entity.Id, task.Entity.CreatorId, task.Entity.ExecutorId, userID)
	if err != nil {
		return nil, err
	}
	if !readable {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权查看这条任务")
	}

	payload := parsePayload(task.Entity.Payload)
	label, _ := statusMeta(payload, task.Entity.FlowStatus)
	terminal := task.Entity.ClosedAt != nil
	names, err := userNames(ctx, []string{task.Entity.CreatorId, task.Entity.ExecutorId})
	if err != nil {
		return nil, err
	}

	family, err := loadTaskFamily(ctx, task)
	if err != nil {
		return nil, err
	}
	links, familyAttachmentIDs := familyContent(family)
	attachments, err := resolveTaskAttachments(ctx, familyAttachmentIDs)
	if err != nil {
		return nil, err
	}
	ownAttachments, err := resolveTaskAttachments(ctx, payload.Attachments)
	if err != nil {
		return nil, err
	}

	children, childrenCount, err := detailChildren(ctx, task.Entity.Id, family)
	if err != nil {
		return nil, err
	}
	members, actions, err := detailPeople(ctx, task.Entity.Id)
	if err != nil {
		return nil, err
	}
	reached, err := detailReached(ctx, task.Entity.Id)
	if err != nil {
		return nil, err
	}
	isMember, err := IsParticipant(ctx, task.Entity.Id, userID)
	if err != nil {
		return nil, err
	}
	permissions, err := taskPermissions(ctx, task.Entity, payload, userID, isMember, terminal)
	if err != nil {
		return nil, err
	}

	return &Detail{
		Task: DetailTask{
			Id: task.Entity.Id, Name: task.Entity.Name, Description: task.Entity.Description,
			Status: task.Entity.FlowStatus, StatusLabel: label, CreatorId: task.Entity.CreatorId,
			CreatorName: names[task.Entity.CreatorId], ExecutorId: ptrString(task.Entity.ExecutorId),
			ExecutorName: names[task.Entity.ExecutorId], ParentId: ptrString(task.Entity.ParentId),
			DueAt: task.Entity.DueAt, CreatedAt: task.Entity.CreatedAt, UpdatedAt: task.Entity.UpdatedAt,
			Priority: task.Priority, Terminal: terminal, Payload: payloadJSON(task.Entity.Payload),
			Workflow: payload.Workflow, ReportSchema: reportSchemaJSON(payload),
			ReminderConfig: parseReminderConfig(payload.Reminders),
		},
		Links: links, Attachments: attachments,
		Own: OwnContent{
			Links: nonNilLinks(payload.Links), Attachments: ownAttachments,
			AttachmentIds: nonNilStrings(payload.Attachments),
		},
		Children: children, ChildrenCount: childrenCount,
		Members: members, Actions: actions, Reached: reached,
		Permissions: *permissions, MeId: userID,
	}, nil
}

func loadTaskRecord(ctx context.Context, taskID string) (*taskRecord, error) {
	cols := dao.TcTask.Columns()
	record, err := dao.TcTask.Ctx(ctx).
		Where(cols.Id, taskID).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "任务不存在")
	}
	row := &taskRecord{}
	if err = record.Struct(&row.Entity); err != nil {
		return nil, err
	}
	if value := record[cols.Priority]; value != nil && !value.IsNil() {
		priority := value.Int()
		row.Priority = &priority
	}
	return row, nil
}

func loadTaskFamily(ctx context.Context, root *taskRecord) ([]taskRecord, error) {
	cols := dao.TcTask.Columns()
	rows := []taskRecord{*root}
	seen := map[string]bool{root.Entity.Id: true}
	frontier := []string{root.Entity.Id}
	for len(frontier) > 0 {
		records, err := dao.TcTask.Ctx(ctx).
			WhereIn(cols.ParentId, frontier).
			WhereNull(cols.DeletedAt).
			OrderAsc(cols.CreatedAt).
			OrderAsc(cols.Id).
			All()
		if err != nil {
			return nil, err
		}
		next := make([]string, 0, len(records))
		for _, record := range records {
			var row taskRecord
			if err = record.Struct(&row.Entity); err != nil {
				return nil, err
			}
			if seen[row.Entity.Id] {
				continue
			}
			if value := record[cols.Priority]; value != nil && !value.IsNil() {
				priority := value.Int()
				row.Priority = &priority
			}
			seen[row.Entity.Id] = true
			rows = append(rows, row)
			next = append(next, row.Entity.Id)
		}
		frontier = next
	}
	return rows, nil
}

func familyContent(rows []taskRecord) ([]LinkBlock, []string) {
	links := make([]LinkBlock, 0)
	linkSeen := map[string]bool{}
	attachmentIDs := make([]string, 0)
	for _, row := range rows {
		payload := parsePayload(row.Entity.Payload)
		for _, link := range payload.Links {
			if linkSeen[link.URL] {
				continue
			}
			linkSeen[link.URL] = true
			links = append(links, link)
		}
		attachmentIDs = append(attachmentIDs, payload.Attachments...)
	}
	return links, attachmentIDs
}

func resolveTaskAttachments(ctx context.Context, ids []string) ([]DetailAttachment, error) {
	unique := uniqueStrings(ids)
	if len(unique) == 0 {
		return []DetailAttachment{}, nil
	}
	cols := dao.SysFile.Columns()
	records, err := dao.SysFile.Ctx(ctx).
		WhereIn(cols.Id, unique).
		Where(cols.FileStatus, 1).
		Fields(cols.Id, cols.OriginName, cols.Size, cols.ContentType).
		All()
	if err != nil {
		return nil, err
	}
	byID := make(map[string]DetailAttachment, len(records))
	for _, record := range records {
		id := record[cols.Id].String()
		byID[id] = DetailAttachment{
			Id: id, Name: record[cols.OriginName].String(), Size: record[cols.Size].Int64(),
			ContentType: ptrString(record[cols.ContentType].String()),
		}
	}
	out := make([]DetailAttachment, 0, len(unique))
	for _, id := range unique {
		if row, ok := byID[id]; ok {
			out = append(out, row)
		}
	}
	return out, nil
}

func detailChildren(ctx context.Context, taskID string, family []taskRecord) ([]ChildItem, int, error) {
	direct := make([]taskRecord, 0)
	for _, row := range family {
		if row.Entity.ParentId == taskID {
			direct = append(direct, row)
		}
	}
	total := len(direct)
	if total > 20 {
		direct = direct[:20]
	}
	items, err := childItemsOf(ctx, direct)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func childItemsOf(ctx context.Context, rows []taskRecord) ([]ChildItem, error) {
	if len(rows) == 0 {
		return []ChildItem{}, nil
	}
	ids := make([]string, 0, len(rows))
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.Entity.Id)
		names = append(names, row.Entity.CreatorId, row.Entity.ExecutorId)
	}
	nameOf, err := userNames(ctx, names)
	if err != nil {
		return nil, err
	}
	childCounts, err := childCountsOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	items := make([]ChildItem, 0, len(rows))
	for _, row := range rows {
		label, _ := statusMeta(parsePayload(row.Entity.Payload), row.Entity.FlowStatus)
		terminal := row.Entity.ClosedAt != nil
		items = append(items, ChildItem{
			Id: row.Entity.Id, Name: row.Entity.Name, Description: row.Entity.Description,
			Status: row.Entity.FlowStatus, StatusLabel: label, CreatorId: row.Entity.CreatorId,
			CreatorName: nameOf[row.Entity.CreatorId], ExecutorId: ptrString(row.Entity.ExecutorId),
			ExecutorName: nameOf[row.Entity.ExecutorId], DueAt: row.Entity.DueAt,
			CreatedAt: row.Entity.CreatedAt, Priority: row.Priority, Terminal: terminal,
			ChildCount: childCounts[row.Entity.Id],
		})
	}
	return items, nil
}

func detailPeople(ctx context.Context, taskID string) ([]MemberItem, []ActionItem, error) {
	memberCols := dao.TcMember.Columns()
	memberRecords, err := dao.TcMember.Ctx(ctx).
		Where(memberCols.TaskId, taskID).
		WhereNull(memberCols.DeletedAt).
		OrderAsc(memberCols.CreatedAt).
		OrderAsc(memberCols.Id).
		All()
	if err != nil {
		return nil, nil, err
	}
	actionCols := dao.TcAction.Columns()
	actionRecords, err := dao.TcAction.Ctx(ctx).
		Where(actionCols.TaskId, taskID).
		WhereNull(actionCols.DeletedAt).
		OrderAsc(actionCols.CreatedAt).
		OrderAsc(actionCols.Id).
		All()
	if err != nil {
		return nil, nil, err
	}
	userIDs := make([]string, 0, len(memberRecords)+len(actionRecords)*2)
	for _, record := range memberRecords {
		userIDs = append(userIDs, record[memberCols.UserId].String())
	}
	for _, record := range actionRecords {
		userIDs = append(userIDs, record[actionCols.CreatorId].String(), record[actionCols.AssigneeId].String())
	}
	nameOf, err := userNames(ctx, userIDs)
	if err != nil {
		return nil, nil, err
	}
	members := make([]MemberItem, 0, len(memberRecords))
	for _, record := range memberRecords {
		userID := record[memberCols.UserId].String()
		members = append(members, MemberItem{UserId: userID, Name: nameOf[userID]})
	}
	actions := make([]ActionItem, 0, len(actionRecords))
	for _, record := range actionRecords {
		creatorID := record[actionCols.CreatorId].String()
		assigneeID := record[actionCols.AssigneeId].String()
		actions = append(actions, ActionItem{
			Id: record[actionCols.Id].String(), RootActionId: record[actionCols.RootActionId].String(),
			IsLocking:  record[actionCols.IsLocking].Int() != 0,
			FromStatus: ptrString(record[actionCols.FromStatus].String()),
			ToStatus:   ptrString(record[actionCols.ToStatus].String()),
			CreatorId:  creatorID, CreatorName: nameOf[creatorID],
			AssigneeId: assigneeID, AssigneeName: nameOf[assigneeID],
			Status: record[actionCols.ActionStatus].String(),
		})
	}
	return members, actions, nil
}

func detailReached(ctx context.Context, taskID string) ([]ReachedItem, error) {
	cols := dao.TcLog.Columns()
	records, err := dao.TcLog.Ctx(ctx).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		WhereNotNull(cols.ToStatus).
		Fields(cols.ToStatus, "min(created_at) as reached_at").
		Group(cols.ToStatus).
		OrderAsc("reached_at").
		All()
	if err != nil {
		return nil, err
	}
	items := make([]ReachedItem, 0, len(records))
	for _, record := range records {
		status := record[cols.ToStatus].String()
		if status == "" {
			continue
		}
		var at *gtime.Time
		if value := record["reached_at"]; value != nil && !value.IsNil() {
			at = value.GTime()
		}
		items = append(items, ReachedItem{Status: status, At: at})
	}
	return items, nil
}

func taskPermissions(
	ctx context.Context, task entity.TcTask, payload Payload, userID string,
	isMember, terminal bool,
) (*TaskPermissions, error) {
	isAdmin, err := IsAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	locked, err := taskLocked(ctx, task.Id)
	if err != nil {
		return nil, err
	}
	isCreator := task.CreatorId == userID
	isExecutor := task.ExecutorId == userID
	transitions := make([]string, 0)
	actionTargets := make([]string, 0)
	for _, edge := range payload.Workflow.Edges {
		if locked {
			break
		}
		if edge.From != task.FlowStatus {
			continue
		}
		if !isAdmin && !whoAllows(task, userID, edge.Who, isMember) {
			continue
		}
		if edge.Via == "direct" {
			transitions = append(transitions, edge.To)
		} else {
			actionTargets = append(actionTargets, edge.To)
		}
	}
	isParticipant := isAdmin || isCreator || isExecutor || isMember
	return &TaskPermissions{
		IsAdmin: isAdmin, Locked: locked, Transitions: transitions, ActionTargets: actionTargets,
		IsParticipant: isParticipant, CanInitiateConsult: isParticipant && !terminal,
		CanDispatch:       (isAdmin || isExecutor) && !terminal,
		CanManage:         isAdmin || isCreator,
		CanRemoveChildren: isAdmin || isCreator || isExecutor,
		CanTransfer:       isAdmin || isExecutor,
	}, nil
}

func whoAllows(task entity.TcTask, userID string, who []string, isMember bool) bool {
	if len(who) == 0 {
		return false
	}
	for _, role := range who {
		switch role {
		case "creator":
			if task.CreatorId == userID {
				return true
			}
		case "executor":
			if task.ExecutorId == userID {
				return true
			}
		case "participant":
			if isMember {
				return true
			}
		}
	}
	return false
}

func taskLocked(ctx context.Context, taskID string) (bool, error) {
	cols := dao.TcAction.Columns()
	count, err := dao.TcAction.Ctx(ctx).
		Where(cols.TaskId, taskID).
		Where(cols.IsLocking, 1).
		WhereIn(cols.ActionStatus, []string{"active", "queued"}).
		WhereNull(cols.DeletedAt).
		Count()
	return count > 0, err
}

func payloadJSON(raw string) json.RawMessage {
	if strings.TrimSpace(raw) == "" || !json.Valid([]byte(raw)) {
		return nil
	}
	return json.RawMessage(raw)
}

func reportSchemaJSON(payload Payload) json.RawMessage {
	if payload.Report == nil {
		return nil
	}
	schema := payload.Report.Schema
	if len(schema) == 0 || string(schema) == "null" || !json.Valid(schema) {
		return nil
	}
	return schema
}

var reminderTimePattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

func defaultReminderConfig() ReminderConfig {
	afterMinutes := 60
	return ReminderConfig{
		Executor: ExecutorReminderRule{Cadence: "off", Time: "09:00", DaysBefore: 3, Channels: []string{}},
		Node:     NodeReminderRule{AfterMinutes: &afterMinutes, Channels: []string{"in_app"}},
	}
}

func parseReminderConfig(raw json.RawMessage) ReminderConfig {
	fallback := defaultReminderConfig()
	if len(raw) == 0 || string(raw) == "null" {
		return fallback
	}
	var config ReminderConfig
	if json.Unmarshal(raw, &config) != nil || !validReminderConfig(config) {
		return fallback
	}
	if config.Executor.Channels == nil {
		config.Executor.Channels = []string{}
	}
	if config.Node.Channels == nil {
		config.Node.Channels = []string{}
	}
	return config
}

func validReminderConfig(config ReminderConfig) bool {
	if !validExecutorReminderRule(config.Executor) {
		return false
	}
	if config.Node.AfterMinutes != nil &&
		(*config.Node.AfterMinutes < 1 || *config.Node.AfterMinutes > 10080) {
		return false
	}
	if !validChannels(config.Node.Channels) ||
		(config.Node.AfterMinutes != nil && len(config.Node.Channels) == 0) {
		return false
	}
	return true
}

func validExecutorReminderRule(rule ExecutorReminderRule) bool {
	switch rule.Cadence {
	case "off", "daily", "weekly":
	default:
		return false
	}
	return reminderTimePattern.MatchString(rule.Time) &&
		rule.DaysBefore >= 1 && rule.DaysBefore <= 90 &&
		validChannels(rule.Channels) &&
		(rule.Cadence == "off" || len(rule.Channels) > 0)
}

func validChannels(channels []string) bool {
	if len(channels) > 3 {
		return false
	}
	seen := map[string]bool{}
	for _, channel := range channels {
		channel = strings.TrimSpace(channel)
		if channel == "" || seen[channel] || !supportedReminderChannels[channel] {
			return false
		}
		seen[channel] = true
	}
	return true
}

func nonNilLinks(links []LinkBlock) []LinkBlock {
	if links == nil {
		return []LinkBlock{}
	}
	return links
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
