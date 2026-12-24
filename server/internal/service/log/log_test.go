package log_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	logsvc "stacktpl/server/internal/service/log"
)

func TestLogList(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过日志集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	path := "test.log." + suffix
	id1, id2 := ids.New(), ids.New()
	for _, row := range []do.SysLog{
		{Id: id1, Path: path, Label: "成功动作" + suffix, Type: "mutation", OperatorId: "op-" + suffix, OperatorName: "测试人" + suffix, Status: 1},
		{Id: id2, Path: path, Label: "失败动作" + suffix, Type: "mutation", OperatorId: "op-" + suffix, OperatorName: "测试人" + suffix, Status: 0},
	} {
		if _, err = dao.SysLog.Ctx(ctx).Data(row).Insert(); err != nil {
			t.Fatalf("插入日志: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = dao.SysLog.Ctx(ctx).WhereIn(dao.SysLog.Columns().Id, []string{id1, id2}).Delete()
	})

	rows, err := listRows(ctx, logsvc.Filter{Path: path})
	if err != nil || len(rows) != 2 {
		t.Fatalf("按 path 查询: %d %v", len(rows), err)
	}
	failed := 0
	rows, err = listRows(ctx, logsvc.Filter{Path: path, Status: &failed})
	if err != nil || len(rows) != 1 || rows[0].Id != id2 {
		t.Fatalf("按状态查询: %+v %v", rows, err)
	}
	rows, err = listRows(ctx, logsvc.Filter{Keyword: suffix})
	if err != nil || len(rows) != 2 {
		t.Fatalf("关键词查询: %d %v", len(rows), err)
	}
	if _, err = listRows(ctx, logsvc.Filter{StartTime: "bad-time"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法时间应 400,得到 %v", err)
	}
	badStatus := 2
	if _, err = listRows(ctx, logsvc.Filter{Status: &badStatus}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法状态应 400,得到 %v", err)
	}
	rows, err = listRows(ctx, logsvc.Filter{OperatorID: "op-" + suffix})
	if err != nil || len(rows) != 2 {
		t.Fatalf("按操作人查询: %d %v", len(rows), err)
	}
	rows, err = listRows(ctx, logsvc.Filter{Path: path, StartTime: "2000-01-01 00:00:00", EndTime: "2999-12-31T23:59:59+08:00"})
	if err != nil || len(rows) != 2 {
		t.Fatalf("时间范围: %d %v", len(rows), err)
	}
}

func listRows(ctx context.Context, filter logsvc.Filter) ([]logsvc.Row, error) {
	filter.Page = 1
	filter.PageSize = 200
	rows, _, err := logsvc.Page(ctx, filter)
	return rows, err
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func TestLogPageAndDiff(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过日志分页测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	path := "test.log.diff." + randomHex(4)
	audit.Write(ctx, audit.Entry{
		Path: path, Label: "修改测试", OperatorID: "u1", OperatorName: "测试人",
		Target: "t1", BeforeData: `{"name":"旧名"}`, AfterData: `{"name":"新名"}`,
	})
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_log WHERE path = ?", path)
	})
	rows, total, err := logsvc.Page(ctx, logsvc.Filter{Path: path, Page: 1, PageSize: 10})
	if err != nil || total != 1 || len(rows) != 1 {
		t.Fatalf("分页查询: total=%d rows=%d err=%v", total, len(rows), err)
	}
	if rows[0].BeforeData == nil || *rows[0].BeforeData != `{"name":"旧名"}` || rows[0].AfterData == nil {
		t.Fatalf("before/after 快照丢失: %+v", rows[0])
	}
}

func TestLogPageDefaultsAndEndTimeError(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过日志分页测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := context.Background()
	rows, total, err := logsvc.Page(ctx, logsvc.Filter{Page: 0, PageSize: 0})
	if err != nil || total == 0 || len(rows) == 0 {
		t.Fatalf("默认分页应返回数据: total=%d rows=%d err=%v", total, len(rows), err)
	}
	if _, _, err = logsvc.Page(ctx, logsvc.Filter{EndTime: "bad-end"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法结束时间应 400: %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err = logsvc.Page(canceled, logsvc.Filter{}); err == nil {
		t.Fatal("取消 context 应返回错误")
	}
}
