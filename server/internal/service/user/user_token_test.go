package user_test

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/do"
	usersvc "stacktpl/server/internal/service/user"
)

// 外链令牌默认有效期约十年、超过 3650 天按上限封顶，停用账号禁止签发。
func TestIssueAccessTokenTTLAndDisabledGuard(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过外链令牌有效期集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	target, err := usersvc.Create(ctx, "外链用户", "token-"+randomHex(4)+"@example.com", "Passw0rd!123", "")
	if err != nil {
		t.Fatalf("创建用户: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().UserId, target.Id).Unscoped().Delete()
		_, _ = dao.SysAccount.Ctx(ctx).Where(dao.SysAccount.Columns().UserId, target.Id).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, target.Id).Unscoped().Delete()
	})

	_, expiresAt, err := usersvc.IssueAccessToken(ctx, target.Id, target.Id, true, 0)
	if err != nil || expiresAt == nil {
		t.Fatalf("默认外链签发失败: %v %v", expiresAt, err)
	}
	ttl := expiresAt.Sub(gtime.Now())
	if ttl < session.AccessTokenTTL-24*time.Hour || ttl > session.AccessTokenTTL+time.Hour {
		t.Fatalf("默认外链有效期应接近 AccessTokenTTL，得到 %v", ttl)
	}
	if _, expiresAt, err = usersvc.IssueAccessToken(ctx, target.Id, target.Id, true, 99999); err != nil || expiresAt == nil {
		t.Fatalf("封顶外链签发失败: %v %v", expiresAt, err)
	}
	ttl = expiresAt.Sub(gtime.Now())
	if ttl < 3649*24*time.Hour || ttl > 3651*24*time.Hour {
		t.Fatalf("超过 3650 天应封顶为 3650 天，得到 %v", ttl)
	}
	if _, err = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, target.Id).Data(do.SysUser{Status: 0}).Update(); err != nil {
		t.Fatalf("停用账号: %v", err)
	}
	if _, _, err = usersvc.IssueAccessToken(ctx, target.Id, target.Id, true, 1); gerror.Code(err).Code() != consts.CodeBadRequest.Code() || err.Error() != "账号已停用,不能签发外链" {
		t.Fatalf("停用账号应拒绝签发: %v", err)
	}
}
