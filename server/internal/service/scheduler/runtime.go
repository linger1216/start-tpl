package scheduler

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/entity"
)

type claim struct {
	Job         entity.SysScheduledJob
	Token       string
	ExecutionID string
	Started     time.Time
	Attempts    int
}

func Run(ctx context.Context) {
	ticker := time.NewTicker(PollSeconds * time.Second)
	defer ticker.Stop()
	for {
		if err := runDue(ctx); err != nil && !errors.Is(err, context.Canceled) {
			g.Log().Errorf(ctx, "调度轮询失败: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func runDue(ctx context.Context) error {
	now := time.Now()
	cols := dao.SysScheduledJob.Columns()
	records, err := dao.SysScheduledJob.Ctx(ctx).
		Where(cols.Status, 1).
		WhereNull(cols.DeletedAt).
		WhereLTE(cols.NextRunAt, gtime.New(now)).
		Where("(locked_until IS NULL OR locked_until <= ?)", now).
		OrderAsc(cols.NextRunAt).
		OrderAsc(cols.Id).
		Limit(BatchSize).
		Fields(cols.Id).
		All()
	if err != nil {
		return err
	}
	for _, record := range records {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		jobID := record[cols.Id].String()
		claimed, err := claimJob(ctx, jobID, now)
		if err != nil {
			g.Log().Errorf(ctx, "领取调度任务 %s 失败: %v", jobID, err)
			continue
		}
		if claimed == nil {
			continue
		}
		executeClaim(ctx, claimed)
	}
	return nil
}

func claimJob(ctx context.Context, id string, now time.Time) (*claim, error) {
	var claimed *claim
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysScheduledJob.Columns()
		record, err := dao.SysScheduledJob.Ctx(ctx).TX(tx).Where(cols.Id, id).WhereNull(cols.DeletedAt).LockUpdate().One()
		if err != nil {
			return err
		}
		if record.IsEmpty() {
			return nil
		}
		var job entity.SysScheduledJob
		if err = record.Struct(&job); err != nil {
			return err
		}
		if job.Status != 1 || job.NextRunAt == nil || job.NextRunAt.Time.After(now) {
			return nil
		}
		if job.LockedUntil != nil && job.LockedUntil.Time.After(now) {
			return nil
		}
		token := ids.New()
		timeout := job.TimeoutSeconds
		if timeout < 1 {
			timeout = 1
		}
		leaseUntil := now.Add(time.Duration(timeout)*time.Second + leaseBuffer)
		result, err := dao.SysScheduledJob.Ctx(ctx).TX(tx).
			Where(cols.Id, id).
			Where(cols.Status, 1).
			WhereLTE(cols.NextRunAt, gtime.New(now)).
			Where("(locked_until IS NULL OR locked_until <= ?)", now).
			Data(g.Map{
				cols.LockToken:   token,
				cols.LockedUntil: gtime.New(leaseUntil),
				cols.Attempts:    gdb.Raw("attempts + 1"),
				cols.UpdatedAt:   gtime.Now(),
			}).Update()
		if err != nil {
			return err
		}
		if affected, _ := result.RowsAffected(); affected != 1 {
			return nil
		}
		execCols := dao.SysJobExecution.Columns()
		if _, err = dao.SysJobExecution.Ctx(ctx).TX(tx).
			Where(execCols.JobId, id).
			Where(execCols.Status, "running").
			Data(g.Map{
				execCols.Status:     "failed",
				execCols.Error:      "执行租约过期,进程可能已退出",
				execCols.FinishedAt: gtime.Now(),
			}).Update(); err != nil {
			return err
		}
		executionID := ids.New()
		if _, err = dao.SysJobExecution.Ctx(ctx).TX(tx).Data(g.Map{
			execCols.Id:        executionID,
			execCols.JobId:     id,
			execCols.StartedAt: gtime.New(now),
			execCols.Status:    "running",
		}).Insert(); err != nil {
			return err
		}
		claimed = &claim{Job: job, Token: token, ExecutionID: executionID, Started: now, Attempts: job.Attempts + 1}
		return nil
	})
	return claimed, err
}

func executeClaim(ctx context.Context, claimed *claim) {
	handler, ok := lookupHandler(claimed.Job.Handler)
	var runErr error
	if !ok {
		runErr = fmt.Errorf("未注册的任务处理器:%s", claimed.Job.Handler)
	} else {
		timeout := claimed.Job.TimeoutSeconds
		if timeout < 1 {
			timeout = 1
		}
		handlerCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
		runErr = runHandler(handlerCtx, handler)
		if runErr == nil && errors.Is(handlerCtx.Err(), context.DeadlineExceeded) {
			runErr = fmt.Errorf("执行超时(%d 秒)", timeout)
		}
		cancel()
	}
	finishClaim(context.WithoutCancel(ctx), claimed, runErr)
}

func runHandler(ctx context.Context, handler Handler) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("任务 panic: %v", recovered)
		}
	}()
	return handler(ctx)
}

