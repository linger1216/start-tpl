package bi

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

func cleanupBiRow(t *testing.T, table, id string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = g.DB().Model(table).Where("id", id).Unscoped().Delete()
	})
}

func sampleSheetConfig() bi.SheetConfig {
	return bi.SheetConfig{
		Columns: []bi.SheetColumnConfig{
			{ID: "col-1", Label: "分组", Mode: "group", Data: map[string]any{}},
			{ID: "col-2", Label: "销售额", Mode: "metric", Data: map[string]any{"id": "metric-1", "variant": "current"}},
		},
		Total: bi.SheetTotalConfig{
			Enabled:    true,
			Strategies: map[string]string{"current": "SUM", "yoy": "NONE"},
		},
		Appearance: map[string]any{},
	}
}

func TestSheetCRUDRoundTrip(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	actor := Actor{ID: ids.New()}
	name := "集成测试报表-" + ids.New()

	created, err := CreateSheet(ctx, actor, SheetInput{
		Name:        name,
		Description: "说明",
		Config:      sampleSheetConfig(),
	})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_sheet", created.ID)
	if created.Name != name || len(created.Config.Columns) != 2 || !created.CanManage || created.CreatedAt == nil {
		t.Fatalf("创建结果不符: %+v", created)
	}

	items, total, err := ListSheets(ctx, actor, ListFilter{Page: 1, PageSize: 10, Keyword: name, Scope: bi.ScopeOwned})
	if err != nil {
		t.Fatalf("报表列表: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != created.ID {
		t.Fatalf("报表列表结果不符: total=%d items=%+v", total, items)
	}

	other := Actor{ID: ids.New()}
	if _, err = GetSheet(ctx, other, created.ID); err == nil {
		t.Fatal("私有报表不应被其他用户看到")
	}

	updatedName := name + "-改"
	updated, err := UpdateSheet(ctx, actor, created.ID, SheetInput{
		Name:   updatedName,
		Config: sampleSheetConfig(),
		Share:  1,
	})
	if err != nil {
		t.Fatalf("更新报表: %v", err)
	}
	if updated.Name != updatedName || updated.Share != 1 {
		t.Fatalf("更新结果不符: %+v", updated)
	}
	shared, err := GetSheet(ctx, other, created.ID)
	if err != nil || shared.CanManage {
		t.Fatalf("共享报表应可见但不可管理: %+v %v", shared, err)
	}
	if _, err = UpdateSheet(ctx, other, created.ID, SheetInput{Name: updatedName, Config: sampleSheetConfig()}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建者修改应返回 403: %v", err)
	}
	if err = RemoveSheet(ctx, actor, created.ID); err != nil {
		t.Fatalf("删除报表: %v", err)
	}
	if _, err = GetSheet(ctx, actor, created.ID); err == nil {
		t.Fatal("软删后不应再查到")
	}
}

func TestReportCRUDAndClone(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	actor := Actor{ID: ids.New()}
	name := "集成测试报告-" + ids.New()
	config := bi.ReportConfig{
		Components: []map[string]any{{"id": "c1", "type": "title", "x": 0, "y": 0, "w": 8, "h": 4}},
		Canvas:     "grid",
		Width:      794,
		Height:     1123,
	}
	created, err := CreateReport(ctx, actor, ReportInput{Name: name, Config: config})
	if err != nil {
		t.Fatalf("创建报告: %v", err)
	}
	cleanupBiRow(t, "bi_report", created.ID)
	if created.Name != name || len(created.Config.Components) != 1 || !created.CanManage {
		t.Fatalf("创建结果不符: %+v", created)
	}
	updatedName := name + "-改"
	updated, err := UpdateReport(ctx, actor, created.ID, ReportInput{Name: updatedName, Config: config, Share: 1})
	if err != nil {
		t.Fatalf("更新报告: %v", err)
	}
	if updated.Name != updatedName || updated.Share != 1 {
		t.Fatalf("更新结果不符: %+v", updated)
	}
	cloned, err := CloneReport(ctx, actor, created.ID)
	if err != nil {
		t.Fatalf("复制报告: %v", err)
	}
	cleanupBiRow(t, "bi_report", cloned.ID)
	if cloned.ID == created.ID || cloned.Name != updatedName+"-复制" || cloned.Share != 0 || cloned.CreatedBy != actor.ID {
		t.Fatalf("复制结果不符: %+v", cloned)
	}
	other := Actor{ID: ids.New()}
	if _, err = GetReport(ctx, other, created.ID); err != nil {
		t.Fatalf("共享后其他用户应可见: %v", err)
	}
	if _, err = CloneReport(ctx, other, created.ID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建者复制应返回 403: %v", err)
	}
	if err = RemoveReport(ctx, actor, created.ID); err != nil {
		t.Fatalf("删除报告: %v", err)
	}
	if _, err = GetReport(ctx, actor, created.ID); err == nil {
		t.Fatal("软删后不应再查到")
	}
}

func TestShareLifecycleAndVisibility(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	recipient := Actor{ID: ids.New()}
	third := Actor{ID: ids.New()}
	recipient2 := Actor{ID: ids.New()}

	sheet, err := CreateSheet(ctx, owner, SheetInput{Name: "分享测试报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_sheet", sheet.ID)
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_share").Where("target_id", sheet.ID).Unscoped().Delete()
	})

	created, err := CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet,
		TargetID:   sheet.ID,
		ToUserIDs:  []string{recipient.ID, recipient.ID, owner.ID},
		Permission: "ALLOW",
	})
	if err != nil {
		t.Fatalf("创建分享: %v", err)
	}
	if len(created) != 1 {
		t.Fatalf("应只创建一条去重后的分享: %+v", created)
	}
	share := created[0]
	if share.TargetName != sheet.Name || share.ToUser == nil || share.ToUser.ID != recipient.ID ||
		share.FromUser == nil || share.FromUser.ID != owner.ID || share.Permission != "ALLOW" {
		t.Fatalf("分享行不符: %+v", share)
	}

	if again, err := CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, ToUserIDs: []string{recipient.ID}, Permission: "ALLOW",
	}); err != nil || len(again) != 0 {
		t.Fatalf("重复分享应跳过: %+v %v", again, err)
	}

	fromItems, err := ListShares(ctx, owner, "from")
	if err != nil || len(fromItems) != 1 || fromItems[0].ID != share.ID {
		t.Fatalf("我发出的分享列表不符: %+v %v", fromItems, err)
	}
	toItems, err := ListShares(ctx, recipient, "to")
	if err != nil || len(toItems) != 1 || toItems[0].ID != share.ID {
		t.Fatalf("我收到的分享列表不符: %+v %v", toItems, err)
	}
	visible, err := GetSheet(ctx, recipient, sheet.ID)
	if err != nil || visible.CanManage {
		t.Fatalf("收到分享后应可见: %+v %v", visible, err)
	}

	if _, err = CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, ToUserIDs: []string{recipient2.ID}, Permission: "ALLOW",
	}); err != nil {
		t.Fatalf("准备二次分享: %v", err)
	}
	granteeItems, err := ListShareGrantees(ctx, owner, bi.TargetTypeSheet, sheet.ID)
	if err != nil || len(granteeItems) != 2 {
		t.Fatalf("直接接收人列表不符: %+v %v", granteeItems, err)
	}
	if _, err = ListShareGrantees(ctx, third, bi.TargetTypeSheet, sheet.ID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非 owner 查看接收人应返回 403: %v", err)
	}

	forwarded, err := CreateShares(ctx, recipient, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, ToUserIDs: []string{third.ID},
		Permission: "ALLOW", ParentShareID: share.ID,
	})
	if err != nil || len(forwarded) != 1 || forwarded[0].ParentShareID != share.ID {
		t.Fatalf("转发分享失败: %+v %v", forwarded, err)
	}
	fromItems, err = ListShares(ctx, owner, "from")
	if err != nil {
		t.Fatalf("再次查询我发出的分享: %v", err)
	}
	rootChildCount := -1
	for _, item := range fromItems {
		if item.ID == share.ID {
			rootChildCount = item.ChildCount
		}
	}
	if rootChildCount != 1 {
		t.Fatalf("子分享计数不符: %d %+v", rootChildCount, fromItems)
	}

	removed, err := RevokeShare(ctx, owner, share.ID)
	if err != nil || removed != 2 {
		t.Fatalf("撤销应连带失效子分享: removed=%d err=%v", removed, err)
	}
	if _, err = GetSheet(ctx, recipient, sheet.ID); err == nil {
		t.Fatal("撤销后接收人不应再可见")
	}
	if _, err = GetSheet(ctx, third, sheet.ID); err == nil {
		t.Fatal("撤销后转发接收人不应再可见")
	}
	if _, err = RevokeShare(ctx, owner, share.ID); err == nil {
		t.Fatal("重复撤销应报不存在")
	}

	if _, err = RevokeShareGrant(ctx, owner, bi.TargetTypeSheet, sheet.ID, recipient2.ID); err != nil {
		t.Fatalf("按目标+接收人撤销失败: %v", err)
	}
	if _, err = GetSheet(ctx, recipient2, sheet.ID); err == nil {
		t.Fatal("revoke-grant 后接收人不应再可见")
	}
}

