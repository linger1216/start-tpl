// Package task 的任务详情聚合与权限计算。
//
// 详情是只读快照拼接：任务本体 + 任务族内容并集 + 直属子任务 + 成员 + 动作
// + 到达时间 + 权限。整树内容并集只用于展示链接/附件，不会向上写。
// 终态口径：Terminal 只看 closed_at 是否非空；状态标签来自任务自己的
// workflow 快照，模板后续修改不影响历史任务。
// 权限口径：管理员旁路仅跳过 who 限制，Locked 仍对管理员生效；
// 即管理员也不能在存在锁定动作时直接改状态。
package task

import (
	"context"
	"encoding/json"
	"regexp"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/entity"
	filesvc "stacktpl/server/internal/service/file"
)

// DetailTask 是任务详情中的任务本体。
type DetailTask struct {
	Id             string         `json:"id"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	Status         string         `json:"status"`
	StatusLabel    string         `json:"statusLabel"`
	CreatorId      string         `json:"creatorId"`
	CreatorName    *string        `json:"creatorName"`
	ExecutorId     *string        `json:"executorId"`
	ExecutorName   *string        `json:"executorName"`
	ParentId       *string        `json:"parentId"`
	DueAt          *gtime.Time    `json:"dueAt"`
	CreatedAt      *gtime.Time    `json:"createdAt"`
	UpdatedAt      *gtime.Time    `json:"updatedAt"`
	Priority       *int           `json:"priority"`
	Terminal       bool           `json:"terminal"`
	Workflow       Workflow       `json:"workflow"`
	ReminderConfig ReminderConfig `json:"reminderConfig"`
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

// ChildItem 是直属子任务卡片,在公共字段上追加执行人。
type ChildItem struct {
	TaskCard
	ExecutorId *string `json:"executorId,omitempty"`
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
//
// 错误语义：任务不存在返回 CodeNotFound；已存在但调用者不可见统一返回
// CodeForbidden，避免通过状态码探测任务是否存在。子任务只展开直属前 20 个，
// 更多由分页接口获取；ChildrenCount 始终是直属全量数。
func GetTaskDetail(ctx context.Context, userID, taskID string) (*Detail, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	isAdmin, err := IsAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	isMember, err := IsParticipant(ctx, task.Entity.Id, userID)
	if err != nil {
		return nil, err
	}
	if err = assertTaskReadableWith(ctx, task.Entity, userID, isAdmin, isMember); err != nil {
		return nil, err
	}

	payload := parsePayload(task.Entity.Payload)
	label := statusMeta(payload, task.Entity.FlowStatus)
	terminal := task.Entity.ClosedAt != nil
	names, err := userNames(ctx, []string{task.Entity.CreatorId, task.Entity.ExecutorId})
	if err != nil {
		return nil, err
	}

	// 详情展示整棵树的内容并集：父任务能看到后代的链接与附件。
	// 这里只读、不加锁；真正的写权限与任务锁由各写路径单独把关。
	cols := dao.TcTask.Columns()
	family, err := walkTaskDescendants(ctx, nil, task, false, true, cols.CreatedAt, cols.Id)
	if err != nil {
		return nil, err
	}
	links, familyAttachmentIDs := familyContent(family)
	attachments, err := attachmentsByIDs(ctx, familyAttachmentIDs, true)
	if err != nil {
		return nil, err
	}
	attachmentByID := make(map[string]DetailAttachment, len(attachments))
	for _, attachment := range attachments {
		attachmentByID[attachment.Id] = attachment
	}
	ownAttachments := make([]DetailAttachment, 0, len(payload.Attachments))
	for _, id := range uniqueStrings(payload.Attachments) {
		if attachment, ok := attachmentByID[id]; ok {
			ownAttachments = append(ownAttachments, attachment)
		}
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
	permissions := taskPermissions(task.Entity, payload, actions, userID, isAdmin, isMember, terminal)

	return &Detail{
		Task: DetailTask{
			Id: task.Entity.Id, Name: task.Entity.Name, Description: task.Entity.Description,
			Status: task.Entity.FlowStatus, StatusLabel: label, CreatorId: task.Entity.CreatorId,
			CreatorName: names[task.Entity.CreatorId], ExecutorId: convert.Optional(task.Entity.ExecutorId),
			ExecutorName: names[task.Entity.ExecutorId], ParentId: convert.Optional(task.Entity.ParentId),
			DueAt: task.Entity.DueAt, CreatedAt: task.Entity.CreatedAt, UpdatedAt: task.Entity.UpdatedAt,
			Priority: task.Priority, Terminal: terminal,
			Workflow:       payload.Workflow,
			ReminderConfig: parseReminderConfig(payload.Reminders),
		},
		Links: links, Attachments: attachments,
		Own: OwnContent{
			Links: nonNilLinks(payload.Links), Attachments: ownAttachments,
			AttachmentIds: convert.NonNilStrings(payload.Attachments),
		},
		Children: children, ChildrenCount: childrenCount,
		Members: members, Actions: actions, Reached: reached,
		Permissions: *permissions, MeId: userID,
	}, nil
}

// loadTaskRecord 读取未删除任务并提取 priority。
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
	return taskRecordOf(record)
}

// loadReadableTask 读取未删除任务并确认调用者可读;不可见统一返回 403。
func loadReadableTask(ctx context.Context, userID, taskID string) (*taskRecord, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err = assertTaskReadable(ctx, task.Entity, userID); err != nil {
		return nil, err
	}
	return task, nil
}

// assertTaskReadable 校验任务可见性;不可见时返回 403,避免通过状态码探测任务是否存在。
func assertTaskReadable(ctx context.Context, task entity.TcTask, userID string) error {
	isAdmin, err := IsAdmin(ctx, userID)
	if err != nil {
		return err
	}
	if isAdmin || task.CreatorId == userID || task.ExecutorId == userID {
		return nil
	}
	isMember, err := IsParticipant(ctx, task.Id, userID)
	if err != nil {
		return err
	}
	return assertTaskReadableWith(ctx, task, userID, false, isMember)
}

// assertTaskReadableWith 用调用方已预取的 isAdmin / isMember 校验可见性。
func assertTaskReadableWith(
	ctx context.Context, task entity.TcTask, userID string, isAdmin, isMember bool,
) error {
	readable, err := CanRead(ctx, task.Id, task.CreatorId, task.ExecutorId, userID, isAdmin, isMember)
	if err != nil {
		return err
	}
	if !readable {
		return gerror.NewCode(consts.CodeForbidden, "无权查看这条任务")
	}
	return nil
}

// taskRecordOf 把数据库记录投影成 taskRecord;priority 可能为 NULL,单独取值。
func taskRecordOf(record gdb.Record) (*taskRecord, error) {
	row := &taskRecord{}
	if err := record.Struct(&row.Entity); err != nil {
		return nil, err
	}
	if value := record[dao.TcTask.Columns().Priority]; value != nil && !value.IsNil() {
		priority := value.Int()
		row.Priority = &priority
	}
	return row, nil
}

// walkTaskDescendants 广度优先加载 root 与全部后代，返回父→子顺序的任务行。
//
// 输入：tx 为 nil 时走非事务连接；非 nil 时与调用方共享事务。
// lock=true 时每层查询加 SELECT ... FOR UPDATE，调用方必须已处于事务中，
// 否则行锁会在语句结束时释放；删除路径依赖该锁保证整棵子树不被并发修改。
// needRecord=false 只投影 id，删除路径不需要完整行，可显著减少 IO。
// orderCols 决定同层顺序（详情传 created_at,id 保证展示稳定）。
// 返回：包含 root 与所有未删除后代；seen 同时承担防环与去重，脏数据出现
// parent 环时不会无限扩展。错误只来自数据库查询/记录投影失败。
func walkTaskDescendants(
	ctx context.Context, tx gdb.TX, root *taskRecord,
	lock, needRecord bool, orderCols ...string,
) ([]taskRecord, error) {
	cols := dao.TcTask.Columns()
	rows := []taskRecord{*root}
	seen := map[string]bool{root.Entity.Id: true}
	frontier := []string{root.Entity.Id}
	for len(frontier) > 0 {
		query := dao.TcTask.Ctx(ctx)
		if tx != nil {
			query = query.TX(tx)
		}
		query = query.WhereIn(cols.ParentId, frontier).WhereNull(cols.DeletedAt)
		if !needRecord {
			query = query.Fields(cols.Id)
		}
		if lock {
			query = query.LockUpdate()
		}
		for _, col := range orderCols {
			query = query.OrderAsc(col)
		}
		records, err := query.All()
		if err != nil {
			return nil, err
		}
		next := make([]string, 0, len(records))
		for _, record := range records {
			row, err := taskRecordOf(record)
			if err != nil {
				return nil, err
			}
			if seen[row.Entity.Id] {
				continue
			}
			seen[row.Entity.Id] = true
			rows = append(rows, *row)
			next = append(next, row.Entity.Id)
		}
		frontier = next
	}
	return rows, nil
}

// familyContent 汇总整棵任务树的内容区：链接按 URL 去重，附件 ID 保留全部。
// 附件去重留给 attachmentsByIDs，保证顺序稳定且不重复查库。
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

// attachmentsByIDs 批量把文件 ID 解析为元数据，保持输入顺序并静默跳过找不到的 ID。
//
// 输入：ids 允许重复与空白，内部先 trim 去重；readyOnly=true 只收
// file_status=READY 的文件（详情/评论展示），false 不过滤状态（填报导出，
// 需要展示已引用但状态异常的文件名）。
// 返回：按首次出现顺序输出，未知 ID 静默跳过而不是报错——附件可能已被清理，
// 单个悬空引用不应让整个详情/评论列表 500。
// 错误只来自数据库查询失败；调用方不得把返回值当作鉴权结果，鉴权另走引用表。
func attachmentsByIDs(ctx context.Context, ids []string, readyOnly bool) ([]DetailAttachment, error) {
	unique := uniqueStrings(ids)
	if len(unique) == 0 {
		return []DetailAttachment{}, nil
	}
	cols := dao.SysFile.Columns()
	query := dao.SysFile.Ctx(ctx).WhereIn(cols.Id, unique)
	if readyOnly {
		query = query.Where(cols.FileStatus, filesvc.FileStatusReady)
	}
	records, err := query.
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
			ContentType: convert.Optional(record[cols.ContentType].String()),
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

// detailChildren 从任务族中筛出直属子任务，最多内嵌 20 条。
// family 已按创建时间升序，因此截断结果稳定；total 不受截断影响。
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

// childItemsOf 把任务行转成子任务卡片；批量补姓名与二级子任务数。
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
		items = append(items, ChildItem{
			TaskCard:   taskCardOf(row.Entity, row.Priority, nameOf, childCounts[row.Entity.Id]),
			ExecutorId: convert.Optional(row.Entity.ExecutorId),
		})
	}
	return items, nil
}

// detailPeople 读取成员与动作流，并一次性补全相关用户姓名。
// 动作按创建时间升序，返回全部未软删动作。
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
			FromStatus: convert.Optional(record[actionCols.FromStatus].String()),
			ToStatus:   convert.Optional(record[actionCols.ToStatus].String()),
			CreatorId:  creatorID, CreatorName: nameOf[creatorID],
			AssigneeId: assigneeID, AssigneeName: nameOf[assigneeID],
			Status: record[actionCols.ActionStatus].String(),
		})
	}
	return members, actions, nil
}

// detailReached 从活动日志聚合每个流程状态的首次到达时间。
// 以 to_status 非空为口径，与状态推进/动作产生的日志保持一致。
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

// taskPermissions 计算「我能做什么」。
//
// Locked 优先于一切：存在 active/queued 锁定动作时，transitions/actionTargets
// 直接为空，管理员也不例外（管理员旁路只跳过 who，不绕过锁）。
// canXxx 标志管理动作能力，不代表可绕过状态机；执行人可下发，创建人可管理。
func taskPermissions(
	task entity.TcTask, payload Payload, actions []ActionItem, userID string,
	isAdmin, isMember, terminal bool,
) *TaskPermissions {
	locked := actionsLocked(actions)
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
		if !isAdmin && !whoMatches(edge.Who, task.CreatorId, task.ExecutorId, userID, isMember) {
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
	}
}

// actionsLocked 判断已加载的动作里是否存在占用任务的锁定动作。
// 只认 active/queued：done/rejected/cancelled 不再阻塞任务状态推进。
func actionsLocked(actions []ActionItem) bool {
	for _, action := range actions {
		if action.IsLocking && (action.Status == "active" || action.Status == "queued") {
			return true
		}
	}
	return false
}

var reminderTimePattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// defaultReminderConfig 是提醒配置缺省值：执行人提醒关闭，节点未读 60 分钟后
// 发一次站内提醒。缺省必须显式列出渠道，避免前端拿到 null 无法渲染开关。
func defaultReminderConfig() ReminderConfig {
	afterMinutes := 60
	return ReminderConfig{
		Executor: ExecutorReminderRule{Cadence: "off", Time: "09:00", DaysBefore: 3, Channels: []string{}},
		Node:     NodeReminderRule{AfterMinutes: &afterMinutes, Channels: []string{"in_app"}},
	}
}

// parseReminderConfig 解析提醒配置，非法或缺失时整体回落默认值。
// 不做字段级修补：提醒涉及后台调度，半合法配置比默认值风险更高。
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

// validReminderConfig 校验整体提醒配置：节点提醒必须给渠道，且分钟数在 1..
// 10080（7 天）内；执行人规则复用 validExecutorReminderRule。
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

// validExecutorReminderRule 校验执行人提醒：频率枚举、HH:MM、提前 1..90 天，
// 非 off 时必须至少一个渠道。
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

// validChannels 校验渠道：最多 3 个、不支持或重复即拒绝。
func validChannels(channels []string) bool {
	_, ok := normalizeChannelsStrict(channels)
	return ok
}

// nonNilLinks 保证 JSON 输出 [] 而不是 null，前端可直接 length/遍历。
func nonNilLinks(links []LinkBlock) []LinkBlock {
	if links == nil {
		return []LinkBlock{}
	}
	return links
}
