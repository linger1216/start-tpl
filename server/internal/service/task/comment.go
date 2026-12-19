// Package task 的任务评论与活动日志。
//
// 写入边界：评论正文、附件引用、@ 提及校验和日志必须在同一事务内完成；
// 事务外只做通知。评论附件先校验文件 ID 归属，再写 tc_attachment_ref，
// 保证附件鉴权始终能通过引用表回答。
// 读取边界：评论按任务可见范围放行；活动日志只读且不暴露内部 detail 结构，
// 由调用方按 event 解释。
package task

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
)

const (
	defaultCommentPageSize = 20
	maxCommentPageSize     = 100
	maxCommentAttachments  = 20
	maxCommentLength       = 5000
	maxLogExcerptRunes     = 80
)

// CommentItem 是任务评论。
type CommentItem struct {
	Id          string             `json:"id"`
	TaskId      string             `json:"taskId"`
	AuthorId    string             `json:"authorId"`
	AuthorName  *string            `json:"authorName"`
	Content     string             `json:"content"`
	Attachments []DetailAttachment `json:"attachments"`
	CreatedAt   *gtime.Time        `json:"createdAt"`
}

// CommentFilter 是评论分页筛选。
type CommentFilter struct {
	Page     int
	PageSize int
}

// CommentResult 是评论分页结果。
type CommentResult struct {
	Items    []CommentItem
	Total    int
	Page     int
	PageSize int
}

// CreateCommentInput 是新建评论入参。
type CreateCommentInput struct {
	Content     string
	Attachments []string
	MentionIds  []string
}

// CreateCommentResult 是新建评论结果。
type CreateCommentResult struct {
	Id         string
	MentionIds []string
}

// LogFilter 是任务活动流分页筛选。
type LogFilter struct {
	Page     int
	PageSize int
}

// LogItem 是任务活动流中的一条日志。
type LogItem struct {
	Id         string
	Event      string
	FromStatus *string
	ToStatus   *string
	TargetId   *string
	TargetName *string
	ActorId    string
	ActorName  *string
	Detail     json.RawMessage
	Excerpt    *string
	CreatedAt  *gtime.Time
}

// LogResult 是任务活动流分页结果。
type LogResult struct {
	Items    []LogItem
	Total    int
	Page     int
	PageSize int
}

// commentAttachmentIDs 从数据库列解析附件 ID 列表；兼容旧数据中的混合类型。
func commentAttachmentIDs(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return parseAttachmentIDs(json.RawMessage(raw))
}

// normalizeCommentAttachments 清洗附件 ID：去空白、去重、限长 36、最多 20 个。
// 这里只做形状校验，文件是否属于当前用户由 assertTaskAttachments 在事务内判定。
func normalizeCommentAttachments(values []string) ([]string, error) {
	out := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		fileID := strings.TrimSpace(value)
		if fileID == "" {
			continue
		}
		if len(fileID) > 36 {
			return nil, gerror.NewCode(consts.CodeBadRequest, "附件不存在或还没上传完成")
		}
		if seen[fileID] {
			continue
		}
		seen[fileID] = true
		out = append(out, fileID)
	}
	if len(out) > maxCommentAttachments {
		return nil, gerror.NewCode(consts.CodeBadRequest, "附件最多 20 个")
	}
	return out, nil
}

// mentionReceivers 校验 @ 只指向任务成员(创建者 + tc_member),并排除作者自己。
// 返回的空切片而非 nil，便于调用方直接序列化为 []。
// 非成员不静默忽略而是返回 400：避免前端以为提及成功、实际无人收到通知。
func mentionReceivers(
	ctx context.Context, tx gdb.TX, task *taskRecord, authorID string, mentionIDs []string,
) ([]string, error) {
	receivers := make([]string, 0, len(mentionIDs))
	seen := make(map[string]bool, len(mentionIDs))
	for _, mentionID := range mentionIDs {
		mentionID = strings.TrimSpace(mentionID)
		if mentionID == "" || mentionID == authorID || seen[mentionID] {
			continue
		}
		seen[mentionID] = true
		receivers = append(receivers, mentionID)
	}
	if len(receivers) == 0 {
		return []string{}, nil
	}
	cols := dao.TcMember.Columns()
	records, err := dao.TcMember.Ctx(ctx).TX(tx).
		Where(cols.TaskId, task.Entity.Id).
		WhereNull(cols.DeletedAt).
		Fields(cols.UserId).
		All()
	if err != nil {
		return nil, err
	}
	roster := map[string]bool{task.Entity.CreatorId: true}
	if task.Entity.ExecutorId != "" {
		roster[task.Entity.ExecutorId] = true
	}
	for _, record := range records {
		roster[record[cols.UserId].String()] = true
	}
	for _, receiverID := range receivers {
		if !roster[receiverID] {
			return nil, gerror.NewCode(consts.CodeBadRequest, "只能提及任务成员")
		}
	}
	return receivers, nil
}

