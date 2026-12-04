// Package task 的站内通知辅助。
//
// 通知是业务写操作完成后的副作用：必须在事务提交后调用，失败只记日志，
// 不能回滚主业务，也不能让通知通道故障阻塞任务流转。
package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/dao"
	noticesvc "stacktpl/server/internal/service/notice"
)

// notifyTaskUsers 在业务事务提交后发站内通知。通知失败不回滚主业务。
//
// 去重规则：recipients 去掉空白、操作人自己与重复 ID；DedupeKey 由调用方提供
// 前缀后统一拼成 "prefix:taskID"，让同一任务的同类事件只落一条。
// 失败场景：任务已被删除/查不到名称时退化为 taskID 作为文案，仍尝试投递。
func notifyTaskUsers(
	ctx context.Context, actorID, noticeType, sourceType, sourceID, taskID string,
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
	body := strings.TrimSpace(content)
	if body == "" {
		body = "任务：" + name
	}
	if _, _, err := noticesvc.Send(ctx, noticesvc.SendInput{
		Type: noticeType, SourceType: sourceType, SourceID: sourceID,
		Title: title, Content: body, Path: "/task-close/" + taskID,
		Level: noticesvc.LevelInfo, OperatorID: actorID, DedupeKey: dedupeKey,
		Recipients: recipients,
	}); err != nil {
		g.Log().Warningf(ctx, "任务通知发送失败: task=%s source=%s err=%v", taskID, sourceID, err)
	}
}
