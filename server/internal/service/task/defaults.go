// Package task 的创建默认值。
//
// 默认截止时间与提醒排期必须共用 library/workday 的工作日口径，
// 否则「3 个工作日后到期」与「提前 1 个工作日提醒」会出现跨周末偏差。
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
// 纯函数、无 IO；调用方拿到的是新对象，可安全修改。
func GetTaskCreateDefaults() *Defaults {
	return &Defaults{DueAt: gtime.New(workday.WorkingDaysAfter(time.Now(), 3)), Priority: 2}
}
