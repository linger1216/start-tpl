package task

import (
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	tasksvc "stacktpl/server/internal/service/task"
	workflowsvc "stacktpl/server/internal/service/workflow"
)

// Controller 承接任务闭环 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

func toTaskWorkflowItem(row workflowsvc.Row) v1.TaskWorkflowItem {
	statuses := make([]v1.TaskWorkflowStatus, 0, len(row.Payload.Statuses))
	for _, item := range row.Payload.Statuses {
		statuses = append(statuses, v1.TaskWorkflowStatus{Value: item.Value, Label: item.Label, Terminal: item.Terminal})
	}
	edges := make([]v1.TaskWorkflowEdge, 0, len(row.Payload.Edges))
	for _, item := range row.Payload.Edges {
		edges = append(edges, v1.TaskWorkflowEdge{From: item.From, To: item.To, Who: item.Who, Via: item.Via})
	}
	return v1.TaskWorkflowItem{
		Id: row.Id, Name: row.Name, Builtin: row.Builtin,
		CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt),
		Payload: v1.TaskWorkflowPayload{
			Name: row.Payload.Name, Statuses: statuses, Initial: row.Payload.Initial, Edges: edges,
		},
	}
}

// timeString 把数据库时间统一成 RFC3339;零值返回 null。
func timeString(value *gtime.Time) *string {
	if value == nil || value.IsZero() {
		return nil
	}
	formatted := value.Time.Format(time.RFC3339)
	return &formatted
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
