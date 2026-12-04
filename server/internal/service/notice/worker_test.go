package notice

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

func TestDeliveryWorkerRetriesSMS(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过投递 worker 测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	notificationID := ids.New()
	deliveryID := ids.New()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	if _, err = dao.SysNotification.Ctx(ctx).Data(do.SysNotification{
		Id: notificationID, Type: "test", Title: "投递测试 " + suffix, Content: "正文",
		DedupeKey: notificationID, CreatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入通知: %v", err)
	}
	if _, err = dao.SysNotificationDelivery.Ctx(ctx).Data(do.SysNotificationDelivery{
		Id: deliveryID, NotificationId: notificationID, RecipientId: ids.New(),
		Channel: channelSMS, Target: "13800000000", Status: statusPending,
		NextAttemptAt: gtime.Now().Add(-time.Minute), CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入投递: %v", err)
	}
	t.Cleanup(func() {
		attemptCols := dao.SysNotificationAttempt.Columns()
		_, _ = dao.SysNotificationAttempt.Ctx(ctx).Where(attemptCols.DeliveryId, deliveryID).Unscoped().Delete()
		deliveryCols := dao.SysNotificationDelivery.Columns()
		_, _ = dao.SysNotificationDelivery.Ctx(ctx).Where(deliveryCols.Id, deliveryID).Unscoped().Delete()
		_, _ = dao.SysNotification.Ctx(ctx).Where(dao.SysNotification.Columns().Id, notificationID).Unscoped().Delete()
	})

	if err = processOne(ctx, deliveryID); err != nil {
		t.Fatalf("processOne: %v", err)
	}
	cols := dao.SysNotificationDelivery.Columns()
	record, err := dao.SysNotificationDelivery.Ctx(ctx).Where(cols.Id, deliveryID).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取投递: %v %v", record, err)
	}
	if record[cols.Status].String() != statusPending || record[cols.Attempts].Int() != 1 {
		t.Fatalf("失败后应待重试: %v", record.Map())
	}
	if record[cols.NextAttemptAt].IsNil() || !strings.Contains(record[cols.LastError].String(), "短信") {
		t.Fatalf("重试时间/错误不正确: %v", record)
	}
	attempts, err := Attempts(ctx, deliveryID)
	if err != nil || len(attempts) != 1 || attempts[0].Status != statusFailed || attempts[0].Provider == nil {
		t.Fatalf("尝试记录不正确: %+v %v", attempts, err)
	}

	// 用尽重试次数后应直接失败。
	if _, err = dao.SysNotificationDelivery.Ctx(ctx).Where(cols.Id, deliveryID).Data(g.Map{
		cols.Status: statusPending, cols.Attempts: maxDeliveries, cols.NextAttemptAt: gtime.Now().Add(-time.Minute),
		cols.LockToken: "", cols.LockedUntil: gdb.Raw("NULL"),
	}).Update(); err != nil {
		t.Fatalf("重置投递: %v", err)
	}
	if err = processOne(ctx, deliveryID); err != nil {
		t.Fatalf("processOne exhausted: %v", err)
	}
	record, _ = dao.SysNotificationDelivery.Ctx(ctx).Where(cols.Id, deliveryID).One()
	if record[cols.Status].String() != statusFailed {
		t.Fatalf("次数用尽应失败: %v", record)
	}
}

func TestCreateValidatesAndSanitizes(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过通知测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "通知校验", Email: "notice-check-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("创建用户: %v", err)
	}
	t.Cleanup(func() {
		deliveryCols := dao.SysNotificationDelivery.Columns()
		_, _ = dao.SysNotificationDelivery.Ctx(ctx).Where(deliveryCols.RecipientId, userID).Unscoped().Delete()
		notificationCols := dao.SysNotification.Columns()
		_, _ = dao.SysNotification.Ctx(ctx).WhereLike(notificationCols.Title, "%"+suffix+"%").Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})
	if _, err = Create(ctx, userID, CreateInput{UserIDs: []string{userID}, Title: "bad", Level: "oops"}); err == nil {
		t.Fatal("非法级别应拒绝")
	}
	title := "路径校验 " + suffix
	if _, err = Create(ctx, userID, CreateInput{
		UserIDs: []string{userID}, Title: title, Path: "javascript:alert(1)", Level: LevelInfo,
	}); err != nil {
		t.Fatalf("创建通知: %v", err)
	}
	record, err := dao.SysNotification.Ctx(ctx).Where(dao.SysNotification.Columns().Title, title).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取通知: %v %v", record, err)
	}
	if record[dao.SysNotification.Columns().Path].String() != "" {
		t.Fatalf("非法路径应被清空: %v", record)
	}
}