// ListComments 分页读取任务评论,按创建时间升序。
// 升序符合聊天式阅读；created_at,id 双排序保证同秒评论分页稳定。
func ListComments(ctx context.Context, userID, taskID string, filter CommentFilter) (*CommentResult, error) {
	if _, err := loadReadableTask(ctx, userID, taskID); err != nil {
		return nil, err
	}

	page, pageSize := clampPage(filter.Page, filter.PageSize, defaultCommentPageSize, maxCommentPageSize)
	cols := dao.TcComment.Columns()
	base := dao.TcComment.Ctx(ctx).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt)
	total, err := base.Clone().Count()
	if err != nil {
		return nil, err
	}
	records, err := base.
		OrderAsc(cols.CreatedAt).
		OrderAsc(cols.Id).
		Page(page, pageSize).
		All()
	if err != nil {
		return nil, err
	}

	authorIDs := make([]string, 0, len(records))
	commentIDs := make([][]string, len(records))
	allAttachmentIDs := make([]string, 0, len(records))
	for index, record := range records {
		authorIDs = append(authorIDs, record[cols.AuthorId].String())
		ids := uniqueStrings(commentAttachmentIDs(record[cols.Attachments].String()))
		commentIDs[index] = ids
		allAttachmentIDs = append(allAttachmentIDs, ids...)
	}
	nameOf, err := userNames(ctx, authorIDs)
	if err != nil {
		return nil, err
	}
	resolvedAttachments, err := attachmentsByIDs(ctx, allAttachmentIDs, true)
	if err != nil {
		return nil, err
	}
	attachmentByID := make(map[string]DetailAttachment, len(resolvedAttachments))
	for _, attachment := range resolvedAttachments {
		attachmentByID[attachment.Id] = attachment
	}

	items := make([]CommentItem, 0, len(records))
	for index, record := range records {
		attachments := make([]DetailAttachment, 0, len(commentIDs[index]))
		for _, fileID := range commentIDs[index] {
			if attachment, ok := attachmentByID[fileID]; ok {
				attachments = append(attachments, attachment)
			}
		}
		authorID := record[cols.AuthorId].String()
		items = append(items, CommentItem{
			Id: record[cols.Id].String(), TaskId: record[cols.TaskId].String(),
			AuthorId: authorID, AuthorName: nameOf[authorID],
			Content: record[cols.Content].String(), Attachments: attachments,
			CreatedAt: record[cols.CreatedAt].GTime(),
		})
	}
	return &CommentResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// insertCommentRow 插入一条评论并同步附件引用;两者必须处于同一事务。
// source_type=comment、source_id=评论 ID,保证附件鉴权可回溯。
func insertCommentRow(
	ctx context.Context, tx gdb.TX, taskID, authorID, content string, attachments []string, now *gtime.Time,
) (string, error) {
	commentID := ids.New()
	cols := dao.TcComment.Columns()
	data := gdb.Map{
		cols.Id: commentID, cols.TaskId: taskID, cols.AuthorId: authorID,
		cols.Content: content, cols.CreatedAt: now, cols.UpdatedAt: now,
		cols.CreatedBy: authorID, cols.UpdatedBy: authorID, cols.Status: 1,
	}
	if len(attachments) > 0 {
		body, err := json.Marshal(attachments)
		if err != nil {
			return "", err
		}
		data[cols.Attachments] = string(body)
	}
	if _, err := dao.TcComment.Ctx(ctx).TX(tx).Data(data).Insert(); err != nil {
		return "", err
	}
	if err := syncAttachmentRefs(ctx, tx, taskID, "comment", commentID, attachments, authorID, now); err != nil {
		return "", err
	}
	return commentID, nil
}

