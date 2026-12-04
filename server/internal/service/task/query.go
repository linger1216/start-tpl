package task

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

const (
	dueSoonDuration = 48 * time.Hour
)

// List 查询任务卡片列表与统计。
func List(ctx context.Context, userID string, filter ListFilter) (*ListResult, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	admin, err := IsAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	cols := dao.TcTask.Columns()
	base := dao.TcTask.Ctx(ctx).WhereNull(cols.DeletedAt)
	whereSQL, args := listWhere(userID, admin, filter)
	if whereSQL != "" {
		base = base.Where(whereSQL, args...)
	}
	total, err := base.Clone().Count()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	weekAgo := now.Add(-7 * 24 * time.Hour)
	weekLater := now.Add(7 * 24 * time.Hour)
	counts := make([]int, 4)
	countQueries := []*gdb.Model{
		base.Clone().WhereGTE(cols.CreatedAt, gtime.New(weekAgo)),
		base.Clone().WhereGTE(cols.DueAt, gtime.New(now)).WhereLT(cols.DueAt, gtime.New(weekLater)).WhereNull(cols.ClosedAt),
		base.Clone().WhereLT(cols.DueAt, gtime.New(now)).WhereNull(cols.ClosedAt),
		nil,
	}
	for i := 0; i < 3; i++ {
		counts[i], err = countQueries[i].Count()
		if err != nil {
			return nil, err
		}
	}
	counts[3], err = dao.TcTask.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		Where("id in (select task_id from tc_action where assignee_id = ? and action_status = 'active' and deleted_at is null)", userID).
		Count()
	if err != nil {
		return nil, err
	}
	records, err := base.OrderDesc(cols.CreatedAt).OrderDesc(cols.Id).Page(page, pageSize).All()
	if err != nil {
		return nil, err
	}
	tasks := make([]entity.TcTask, 0, len(records))
	priorities := map[string]*int{}
	for _, record := range records {
		var row entity.TcTask
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		tasks = append(tasks, row)
		if !record[cols.Priority].IsNil() {
			value := record[cols.Priority].Int()
			priorities[row.Id] = &value
		}
	}
	items, err := briefsOf(ctx, userID, admin, tasks, priorities)
	if err != nil {
		return nil, err
	}
	return &ListResult{
		Items: items, Total: total,
		Stats: Stats{Total: total, RecentCreated: counts[0], DueSoon: counts[1], Overdue: counts[2], PendingMine: counts[3]},
	}, nil
}

func listWhere(userID string, admin bool, filter ListFilter) (string, []any) {
	parts := make([]string, 0, 4)
	args := make([]any, 0, 4)
	if !admin {
		// 自己相关的任务,以及父任务相关方(创建人/执行人/参与者)可见的子任务。
		parts = append(parts, `(creator_id = ? OR executor_id = ? OR id IN (SELECT task_id FROM tc_member WHERE user_id = ? AND deleted_at IS NULL) OR parent_id IN (SELECT id FROM tc_task WHERE deleted_at IS NULL AND (creator_id = ? OR executor_id = ? OR id IN (SELECT task_id FROM tc_member WHERE user_id = ? AND deleted_at IS NULL))))`)
		args = append(args, userID, userID, userID, userID, userID, userID)
	}
	if filter.Mine {
		parts = append(parts, `(creator_id = ? OR executor_id = ? OR id IN (SELECT task_id FROM tc_member WHERE user_id = ? AND deleted_at IS NULL))`)
		args = append(args, userID, userID, userID)
	}
	if filter.Status != "" {
		parts = append(parts, "flow_status = ?")
		args = append(args, filter.Status)
	}
	if filter.StartTime != nil {
		parts = append(parts, "created_at >= ?")
		args = append(args, filter.StartTime)
	}
	if filter.EndTime != nil {
		parts = append(parts, "created_at <= ?")
		args = append(args, filter.EndTime)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		parts = append(parts, "name LIKE ?")
		args = append(args, "%"+keyword+"%")
	}
	if filter.Pending {
		parts = append(parts, "id IN (SELECT task_id FROM tc_action WHERE assignee_id = ? AND action_status = 'active' AND deleted_at IS NULL)")
		args = append(args, userID)
	}
	if len(filter.Priority) > 0 {
		placeholders := make([]string, len(filter.Priority))
		for i, value := range filter.Priority {
			placeholders[i] = "?"
			args = append(args, value)
		}
		parts = append(parts, "priority IN ("+strings.Join(placeholders, ",")+")")
	}
	now := gtime.Now()
	if filter.Deadline == "overdue" {
		parts = append(parts, "due_at IS NOT NULL AND due_at < ? AND closed_at IS NULL")
		args = append(args, now)
	} else if filter.Deadline == "soon" {
		parts = append(parts, "due_at IS NOT NULL AND due_at >= ? AND due_at < ? AND closed_at IS NULL")
		args = append(args, now, gtime.New(now.Add(dueSoonDuration)))
	}
	if len(parts) == 0 {
		return "", nil
	}
	return strings.Join(parts, " AND "), args
}

