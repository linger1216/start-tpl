package task

import (
	"context"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/convert"
	tasksvc "stacktpl/server/internal/service/task"
)

// Get 处理任务详情请求。
func (c *Controller) Get(ctx context.Context, req *v1.GetTaskReq) (*v1.GetTaskRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	detail, err := tasksvc.GetTaskDetail(ctx, identity.ID, req.Id)
	if err != nil {
		return nil, err
	}
	return &v1.GetTaskRes{
		Task: toTaskDetailTask(detail.Task), Links: toTaskLinks(detail.Links),
		Attachments: toTaskAttachments(detail.Attachments),
		Own: v1.TaskOwnContent{
			Links: toTaskLinks(detail.Own.Links), Attachments: toTaskAttachments(detail.Own.Attachments),
			AttachmentIds: convert.NonNilStrings(detail.Own.AttachmentIds),
		},
		Children: toTaskDetailChildren(detail.Children), ChildrenCount: detail.ChildrenCount,
		Members: toTaskMembers(detail.Members), Actions: toTaskActions(detail.Actions),
		Reached: toTaskReached(detail.Reached), Permissions: toTaskPermissions(detail.Permissions),
		MeId: detail.MeId,
	}, nil
}

// ListChildren 处理任务直属子任务分页请求。
func (c *Controller) ListChildren(ctx context.Context, req *v1.ListTaskChildrenReq) (*v1.ListTaskChildrenRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.ListTaskChildren(ctx, identity.ID, req.Id, tasksvc.ChildrenFilter{
		Keyword: req.Keyword, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListTaskChildrenRes{
		Items: toTaskChildren(result.Items), Total: result.Total,
		Page: result.Page, PageSize: result.PageSize,
	}, nil
}

// GetDefaults 处理新建任务默认值请求。
func (c *Controller) GetDefaults(ctx context.Context, req *v1.GetTaskDefaultsReq) (*v1.GetTaskDefaultsRes, error) {
	if _, err := guard.Identity(ctx); err != nil {
		return nil, err
	}
	defaults := tasksvc.GetTaskCreateDefaults()
	return &v1.GetTaskDefaultsRes{DueAt: convert.TimeString(defaults.DueAt), Priority: defaults.Priority}, nil
}

// GetAttachmentURL 处理任务附件访问地址请求。
func (c *Controller) GetAttachmentURL(
	ctx context.Context, req *v1.GetTaskAttachmentURLReq,
) (*v1.GetTaskAttachmentURLRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.GetTaskAttachmentURL(ctx, identity.ID, req.Id, req.FileId, req.Download)
	if err != nil {
		return nil, err
	}
	return toTaskFileURL(result), nil
}

func toTaskDetailTask(row tasksvc.DetailTask) v1.TaskDetailTask {
	return v1.TaskDetailTask{
		Id: row.Id, Name: row.Name, Description: row.Description, Status: row.Status,
		StatusLabel: row.StatusLabel, CreatorId: row.CreatorId, CreatorName: row.CreatorName,
		ExecutorId: row.ExecutorId, ExecutorName: row.ExecutorName, ParentId: row.ParentId,
		DueAt: convert.TimeString(row.DueAt), CreatedAt: convert.TimeString(row.CreatedAt), UpdatedAt: convert.TimeString(row.UpdatedAt),
		Priority: row.Priority, Terminal: row.Terminal,
		Workflow:       toTaskWorkflow(row.Workflow),
		ReminderConfig: toTaskReminderConfig(row.ReminderConfig),
	}
}

func toTaskWorkflow(row tasksvc.Workflow) v1.TaskWorkflowPayload {
	statuses := make([]v1.TaskWorkflowStatus, 0, len(row.Statuses))
	for _, item := range row.Statuses {
		statuses = append(statuses, v1.TaskWorkflowStatus{
			Value: item.Value, Label: item.Label, Terminal: item.Terminal,
		})
	}
	edges := make([]v1.TaskWorkflowEdge, 0, len(row.Edges))
	for _, item := range row.Edges {
		edges = append(edges, v1.TaskWorkflowEdge{
			From: item.From, To: item.To, Who: convert.NonNilStrings(item.Who), Via: item.Via,
		})
	}
	return v1.TaskWorkflowPayload{
		Name: row.Name, Statuses: statuses, Initial: row.Initial, Edges: edges,
	}
}

func toTaskReminderConfig(row tasksvc.ReminderConfig) v1.TaskReminderConfig {
	return v1.TaskReminderConfig{
		Executor: v1.TaskExecutorReminder{
			Cadence: row.Executor.Cadence, Time: row.Executor.Time,
			DaysBefore: row.Executor.DaysBefore, Channels: convert.NonNilStrings(row.Executor.Channels),
		},
		Node: v1.TaskNodeReminder{
			AfterMinutes: row.Node.AfterMinutes, Channels: convert.NonNilStrings(row.Node.Channels),
		},
	}
}

func toTaskLinks(rows []tasksvc.LinkBlock) []v1.TaskLinkBlock {
	items := make([]v1.TaskLinkBlock, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskLinkBlock{Kind: row.Kind, URL: row.URL})
	}
	return items
}

func toTaskAttachments(rows []tasksvc.DetailAttachment) []v1.TaskAttachmentItem {
	items := make([]v1.TaskAttachmentItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskAttachmentItem{
			Id: row.Id, Name: row.Name, Size: row.Size, ContentType: row.ContentType,
		})
	}
	return items
}

