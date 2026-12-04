package task

import (
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/workday"
)

// Defaults 是新建任务的默认值。
type Defaults struct {
	DueAt    *gtime.Time `json:"dueAt"`
	Priority int         `json:"priority"`
}

// GetTaskCreateDefaults 返回新建任务默认值:今天 + 3 个工作日、P2。
// 工作日口径与提醒排期共用 library/workday。
func GetTaskCreateDefaults() *Defaults {
	return &Defaults{DueAt: gtime.New(workday.WorkingDaysAfter(time.Now(), 3)), Priority: 2}
}