// CreateComment 新建评论;任务相关方可以评论,附件与 @ 提及在同一事务内校验。
//
// 先 lockTaskRecord 再校验，保证与状态推进/成员变更串行；附件引用在插入评论
// 后同步写 tc_attachment_ref，source_type=comment、source_id=评论 ID。
// 通知在事务提交后发送，收件人只含实际有效的成员提及。
func CreateComment(
	ctx context.Context, actorID, actorName, taskID string, input CreateCommentInput,
) (*CreateCommentResult, error) {
	content := strings.TrimSpace(input.Content)
	if content == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "评论内容不能为空")
	}
	if len([]rune(content)) > maxCommentLength {
		return nil, gerror.NewCode(consts.CodeBadRequest, "评论内容过长")
	}
	attachments, err := normalizeCommentAttachments(input.Attachments)
	if err != nil {
		return nil, err
	}

	commentID := ""
	receivers := []string{}
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		if err = assertTaskReadable(ctx, task.Entity, actorID); err != nil {
			return err
		}
		if err = assertTaskAttachments(ctx, tx, attachments, nil, actorID); err != nil {
			return err
		}
		receivers, err = mentionReceivers(ctx, tx, task, actorID, input.MentionIds)
		if err != nil {
			return err
		}

		now := gtime.Now()
		commentID, err = insertCommentRow(ctx, tx, taskID, actorID, content, attachments, now)
		if err != nil {
			return err
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "comment.create", TargetId: commentID,
			ActorId: actorID, ActorName: actorName, At: now,
			Detail: map[string]any{"attachments": len(attachments), "mentionIds": receivers},
		})
	})
	if err != nil {
		return nil, err
	}
	if len(receivers) > 0 {
		notifyTaskUsers(ctx, actorID, "comment.mentioned", "task", taskID, taskID, receivers,
			"task.comment:"+commentID, "任务评论提到了你", content)
	}
	return &CreateCommentResult{Id: commentID, MentionIds: receivers}, nil
}

// RemoveComment 软删评论;作者本人或管理员可以删除。
//
// 软删而不是硬删，保留活动流引用的可解释性；同时软删对应 attachment_ref，
// 使该评论的附件立即失去鉴权放行（commentRefAlive 也会再校验一次）。
// 重复删除时 affected=0，直接返回成功，保持幂等。
func RemoveComment(ctx context.Context, actorID, actorName, taskID, commentID string) error {
	commentID = strings.TrimSpace(commentID)
	if commentID == "" {
		return gerror.NewCode(consts.CodeBadRequest, "评论不能为空")
	}
	cols := dao.TcComment.Columns()
	record, err := dao.TcComment.Ctx(ctx).
		Where(cols.Id, commentID).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return gerror.NewCode(consts.CodeNotFound, "评论不存在")
	}
	admin, err := IsAdmin(ctx, actorID)
	if err != nil {
		return err
	}
	if record[cols.AuthorId].String() != actorID && !admin {
		return gerror.NewCode(consts.CodeForbidden, "只能删除自己的评论(管理员除外)")
	}
	return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		result, err := dao.TcComment.Ctx(ctx).TX(tx).
			Where(cols.Id, commentID).
			WhereNull(cols.DeletedAt).
			Data(gdb.Map{
				cols.DeletedAt: now,
				cols.UpdatedAt: now,
				cols.UpdatedBy: actorID,
			}).Update()
		if err != nil {
			return err
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			return nil
		}
		refCols := dao.TcAttachmentRef.Columns()
		if _, err := dao.TcAttachmentRef.Ctx(ctx).TX(tx).
			Where(refCols.SourceType, "comment").
			Where(refCols.SourceId, commentID).
			WhereNull(refCols.DeletedAt).
			Data(do.TcAttachmentRef{DeletedAt: now, UpdatedAt: now, UpdatedBy: actorID}).
			Update(); err != nil {
			return err
		}
		return writeTaskLog(ctx, tx, taskLogEntry{
			TaskId: taskID, Event: "comment.remove", TargetId: commentID,
			ActorId: actorID, ActorName: actorName, At: now,
		})
	})
}

// logDetailField 从日志 detail JSON 中取字符串字段；解析失败按空值处理。
func logDetailField(raw, key string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	var fields map[string]any
	if json.Unmarshal([]byte(raw), &fields) != nil {
		return ""
	}
	value, _ := fields[key].(string)
	return value
}

