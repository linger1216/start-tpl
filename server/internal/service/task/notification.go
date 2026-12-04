package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/dao"
	noticesvc "stacktpl/server/internal/service/notice"
)

// notifyTaskUsers 在业务事务提交后发站内通知。通知失败不回滚主业务。
func notifyTaskUsers(
	ctx context.Context, actorID, sourceType, sourceID, taskID string,
	userIDs []string, dedupePrefix, title, content string,
) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return
	}
	recipients := make([]noticesvc.Recipient, 0, len(userIDs))
	seen := make(map[string]bool, len(userIDs))
	for _, userID := range userIDs {
		userID = strings.TrimSpace(userID)
		if userID == "" || userID == actorID || seen[userID] {
			continue
		}
		seen[userID] = true
		recipients = append(recipients, noticesvc.Recipient{UserID: userID, Channel: "in_app"})
	}
	if len(recipients) == 0 {
		return
	}
	name := taskID
	if value, err := dao.TcTask.Ctx(ctx).Where(dao.TcTask.Columns().Id, taskID).Value(dao.TcTask.Columns().Name); err == nil {
		if text := value.String(); text != "" {
			name = text
		}
	}
	dedupeKey := ""
	if strings.TrimSpace(dedupePrefix) != "" {
		dedupeKey = dedupePrefix + ":" + taskID
	}
	if _, _, err := noticesvc.Send(ctx, noticesvc.SendInput{
		Type: "task.action", SourceType: sourceType, SourceID: sourceID,
		Title: title, Content: "任务：" + name, Path: "/task-close/" + taskID,
		Level: noticesvc.LevelInfo, OperatorID: actorID, DedupeKey: dedupeKey,
		Recipients: recipients,
	}); err != nil {
		g.Log().Warningf(ctx, "任务通知发送失败: task=%s source=%s err=%v", taskID, sourceID, err)
	}
}
