package bi

import (
	"context"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
)

// commentRow 是评论表的一行原始数据,便于纯逻辑组装测试。
type commentRow struct {
	ID         string
	TargetType string
	TargetID   string
	UserID     string
	Content    string
	ParentID   string
	Status     int
	CreatedAt  *gtime.Time
	UpdatedAt  *gtime.Time
}

// commentMentionRow 是评论提及表的一行原始数据。
type commentMentionRow struct {
	ID        string
	CommentID string
	UserID    string
}

func decodeCommentRow(record gdb.Record) commentRow {
	return commentRow{
		ID:         recordString(record, "id"),
		TargetType: recordString(record, "target_type"),
		TargetID:   recordString(record, "target_id"),
		UserID:     recordString(record, "user_id"),
		Content:    recordString(record, "content"),
		ParentID:   recordString(record, "parent_id"),
		Status:     recordInt(record, "status"),
		CreatedAt:  recordTime(record, "created_at"),
		UpdatedAt:  recordTime(record, "updated_at"),
	}
}

func commentTimeBefore(left, right *gtime.Time) bool {
	if left == nil && right == nil {
		return false
	}
	if left == nil {
		return true
	}
	if right == nil {
		return false
	}
	return left.Before(right)
}

func commentBriefFor(userID string, users map[string]UserBrief) UserBrief {
	if brief, ok := users[userID]; ok && (brief.ID != "" || brief.Name != "") {
		return brief
	}
	return UserBrief{ID: userID, Name: "未知"}
}

// assembleCommentTree 把评论与提及组装成根评论+回复的两层结构,按 createdAt 升序。
func assembleCommentTree(rows []commentRow, mentions []commentMentionRow, users map[string]UserBrief) []Comment {
	sorted := make([]commentRow, len(rows))
	copy(sorted, rows)
	sort.SliceStable(sorted, func(left, right int) bool {
		if sorted[left].CreatedAt != nil && sorted[right].CreatedAt != nil &&
			!sorted[left].CreatedAt.Equal(sorted[right].CreatedAt) {
			return commentTimeBefore(sorted[left].CreatedAt, sorted[right].CreatedAt)
		}
		return sorted[left].ID < sorted[right].ID
	})
	mentionsByComment := map[string][]CommentMention{}
	for _, mention := range mentions {
		mentionsByComment[mention.CommentID] = append(mentionsByComment[mention.CommentID], CommentMention{
			ID:     mention.ID,
			UserID: mention.UserID,
			User:   commentBriefFor(mention.UserID, users),
		})
	}
	rootIDs := map[string]bool{}
	for _, row := range sorted {
		if row.ParentID == "" {
			rootIDs[row.ID] = true
		}
	}
	repliesByParent := map[string][]Comment{}
	for _, row := range sorted {
		if row.ParentID == "" {
			continue
		}
		if !rootIDs[row.ParentID] {
			continue
		}
		repliesByParent[row.ParentID] = append(repliesByParent[row.ParentID], Comment{
			ID:         row.ID,
			TargetType: row.TargetType,
			TargetID:   row.TargetID,
			UserID:     row.UserID,
			Content:    row.Content,
			ParentID:   row.ParentID,
			Status:     row.Status,
			CreatedAt:  row.CreatedAt,
			UpdatedAt:  row.UpdatedAt,
			User:       commentBriefFor(row.UserID, users),
			Mentions:   nonNilCommentMentions(mentionsByComment[row.ID]),
		})
	}
	roots := make([]Comment, 0)
	for _, row := range sorted {
		if row.ParentID != "" {
			continue
		}
		roots = append(roots, Comment{
			ID:         row.ID,
			TargetType: row.TargetType,
			TargetID:   row.TargetID,
			UserID:     row.UserID,
			Content:    row.Content,
			Status:     row.Status,
			CreatedAt:  row.CreatedAt,
			UpdatedAt:  row.UpdatedAt,
			User:       commentBriefFor(row.UserID, users),
			Mentions:   nonNilCommentMentions(mentionsByComment[row.ID]),
			Replies:    nonNilComments(repliesByParent[row.ID]),
		})
	}
	return roots
}

