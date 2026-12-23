package bi

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/ids"
)

// commentRow 是评论表的一行原始数据,便于纯逻辑组装测试。
type commentRow struct {
	ID           string
	TargetType   string
	TargetID     string
	UserID       string
	Content      string
	ParentID     string
	MentionsJSON string
	Status       int
	CreatedAt    *gtime.Time
	UpdatedAt    *gtime.Time
}

func decodeCommentRow(record gdb.Record) commentRow {
	return commentRow{
		ID:           recordString(record, "id"),
		TargetType:   recordString(record, "target_type"),
		TargetID:     recordString(record, "target_id"),
		UserID:       recordString(record, "user_id"),
		Content:      recordString(record, "content"),
		ParentID:     recordString(record, "parent_id"),
		MentionsJSON: recordString(record, "mentions_json"),
		Status:       recordInt(record, "status"),
		CreatedAt:    recordTime(record, "created_at"),
		UpdatedAt:    recordTime(record, "updated_at"),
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

// decodeCommentMentionIDs 解析 mentions_json 为去重后的用户 ID;无效或空值按空数组处理。
func decodeCommentMentionIDs(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return []string{}
	}
	return normalizeMentionUserIDs(values)
}

// encodeCommentMentionIDs 把提及用户 ID 编码为 mentions_json 列取值;无提及写 NULL。
func encodeCommentMentionIDs(mentionIDs []string) (any, error) {
	if len(mentionIDs) == 0 {
		return nil, nil
	}
	encoded, err := json.Marshal(mentionIDs)
	if err != nil {
		return nil, err
	}
	return string(encoded), nil
}

// commentMentionID 合成提及的确定性 ID(原提及表 ID 已不再存储)。
func commentMentionID(commentID, userID string) string {
	return commentID + ":" + userID
}

// assembleCommentMentions 把评论的提及用户 ID 组装成带用户信息的提及列表。
func assembleCommentMentions(commentID string, mentionIDs []string, users map[string]UserBrief) []CommentMention {
	items := make([]CommentMention, 0, len(mentionIDs))
	for _, userID := range mentionIDs {
		items = append(items, CommentMention{
			ID:     commentMentionID(commentID, userID),
			UserID: userID,
			User:   commentBriefFor(userID, users),
		})
	}
	return items
}

// assembleCommentTree 把评论与提及组装成根评论+回复的两层结构,按 createdAt 升序。
func assembleCommentTree(rows []commentRow, users map[string]UserBrief) []Comment {
	sorted := make([]commentRow, len(rows))
	copy(sorted, rows)
	sort.SliceStable(sorted, func(left, right int) bool {
		if sorted[left].CreatedAt != nil && sorted[right].CreatedAt != nil &&
			!sorted[left].CreatedAt.Equal(sorted[right].CreatedAt) {
			return commentTimeBefore(sorted[left].CreatedAt, sorted[right].CreatedAt)
		}
		return sorted[left].ID < sorted[right].ID
	})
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
		repliesByParent[row.ParentID] = append(repliesByParent[row.ParentID], commentFromRow(row, users))
	}
	roots := make([]Comment, 0)
	for _, row := range sorted {
		if row.ParentID != "" {
			continue
		}
		root := commentFromRow(row, users)
		root.Replies = nonNilComments(repliesByParent[row.ID])
		roots = append(roots, root)
	}
	return roots
}

// commentFromRow 把一行评论转成 Comment(不含回复,提及从 mentions_json 解析)。
func commentFromRow(row commentRow, users map[string]UserBrief) Comment {
	return Comment{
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
		Mentions:   assembleCommentMentions(row.ID, decodeCommentMentionIDs(row.MentionsJSON), users),
		Replies:    []Comment{},
	}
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
	records, err := g.DB().Model("bi_comment").Ctx(ctx).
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
	userIDs := make([]string, 0, len(records))
	for _, record := range records {
		row := decodeCommentRow(record)
		rows = append(rows, row)
		userIDs = append(userIDs, row.UserID)
		userIDs = append(userIDs, decodeCommentMentionIDs(row.MentionsJSON)...)
	}
	users, err := loadUserBriefs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	return assembleCommentTree(rows, users), nil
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
		parentRecord, queryErr := g.DB().Model("bi_comment").Ctx(ctx).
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
	mentionsJSON, err := encodeCommentMentionIDs(mentionIDs)
	if err != nil {
		return Comment{}, err
	}
	commentID := ids.New()
	now := gtime.Now()
	data := g.Map{
		"id":            commentID,
		"target_type":   normalized,
		"target_id":     targetID,
		"user_id":       actor.ID,
		"content":       content,
		"parent_id":     nil,
		"mentions_json": mentionsJSON,
		"status":        1,
		"created_at":    now,
		"updated_at":    now,
		"created_by":    actor.ID,
		"updated_by":    actor.ID,
	}
	if parentID != "" {
		data["parent_id"] = parentID
	}
	if _, err = g.DB().Model("bi_comment").Ctx(ctx).Data(data).Insert(); err != nil {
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
		Mentions:   assembleCommentMentions(commentID, mentionIDs, users),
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

// DeleteComment 软删评论;本人或管理员可删。
func DeleteComment(ctx context.Context, actor Actor, id string) error {
	record, err := g.DB().Model("bi_comment").Ctx(ctx).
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
	_, err = g.DB().Model("bi_comment").Ctx(ctx).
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
