package log_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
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

	rows, err := logsvc.List(ctx, logsvc.Filter{Path: path})
	if err != nil || len(rows) != 2 {
		t.Fatalf("按 path 查询: %d %v", len(rows), err)
	}
	failed := 0
	rows, err = logsvc.List(ctx, logsvc.Filter{Path: path, Status: &failed})
	if err != nil || len(rows) != 1 || rows[0].Id != id2 {
		t.Fatalf("按状态查询: %+v %v", rows, err)
	}
	rows, err = logsvc.List(ctx, logsvc.Filter{Keyword: suffix})
	if err != nil || len(rows) != 2 {
		t.Fatalf("关键词查询: %d %v", len(rows), err)
	}
	if _, err = logsvc.List(ctx, logsvc.Filter{StartTime: "bad-time"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法时间应 400,得到 %v", err)
	}
	badStatus := 2
	if _, err = logsvc.List(ctx, logsvc.Filter{Status: &badStatus}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法状态应 400,得到 %v", err)
	}
	rows, err = logsvc.List(ctx, logsvc.Filter{OperatorID: "op-" + suffix})
	if err != nil || len(rows) != 2 {
		t.Fatalf("按操作人查询: %d %v", len(rows), err)
	}
	rows, err = logsvc.List(ctx, logsvc.Filter{Path: path, StartTime: "2000-01-01 00:00:00", EndTime: "2999-12-31T23:59:59+08:00", Limit: 1})
	if err != nil || len(rows) != 1 {
		t.Fatalf("时间范围/limit: %d %v", len(rows), err)
	}
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
