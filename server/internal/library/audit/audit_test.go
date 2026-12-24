package audit

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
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

func TestWriteSnapshotsAndDBFailure(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过审计集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	path := "test.audit.diff"
	Write(ctx, Entry{
		Path: path, Label: "修改测试", OperatorID: "u1", OperatorName: "测试人",
		BeforeData: `{"name":"旧"}`, AfterData: `{"name":"新"}`,
	})
	record, err := dao.SysLog.Ctx(ctx).Where(dao.SysLog.Columns().Path, path).OrderDesc(dao.SysLog.Columns().CreatedAt).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("审计快照未写入: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysLog.Ctx(ctx).Where(dao.SysLog.Columns().Id, record[dao.SysLog.Columns().Id].String()).Delete()
	})
	// 直接验证 before/after 列（字段不在生成的 entity 中）。
	row, err := g.DB().GetOne(ctx, "SELECT before_data, after_data FROM sys_log WHERE id = ?", record[dao.SysLog.Columns().Id].String())
	if err != nil || row["before_data"].String() != `{"name":"旧"}` || row["after_data"].String() != `{"name":"新"}` {
		t.Fatalf("before/after 快照不正确: %v %v", row.Map(), err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	Write(canceled, Entry{Path: "test.audit.canceled", Label: "写失败"})
}
