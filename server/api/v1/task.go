// 任务闭环的 HTTP 契约。
//
// 本文件只承载任务卡片列表与红点计数：请求/响应结构属于传输层，
// 不包含权限、状态机或数据范围判断——这些均由 service/task 负责。
// 列表接口按登录用户可见范围返回；统计卡与分页使用同一筛选口径，
// 避免前端出现「总数与列表条数不一致」的观感。
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// TaskBriefItem 是任务卡片列表项,在详情子任务字段上追加当前用户相关标记。
type TaskBriefItem struct {
	TaskDetailChildItem
	HasMyAction bool `json:"hasMyAction"`
	CanRemove   bool `json:"canRemove"`
}

// TaskListStats 是列表统计卡。
// PendingMine 只按当前用户与 active 动作统计，不受列表筛选影响。
type TaskListStats struct {
	DueSoon     int `json:"dueSoon"`
	Overdue     int `json:"overdue"`
	PendingMine int `json:"pendingMine"`
}

// ListTasksReq 是任务卡片列表入参。
//
// Status 是单个状态值（精确匹配 flow_status）；Mine/Pending 与
// Priority/Deadline 是互不排斥的筛选项，但组合后的语义由查询层解释。
// Page/PageSize 缺省时由服务端兜底，客户端不保证传值。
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

// ListTasksRes 是任务卡片列表结果。
// Stats 基于当前筛选条件下的全量数据统计，不受分页限制；PendingMine 例外，见 TaskListStats。
type ListTasksRes struct {
	Items []TaskBriefItem `json:"items"`
	Total int             `json:"total"`
	Stats TaskListStats   `json:"stats"`
}

// TaskMenuBadgeReq 是任务菜单红点入参，无筛选参数。
type TaskMenuBadgeReq struct {
	g.Meta `path:"/task-actions/badge" method:"get" tags:"Task" summary:"任务红点"`
}

// TaskMenuBadgeRes 是任务菜单红点数量。
// Count 是当前用户未读的站内任务通知数，与列表 Pending 筛选口径无关。
type TaskMenuBadgeRes struct {
	Count int `json:"count"`
}