func nonNilCommentMentions(items []CommentMention) []CommentMention {
	if items == nil {
		return []CommentMention{}
	}
	return items
}

func nonNilComments(items []Comment) []Comment {
	if items == nil {
		return []Comment{}
	}
	return items
}

// requireVisibleCommentTarget 校验目标类型合法且当前用户可见。
func requireVisibleCommentTarget(ctx context.Context, actor Actor, targetType, targetID string) (gdb.Record, error) {
	normalized, err := normalizeShareTargetType(targetType)
	if err != nil {
		return nil, err
	}
	targetID = strings.TrimSpace(targetID)
	if targetID == "" {
		return nil, badRequestError("评论目标不能为空")
	}
	kind, label, err := shareTargetKind(normalized)
	if err != nil {
		return nil, err
	}
	return visibleResourceRecord(ctx, kind, actor, targetID, label)
}

// ListComments 返回目标的根评论(含回复)树;过滤软删记录。
func ListComments(ctx context.Context, actor Actor, targetType, targetID string) ([]Comment, error) {
	if _, err := requireVisibleCommentTarget(ctx, actor, targetType, targetID); err != nil {
		return nil, err
	}
	normalized, _ := normalizeShareTargetType(targetType)
	targetID = strings.TrimSpace(targetID)
	records, err := g.DB().Model("bi_comment").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("target_type", normalized).
		Where("target_id", targetID).
		OrderAsc("created_at").
		OrderAsc("id").
		All()
	if err != nil {
		return nil, err
	}
	rows := make([]commentRow, 0, len(records))
	commentIDs := make([]string, 0, len(records))
	userIDs := make([]string, 0, len(records))
	for _, record := range records {
		row := decodeCommentRow(record)
		rows = append(rows, row)
		commentIDs = append(commentIDs, row.ID)
		userIDs = append(userIDs, row.UserID)
	}
	mentionRows := make([]commentMentionRow, 0)
	if len(commentIDs) > 0 {
		mentionRecords, queryErr := g.DB().Model("bi_comment_mention").
			WhereNull("deleted_at").
			Where("status", 1).
			WhereIn("comment_id", commentIDs).
			OrderAsc("created_at").
			OrderAsc("id").
			All()
		if queryErr != nil {
			return nil, queryErr
		}
		for _, record := range mentionRecords {
			mention := commentMentionRow{
				ID:        recordString(record, "id"),
				CommentID: recordString(record, "comment_id"),
				UserID:    recordString(record, "user_id"),
			}
			mentionRows = append(mentionRows, mention)
			userIDs = append(userIDs, mention.UserID)
		}
	}
	users, err := loadUserBriefs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	return assembleCommentTree(rows, mentionRows, users), nil
}

