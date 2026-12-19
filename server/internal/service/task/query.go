// Package task 的任务列表查询。
//
// 可见性口径必须与详情/附件一致：非管理员只能看到「自己相关」或「父任务相关」
// 的任务；子查询刻意不用 JOIN，保持与主查询同一 deleted_at 口径。
// 终态口径：列表的「进行中」相关统计一律用 closed_at IS NULL 判断，
// 而不是看 flow_status 文本——closed_at 是任务关闭的唯一事实，模板状态可自定义。
package task

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/entity"
)

const (
	dueSoonDuration   = 7 * 24 * time.Hour
	userNameBatchSize = 200
)

// List 查询任务卡片列表与统计。
//
// 统计卡与列表共用同一 base 条件（whereSQL），确保数字与列表可对账；
// PendingMine 例外：它只按当前用户与 active 动作统计，不受列表筛选影响。
// 分页越界（<1 或 >100）回落到 20；排序 created_at,id 双键保证稳定分页。
func List(ctx context.Context, userID string, filter ListFilter) (*ListResult, error) {
	page, pageSize := clampPage(filter.Page, filter.PageSize, 20, 100)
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
	counts := make([]int, 3)
	countQueries := []*gdb.Model{
		base.Clone().WhereGTE(cols.DueAt, gtime.New(now)).WhereLT(cols.DueAt, gtime.New(now.Add(dueSoonDuration))).WhereNull(cols.ClosedAt),
		base.Clone().WhereLT(cols.DueAt, gtime.New(now)).WhereNull(cols.ClosedAt),
		nil,
	}
	for i := 0; i < 2; i++ {
		counts[i], err = countQueries[i].Count()
		if err != nil {
			return nil, err
		}
	}
	counts[2], err = dao.TcTask.Ctx(ctx).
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
		Stats: Stats{DueSoon: counts[0], Overdue: counts[1], PendingMine: counts[2]},
	}, nil
}

// listWhere 把筛选条件拼成参数化 SQL。
// 管理员不追加可见性条件；非管理员的子任务可见性依赖 parent_id 子查询，
// 只认直接父任务，与 CanRead 一致（祖父任务相关方不可见）。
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
		parts = append(parts, "name LIKE ? ESCAPE '!'")
		args = append(args, likeContains(keyword))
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

// likeContains 把用户输入当字面字符串匹配，转义 LIKE 的 %、_ 与转义符 !。
func likeContains(term string) string {
	term = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(term)
	return "%" + term + "%"
}

// briefsOf 批量补全列表卡片所需的姓名、子任务数、待办动作与删除权限。
// 所有查询按当页 ID 批量执行，避免 N+1；CanRemove 允许父任务创建人/执行人
// 删除子任务，与详情页权限保持一致。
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
		parent := parents[task.ParentId]
		canRemove := admin || task.CreatorId == userID ||
			(parent.CreatorId == userID || parent.ExecutorId == userID)
		items = append(items, Brief{
			TaskCard:    taskCardOf(task, priorities[task.Id], names, childCounts[task.Id]),
			HasMyAction: pending[task.Id], CanRemove: canRemove,
		})
	}
	return items, nil
}

// userNames 分批批量查询用户姓名；查不到的用户不出现在 map 中，调用方按 nil 处理。
//
// 每批 200 个 ID：MySQL 的占位符/包大小有限，报表页可能一次传入上千个执行人，
// 分批可避免 IN 列表过长与单次响应过大。空字符串与重复 ID 先被 uniqueStrings
// 清理。不校验用户状态：历史任务仍需展示已停用用户的名字；已软删用户由
// 调用方回退为占位文案。
func userNames(ctx context.Context, ids []string) (map[string]*string, error) {
	out := map[string]*string{}
	unique := uniqueStrings(ids)
	if len(unique) == 0 {
		return out, nil
	}
	cols := dao.SysUser.Columns()
	for start := 0; start < len(unique); start += userNameBatchSize {
		end := start + userNameBatchSize
		if end > len(unique) {
			end = len(unique)
		}
		records, err := dao.SysUser.Ctx(ctx).
			WhereIn(cols.Id, unique[start:end]).Fields(cols.Id, cols.Name).All()
		if err != nil {
			return nil, err
		}
		for _, record := range records {
			name := record[cols.Name].String()
			out[record[cols.Id].String()] = convert.Optional(name)
		}
	}
	return out, nil
}

// childCountsOf 统计每个父任务的有效直属子任务数。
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

// pendingSet 标记当前用户在这些任务上是否有 active 动作。
// 只认 active：queued 是串行链路中尚未轮到处理的动作，不应给用户造成红点。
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

// parentAccess 批量读取父任务的创建人/执行人，用于列表的删除权限判断。
// 已删除父任务仍参与判断，避免删除父任务瞬间子任务权限不一致。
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

// uniqueStrings 去空白并保序去重；空字符串被丢弃。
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
