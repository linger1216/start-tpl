package scheduler

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

type Row struct {
	Id              string      `json:"id"`      // 唯一标识
	Name            string      `json:"name"`    // 显示名称
	Handler         string      `json:"handler"` // 任务处理器的注册名称
	Enabled         bool        `json:"enabled"`
	IntervalSeconds int         `json:"intervalSeconds"` // 间隔调度的秒数
	CronExpression  *string     `json:"cronExpression"`  // Cron 调度表达式
	Timezone        string      `json:"timezone"`        // 计算 Cron 时间所使用的时区
	TimeoutSeconds  int         `json:"timeoutSeconds"`  // 单次执行允许的时间
	NextRunAt       *gtime.Time `json:"nextRunAt"`       // 计划下一次执行的时间
	LockedUntil     *gtime.Time `json:"lockedUntil"`     // 当前租约的到期时间
}

type ExecutionRow struct {
	Id         string      `json:"id"`         // 唯一标识
	Status     string      `json:"status"`     // 状态值
	Error      string      `json:"error"`      // 执行失败时记录的原因
	DurationMs int         `json:"durationMs"` // 执行耗时，单位为毫秒
	StartedAt  *gtime.Time `json:"startedAt"`  // 执行开始时间
	FinishedAt *gtime.Time `json:"finishedAt"` // 执行结束时间
}

func List(ctx context.Context) ([]Row, error) {
	cols := dao.SysScheduledJob.Columns()
	records, err := dao.SysScheduledJob.Ctx(ctx).WhereNull(cols.DeletedAt).OrderAsc(cols.Name).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var job entity.SysScheduledJob
		if err = record.Struct(&job); err != nil {
			return nil, err
		}
		rows = append(rows, toRow(job))
	}
	return rows, nil
}

func Executions(ctx context.Context, jobID string, limit int) ([]ExecutionRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	cols := dao.SysJobExecution.Columns()
	records, err := dao.SysJobExecution.Ctx(ctx).
		Where(cols.JobId, jobID).
		OrderDesc(cols.StartedAt).
		Limit(limit).
		All()
	if err != nil {
		return nil, err
	}
	rows := make([]ExecutionRow, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var execution entity.SysJobExecution
		if err = record.Struct(&execution); err != nil {
			return nil, err
		}
		rows = append(rows, ExecutionRow{
			Id: execution.Id, Status: execution.Status, Error: execution.Error,
			DurationMs: execution.DurationMs, StartedAt: execution.StartedAt, FinishedAt: execution.FinishedAt,
		})
	}
	return rows, nil
}

func SetEnabled(ctx context.Context, id string, enabled bool, actorID string) error {
	cols := dao.SysScheduledJob.Columns()
	status := 0
	if enabled {
		status = 1
	}
	result, err := dao.SysScheduledJob.Ctx(ctx).
		Where(cols.Id, id).
		WhereNull(cols.DeletedAt).
		Data(do.SysScheduledJob{Status: status, UpdatedBy: nullableActor(actorID), UpdatedAt: gtime.Now()}).
		Update()
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		// MySQL 对“值没变”的更新可能返回 0;不能把存在但状态相同的任务误判为 404。
		exists, countErr := dao.SysScheduledJob.Ctx(ctx).
			Where(cols.Id, id).WhereNull(cols.DeletedAt).Count()
		if countErr != nil {
			return countErr
		}
		if exists == 0 {
			return gerror.NewCode(consts.CodeNotFound, "调度任务不存在")
		}
	}
	return nil
}

// lockedTimezones 是处理器固定时区:这类任务不允许管理端改时区。
var lockedTimezones = map[string]string{
	"notice.delivery": "Asia/Shanghai",
}

func lockedTimezoneOf(handler string) string {
	return lockedTimezones[handler]
}

