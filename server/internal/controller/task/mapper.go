package task

import (
	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	tasksvc "stacktpl/server/internal/service/task"
	workflowsvc "stacktpl/server/internal/service/workflow"
)

// Controller 承接任务闭环 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// toTaskFileURL 把服务层文件地址结果映射为统一响应。
func toTaskFileURL(result *tasksvc.FileURLResult) *v1.TaskFileURLRes {
	return &v1.TaskFileURLRes{
		URL: result.URL, OriginName: result.OriginName, ContentType: result.ContentType,
		Size: result.Size, Ext: result.Ext,
	}
}

func toTaskWorkflowItem(row workflowsvc.Row) v1.TaskWorkflowItem {
	return v1.TaskWorkflowItem{
		Id: row.Id, Name: row.Name, Builtin: row.Builtin,
		CreatedAt: convert.TimeString(row.CreatedAt), UpdatedAt: convert.TimeString(row.UpdatedAt),
		Payload: toTaskWorkflow(row.Payload),
	}
}

func toTaskReminderConfigInput(input *v1.TaskReminderConfig) *tasksvc.ReminderConfig {
	if input == nil {
		return nil
	}
	return &tasksvc.ReminderConfig{
		Executor: tasksvc.ExecutorReminderRule{
			Cadence: input.Executor.Cadence, Time: input.Executor.Time,
			DaysBefore: input.Executor.DaysBefore, Channels: input.Executor.Channels,
		},
		Node: tasksvc.NodeReminderRule{
			AfterMinutes: input.Node.AfterMinutes, Channels: input.Node.Channels,
		},
	}
}

func toWorkflowInput(name string, statuses []v1.TaskWorkflowStatus, initial string, edges []v1.TaskWorkflowEdge) workflowsvc.Input {
	outStatuses := make([]workflowsvc.Status, 0, len(statuses))
	for _, item := range statuses {
		outStatuses = append(outStatuses, workflowsvc.Status{Value: item.Value, Label: item.Label, Terminal: item.Terminal})
	}
	outEdges := make([]workflowsvc.Edge, 0, len(edges))
	for _, item := range edges {
		outEdges = append(outEdges, workflowsvc.Edge{From: item.From, To: item.To, Who: item.Who, Via: item.Via})
	}
	return workflowsvc.Input{Name: name, Statuses: outStatuses, Initial: initial, Edges: outEdges}
}
