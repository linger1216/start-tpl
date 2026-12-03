package audit

import (
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
)

func TestWrite(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过审计集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	Write(ctx, Entry{
		Path:         "test.audit",
		Label:        "审计测试",
		OperatorID:   "u1",
		OperatorName: "测试人",
		IP:           "127.0.0.1",
		Target:       "t1",
	})
	cols := dao.SysLog.Columns()
	record, err := dao.SysLog.Ctx(ctx).Where(cols.Path, "test.audit").OrderDesc(cols.CreatedAt).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("审计行未写入: %v", err)
	}
	id := record[cols.Id].String()
	t.Cleanup(func() {
		_, _ = dao.SysLog.Ctx(ctx).Where(cols.Id, id).Delete()
	})
	if record[cols.Status].Int() != 1 || record[cols.OperatorName].String() != "测试人" {
		t.Fatalf("审计字段不正确: %v", record.Map())
	}

	Write(ctx, Entry{Path: "test.audit.fail", Label: "失败", Err: gerror.New("boom")})
	record, err = dao.SysLog.Ctx(ctx).Where(cols.Path, "test.audit.fail").One()
	if err != nil || record.IsEmpty() || record[cols.Status].Int() != 0 {
		t.Fatalf("失败审计不正确: %v %v", record.Map(), err)
	}
	failID := record[cols.Id].String()
	t.Cleanup(func() {
		_, _ = dao.SysLog.Ctx(ctx).Where(cols.Id, failID).Delete()
	})
}

func TestTruncateRunes(t *testing.T) {
	if got := truncateRunes("你好世界", 2); got != "你好" {
		t.Fatalf("截断: %q", got)
	}
	if got := truncateRunes("abc", 5); got != "abc" {
		t.Fatalf("短文本原样: %q", got)
	}
}
