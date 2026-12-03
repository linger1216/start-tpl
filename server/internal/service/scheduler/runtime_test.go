package scheduler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

func TestClaimConcurrencyAndFinish(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过调度集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	jobID := ids.New()
	cols := dao.SysScheduledJob.Columns()
	t.Cleanup(func() {
		_, _ = dao.SysJobExecution.Ctx(ctx).Where(dao.SysJobExecution.Columns().JobId, jobID).Unscoped().Delete()
		_, _ = dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, jobID).Unscoped().Delete()
	})
	if _, err = dao.SysScheduledJob.Ctx(ctx).Data(do.SysScheduledJob{
		Id: jobID, Name: "test.scheduler." + suffix, Handler: "test.handler",
		IntervalSeconds: 60, Status: 1, NextRunAt: gtime.Now().Add(-time.Minute),
		TimeoutSeconds: 5, MaxAttempts: 2, RetryDelaySeconds: 1, Timezone: "UTC",
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建任务: %v", err)
	}

	now := time.Now()
	results := make(chan *claim, 5)
	for i := 0; i < 5; i++ {
		go func() {
			claimed, claimErr := claimJob(ctx, jobID, now)
			if claimErr != nil {
				t.Errorf("claim: %v", claimErr)
			}
			results <- claimed
		}()
	}
	claimedCount := 0
	var claimed *claim
	for i := 0; i < 5; i++ {
		if item := <-results; item != nil {
			claimedCount++
			claimed = item
		}
	}
	if claimedCount != 1 || claimed == nil {
		t.Fatalf("并发领取应只有一个: %d", claimedCount)
	}
	finishClaim(ctx, claimed, nil)
	var job entity.SysScheduledJob
	record, err := dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, jobID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取任务: %v", err)
	}
	if err = record.Struct(&job); err != nil {
		t.Fatalf("任务结构: %v", err)
	}
	if job.Attempts != 0 || job.LockToken != "" || job.LockedUntil != nil {
		t.Fatalf("成功后应重置租约: %+v", job)
	}
	execCols := dao.SysJobExecution.Columns()
	status, err := dao.SysJobExecution.Ctx(ctx).Where(execCols.JobId, jobID).Value(execCols.Status)
	if err != nil || status.String() != "success" {
		t.Fatalf("执行记录状态: %q %v", status.String(), err)
	}
}

func TestFinishRetryBackoff(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过调度集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	jobID := ids.New()
	cols := dao.SysScheduledJob.Columns()
	t.Cleanup(func() {
		_, _ = dao.SysJobExecution.Ctx(ctx).Where(dao.SysJobExecution.Columns().JobId, jobID).Unscoped().Delete()
		_, _ = dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, jobID).Unscoped().Delete()
	})
	now := time.Now()
	if _, err = dao.SysScheduledJob.Ctx(ctx).Data(do.SysScheduledJob{
		Id: jobID, Name: "test.scheduler.retry." + suffix, Handler: "test.handler",
		IntervalSeconds: 60, Status: 1, NextRunAt: gtime.New(now.Add(-time.Minute)),
		TimeoutSeconds: 5, MaxAttempts: 2, RetryDelaySeconds: 1, Timezone: "UTC",
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	claimed, err := claimJob(ctx, jobID, now)
	if err != nil || claimed == nil {
		t.Fatalf("领取: %v", err)
	}
	finishClaim(ctx, claimed, context.DeadlineExceeded)
	record, err := dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, jobID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取: %v", err)
	}
	var job entity.SysScheduledJob
	if err = record.Struct(&job); err != nil {
		t.Fatalf("结构: %v", err)
	}
	if job.Attempts != 1 || job.NextRunAt == nil || !job.NextRunAt.Time.After(time.Now()) {
		t.Fatalf("失败应保留 attempts 并安排重试: %+v", job)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func TestConfigureTriggerAndDisable(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过调度集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	jobID := ids.New()
	cols := dao.SysScheduledJob.Columns()
	t.Cleanup(func() {
		_, _ = dao.SysJobExecution.Ctx(ctx).Where(dao.SysJobExecution.Columns().JobId, jobID).Unscoped().Delete()
		_, _ = dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, jobID).Unscoped().Delete()
	})
	if _, err = dao.SysScheduledJob.Ctx(ctx).Data(do.SysScheduledJob{
		Id: jobID, Name: "test.scheduler.config." + suffix, Handler: "test.handler",
		IntervalSeconds: 60, Status: 1, NextRunAt: gtime.Now(),
		TimeoutSeconds: 5, MaxAttempts: 2, RetryDelaySeconds: 1, Timezone: "UTC",
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	if _, err = Configure(ctx, jobID, "cron", 0, "0 9 * * *", "Asia/Shanghai", ""); err != nil {
		t.Fatalf("配置 cron: %v", err)
	}
	if _, err = Configure(ctx, jobID, "interval", 300, "", "UTC", ""); err != nil {
		t.Fatalf("配置间隔: %v", err)
	}
	var configured entity.SysScheduledJob
	cfgRecord, cfgErr := dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, jobID).One()
	if cfgErr != nil || cfgRecord.IsEmpty() {
		t.Fatalf("读取配置: %v", cfgErr)
	}
	if err = cfgRecord.Struct(&configured); err != nil {
		t.Fatalf("配置结构: %v", err)
	}
	if configured.CronExpression != "" || configured.IntervalSeconds != 300 {
		t.Fatalf("切 interval 应清空 cron: %+v", configured)
	}
	if _, err = Configure(ctx, jobID, "cron", 0, "bad", "UTC", ""); err == nil {
		t.Fatal("非法 cron 应失败")
	}
	if _, err = Trigger(ctx, jobID, ""); err != nil {
		t.Fatalf("触发: %v", err)
	}
	if err = SetEnabled(ctx, jobID, false, ""); err != nil {
		t.Fatalf("停用: %v", err)
	}
	if _, err = Trigger(ctx, jobID, ""); err == nil {
		t.Fatal("停用后触发应失败")
	}
}
