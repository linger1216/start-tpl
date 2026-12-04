package task

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	noticesvc "stacktpl/server/internal/service/notice"
	tasksvc "stacktpl/server/internal/service/task"
)

// List 处理任务卡片列表请求。
func (c *Controller) List(ctx context.Context, req *v1.ListTasksReq) (*v1.ListTasksRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	start, err := parseTime(req.StartTime)
	if err != nil {
		return nil, err
	}
	end, err := parseTime(req.EndTime)
	if err != nil {
		return nil, err
	}
	priority, err := parseTaskPriorityFilter(req.Priority)
	if err != nil {
		return nil, err
	}
	result, err := tasksvc.List(ctx, identity.ID, tasksvc.ListFilter{
		Status: req.Status, StartTime: start, EndTime: end, Keyword: req.Keyword,
		Mine: req.Mine, Pending: req.Pending, Priority: priority, Deadline: req.Deadline,
		Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]v1.TaskBriefItem, 0, len(result.Items))
	for _, row := range result.Items {
		items = append(items, v1.TaskBriefItem{
			Id: row.Id, Name: row.Name, Description: row.Description, Status: row.Status,
			StatusLabel: row.StatusLabel, CreatorId: row.CreatorId, CreatorName: row.CreatorName,
			ExecutorName: row.ExecutorName, DueAt: timeString(row.DueAt), CreatedAt: timeString(row.CreatedAt),
			Priority: row.Priority, Terminal: row.Terminal, ChildCount: row.ChildCount,
			HasMyAction: row.HasMyAction, CanRemove: row.CanRemove,
		})
	}
	return &v1.ListTasksRes{Items: items, Total: result.Total, Stats: v1.TaskListStats{
		Total: result.Stats.Total, RecentCreated: result.Stats.RecentCreated,
		DueSoon: result.Stats.DueSoon, Overdue: result.Stats.Overdue, PendingMine: result.Stats.PendingMine,
	}}, nil
}

// MenuBadge 处理任务红点请求。
func (c *Controller) MenuBadge(ctx context.Context, req *v1.TaskMenuBadgeReq) (*v1.TaskMenuBadgeRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	count, err := noticesvc.TaskUnreadCount(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.TaskMenuBadgeRes{Count: count}, nil
}

// parseTaskPriorityFilter 解析逗号分隔的优先级筛选值(如 "0,1")。
func parseTaskPriorityFilter(value string) ([]int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parts := strings.Split(value, ",")
	priority := make([]int, 0, len(parts))
	seen := make(map[int]bool, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 || number > 2 {
			return nil, gerror.NewCode(consts.CodeBadRequest, "优先级筛选值必须是 0、1 或 2")
		}
		if seen[number] {
			continue
		}
		seen[number] = true
		priority = append(priority, number)
	}
	return priority, nil
}

func parseTime(value string) (*gtime.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return gtime.New(parsed), nil
		}
	}
	return nil, gerror.NewCode(consts.CodeBadRequest, "时间格式必须是 RFC3339、2006-01-02 或 2006-01-02 15:04:05")
}