func TestCommentLifecycle(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	other := Actor{ID: ids.New()}
	mentioned := ids.New()

	sheet, err := CreateSheet(ctx, owner, SheetInput{Name: "评论测试报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_sheet", sheet.ID)
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_comment_mention").Where("comment_id IN (SELECT id FROM bi_comment WHERE target_id = ?)", sheet.ID).Unscoped().Delete()
		_, _ = g.DB().Model("bi_comment").Where("target_id", sheet.ID).Unscoped().Delete()
		_, _ = g.DB().Model("bi_share").Where("target_id", sheet.ID).Unscoped().Delete()
	})
	if _, err = CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, ToUserIDs: []string{other.ID}, Permission: "ALLOW",
	}); err != nil {
		t.Fatalf("分享报表给评论者: %v", err)
	}
	if _, err = CreateComment(ctx, owner, CommentInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, Content: "   ",
	}); err == nil {
		t.Fatal("空评论应报错")
	}

	root, err := CreateComment(ctx, owner, CommentInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, Content: "根评论", Mentions: []string{mentioned, mentioned},
	})
	if err != nil {
		t.Fatalf("创建根评论: %v", err)
	}
	if root.User.ID != owner.ID || len(root.Mentions) != 1 || root.Mentions[0].UserID != mentioned {
		t.Fatalf("根评论结果不符: %+v", root)
	}
	reply, err := CreateComment(ctx, other, CommentInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, Content: "回复", ParentID: root.ID,
	})
	if err != nil {
		t.Fatalf("创建回复: %v", err)
	}
	if reply.ParentID != root.ID || reply.User.ID != other.ID {
		t.Fatalf("回复结果不符: %+v", reply)
	}

	items, err := ListComments(ctx, owner, bi.TargetTypeSheet, sheet.ID)
	if err != nil {
		t.Fatalf("评论列表: %v", err)
	}
	if len(items) != 1 || items[0].ID != root.ID || len(items[0].Replies) != 1 ||
		items[0].Replies[0].ID != reply.ID || len(items[0].Mentions) != 1 {
		t.Fatalf("评论树不符: %+v", items)
	}

	if err = DeleteComment(ctx, other, root.ID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非作者删除根评论应返回 403: %v", err)
	}
	if err = DeleteComment(ctx, other, reply.ID); err != nil {
		t.Fatalf("作者删除回复: %v", err)
	}
	items, err = ListComments(ctx, owner, bi.TargetTypeSheet, sheet.ID)
	if err != nil || len(items) != 1 || len(items[0].Replies) != 0 {
		t.Fatalf("删除回复后列表不符: %+v %v", items, err)
	}
	if err = DeleteComment(ctx, owner, root.ID); err != nil {
		t.Fatalf("作者删除根评论: %v", err)
	}
	items, err = ListComments(ctx, owner, bi.TargetTypeSheet, sheet.ID)
	if err != nil || len(items) != 0 {
		t.Fatalf("删除根评论后列表应为空: %+v %v", items, err)
	}
}

