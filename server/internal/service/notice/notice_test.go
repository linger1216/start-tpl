package notice_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	noticesvc "stacktpl/server/internal/service/notice"
)

func TestNoticeLifecycle(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过通知集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "通知测试用户", Email: "notice-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("创建测试用户: %v", err)
	}
	t.Cleanup(func() {
		deliveryCols := dao.SysNotificationDelivery.Columns()
		_, _ = dao.SysNotificationDelivery.Ctx(ctx).Where(deliveryCols.RecipientId, userID).Unscoped().Delete()
		notificationCols := dao.SysNotification.Columns()
		_, _ = dao.SysNotification.Ctx(ctx).WhereLike(notificationCols.Title, "%"+suffix+"%").Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})

	title := "测试通知 " + suffix
	created, err := noticesvc.Create(ctx, userID, noticesvc.CreateInput{
		UserIDs: []string{userID}, Title: title, Body: "正文", Path: "/notices", Level: noticesvc.LevelInfo,
	})
	if err != nil || created != 1 {
		t.Fatalf("创建通知: created=%d err=%v", created, err)
	}
	result, err := noticesvc.List(ctx, userID, 10)
	if err != nil {
		t.Fatalf("通知列表: %v", err)
	}
	if result.Unread != 1 || len(result.Items) != 1 || result.Items[0].Title != title {
		t.Fatalf("通知列表不正确: %+v", result)
	}
	if err = noticesvc.MarkRead(ctx, userID, result.Items[0].Id); err != nil {
		t.Fatalf("标记已读: %v", err)
	}
	result, err = noticesvc.List(ctx, userID, 10)
	if err != nil || result.Unread != 0 || !result.Items[0].Read {
		t.Fatalf("已读状态不正确: %+v %v", result, err)
	}
	if updated, err := noticesvc.MarkAllRead(ctx, userID); err != nil || updated != 0 {
		t.Fatalf("全部已读: updated=%d err=%v", updated, err)
	}
	history, err := noticesvc.History(ctx, 200)
	if err != nil {
		t.Fatalf("投递记录: %v", err)
	}
	foundHistory := false
	for _, row := range history {
		if row.Title == title {
			foundHistory = true
			break
		}
	}
	if !foundHistory {
		t.Fatalf("投递记录缺少本次通知: %+v", history)
	}
}

func TestCreateRejectsMissingRecipient(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过通知集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	_, err = noticesvc.Create(ctx, "", noticesvc.CreateInput{
		UserIDs: []string{ids.New()}, Title: "不存在的人",
	})
	if err == nil {
		t.Fatal("不存在的收件人应失败")
	}
}
