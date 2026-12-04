package task

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/convert"
	tasksvc "stacktpl/server/internal/service/task"
	workflowsvc "stacktpl/server/internal/service/workflow"
)

func TestParseTimeFormats(t *testing.T) {
	cases := []string{
		"2026-12-04",
		"2026-12-04 08:30:00",
		"2026-12-04T08:30:00+08:00",
	}
	for _, value := range cases {
		parsed, err := parseTime(value)
		if err != nil || parsed == nil {
			t.Fatalf("时间 %q 应可解析: %v", value, err)
		}
	}
	dateOnly, err := parseTime("2026-12-04")
	if err != nil || dateOnly.Time.Format("2006-01-02 15:04:05") != "2026-12-04 00:00:00" {
		t.Fatalf("日期格式解析不正确: %v %v", dateOnly, err)
	}
	if blank, err := parseTime("   "); blank != nil || err != nil {
		t.Fatalf("空白时间应为空: %v %v", blank, err)
	}
	if _, err = parseTime("2026/12/04"); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法时间应返回 40000: %v", err)
	}
}

func TestTimeOutputRFC3339(t *testing.T) {
	at := gtime.New(time.Date(2026, 12, 4, 8, 30, 0, 0, time.Local))

	if got := convert.TimeString(nil); got != nil {
		t.Fatalf("nil 时间应输出 null: %v", *got)
	}
	formatted := convert.TimeString(at)
	if formatted == nil {
		t.Fatal("时间不应为空")
	}
	if _, err := time.Parse(time.RFC3339, *formatted); err != nil {
		t.Fatalf("输出必须是 RFC3339: %q %v", *formatted, err)
	}

	detail := toTaskDetailTask(tasksvc.DetailTask{DueAt: at, CreatedAt: at, UpdatedAt: at})
	for name, value := range map[string]*string{
		"dueAt": detail.DueAt, "createdAt": detail.CreatedAt, "updatedAt": detail.UpdatedAt,
	} {
		if value == nil {
			t.Fatalf("详情 %s 不应为空", name)
		}
		if _, err := time.Parse(time.RFC3339, *value); err != nil {
			t.Fatalf("详情 %s 必须是 RFC3339: %q %v", name, *value, err)
		}
	}

	workflow := toTaskWorkflowItem(workflowsvc.Row{CreatedAt: at, UpdatedAt: at})
	if workflow.CreatedAt == nil || workflow.UpdatedAt == nil {
		t.Fatalf("模板时间不应为空: %+v", workflow)
	}
	if _, err := time.Parse(time.RFC3339, *workflow.CreatedAt); err != nil {
		t.Fatalf("模板 createdAt 必须是 RFC3339: %v", err)
	}

	reached := toTaskReached([]tasksvc.ReachedItem{{Status: "open", At: at}})
	if reached[0].At == nil {
		t.Fatal("到达时间不应为空")
	}
	if _, err := time.Parse(time.RFC3339, *reached[0].At); err != nil {
		t.Fatalf("到达时间必须是 RFC3339: %v", err)
	}
}

func TestParseTaskPriorityFilter(t *testing.T) {
	priority, err := parseTaskPriorityFilter("0, 2,2")
	if err != nil || len(priority) != 2 || priority[0] != 0 || priority[1] != 2 {
		t.Fatalf("逗号分隔优先级解析不正确: %+v %v", priority, err)
	}
	if empty, err := parseTaskPriorityFilter("  "); empty != nil || err != nil {
		t.Fatalf("空白优先级应为空: %+v %v", empty, err)
	}
	if _, err := parseTaskPriorityFilter("3"); err == nil ||
		gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法优先级应返回 40000: %v", err)
	}
}

func TestTaskChildDTOExecutorId(t *testing.T) {
	rows := []tasksvc.ChildItem{{TaskCard: tasksvc.TaskCard{Id: "child-1"}}}

	listJSON, err := json.Marshal(toTaskChildren(rows))
	if err != nil {
		t.Fatalf("序列化子任务列表: %v", err)
	}
	if !strings.Contains(string(listJSON), `"executorId":null`) {
		t.Fatalf("子任务列表无执行人时应保留 executorId:null 键: %s", listJSON)
	}

	detailJSON, err := json.Marshal(toTaskDetailChildren(rows))
	if err != nil {
		t.Fatalf("序列化详情子任务: %v", err)
	}
	if strings.Contains(string(detailJSON), "executorId") {
		t.Fatalf("详情子任务不应输出 executorId: %s", detailJSON)
	}
	if !strings.Contains(string(detailJSON), `"id":"child-1"`) {
		t.Fatalf("详情子任务内容不正确: %s", detailJSON)
	}
}