func toTaskChildren(rows []tasksvc.ChildItem) []v1.TaskChildItem {
	items := make([]v1.TaskChildItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskChildItem{
			TaskDetailChildItem: toTaskDetailChild(row),
			ExecutorId:          row.ExecutorId,
		})
	}
	return items
}

func toTaskDetailChild(row tasksvc.ChildItem) v1.TaskDetailChildItem {
	return v1.TaskDetailChildItem{
		Id: row.Id, Name: row.Name, Description: row.Description, Status: row.Status,
		StatusLabel: row.StatusLabel, CreatorId: row.CreatorId, CreatorName: row.CreatorName,
		ExecutorName: row.ExecutorName, DueAt: convert.TimeString(row.DueAt),
		CreatedAt: convert.TimeString(row.CreatedAt), Priority: row.Priority, Terminal: row.Terminal,
		ChildCount: row.ChildCount,
	}
}

func toTaskDetailChildren(rows []tasksvc.ChildItem) []v1.TaskDetailChildItem {
	items := make([]v1.TaskDetailChildItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toTaskDetailChild(row))
	}
	return items
}

func toTaskMembers(rows []tasksvc.MemberItem) []v1.TaskMemberItem {
	items := make([]v1.TaskMemberItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskMemberItem{UserId: row.UserId, Name: row.Name})
	}
	return items
}

func toTaskActions(rows []tasksvc.ActionItem) []v1.TaskActionItem {
	items := make([]v1.TaskActionItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskActionItem{
			Id: row.Id, RootActionId: row.RootActionId, IsLocking: row.IsLocking,
			FromStatus: row.FromStatus, ToStatus: row.ToStatus, CreatorId: row.CreatorId,
			CreatorName: row.CreatorName, AssigneeId: row.AssigneeId,
			AssigneeName: row.AssigneeName, Status: row.Status,
		})
	}
	return items
}

func toTaskReached(rows []tasksvc.ReachedItem) []v1.TaskReachedItem {
	items := make([]v1.TaskReachedItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, v1.TaskReachedItem{Status: row.Status, At: convert.TimeString(row.At)})
	}
	return items
}

func toTaskPermissions(row tasksvc.TaskPermissions) v1.TaskPermissions {
	return v1.TaskPermissions{
		IsAdmin: row.IsAdmin, Locked: row.Locked, Transitions: convert.NonNilStrings(row.Transitions),
		ActionTargets: convert.NonNilStrings(row.ActionTargets), IsParticipant: row.IsParticipant,
		CanInitiateConsult: row.CanInitiateConsult, CanDispatch: row.CanDispatch,
		CanManage: row.CanManage, CanRemoveChildren: row.CanRemoveChildren,
		CanTransfer: row.CanTransfer,
	}
}
