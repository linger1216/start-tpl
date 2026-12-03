package scheduler

import (
	"context"
	"fmt"
	"regexp"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
)

type Handler func(context.Context) error

type Definition struct {
	Name              string // 显示名称
	Handler           string // 任务处理器的注册名称
	IntervalSeconds   int    // 间隔调度的秒数
	CronExpression    string // Cron 调度表达式
	Timezone          string // 计算 Cron 时间所使用的时区
	TimeoutSeconds    int    // 单次执行允许的时间
	MaxAttempts       int    // 一次调度允许的最大执行次数
	RetryDelaySeconds int    // 失败后首次重试的延迟秒数
}

var (
	registryMu sync.RWMutex
	registry   = map[string]Handler{}
)

var handlerNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.:-]{1,64}$`)

func Register(name string, handler Handler) error {
	if !handlerNamePattern.MatchString(name) {
		return fmt.Errorf("非法处理器名称: %q", name)
	}
	if handler == nil {
		return fmt.Errorf("处理器不能为空: %s", name)
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, exists := registry[name]; exists {
		return fmt.Errorf("处理器重复注册: %s", name)
	}
	registry[name] = handler
	return nil
}

func lookupHandler(name string) (Handler, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	handler, ok := registry[name]
	return handler, ok
}

// Seed 只补缺失的任务定义,不覆盖管理端已经修改的配置。
func Seed(ctx context.Context, definitions []Definition) error {
	cols := dao.SysScheduledJob.Columns()
	// 逐项处理任务定义。
	for _, definition := range definitions {
		if _, ok := lookupHandler(definition.Handler); !ok {
			return fmt.Errorf("任务 %s 的 handler 未注册: %s", definition.Name, definition.Handler)
		}
		schedule, err := ParseSchedule(scheduleMode(definition.IntervalSeconds, definition.CronExpression), definition.IntervalSeconds, definition.CronExpression, definition.Timezone)
		if err != nil {
			return fmt.Errorf("任务 %s 的调度配置无效: %w", definition.Name, err)
		}
		next, err := NextRun(schedule, time.Now())
		if err != nil {
			return err
		}
		count, err := dao.SysScheduledJob.Ctx(ctx).Where(cols.Name, definition.Name).WhereNull(cols.DeletedAt).Count()
		if err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		timeout, attempts, retry := definition.TimeoutSeconds, definition.MaxAttempts, definition.RetryDelaySeconds
		if timeout <= 0 {
			timeout = 60
		}
		if attempts <= 0 {
			attempts = 3
		}
		if retry <= 0 {
			retry = 30
		}
		_, err = dao.SysScheduledJob.Ctx(ctx).Data(do.SysScheduledJob{
			Id: ids.New(), Name: definition.Name, Handler: definition.Handler,
			IntervalSeconds: definition.IntervalSeconds, CronExpression: definition.CronExpression,
			Timezone: normalizeTimezone(definition.Timezone), TimeoutSeconds: timeout,
			MaxAttempts: attempts, RetryDelaySeconds: retry, Status: 1, NextRunAt: gtime.New(next),
			CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
		}).Insert()
		if err != nil {
			return err
		}
	}
	return nil
}

func scheduleMode(intervalSeconds int, cronExpression string) string {
	if cronExpression != "" {
		return "cron"
	}
	return "interval"
}