func TestSendExternalRejectsUnknownChannel(t *testing.T) {
	_, _, err := sendExternal(context.Background(), entity.SysNotificationDelivery{Channel: "bogus", Target: "x"}, entity.SysNotification{})
	if err == nil {
		t.Fatal("未知渠道应失败")
	}
}

func TestProcessDue(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过投递扫描测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	notificationID := ids.New()
	deliveryID := ids.New()
	if _, err = dao.SysNotification.Ctx(ctx).Data(do.SysNotification{
		Id: notificationID, Type: "test", Title: "扫描测试", DedupeKey: notificationID, CreatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入通知: %v", err)
	}
	if _, err = dao.SysNotificationDelivery.Ctx(ctx).Data(do.SysNotificationDelivery{
		Id: deliveryID, NotificationId: notificationID, RecipientId: ids.New(),
		Channel: channelSMS, Target: "13800000000", Status: statusPending,
		NextAttemptAt: gtime.Now().Add(-time.Minute), CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入投递: %v", err)
	}
	t.Cleanup(func() {
		attemptCols := dao.SysNotificationAttempt.Columns()
		_, _ = dao.SysNotificationAttempt.Ctx(ctx).Where(attemptCols.DeliveryId, deliveryID).Unscoped().Delete()
		deliveryCols := dao.SysNotificationDelivery.Columns()
		_, _ = dao.SysNotificationDelivery.Ctx(ctx).Where(deliveryCols.Id, deliveryID).Unscoped().Delete()
		_, _ = dao.SysNotification.Ctx(ctx).Where(dao.SysNotification.Columns().Id, notificationID).Unscoped().Delete()
	})
	ProcessDue(ctx)
	cols := dao.SysNotificationDelivery.Columns()
	record, err := dao.SysNotificationDelivery.Ctx(ctx).Where(cols.Id, deliveryID).One()
	if err != nil || record.IsEmpty() || record[cols.Attempts].Int() == 0 {
		t.Fatalf("到期投递应被处理: %v %v", record.Map(), err)
	}
}

func TestSendExternalCreatesPendingDelivery(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过通知发送测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	userID := ids.New()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "外部通知", Email: "ext-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("创建用户: %v", err)
	}
	t.Cleanup(func() {
		deliveryCols := dao.SysNotificationDelivery.Columns()
		_, _ = dao.SysNotificationDelivery.Ctx(ctx).Where(deliveryCols.RecipientId, userID).Unscoped().Delete()
		notificationCols := dao.SysNotification.Columns()
		_, _ = dao.SysNotification.Ctx(ctx).WhereLike(notificationCols.Title, "%"+suffix+"%").Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Id, userID).Unscoped().Delete()
	})
	id, created, err := Send(ctx, SendInput{
		Type: "test.external", Title: "外部通知 " + suffix, Content: "正文",
		Recipients: []Recipient{{UserID: userID, Channel: channelSMS, Target: "13800000000"}},
	})
	if err != nil || id == "" || created != 1 {
		t.Fatalf("Send: id=%s created=%d err=%v", id, created, err)
	}
	cols := dao.SysNotificationDelivery.Columns()
	record, err := dao.SysNotificationDelivery.Ctx(ctx).
		Where(cols.NotificationId, id).Where(cols.Channel, channelSMS).One()
	if err != nil || record.IsEmpty() || record[cols.Status].String() != statusPending {
		t.Fatalf("外部投递应为 pending: %v %v", record.Map(), err)
	}
	if record[cols.Target].String() != "13800000000" {
		t.Fatalf("投递目标不正确: %v", record)
	}
}
