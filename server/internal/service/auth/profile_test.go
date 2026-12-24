package auth_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/service/auth"
)

func TestUpdateProfileAvatar(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL，跳过头像更新测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := context.Background()
	email := "avatar-test-" + randomHex(4) + "@example.com"
	userID := randomHex(16)
	if _, err = dao.SysUser.Ctx(ctx).Data(map[string]any{
		"id": userID, "name": "头像测试", "email": email, "status": 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	token, _, err := session.CreateSessionWithTTL(ctx, userID, time.Hour, "127.0.0.1", "GoTest")
	if err != nil {
		t.Fatalf("创建会话: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().UserId, userID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})
	if err = auth.UpdateProfileAvatar(ctx, "bad-token", "https://example.com/a.png"); err == nil {
		t.Fatal("无效会话应报错")
	}
	if err = auth.UpdateProfileAvatar(ctx, token, "https://example.com/"+strings.Repeat("a", 520)+".png"); consts.CodeBadRequest.Code() != errCode(err) {
		t.Fatalf("超长地址应返回 400: %v", err)
	}
	if err = auth.UpdateProfileAvatar(ctx, token, "ftp://example.com/a.png"); errCode(err) != consts.CodeBadRequest.Code() {
		t.Fatalf("非法协议应返回 400: %v", err)
	}
	valid := "https://example.com/a.png"
	if err = auth.UpdateProfileAvatar(ctx, token, "  "+valid+"  "); err != nil {
		t.Fatalf("合法地址更新失败: %v", err)
	}
	row, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).One()
	if err != nil || row["image"].String() != valid {
		t.Fatalf("头像未落库: %v %v", row, err)
	}
	if err = auth.UpdateProfileAvatar(ctx, token, ""); err != nil {
		t.Fatalf("清空头像失败: %v", err)
	}
	row, err = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).One()
	if err != nil || row["image"].String() != "" {
		t.Fatalf("头像未清空: %v %v", row, err)
	}
}

func errCode(err error) int {
	if err == nil {
		return 0
	}
	return gerror.Code(err).Code()
}
