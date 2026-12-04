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
	if err = SetEnabled(ctx, jobID, false, ""); err != nil {
		t.Fatalf("重复停用不应误报 404: %v", err)
	}
	if err = SetEnabled(ctx, ids.New(), false, ""); err == nil {
		t.Fatal("不存在的任务应返回 404")
	}
	if _, err = Trigger(ctx, jobID, ""); err == nil {
		t.Fatal("停用后触发应失败")
	}
}

func TestSeedAndListExecutions(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过调度集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	name := "test.seed." + suffix
	handlerName := "test.seed.handler." + suffix
	if err = Register(handlerName, func(context.Context) error { return nil }); err != nil {
		t.Fatalf("注册: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysScheduledJob.Columns()
		_, _ = dao.SysScheduledJob.Ctx(ctx).Where(cols.Name, name).Unscoped().Delete()
	})
	if err = Seed(ctx, []Definition{{Name: name, Handler: handlerName, IntervalSeconds: 60}}); err != nil {
		t.Fatalf("Seed: %v", err)
	}
	if err = Seed(ctx, []Definition{{Name: name, Handler: handlerName, IntervalSeconds: 60}}); err != nil {
		t.Fatalf("重复 Seed: %v", err)
	}
	rows, err := List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	found := 0
	for _, row := range rows {
		if row.Name == name {
			found++
			if row.IntervalSeconds != 60 || !row.Enabled || row.Timezone != "UTC" {
				t.Fatalf("Seed 结果不正确: %+v", row)
			}
		}
	}
	if found != 1 {
		t.Fatalf("Seed 应只插入一条: %d", found)
	}
	execs, err := Executions(ctx, rows[0].Id, 10)
	if err != nil || execs == nil {
		t.Fatalf("Executions: %v", err)
	}
}

func TestExecuteClaimSuccessPanicAndLeaseRecovery(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过调度集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	successHandler := "test.success." + suffix
	panicHandler := "test.panic." + suffix
	if err = Register(successHandler, func(context.Context) error { return nil }); err != nil {
		t.Fatalf("注册成功 handler: %v", err)
	}
	if err = Register(panicHandler, func(context.Context) error { panic("boom") }); err != nil {
		t.Fatalf("注册 panic handler: %v", err)
	}
	makeJob := func(name, handler string) string {
		id := ids.New()
		cols := dao.SysScheduledJob.Columns()
		if _, insertErr := dao.SysScheduledJob.Ctx(ctx).Data(do.SysScheduledJob{
			Id: id, Name: name, Handler: handler, IntervalSeconds: 60, Status: 1,
			NextRunAt: gtime.Now().Add(-time.Minute), TimeoutSeconds: 5, MaxAttempts: 1,
			RetryDelaySeconds: 1, Timezone: "UTC", CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
		}).Insert(); insertErr != nil {
			t.Fatalf("创建任务: %v", insertErr)
		}
		t.Cleanup(func() {
			_, _ = dao.SysJobExecution.Ctx(ctx).Where(dao.SysJobExecution.Columns().JobId, id).Unscoped().Delete()
			_, _ = dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, id).Unscoped().Delete()
		})
		return id
	}
	now := time.Now()
	successID := makeJob("test.run.success."+suffix, successHandler)
	claimed, err := claimJob(ctx, successID, now)
	if err != nil || claimed == nil {
		t.Fatalf("领取成功任务: %v", err)
	}
	executeClaim(ctx, claimed)
	execCols := dao.SysJobExecution.Columns()
	status, err := dao.SysJobExecution.Ctx(ctx).Where(execCols.JobId, successID).Value(execCols.Status)
	if err != nil || status.String() != "success" {
		t.Fatalf("成功执行记录: %q %v", status.String(), err)
	}

	panicID := makeJob("test.run.panic."+suffix, panicHandler)
	claimed, err = claimJob(ctx, panicID, now)
	if err != nil || claimed == nil {
		t.Fatalf("领取 panic 任务: %v", err)
	}
	executeClaim(ctx, claimed)
	msg, _ := dao.SysJobExecution.Ctx(ctx).Where(execCols.JobId, panicID).Value(execCols.Error)
	if msg.String() == "" {
		t.Fatal("panic 应写执行错误")
	}

	recoverID := makeJob("test.run.recover."+suffix, successHandler)
	if _, err = dao.SysScheduledJob.Ctx(ctx).Where(dao.SysScheduledJob.Columns().Id, recoverID).Data(do.SysScheduledJob{
		LockToken: "expired", LockedUntil: gtime.Now().Add(-time.Minute),
	}).Update(); err != nil {
		t.Fatalf("制造过期租约: %v", err)
	}
	if _, err = dao.SysJobExecution.Ctx(ctx).Data(do.SysJobExecution{
		Id: ids.New(), JobId: recoverID, StartedAt: gtime.Now().Add(-time.Minute), Status: "running",
	}).Insert(); err != nil {
		t.Fatalf("制造 running 记录: %v", err)
	}
	claimed, err = claimJob(ctx, recoverID, now)
	if err != nil || claimed == nil {
		t.Fatalf("接管过期租约: %v", err)
	}
	failed, err := dao.SysJobExecution.Ctx(ctx).Where(execCols.JobId, recoverID).Where(execCols.Status, "failed").Count()
	if err != nil || failed == 0 {
		t.Fatalf("旧 running 应标失败: %d %v", failed, err)
	}
}

func TestRunStopsOnCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	Run(ctx)
}

func TestConfigureLocksNoticeDeliveryTimezone(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过调度集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	jobID := ids.New()
	cols := dao.SysScheduledJob.Columns()
	t.Cleanup(func() {
		_, _ = dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, jobID).Unscoped().Delete()
	})
	if _, err = dao.SysScheduledJob.Ctx(ctx).Data(do.SysScheduledJob{
		Id: jobID, Name: "test.notice.timezone." + randomHex(4), Handler: "notice.delivery",
		IntervalSeconds: 10, Status: 1, NextRunAt: gtime.Now(),
		TimeoutSeconds: 5, MaxAttempts: 2, RetryDelaySeconds: 1, Timezone: "UTC",
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建任务: %v", err)
	}
	if _, err = Configure(ctx, jobID, "cron", 0, "0 9 * * *", "UTC", ""); err != nil {
		t.Fatalf("配置 cron: %v", err)
	}
	record, err := dao.SysScheduledJob.Ctx(ctx).Where(cols.Id, jobID).One()
	if err != nil || record.IsEmpty() || record[cols.Timezone].String() != "Asia/Shanghai" {
		t.Fatalf("通知投递时区应锁定为 Asia/Shanghai: %v %v", record.Map(), err)
	}
}