func Configure(ctx context.Context, id, mode string, intervalSeconds int, cronExpression, timezone, actorID string) (*gtime.Time, error) {
	cols := dao.SysScheduledJob.Columns()
	handler, err := dao.SysScheduledJob.Ctx(ctx).
		Where(cols.Id, id).WhereNull(cols.DeletedAt).Value(cols.Handler)
	if err != nil {
		return nil, err
	}
	if handler.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "调度任务不存在")
	}
	if fixed := lockedTimezoneOf(handler.String()); fixed != "" {
		timezone = fixed
	}
	schedule, err := ParseSchedule(mode, intervalSeconds, cronExpression, timezone)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "调度表达式、时区或间隔无效")
	}
	now := time.Now()
	next, err := NextRun(schedule, now)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "调度表达式、时区或间隔无效")
	}
	var result *gtime.Time
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysScheduledJob.Columns()
		record, err := dao.SysScheduledJob.Ctx(ctx).TX(tx).Where(cols.Id, id).WhereNull(cols.DeletedAt).LockUpdate().One()
		if err != nil {
			return err
		}
		if record.IsEmpty() {
			return gerror.NewCode(consts.CodeNotFound, "调度任务不存在")
		}
		var job entity.SysScheduledJob
		if err = record.Struct(&job); err != nil {
			return err
		}
		if job.LockedUntil != nil && job.LockedUntil.Time.After(now) {
			return gerror.NewCode(consts.CodePreconditionFailed, "调度任务正在执行")
		}
		interval, cronValue := 0, any(gdb.Raw("NULL"))
		if mode == "interval" {
			interval = schedule.IntervalSeconds
		} else {
			cronValue = schedule.CronExpression
		}
		_, err = dao.SysScheduledJob.Ctx(ctx).TX(tx).Where(cols.Id, id).Data(do.SysScheduledJob{
			IntervalSeconds: interval,
			CronExpression:  cronValue,
			Timezone:        schedule.Timezone,
			NextRunAt:       gtime.New(next),
			Attempts:        0,
			UpdatedBy:       nullableActor(actorID),
			UpdatedAt:       gtime.Now(),
		}).Update()
		if err == nil {
			result = gtime.New(next)
		}
		return err
	})
	return result, err
}

func Trigger(ctx context.Context, id string, actorID string) (*gtime.Time, error) {
	now := time.Now()
	at := now.Truncate(time.Second)
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysScheduledJob.Columns()
		record, err := dao.SysScheduledJob.Ctx(ctx).TX(tx).Where(cols.Id, id).WhereNull(cols.DeletedAt).LockUpdate().One()
		if err != nil {
			return err
		}
		if record.IsEmpty() {
			return gerror.NewCode(consts.CodeNotFound, "调度任务不存在")
		}
		var job entity.SysScheduledJob
		if err = record.Struct(&job); err != nil {
			return err
		}
		if job.Status != 1 {
			return gerror.NewCode(consts.CodePreconditionFailed, "调度任务已停用")
		}
		if job.LockedUntil != nil && job.LockedUntil.Time.After(now) {
			return gerror.NewCode(consts.CodePreconditionFailed, "调度任务正在执行")
		}
		_, err = dao.SysScheduledJob.Ctx(ctx).TX(tx).Where(cols.Id, id).Data(do.SysScheduledJob{
			NextRunAt: gtime.New(at), Attempts: 0, UpdatedBy: nullableActor(actorID), UpdatedAt: gtime.Now(),
		}).Update()
		return err
	})
	if err != nil {
		return nil, err
	}
	return gtime.New(at), nil
}

func toRow(job entity.SysScheduledJob) Row {
	return Row{
		Id: job.Id, Name: job.Name, Handler: job.Handler, Enabled: job.Status == 1,
		IntervalSeconds: job.IntervalSeconds, CronExpression: optional(job.CronExpression),
		Timezone: job.Timezone, TimeoutSeconds: job.TimeoutSeconds,
		NextRunAt: job.NextRunAt, LockedUntil: job.LockedUntil,
	}
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func nullableActor(id string) any {
	if id == "" {
		return nil
	}
	return id
}
