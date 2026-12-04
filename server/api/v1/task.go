package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// TaskBriefItem 是任务卡片列表项。
type TaskBriefItem struct {
	Id           string  `json:"id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Status       string  `json:"status"`
	StatusLabel  string  `json:"statusLabel"`
	CreatorId    string  `json:"creatorId"`
	CreatorName  *string `json:"creatorName"`
	ExecutorName *string `json:"executorName"`
	DueAt        *string `json:"dueAt"`
	CreatedAt    *string `json:"createdAt"`
	Priority     *int    `json:"priority"`
	Terminal     bool    `json:"terminal"`
	ChildCount   int     `json:"childCount"`
	HasMyAction  bool    `json:"hasMyAction"`
	CanRemove    bool    `json:"canRemove"`
}

// TaskListStats 是列表统计卡。
type TaskListStats struct {
	Total         int `json:"total"`
	RecentCreated int `json:"recentCreated"`
	DueSoon       int `json:"dueSoon"`
	Overdue       int `json:"overdue"`
	PendingMine   int `json:"pendingMine"`
}

type ListTasksReq struct {
	g.Meta    `path:"/tasks" method:"get" tags:"Task" summary:"任务卡片列表"`
	Status    string `json:"status" p:"状态"`
	StartTime string `json:"startTime" p:"开始时间"`
	EndTime   string `json:"endTime" p:"结束时间"`
	Keyword   string `json:"keyword" p:"关键词" v:"max-length:64"`
	Mine      bool   `json:"mine" p:"只看我的"`
	Pending   bool   `json:"pending" p:"待我处理"`
	// Priority 是逗号分隔的优先级筛选(如 "1,2");GoFrame 不会自动把 "1,2" 拆成 []int。
	Priority string `json:"priority" p:"优先级"`
	Deadline string `json:"deadline" p:"期限" v:"in:,soon,overdue"`
	Page     int    `json:"page" p:"页码"`
	PageSize int    `json:"pageSize" p:"每页"`
}

type ListTasksRes struct {
	Items []TaskBriefItem `json:"items"`
	Total int             `json:"total"`
	Stats TaskListStats   `json:"stats"`
}

type TaskMenuBadgeReq struct {
	g.Meta `path:"/task-actions/badge" method:"get" tags:"Task" summary:"任务红点"`
}

type TaskMenuBadgeRes struct {
	Count int `json:"count"`
}
