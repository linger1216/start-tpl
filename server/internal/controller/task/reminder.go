package task

import (
	"context"
	"strings"
	"time"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	tasksvc "stacktpl/server/internal/service/task"
)

// PreviewReminderRule 处理截止提醒规则预览请求;纯计算,不读任务数据。
func (c *Controller) PreviewReminderRule(
	ctx context.Context, req *v1.PreviewTaskReminderRuleReq,
) (*v1.PreviewTaskReminderRuleRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	preview, err := tasksvc.PreviewReminderRule(ctx, tasksvc.ExecutorReminderRule{
		Cadence: req.Cadence, Time: req.Time, DaysBefore: req.DaysBefore,
		Channels: splitReminderChannels(req.Channels),
	}, req.DueAt)
	if err != nil {
		return nil, err
	}
	times := make([]string, 0, len(preview.Times))
	for _, at := range preview.Times {
		times = append(times, at.Format(time.RFC3339))
	}
	var last *string
	if preview.Last != nil {
		text := preview.Last.Format(time.RFC3339)
		last = &text
	}
	return &v1.PreviewTaskReminderRuleRes{
		Times: times, Total: preview.Total, Last: last, Known: preview.Known,
	}, nil
}

func splitReminderChannels(value string) []string {
	parts := strings.Split(value, ",")
	channels := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			channels = append(channels, trimmed)
		}
	}
	return channels
}

// GetReminderPreview 处理提醒计划预览请求。
func (c *Controller) GetReminderPreview(
	ctx context.Context, req *v1.GetTaskReminderPreviewReq,
) (*v1.GetTaskReminderPreviewRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	preview, err := tasksvc.GetTaskReminderPreview(ctx, identity.ID, req.Id)
	if err != nil {
		return nil, err
	}
	items := make([]v1.TaskReminderPreviewItem, 0, len(preview.Items))
	for _, item := range preview.Items {
		items = append(items, v1.TaskReminderPreviewItem{
			Id: item.Id, Reminder: item.Reminder, ScheduledAt: convert.TimeString(item.ScheduledAt),
			RecipientName: item.RecipientName, Channels: convert.NonNilStrings(item.Channels),
		})
	}
	return &v1.GetTaskReminderPreviewRes{
		Total: preview.Total, Items: items, Last: convert.TimeString(preview.Last),
	}, nil
}

// GetReminderHistory 处理提醒记录请求。
func (c *Controller) GetReminderHistory(
	ctx context.Context, req *v1.GetTaskReminderHistoryReq,
) (*v1.GetTaskReminderHistoryRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	history, err := tasksvc.GetTaskReminderHistory(ctx, identity.ID, req.Id)
	if err != nil {
		return nil, err
	}
	planned := make([]v1.TaskReminderPlanItem, 0, len(history.Planned))
	for _, item := range history.Planned {
		planned = append(planned, v1.TaskReminderPlanItem{
			Kind: item.Kind, Id: item.Id, Reminder: item.Reminder,
			ScheduledAt: convert.TimeString(item.ScheduledAt), RecipientId: item.RecipientId,
			RecipientName: item.RecipientName, Channels: convert.NonNilStrings(item.Channels),
		})
	}
	records := make([]v1.TaskReminderDeliveryItem, 0, len(history.Records))
	for _, item := range history.Records {
		records = append(records, v1.TaskReminderDeliveryItem{
			Kind: item.Kind, Id: item.Id, SenderId: item.SenderId, SenderName: item.SenderName,
			RecipientId: item.RecipientId, RecipientName: item.RecipientName,
			Channel: item.Channel, Status: item.Status, Error: item.Error,
			CreatedAt: convert.TimeString(item.CreatedAt),
		})
	}
	return &v1.GetTaskReminderHistoryRes{
		Planned: planned, Records: records, PlannedTotal: history.PlannedTotal,
	}, nil
}

// SendReminder 处理手动提醒请求。
func (c *Controller) SendReminder(
	ctx context.Context, req *v1.SendTaskReminderReq,
) (*v1.SendTaskReminderRes, error) {
	identity, err := guard.Require(ctx, "sys:tc_task:edit")
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.SendManualReminder(ctx, identity.ID, req.Id, tasksvc.ManualReminderInput{
		RecipientIds: req.RecipientIds, Channels: req.Channels, RequestId: req.RequestId,
	})
	if err != nil {
		return nil, err
	}
	results := make([]v1.TaskReminderSendResult, 0, len(result.Results))
	for _, item := range result.Results {
		results = append(results, v1.TaskReminderSendResult{
			RecipientId: item.RecipientId, Status: item.Status, NotificationId: item.NotificationId,
		})
	}
	return &v1.SendTaskReminderRes{Results: results}, nil
}
