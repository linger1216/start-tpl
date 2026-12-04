package task_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	tasksvc "stacktpl/server/internal/service/task"
)

func TestTaskList(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过任务列表测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	keyword := "列表测试" + fmt.Sprintf("%d", time.Now().UnixNano())
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "任务列表用户", Email: keyword + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("创建用户: %v", err)
	}
	openID, closedID := ids.New(), ids.New()
	payload := `{"workflow":{"name":"测试","initial":"open","statuses":[{"value":"open","label":"进行中"},{"value":"done","label":"完成","terminal":true}]}}`
	now := gtime.Now()
	if _, err = dao.TcTask.Ctx(ctx).Data(do.TcTask{
		Id: openID, Name: keyword + "-open", FlowStatus: "open", CreatorId: userID,
		Payload: payload, Priority: 1, Status: 1, CreatedAt: now, UpdatedAt: now,
	}).Insert(); err != nil {
		t.Fatalf("创建未结任务: %v", err)
	}
	if _, err = dao.TcTask.Ctx(ctx).Data(do.TcTask{
		Id: closedID, Name: keyword + "-closed", FlowStatus: "done", CreatorId: userID,
		Payload: payload, Priority: 2, Status: 1, ClosedAt: now, CreatedAt: now, UpdatedAt: now,
	}).Insert(); err != nil {
		t.Fatalf("创建终态任务: %v", err)
	}
	actionID := ids.New()
	if _, err = dao.TcAction.Ctx(ctx).Data(do.TcAction{
		Id: actionID, TaskId: openID, RootActionId: actionID, IsLocking: 0, Sequence: 0,
		CreatorId: userID, AssigneeId: userID, ActionStatus: "active", Status: 1, CreatedAt: now, UpdatedAt: now,
	}).Insert(); err != nil {
		t.Fatalf("创建动作: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.TcAction.Ctx(ctx).Where(dao.TcAction.Columns().TaskId, openID).Unscoped().Delete()
		_, _ = dao.TcTask.Ctx(ctx).WhereIn(dao.TcTask.Columns().Id, []string{openID, closedID}).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})
	result, err := tasksvc.List(ctx, userID, tasksvc.ListFilter{Keyword: keyword})
	if err != nil {
		t.Fatalf("任务列表: %v", err)
	}
	if result.Total != 2 || len(result.Items) != 2 || result.Stats.PendingMine != 1 {
		t.Fatalf("任务列表不正确: %+v", result)
	}
	for _, item := range result.Items {
		if item.Id == openID && (!item.HasMyAction || item.Terminal) {
			t.Fatalf("未结任务不正确: %+v", item)
		}
		if item.Id == closedID && !item.Terminal {
			t.Fatalf("终态任务应 terminal: %+v", item)
		}
	}
	deadline, err := tasksvc.List(ctx, userID, tasksvc.ListFilter{Keyword: keyword, Deadline: "overdue"})
	if err != nil || deadline.Total != 0 {
		t.Fatalf("终态任务不应进入超期筛选: %+v %v", deadline, err)
	}
}
