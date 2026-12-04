package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
)

const (
	defaultChildrenPageSize = 20
	maxChildrenPageSize     = 50
)

// ListTaskChildren 分页读取直属子任务,关键字同时匹配任务名与执行人姓名。
func ListTaskChildren(ctx context.Context, userID, taskID string, filter ChildrenFilter) (*ChildrenResult, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	readable, err := CanRead(ctx, task.Entity.Id, task.Entity.CreatorId, task.Entity.ExecutorId, userID)
	if err != nil {
		return nil, err
	}
	if !readable {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权查看这条任务")
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > maxChildrenPageSize {
		pageSize = defaultChildrenPageSize
	}
	cols := dao.TcTask.Columns()
	base := dao.TcTask.Ctx(ctx).Where(cols.ParentId, taskID).WhereNull(cols.DeletedAt)
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		base = base.Where(
			"(name LIKE ? OR executor_id IN (SELECT id FROM sys_user WHERE name LIKE ? AND deleted_at IS NULL))",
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
		var row taskRecord
		if err = record.Struct(&row.Entity); err != nil {
			return nil, err
		}
		if value := record[cols.Priority]; value != nil && !value.IsNil() {
			priority := value.Int()
			row.Priority = &priority
		}
		rows = append(rows, row)
	}
	items, err := childItemsOf(ctx, rows)
	if err != nil {
		return nil, err
	}
	return &ChildrenResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}