func briefsOf(ctx context.Context, userID string, admin bool, tasks []entity.TcTask, priorities map[string]*int) ([]Brief, error) {
	if len(tasks) == 0 {
		return []Brief{}, nil
	}
	ids := make([]string, 0, len(tasks))
	creatorIDs := make([]string, 0, len(tasks))
	executorIDs := make([]string, 0, len(tasks))
	for _, task := range tasks {
		ids = append(ids, task.Id)
		creatorIDs = append(creatorIDs, task.CreatorId)
		if task.ExecutorId != "" {
			executorIDs = append(executorIDs, task.ExecutorId)
		}
	}
	names, err := userNames(ctx, append(creatorIDs, executorIDs...))
	if err != nil {
		return nil, err
	}
	childCounts, err := childCountsOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	pending, err := pendingSet(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	parentIDs := make([]string, 0)
	for _, task := range tasks {
		if task.ParentId != "" {
			parentIDs = append(parentIDs, task.ParentId)
		}
	}
	parents, err := parentAccess(ctx, parentIDs)
	if err != nil {
		return nil, err
	}
	items := make([]Brief, 0, len(tasks))
	for _, task := range tasks {
		label, _ := statusMeta(parsePayload(task.Payload), task.FlowStatus)
		terminal := task.ClosedAt != nil
		parent := parents[task.ParentId]
		canRemove := admin || task.CreatorId == userID ||
			(parent.CreatorId == userID || parent.ExecutorId == userID)
		items = append(items, Brief{
			Id: task.Id, Name: task.Name, Description: task.Description,
			Status: task.FlowStatus, StatusLabel: label, CreatorId: task.CreatorId,
			CreatorName: names[task.CreatorId], ExecutorName: names[task.ExecutorId],
			DueAt: task.DueAt, CreatedAt: task.CreatedAt, Priority: priorities[task.Id],
			Terminal: terminal, ChildCount: childCounts[task.Id], HasMyAction: pending[task.Id],
			CanRemove: canRemove,
		})
	}
	return items, nil
}

func userNames(ctx context.Context, ids []string) (map[string]*string, error) {
	out := map[string]*string{}
	unique := uniqueStrings(ids)
	if len(unique) == 0 {
		return out, nil
	}
	cols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).WhereIn(cols.Id, unique).Fields(cols.Id, cols.Name).All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		name := record[cols.Name].String()
		out[record[cols.Id].String()] = ptrString(name)
	}
	return out, nil
}

func childCountsOf(ctx context.Context, parentIDs []string) (map[string]int, error) {
	out := map[string]int{}
	if len(parentIDs) == 0 {
		return out, nil
	}
	cols := dao.TcTask.Columns()
	records, err := dao.TcTask.Ctx(ctx).
		WhereIn(cols.ParentId, parentIDs).WhereNull(cols.DeletedAt).
		Fields(cols.ParentId, "count(*) as n").Group(cols.ParentId).All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		out[record[cols.ParentId].String()] = record["n"].Int()
	}
	return out, nil
}

func pendingSet(ctx context.Context, userID string, taskIDs []string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(taskIDs) == 0 {
		return out, nil
	}
	cols := dao.TcAction.Columns()
	records, err := dao.TcAction.Ctx(ctx).
		WhereIn(cols.TaskId, taskIDs).
		Where(cols.AssigneeId, userID).
		Where(cols.ActionStatus, "active").
		Fields(cols.TaskId).All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		out[record[cols.TaskId].String()] = true
	}
	return out, nil
}

type parentAccessRow struct{ CreatorId, ExecutorId string }

func parentAccess(ctx context.Context, parentIDs []string) (map[string]parentAccessRow, error) {
	out := map[string]parentAccessRow{}
	unique := uniqueStrings(parentIDs)
	if len(unique) == 0 {
		return out, nil
	}
	cols := dao.TcTask.Columns()
	records, err := dao.TcTask.Ctx(ctx).WhereIn(cols.Id, unique).Fields(cols.Id, cols.CreatorId, cols.ExecutorId).All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		out[record[cols.Id].String()] = parentAccessRow{
			CreatorId: record[cols.CreatorId].String(), ExecutorId: record[cols.ExecutorId].String(),
		}
	}
	return out, nil
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}
