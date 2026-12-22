package bi

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
	noticesvc "stacktpl/server/internal/service/notice"
)

func biNotificationPath(targetType string) string {
	if strings.ToUpper(strings.TrimSpace(targetType)) == bi.TargetTypeReport {
		return "/bi/reports"
	}
	return "/bi/shares"
}

func biUserDisplayName(ctx context.Context, userID string) string {
	users, err := loadUserBriefs(ctx, []string{userID})
	if err == nil {
		if brief, ok := users[userID]; ok && strings.TrimSpace(brief.Name) != "" {
			return brief.Name
		}
	}
	return "某用户"
}

func truncateCommentPreview(content string) string {
	trimmed := strings.TrimSpace(content)
	runes := []rune(trimmed)
	if len(runes) <= 100 {
		return trimmed
	}
	return string(runes[:100])
}

func sendBiInAppNotice(ctx context.Context, actorID, recipientID, noticeType, sourceType, sourceID, title, content, path, dedupeKey string) {
	recipientID = strings.TrimSpace(recipientID)
	if recipientID == "" {
		return
	}
	recipients := []noticesvc.Recipient{{UserID: recipientID, Channel: "in_app"}}
	if _, _, err := noticesvc.Send(ctx, noticesvc.SendInput{
		Type:       noticeType,
		SourceType: sourceType,
		SourceID:   sourceID,
		Title:      title,
		Content:    content,
		Path:       path,
		Level:      noticesvc.LevelInfo,
		OperatorID: actorID,
		DedupeKey:  dedupeKey,
		Recipients: recipients,
	}); err != nil {
		g.Log().Warningf(ctx, "BI 通知发送失败 recipient=%s source=%s/%s: %v", recipientID, sourceType, sourceID, err)
	}
}

// notifyShareCreated 在分享创建后给接收人写站内通知;失败只记日志。
func notifyShareCreated(ctx context.Context, actorID string, shares []Share, targetType, targetID, targetName string) {
	if len(shares) == 0 {
		return
	}
	recipients := make([]noticesvc.Recipient, 0, len(shares))
	seen := map[string]bool{actorID: true}
	for _, share := range shares {
		if share.ToUser == nil {
			continue
		}
		userID := strings.TrimSpace(share.ToUser.ID)
		if userID == "" || seen[userID] {
			continue
		}
		seen[userID] = true
		recipients = append(recipients, noticesvc.Recipient{UserID: userID, Channel: "in_app"})
	}
	if len(recipients) == 0 {
		return
	}
	fromName := biUserDisplayName(ctx, actorID)
	if strings.TrimSpace(targetName) == "" {
		targetName = "资源"
	}
	title := fromName + "分享了「" + targetName + "」给你"
	dedupeKey := "bi:share:" + shares[0].ID
	if _, _, err := noticesvc.Send(ctx, noticesvc.SendInput{
		Type:       "bi.share",
		SourceType: "bi_share",
		SourceID:   targetID,
		Title:      title,
		Content:    "",
		Path:       biNotificationPath(targetType),
		Level:      noticesvc.LevelInfo,
		OperatorID: actorID,
		DedupeKey:  dedupeKey,
		Recipients: recipients,
	}); err != nil {
		g.Log().Warningf(ctx, "BI 分享通知发送失败 target=%s/%s: %v", targetType, targetID, err)
	}
}

// notifyCommentCreated 在评论/回复/@提及后给相关用户写站内通知;失败只记日志。
func notifyCommentCreated(ctx context.Context, actorID string, comment Comment, mentionIDs []string, parentUserID, targetOwnerID string) {
	type commentNotice struct {
		userID string
		action string
		suffix string
	}
	notices := make([]commentNotice, 0)
	notified := map[string]bool{actorID: true}
	add := func(userID, action, suffix string) {
		userID = strings.TrimSpace(userID)
		if userID == "" || notified[userID] {
			return
		}
		notified[userID] = true
		notices = append(notices, commentNotice{userID: userID, action: action, suffix: suffix})
	}
	if strings.TrimSpace(comment.ParentID) != "" {
		add(parentUserID, "回复了你的评论", "reply")
	}
	for _, mentionID := range mentionIDs {
		add(mentionID, "在评论中提到了你", "mention")
	}
	if strings.TrimSpace(comment.ParentID) == "" {
		add(targetOwnerID, "评论了你的资源", "comment")
	}
	if len(notices) == 0 {
		return
	}
	fromName := biUserDisplayName(ctx, actorID)
	content := truncateCommentPreview(comment.Content)
	path := biNotificationPath(comment.TargetType)
	for _, item := range notices {
		dedupeKey := "bi:comment:" + comment.ID + ":" + item.userID + ":" + item.suffix
		sendBiInAppNotice(ctx, actorID, item.userID, "bi.comment", "bi_comment", comment.ID,
			fromName+item.action, content, path, dedupeKey)
	}
}