// logTargetPersonID 返回事件对应、需要补全姓名的人员 ID;没有目标人时返回空串。
func logTargetPersonID(event, detail, targetID string) string {
	switch event {
	case "member.add", "member.remove", "member.transfer":
		return targetID
	case "action.create":
		return logDetailField(detail, "assigneeId")
	case "action.reply":
		return logDetailField(detail, "consultOf")
	}
	return ""
}

// logExcerpt 生成评论摘要，最多 80 个 rune，避免活动流返回整段正文。
func logExcerpt(content string) *string {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil
	}
	runes := []rune(content)
	if len(runes) > maxLogExcerptRunes {
		runes = runes[:maxLogExcerptRunes]
	}
	text := string(runes)
	return &text
}

// ListTaskLogs 分页读取任务活动流,按时间倒序。
//
// 日志里的目标人/评论正文不在写入时冗余，而是在读取时批量补全，避免用户改名
// 或评论删除后展示陈旧信息。行数固定为当前页，批量查询不会随历史增长。
func ListTaskLogs(ctx context.Context, userID, taskID string, filter LogFilter) (*LogResult, error) {
	if _, err := loadReadableTask(ctx, userID, taskID); err != nil {
		return nil, err
	}

	page, pageSize := clampPage(filter.Page, filter.PageSize, defaultCommentPageSize, maxCommentPageSize)
	cols := dao.TcLog.Columns()
	base := dao.TcLog.Ctx(ctx).Where(cols.TaskId, taskID).WhereNull(cols.DeletedAt)
	total, err := base.Clone().Count()
	if err != nil {
		return nil, err
	}
	records, err := base.
		OrderDesc(cols.CreatedAt).
		OrderDesc(cols.Id).
		Page(page, pageSize).
		All()
	if err != nil {
		return nil, err
	}

	personIDs := make([]string, 0, len(records)*2)
	commentIDs := make([]string, 0, len(records))
	for _, record := range records {
		event := record[cols.Event].String()
		detail := record[cols.Detail].String()
		targetID := record[cols.TargetId].String()
		if record[cols.ActorName].String() == "" {
			personIDs = append(personIDs, record[cols.ActorId].String())
		}
		if personID := logTargetPersonID(event, detail, targetID); personID != "" {
			personIDs = append(personIDs, personID)
		}
		if event == "comment.create" || event == "comment.remove" || event == "action.reply" {
			commentIDs = append(commentIDs, targetID)
		}
	}
	nameOf, err := userNames(ctx, personIDs)
	if err != nil {
		return nil, err
	}
	contentOf := map[string]string{}
	if len(commentIDs) > 0 {
		commentCols := dao.TcComment.Columns()
		commentRecords, findErr := dao.TcComment.Ctx(ctx).
			WhereIn(commentCols.Id, uniqueStrings(commentIDs)).
			WhereNull(commentCols.DeletedAt).
			Fields(commentCols.Id, commentCols.Content).
			All()
		if findErr != nil {
			return nil, findErr
		}
		for _, record := range commentRecords {
			contentOf[record[commentCols.Id].String()] = record[commentCols.Content].String()
		}
	}

	items := make([]LogItem, 0, len(records))
	for _, record := range records {
		event := record[cols.Event].String()
		detail := record[cols.Detail].String()
		targetID := record[cols.TargetId].String()
		personID := logTargetPersonID(event, detail, targetID)
		var targetName *string
		if personID != "" {
			targetName = nameOf[personID]
			if targetName == nil {
				targetName = convert.Optional(personID)
			}
		}
		var excerpt *string
		if content, ok := contentOf[targetID]; ok {
			excerpt = logExcerpt(content)
		}
		actorName := convert.Optional(record[cols.ActorName].String())
		if actorName == nil {
			actorName = nameOf[record[cols.ActorId].String()]
		}
		items = append(items, LogItem{
			Id: record[cols.Id].String(), Event: event,
			FromStatus: convert.Optional(record[cols.FromStatus].String()),
			ToStatus:   convert.Optional(record[cols.ToStatus].String()),
			TargetId:   convert.Optional(targetID), TargetName: targetName,
			ActorId: record[cols.ActorId].String(), ActorName: actorName,
			Detail: rawJSONMessage(detail), Excerpt: excerpt,
			CreatedAt: record[cols.CreatedAt].GTime(),
		})
	}
	return &LogResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}