// CreateComment 创建评论或回复,写入提及并触发站内通知。
func CreateComment(ctx context.Context, actor Actor, input CommentInput) (Comment, error) {
	targetRecord, err := requireVisibleCommentTarget(ctx, actor, input.TargetType, input.TargetID)
	if err != nil {
		return Comment{}, err
	}
	normalized, _ := normalizeShareTargetType(input.TargetType)
	targetID := strings.TrimSpace(input.TargetID)
	targetOwnerID := recordString(targetRecord, "created_by")
	content := strings.TrimSpace(input.Content)
	if content == "" {
		return Comment{}, badRequestError("评论内容不能为空")
	}
	if len([]rune(content)) > 2000 {
		return Comment{}, badRequestError("评论内容不能超过 2000 个字符")
	}
	parentID := strings.TrimSpace(input.ParentID)
	parentUserID := ""
	if parentID != "" {
		parentRecord, queryErr := g.DB().Model("bi_comment").
			WhereNull("deleted_at").
			Where("status", 1).
			Where("id", parentID).
			Where("target_type", normalized).
			Where("target_id", targetID).
			Fields("id", "user_id").
			One()
		if queryErr != nil {
			return Comment{}, queryErr
		}
		if parentRecord.IsEmpty() {
			return Comment{}, badRequestError("父评论不存在或不可回复")
		}
		parentUserID = recordString(parentRecord, "user_id")
	}
	mentionIDs := normalizeMentionUserIDs(input.Mentions)
	if len(mentionIDs) > 50 {
		return Comment{}, badRequestError("一次最多提及 50 个用户")
	}
	commentID := ids.New()
	now := gtime.Now()
	mentionRows := make([]commentMentionRow, 0, len(mentionIDs))
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		data := g.Map{
			"id":          commentID,
			"target_type": normalized,
			"target_id":   targetID,
			"user_id":     actor.ID,
			"content":     content,
			"parent_id":   nil,
			"status":      1,
			"created_at":  now,
			"updated_at":  now,
			"created_by":  actor.ID,
			"updated_by":  actor.ID,
		}
		if parentID != "" {
			data["parent_id"] = parentID
		}
		if _, insertErr := g.DB().Model("bi_comment").TX(tx).Data(data).Insert(); insertErr != nil {
			return insertErr
		}
		for _, userID := range mentionIDs {
			mentionID := ids.New()
			if _, insertErr := g.DB().Model("bi_comment_mention").TX(tx).Data(g.Map{
				"id":         mentionID,
				"comment_id": commentID,
				"user_id":    userID,
				"status":     1,
				"created_at": now,
				"updated_at": now,
				"created_by": actor.ID,
				"updated_by": actor.ID,
			}).Insert(); insertErr != nil {
				return insertErr
			}
			mentionRows = append(mentionRows, commentMentionRow{
				ID: mentionID, CommentID: commentID, UserID: userID,
			})
		}
		return nil
	})
	if err != nil {
		return Comment{}, err
	}
	userIDs := append([]string{actor.ID}, mentionIDs...)
	users, err := loadUserBriefs(ctx, userIDs)
	if err != nil {
		return Comment{}, err
	}
	comment := Comment{
		ID:         commentID,
		TargetType: normalized,
		TargetID:   targetID,
		UserID:     actor.ID,
		Content:    content,
		ParentID:   parentID,
		Status:     1,
		CreatedAt:  now,
		UpdatedAt:  now,
		User:       commentBriefFor(actor.ID, users),
		Mentions:   assembleMentions(mentionRows, users),
		Replies:    []Comment{},
	}
	notifyCommentCreated(ctx, actor.ID, comment, mentionIDs, parentUserID, targetOwnerID)
	return comment, nil
}

func normalizeMentionUserIDs(values []string) []string {
	result := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func assembleMentions(rows []commentMentionRow, users map[string]UserBrief) []CommentMention {
	items := make([]CommentMention, 0, len(rows))
	for _, row := range rows {
		items = append(items, CommentMention{
			ID:     row.ID,
			UserID: row.UserID,
			User:   commentBriefFor(row.UserID, users),
		})
	}
	return items
}

// DeleteComment 软删评论;本人或管理员可删。
func DeleteComment(ctx context.Context, actor Actor, id string) error {
	record, err := g.DB().Model("bi_comment").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("id", id).
		Fields("id", "user_id").
		One()
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return notFoundError("评论")
	}
	userID := recordString(record, "user_id")
	if !actor.Admin && actor.ID != userID {
		return forbiddenError("只有评论作者或管理员可以删除评论")
	}
	now := gtime.Now()
	_, err = g.DB().Model("bi_comment").
		Where("id", id).
		WhereNull("deleted_at").
		Data(g.Map{
			"status":     0,
			"deleted_at": now,
			"updated_at": now,
			"updated_by": actor.ID,
		}).Update()
	return err
}
