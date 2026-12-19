// Package task 的直属子任务查询。
//
// 子任务只按 parent_id 直接关联，不递归展开；跨层汇总由填报逻辑负责。
// 可读性沿用父任务同一套 CanRead 规则（子任务创建人/执行人/参与者，或直接父任务相关方）。
package task

import (
	"context"
	"strings"

	"stacktpl/server/internal/dao"
)

const (
	defaultChildrenPageSize = 20
	maxChildrenPageSize     = 50
)

// ListTaskChildren 分页读取直属子任务,关键字同时匹配任务名与执行人姓名。
//
// 返回错误语义：任务不存在为 CodeNotFound，存在但不可见为 CodeForbidden。
// 分页参数越界时回落到默认值而不是报错，保持列表接口的容错性。
// 排序使用 created_at,id 双键，保证相同创建时间下分页稳定、不丢行。
func ListTaskChildren(ctx context.Context, userID, taskID string, filter ChildrenFilter) (*ChildrenResult, error) {
	if _, err := loadReadableTask(ctx, userID, taskID); err != nil {
		return nil, err
	}

	page, pageSize := clampPage(filter.Page, filter.PageSize, defaultChildrenPageSize, maxChildrenPageSize)
	cols := dao.TcTask.Columns()
	base := dao.TcTask.Ctx(ctx).Where(cols.ParentId, taskID).WhereNull(cols.DeletedAt)
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		pattern := likeContains(keyword)
		base = base.Where(
			"(name LIKE ? ESCAPE '!' OR executor_id IN (SELECT id FROM sys_user WHERE name LIKE ? ESCAPE '!' AND deleted_at IS NULL))",
			pattern, pattern,
		)
	}
	total, err := base.Clone().Count()
	if err != nil {
		return nil, err
	}
	records, err := base.
		OrderAsc(cols.CreatedAt).
		OrderAsc(cols.Id).
		Page(page, pageSize).
		All()
	if err != nil {
		return nil, err
	}
	rows := make([]taskRecord, 0, len(records))
	for _, record := range records {
		row, err := taskRecordOf(record)
		if err != nil {
			return nil, err
		}
		rows = append(rows, *row)
	}
	items, err := childItemsOf(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &ChildrenResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}