func TestBiNotificationsOnShareAndComment(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	recipientID := ids.New()
	recipientEmail := "bi-notify-" + recipientID + "@example.com"
	if _, err := g.DB().Model("sys_user").Data(g.Map{
		"id": recipientID, "name": "通知接收人", "email": recipientEmail, "status": 1,
	}).Insert(); err != nil {
		t.Fatalf("创建通知接收人: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("sys_user").Where("id", recipientID).Unscoped().Delete()
	})

	sheet, err := CreateSheet(ctx, owner, SheetInput{Name: "通知测试报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_sheet", sheet.ID)
	commentID := ""
	t.Cleanup(func() {
		notificationIDs := make([]string, 0)
		records, _ := g.DB().Model("sys_notification").
			Where("(source_type = 'bi_share' AND source_id = ?) OR (source_type = 'bi_comment' AND source_id = ?)", sheet.ID, commentID).
			Fields("id").All()
		for _, record := range records {
			notificationIDs = append(notificationIDs, recordString(record, "id"))
		}
		if len(notificationIDs) > 0 {
			_, _ = g.DB().Model("sys_notification_delivery").WhereIn("notification_id", notificationIDs).Unscoped().Delete()
			_, _ = g.DB().Model("sys_notification").WhereIn("id", notificationIDs).Unscoped().Delete()
		}
		_, _ = g.DB().Model("bi_comment_mention").Where("comment_id", commentID).Unscoped().Delete()
		_, _ = g.DB().Model("bi_comment").Where("target_id", sheet.ID).Unscoped().Delete()
		_, _ = g.DB().Model("bi_share").Where("target_id", sheet.ID).Unscoped().Delete()
	})

	if _, err = CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, ToUserIDs: []string{recipientID}, Permission: "ALLOW",
	}); err != nil {
		t.Fatalf("创建分享: %v", err)
	}
	shareNotices, err := g.DB().Model("sys_notification").
		Where("source_type", "bi_share").
		Where("source_id", sheet.ID).
		Where("type", "bi.share").
		All()
	if err != nil || len(shareNotices) != 1 {
		t.Fatalf("分享通知应落库 1 条: %+v %v", shareNotices, err)
	}
	shareNotice := shareNotices[0]
	if !strings.Contains(recordString(shareNotice, "title"), sheet.Name) || recordString(shareNotice, "path") != "/bi/shares" {
		t.Fatalf("分享通知内容/路径不符: %+v", shareNotice)
	}
	deliveryCount, err := g.DB().Model("sys_notification_delivery").
		Where("notification_id", recordString(shareNotice, "id")).
		Where("recipient_id", recipientID).
		Where("channel", "in_app").
		Where("status", "sent").
		Count()
	if err != nil || deliveryCount != 1 {
		t.Fatalf("分享通知投递记录不符: count=%d err=%v", deliveryCount, err)
	}

	comment, err := CreateComment(ctx, owner, CommentInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, Content: "请看这里 @通知接收人", Mentions: []string{recipientID},
	})
	if err != nil {
		t.Fatalf("创建评论: %v", err)
	}
	commentID = comment.ID
	commentNotices, err := g.DB().Model("sys_notification").
		Where("source_type", "bi_comment").
		Where("source_id", comment.ID).
		Where("type", "bi.comment").
		All()
	if err != nil || len(commentNotices) != 1 {
		t.Fatalf("评论提及通知应落库 1 条: %+v %v", commentNotices, err)
	}
	commentNotice := commentNotices[0]
	if !strings.Contains(recordString(commentNotice, "title"), "提到了你") {
		t.Fatalf("评论提及通知标题不符: %+v", commentNotice)
	}
	commentDeliveryCount, err := g.DB().Model("sys_notification_delivery").
		Where("notification_id", recordString(commentNotice, "id")).
		Where("recipient_id", recipientID).
		Where("channel", "in_app").
		Where("status", "sent").
		Count()
	if err != nil || commentDeliveryCount != 1 {
		t.Fatalf("评论通知投递记录不符: count=%d err=%v", commentDeliveryCount, err)
	}
}