func finishClaim(ctx context.Context, claimed *claim, runErr error) {
	now := time.Now()
	errorText := ""
	if runErr != nil {
		errorText = truncate(runErr.Error(), 2000)
	}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysScheduledJob.Columns()
		record, err := dao.SysScheduledJob.Ctx(ctx).TX(tx).Where(cols.Id, claimed.Job.Id).One()
		var current entity.SysScheduledJob
		if err == nil && !record.IsEmpty() {
			err = record.Struct(&current)
		}
		if err != nil {
			return err
		}
		attempts := claimed.Attempts
		retry := runErr != nil && attempts < current.MaxAttempts
		var next time.Time
		invalidSchedule := false
		if retry {
			delay := time.Duration(current.RetryDelaySeconds) * time.Second * time.Duration(math.Pow(2, float64(attempts-1)))
			if delay > maxRetryDelay || delay <= 0 {
				delay = maxRetryDelay
			}
			next = now.Add(delay)
		} else {
			next, err = NextRun(Schedule{
				IntervalSeconds: current.IntervalSeconds,
				CronExpression:  current.CronExpression,
				Timezone:        current.Timezone,
			}, now)
			if err != nil {
				invalidSchedule = true
				errorText = truncate("调度配置无效:"+err.Error(), 2000)
				next = now.Add(time.Minute)
			}
		}
		if !retry && !invalidSchedule {
			attempts = 0
		}
		data := g.Map{
			cols.Attempts:    attempts,
			cols.NextRunAt:   gtime.New(next),
			cols.LockToken:   gdb.Raw("NULL"),
			cols.LockedUntil: gdb.Raw("NULL"),
			cols.UpdatedAt:   gtime.Now(),
		}
		if invalidSchedule {
			data[cols.Status] = 0
		}
		if _, err = dao.SysScheduledJob.Ctx(ctx).TX(tx).
			Where(cols.Id, claimed.Job.Id).
			Where(cols.LockToken, claimed.Token).
			Data(data).Update(); err != nil {
			return err
		}
		execCols := dao.SysJobExecution.Columns()
		executionStatus := "success"
		executionError := any(nil)
		if errorText != "" {
			executionStatus, executionError = "failed", errorText
		}
		_, err = dao.SysJobExecution.Ctx(ctx).TX(tx).
			Where(execCols.Id, claimed.ExecutionID).
			Where(execCols.Status, "running").
			Data(g.Map{
				execCols.Status:     executionStatus,
				execCols.Error:      executionError,
				execCols.FinishedAt: gtime.New(now),
				execCols.DurationMs: int(now.Sub(claimed.Started).Milliseconds()),
			}).Update()
		return err
	})
	if err != nil {
		g.Log().Errorf(ctx, "回写调度任务 %s 失败: %v", claimed.Job.Id, err)
	}
}

func truncate(value string, limit int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}
