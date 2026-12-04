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

func normalizeCommentPage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > maxCommentPageSize {
		pageSize = defaultCommentPageSize
	}
	return page, pageSize
}

func commentAttachmentIDs(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return parseAttachmentIDs(json.RawMessage(raw))
}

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
func ListComments(ctx context.Context, userID, taskID string, filter CommentFilter) (*CommentResult, error) {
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

	page, pageSize := normalizeCommentPage(filter.Page, filter.PageSize)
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
	for _, record := range records {
		authorIDs = append(authorIDs, record[cols.AuthorId].String())
	}
	nameOf, err := userNames(ctx, authorIDs)
	if err != nil {
		return nil, err
	}

	items := make([]CommentItem, 0, len(records))
	for _, record := range records {
		attachments, resolveErr := resolveTaskAttachments(
			ctx, commentAttachmentIDs(record[cols.Attachments].String()),
		)
		if resolveErr != nil {
			return nil, resolveErr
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

// CreateComment 新建评论;任务相关方可以评论,附件与 @ 提及在同一事务内校验。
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

	commentID := ids.New()
	receivers := []string{}
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		task, err := lockTaskRecord(ctx, tx, taskID)
		if err != nil {
			return err
		}
		readable, err := CanRead(ctx, task.Entity.Id, task.Entity.CreatorId, task.Entity.ExecutorId, actorID)
		if err != nil {
			return err
		}
		if !readable {
			return gerror.NewCode(consts.CodeForbidden, "无权查看这条任务")
		}
		if err = assertTaskAttachments(ctx, tx, attachments, nil, actorID); err != nil {
			return err
		}
		receivers, err = mentionReceivers(ctx, tx, task, actorID, input.MentionIds)
		if err != nil {
			return err
		}

		now := gtime.Now()
		cols := dao.TcComment.Columns()
		data := gdb.Map{
			cols.Id: commentID, cols.TaskId: taskID, cols.AuthorId: actorID,
			cols.Content: content, cols.CreatedAt: now, cols.UpdatedAt: now,
			cols.CreatedBy: actorID, cols.UpdatedBy: actorID, cols.Status: 1,
		}
		if len(attachments) > 0 {
			body, marshalErr := json.Marshal(attachments)
			if marshalErr != nil {
				return marshalErr
			}
			data[cols.Attachments] = string(body)
		} else {
			data[cols.Attachments] = gdb.Raw("NULL")
		}
		if _, err = dao.TcComment.Ctx(ctx).TX(tx).Data(data).Insert(); err != nil {
			return err
		}
		if err = syncAttachmentRefs(
			ctx, tx, taskID, "comment", commentID, attachments, actorID, now,
		); err != nil {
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
		notifyTaskUsers(ctx, actorID, "task", taskID, taskID, receivers,
			"task.comment:"+commentID, "任务评论提到了你", content)
	}
	return &CreateCommentResult{Id: commentID, MentionIds: receivers}, nil
}

// RemoveComment 软删评论;作者本人或管理员可以删除。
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

func detailRaw(raw string) json.RawMessage {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return json.RawMessage(raw)
}

// ListTaskLogs 分页读取任务活动流,按时间倒序。
func ListTaskLogs(ctx context.Context, userID, taskID string, filter LogFilter) (*LogResult, error) {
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

	page, pageSize := normalizeCommentPage(filter.Page, filter.PageSize)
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
		if record[cols.ActorName].String() == "" {
			personIDs = append(personIDs, record[cols.ActorId].String())
		}
		switch event {
		case "member.add", "member.remove", "member.transfer":
			personIDs = append(personIDs, record[cols.TargetId].String())
		case "action.create", "action.respond":
			personIDs = append(personIDs, logDetailField(detail, "assigneeId"))
		case "action.reply":
			personIDs = append(personIDs, logDetailField(detail, "consultOf"))
		}
		if event == "comment.create" || event == "comment.remove" || event == "action.reply" {
			commentIDs = append(commentIDs, record[cols.TargetId].String())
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
		var personID string
		switch event {
		case "member.add", "member.remove", "member.transfer":
			personID = targetID
		case "action.create", "action.respond":
			personID = logDetailField(detail, "assigneeId")
		case "action.reply":
			personID = logDetailField(detail, "consultOf")
		}
		var targetName *string
		if personID != "" {
			targetName = nameOf[personID]
			if targetName == nil {
				targetName = ptrString(personID)
			}
		}
		var excerpt *string
		if content, ok := contentOf[targetID]; ok {
			excerpt = logExcerpt(content)
		}
		actorName := ptrString(record[cols.ActorName].String())
		if actorName == nil {
			actorName = nameOf[record[cols.ActorId].String()]
		}
		items = append(items, LogItem{
			Id: record[cols.Id].String(), Event: event,
			FromStatus: ptrString(record[cols.FromStatus].String()),
			ToStatus:   ptrString(record[cols.ToStatus].String()),
			TargetId:   ptrString(targetID), TargetName: targetName,
			ActorId: record[cols.ActorId].String(), ActorName: actorName,
			Detail: detailRaw(detail), Excerpt: excerpt,
			CreatedAt: record[cols.CreatedAt].GTime(),
		})
	}
	return &LogResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}
