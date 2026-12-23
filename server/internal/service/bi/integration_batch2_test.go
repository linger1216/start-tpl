package bi

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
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

// countShareRows 统计目标下的 bi_share 物理行数(硬删后应为 0)。
func countShareRows(t *testing.T, targetID string) int {
	t.Helper()
	count, err := g.DB().Model("bi_share").Where("target_id", targetID).Count()
	if err != nil {
		t.Fatalf("统计分享行数: %v", err)
	}
	return count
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

// assertBiResourceKind 校验合并表 bi_resource 中指定资源的 kind。
func assertBiResourceKind(t *testing.T, ctx context.Context, id, wantKind string) {
	t.Helper()
	record, err := g.DB().Model("bi_resource").Ctx(ctx).Where("id", id).Fields("kind").One()
	if err != nil {
		t.Fatalf("读取 bi_resource[%s] 失败: %v", id, err)
	}
	if record.IsEmpty() {
		t.Fatalf("bi_resource 中应存在资源行: %s", id)
	}
	if got := recordString(record, "kind"); got != wantKind {
		t.Fatalf("bi_resource.kind 不符: id=%s got=%q want=%q", id, got, wantKind)
	}
}

func TestBiResourceMergeSchemaAndKinds(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	for _, name := range []string{"bi_group_mapping", "bi_filter", "bi_metric", "bi_sheet", "bi_report"} {
		count, err := g.DB().GetValue(ctx,
			"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = database() AND table_name = ?", name)
		if err != nil {
			t.Fatalf("检查旧表 %s: %v", name, err)
		}
		if count.Int() != 0 {
			t.Fatalf("旧表 %s 应已合并删除", name)
		}
	}
	mergedCount, err := g.DB().GetValue(ctx,
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = database() AND table_name = 'bi_resource'")
	if err != nil || mergedCount.Int() != 1 {
		t.Fatalf("bi_resource 表应存在: count=%d err=%v", mergedCount.Int(), err)
	}

	actor := Actor{ID: ids.New()}
	stamp := ids.New()

	source, err := CreateDataSource(ctx, actor, DataSourceInput{
		Name: "合并表测试数据源-" + stamp, SourceType: "mysql",
		Connection: bi.Connection{Host: "127.0.0.1", Port: 3306, Database: "demo", Username: "root"},
	})
	if err != nil {
		t.Fatalf("创建数据源: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_data_source").Where("id", source.ID).Unscoped().Delete()
	})

	mapping, err := CreateGroupMapping(ctx, actor, GroupMappingInput{
		Name: "合并表映射-" + stamp, Config: []bi.GroupMappingRow{{Source: "a", Target: "A"}},
	})
	if err != nil {
		t.Fatalf("创建分组映射: %v", err)
	}
	cleanupBiRow(t, "bi_resource", mapping.ID)

	filter, err := CreateFilter(ctx, actor, FilterInput{
		Name:   "合并表筛选-" + stamp,
		Config: bi.FilterConfig{DataSourceID: source.ID, MainTableName: "t", Joins: []bi.FilterJoin{}},
	})
	if err != nil {
		t.Fatalf("创建筛选条件: %v", err)
	}
	cleanupBiRow(t, "bi_resource", filter.ID)

	metric, err := CreateMetric(ctx, actor, MetricInput{
		Name: "合并表指标-" + stamp,
		Config: bi.MetricConfig{
			DataSourceID:    source.ID,
			MainTableName:   "t",
			SearchTimeField: "created_at",
			Groups:          []bi.MetricGroup{},
			Aggregation:     []bi.Aggregation{{Type: bi.AggregationCount}},
		},
	})
	if err != nil {
		t.Fatalf("创建指标: %v", err)
	}
	cleanupBiRow(t, "bi_resource", metric.ID)

	sheet, err := CreateSheet(ctx, actor, SheetInput{
		Name: "合并表报表-" + stamp, Config: sampleSheetConfig(),
	})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", sheet.ID)

	report, err := CreateReport(ctx, actor, ReportInput{
		Name: "合并表报告-" + stamp, Config: bi.ReportConfig{Canvas: "grid"},
	})
	if err != nil {
		t.Fatalf("创建报告: %v", err)
	}
	cleanupBiRow(t, "bi_resource", report.ID)

	assertBiResourceKind(t, ctx, mapping.ID, "group_mapping")
	assertBiResourceKind(t, ctx, filter.ID, "filter")
	assertBiResourceKind(t, ctx, metric.ID, "metric")
	assertBiResourceKind(t, ctx, sheet.ID, "sheet")
	assertBiResourceKind(t, ctx, report.ID, "report")

	// 跨 kind 同表不能互相读取/删除。
	if _, err = GetMetric(ctx, actor, sheet.ID); err == nil {
		t.Fatal("用报表 ID 读取指标应返回不存在")
	}
	if err = RemoveSheet(ctx, actor, mapping.ID); err == nil {
		t.Fatal("用分组映射 ID 删除报表应返回不存在")
	}
	if _, err = GetReport(ctx, actor, metric.ID); err == nil {
		t.Fatal("用指标 ID 读取报告应返回不存在")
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
	cleanupBiRow(t, "bi_resource", created.ID)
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
	cleanupBiRow(t, "bi_resource", created.ID)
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
	cleanupBiRow(t, "bi_resource", cloned.ID)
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
	cleanupBiRow(t, "bi_resource", sheet.ID)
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
	granteeItems, err = ListShareGrantees(ctx, owner, bi.TargetTypeSheet, sheet.ID)
	if err != nil || len(granteeItems) != 2 {
		t.Fatalf("转发后直接接收人列表仍应只含直接分享: %+v %v", granteeItems, err)
	}

	removed, err := RevokeShare(ctx, owner, share.ID)
	if err != nil || removed != 2 {
		t.Fatalf("撤销应连带硬删子分享: removed=%d err=%v", removed, err)
	}
	remaining, err := g.DB().Model("bi_share").WhereIn("id", []string{share.ID, forwarded[0].ID}).Count()
	if err != nil || remaining != 0 {
		t.Fatalf("撤销后根分享与子分享的物理行应被删除: remaining=%d err=%v", remaining, err)
	}
	if _, err = GetSheet(ctx, recipient, sheet.ID); err == nil {
		t.Fatal("撤销后接收人不应再可见")
	}
	if _, err = GetSheet(ctx, third, sheet.ID); err == nil {
		t.Fatal("撤销后转发接收人不应再可见")
	}
	if _, err = RevokeShare(ctx, owner, share.ID); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("重复撤销应返回 404: %v", err)
	}

	if _, err = RevokeShareGrant(ctx, owner, bi.TargetTypeSheet, sheet.ID, recipient2.ID); err != nil {
		t.Fatalf("按目标+接收人撤销失败: %v", err)
	}
	if countShareRows(t, sheet.ID) != 0 {
		t.Fatal("revoke-grant 后该目标的分享物理行应全部删除")
	}
	if _, err = GetSheet(ctx, recipient2, sheet.ID); err == nil {
		t.Fatal("revoke-grant 后接收人不应再可见")
	}
}

func TestShareTreeRevokeChainBranchesAndIsolation(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	memberB := Actor{ID: ids.New()}
	memberC := Actor{ID: ids.New()}
	memberD := Actor{ID: ids.New()}
	memberE := Actor{ID: ids.New()}
	survivor := Actor{ID: ids.New()}

	sheet, err := CreateSheet(ctx, owner, SheetInput{Name: "分享树测试报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	otherSheet, err := CreateSheet(ctx, owner, SheetInput{Name: "分享树隔离报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建隔离报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", sheet.ID)
	cleanupBiRow(t, "bi_resource", otherSheet.ID)
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_share").WhereIn("target_id", []string{sheet.ID, otherSheet.ID}).Unscoped().Delete()
	})

	createShare := func(actor Actor, targetID string, toUserID, parentShareID string) Share {
		t.Helper()
		items, createErr := CreateShares(ctx, actor, ShareInput{
			TargetType:    bi.TargetTypeSheet,
			TargetID:      targetID,
			ToUserIDs:     []string{toUserID},
			Permission:    "ALLOW",
			ParentShareID: parentShareID,
		})
		if createErr != nil || len(items) != 1 {
			t.Fatalf("创建分享失败 actor=%s to=%s: %+v %v", actor.ID, toUserID, items, createErr)
		}
		return items[0]
	}

	root := createShare(owner, sheet.ID, memberB.ID, "")
	child := createShare(memberB, sheet.ID, memberC.ID, root.ID)
	grandchild := createShare(memberC, sheet.ID, memberD.ID, child.ID)
	branch := createShare(memberB, sheet.ID, memberE.ID, root.ID)
	otherRoot := createShare(owner, sheet.ID, survivor.ID, "")
	otherTarget := createShare(owner, otherSheet.ID, memberC.ID, "")
	otherForward := createShare(memberC, otherSheet.ID, memberB.ID, otherTarget.ID)

	removed, err := RevokeShare(ctx, owner, root.ID)
	if err != nil || removed != 4 {
		t.Fatalf("撤销根应删除根+子+孙+分支共 4 条: removed=%d err=%v", removed, err)
	}
	remaining, err := g.DB().Model("bi_share").
		WhereIn("id", []string{root.ID, child.ID, grandchild.ID, branch.ID}).Count()
	if err != nil || remaining != 0 {
		t.Fatalf("撤销后整棵分享树物理行应清空: remaining=%d err=%v", remaining, err)
	}
	kept, err := g.DB().Model("bi_share").
		WhereIn("id", []string{otherRoot.ID, otherTarget.ID, otherForward.ID}).Count()
	if err != nil || kept != 3 {
		t.Fatalf("其它根与其它目标的分享不应受影响: kept=%d err=%v", kept, err)
	}
	for _, actor := range []Actor{memberB, memberC, memberD, memberE} {
		if _, getErr := GetSheet(ctx, actor, sheet.ID); getErr == nil {
			t.Fatalf("撤销根后原接收人不应再可见: %s", actor.ID)
		}
	}
	if _, err = GetSheet(ctx, survivor, sheet.ID); err != nil {
		t.Fatalf("同目标另一根分享的接收人应仍可见: %v", err)
	}
	if _, err = GetSheet(ctx, memberC, otherSheet.ID); err != nil {
		t.Fatalf("其它目标的分享接收人应仍可见: %v", err)
	}

	removed, err = RevokeShareGrant(ctx, owner, bi.TargetTypeSheet, otherSheet.ID, memberC.ID)
	if err != nil || removed != 2 {
		t.Fatalf("按授权撤销应连带删除转发子链共 2 条: removed=%d err=%v", removed, err)
	}
	if countShareRows(t, otherSheet.ID) != 0 {
		t.Fatal("按授权撤销后其它目标的分享物理行应全部删除")
	}
	if kept, err = g.DB().Model("bi_share").Where("id", otherRoot.ID).Count(); err != nil || kept != 1 {
		t.Fatalf("按授权撤销不应影响其它目标的分享: kept=%d err=%v", kept, err)
	}
	if _, err = GetSheet(ctx, survivor, sheet.ID); err != nil {
		t.Fatalf("按授权撤销后原报表的其它根分享应仍可见: %v", err)
	}
	if _, err = RevokeShare(ctx, owner, root.ID); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("重复撤销已删除根应返回 404: %v", err)
	}
}

func TestShareUniqueConstraintAndConcurrentCreate(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	recipient := Actor{ID: ids.New()}
	sheet, err := CreateSheet(ctx, owner, SheetInput{Name: "并发分享测试报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", sheet.ID)
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_share").Where("target_id", sheet.ID).Unscoped().Delete()
	})

	// 并发创建同一授权:预先检查可能同时通过,唯一键 + INSERT IGNORE 保证只落一条。
	results := make([][]Share, 2)
	errs := make([]error, 2)
	var wait sync.WaitGroup
	for index := 0; index < 2; index++ {
		wait.Add(1)
		go func(slot int) {
			defer wait.Done()
			results[slot], errs[slot] = CreateShares(ctx, owner, ShareInput{
				TargetType: bi.TargetTypeSheet,
				TargetID:   sheet.ID,
				ToUserIDs:  []string{recipient.ID},
				Permission: "ALLOW",
			})
		}(index)
	}
	wait.Wait()
	createdTotal := 0
	for index := range results {
		if errs[index] != nil {
			t.Fatalf("并发创建分享[%d]不应报错: %v", index, errs[index])
		}
		createdTotal += len(results[index])
	}
	if createdTotal != 1 {
		t.Fatalf("并发重复分享应只创建一条: createdTotal=%d results=%+v", createdTotal, results)
	}
	if count := countShareRows(t, sheet.ID); count != 1 {
		t.Fatalf("并发重复分享后 DB 应只有一条记录: count=%d", count)
	}

	// 唯一键本身:同键第二次普通插入必须失败;to_user_id 为 NULL 的链接分享不冲突。
	linkTargetID := ids.New()
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_share").Where("target_id", linkTargetID).Unscoped().Delete()
	})
	baseData := g.Map{
		"target_type":     bi.TargetTypeSheet,
		"target_id":       linkTargetID,
		"from_user_id":    owner.ID,
		"to_user_id":      recipient.ID,
		"permission":      "ALLOW",
		"parent_share_id": nil,
		"status":          1,
		"created_by":      owner.ID,
		"updated_by":      owner.ID,
	}
	firstData := g.Map{}
	for key, value := range baseData {
		firstData[key] = value
	}
	firstData["id"] = ids.New()
	if _, err = g.DB().Model("bi_share").Data(firstData).Insert(); err != nil {
		t.Fatalf("首次插入分享应成功: %v", err)
	}
	duplicateData := g.Map{}
	for key, value := range baseData {
		duplicateData[key] = value
	}
	duplicateData["id"] = ids.New()
	if _, err = g.DB().Model("bi_share").Data(duplicateData).Insert(); err == nil {
		t.Fatal("同键重复插入应被唯一键拒绝")
	}

	for index := 0; index < 2; index++ {
		linkData := g.Map{}
		for key, value := range baseData {
			linkData[key] = value
		}
		linkData["id"] = ids.New()
		linkData["to_user_id"] = nil
		if _, err = g.DB().Model("bi_share").Data(linkData).Insert(); err != nil {
			t.Fatalf("链接分享(to_user_id=NULL)第 %d 条不应被唯一键限制: %v", index+1, err)
		}
	}
}

func TestShareBatchCreateOrderAndNotifyActualNew(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	recipients := make([]Actor, 4)
	for index := range recipients {
		recipients[index] = Actor{ID: ids.New()}
		userID := recipients[index].ID
		if _, err := g.DB().Model("sys_user").Data(g.Map{
			"id": userID, "name": "批量分享接收人-" + userID,
			"email": "bi-batch-" + userID + "@example.com", "status": 1,
		}).Insert(); err != nil {
			t.Fatalf("创建批量分享接收人: %v", err)
		}
		t.Cleanup(func() {
			_, _ = g.DB().Model("sys_user").Where("id", userID).Unscoped().Delete()
		})
	}

	sheet, err := CreateSheet(ctx, owner, SheetInput{Name: "批量分享测试报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", sheet.ID)
	t.Cleanup(func() {
		notificationIDs := make([]string, 0)
		records, _ := g.DB().Model("sys_notification").
			Where("source_type", "bi_share").Where("source_id", sheet.ID).Fields("id").All()
		for _, record := range records {
			notificationIDs = append(notificationIDs, recordString(record, "id"))
		}
		if len(notificationIDs) > 0 {
			_, _ = g.DB().Model("sys_notification_delivery").WhereIn("notification_id", notificationIDs).Unscoped().Delete()
			_, _ = g.DB().Model("sys_notification").WhereIn("id", notificationIDs).Unscoped().Delete()
		}
		_, _ = g.DB().Model("bi_share").Where("target_id", sheet.ID).Unscoped().Delete()
	})

	created, err := CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet,
		TargetID:   sheet.ID,
		ToUserIDs:  []string{recipients[2].ID, owner.ID, recipients[0].ID, recipients[1].ID, recipients[0].ID},
		Permission: "ALLOW",
	})
	if err != nil || len(created) != 3 {
		t.Fatalf("批量分享应去重并排除自己创建 3 条: %+v %v", created, err)
	}
	wantOrder := []string{recipients[2].ID, recipients[0].ID, recipients[1].ID}
	for index, item := range created {
		if item.ToUser == nil || item.ToUser.ID != wantOrder[index] {
			t.Fatalf("批量分享返回顺序应与输入顺序一致: index=%d got=%+v want=%s", index, item.ToUser, wantOrder[index])
		}
	}

	second, err := CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet,
		TargetID:   sheet.ID,
		ToUserIDs:  []string{recipients[0].ID, recipients[3].ID, recipients[1].ID},
		Permission: "ALLOW",
	})
	if err != nil || len(second) != 1 || second[0].ToUser == nil || second[0].ToUser.ID != recipients[3].ID {
		t.Fatalf("混合已存在接收人时只应返回并插入新增的那条: %+v %v", second, err)
	}
	again, err := CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet,
		TargetID:   sheet.ID,
		ToUserIDs:  []string{recipients[0].ID, recipients[3].ID},
		Permission: "ALLOW",
	})
	if err != nil || len(again) != 0 {
		t.Fatalf("全部已存在时不应新增: %+v %v", again, err)
	}
	if count := countShareRows(t, sheet.ID); count != 4 {
		t.Fatalf("批量与重复创建后应共 4 条分享: count=%d", count)
	}

	notices, err := g.DB().Model("sys_notification").
		Where("source_type", "bi_share").Where("source_id", sheet.ID).Where("type", "bi.share").All()
	if err != nil || len(notices) != 2 {
		t.Fatalf("应只为两次实际新增分享各写 1 条通知: %+v %v", notices, err)
	}
	noticeIDs := make([]string, 0, len(notices))
	for _, notice := range notices {
		noticeIDs = append(noticeIDs, recordString(notice, "id"))
	}
	deliveries, err := g.DB().Model("sys_notification_delivery").
		WhereIn("notification_id", noticeIDs).Fields("notification_id", "recipient_id").All()
	if err != nil {
		t.Fatalf("查询分享通知投递: %v", err)
	}
	recipientCounts := map[string]int{}
	noticeCounts := map[string]int{}
	for _, delivery := range deliveries {
		recipientCounts[recordString(delivery, "recipient_id")]++
		noticeCounts[recordString(delivery, "notification_id")]++
	}
	if len(deliveries) != 4 {
		t.Fatalf("通知投递应只覆盖实际新增的 4 位接收人: deliveries=%d counts=%v", len(deliveries), recipientCounts)
	}
	for _, recipient := range recipients {
		if recipientCounts[recipient.ID] != 1 {
			t.Fatalf("每位实际新增接收人应只通知 1 次: recipient=%s counts=%v", recipient.ID, recipientCounts)
		}
	}
	perNoticeCounts := make([]int, 0, len(noticeCounts))
	for _, count := range noticeCounts {
		perNoticeCounts = append(perNoticeCounts, count)
	}
	if len(perNoticeCounts) != 2 || !((perNoticeCounts[0] == 3 && perNoticeCounts[1] == 1) || (perNoticeCounts[0] == 1 && perNoticeCounts[1] == 3)) {
		t.Fatalf("两次通知应分别投递 3 人和仅新增的 1 人: %v", perNoticeCounts)
	}
}

func TestShareInvalidatedOnResourceRemoval(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	recipient := Actor{ID: ids.New()}
	sheet, err := CreateSheet(ctx, owner, SheetInput{Name: "删除失效测试报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", sheet.ID)
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_share").Where("target_id", sheet.ID).Unscoped().Delete()
	})

	if _, err = CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, ToUserIDs: []string{recipient.ID}, Permission: "ALLOW",
	}); err != nil {
		t.Fatalf("创建分享: %v", err)
	}
	if _, err = GetSheet(ctx, recipient, sheet.ID); err != nil {
		t.Fatalf("分享后接收人应可见: %v", err)
	}
	if err = RemoveSheet(ctx, owner, sheet.ID); err != nil {
		t.Fatalf("删除报表: %v", err)
	}
	if count := countShareRows(t, sheet.ID); count != 0 {
		t.Fatalf("资源删除后分享物理行应被清理: count=%d", count)
	}
	if _, err = GetSheet(ctx, recipient, sheet.ID); err == nil {
		t.Fatal("资源删除后接收人不应再可见")
	}
}

func TestCommentLifecycle(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	other := Actor{ID: ids.New()}
	mentioned := ids.New()
	silent := ids.New()
	if _, err := g.DB().Model("sys_user").Data(g.Map{
		"id": mentioned, "name": "被提及人", "email": "bi-mention-" + mentioned + "@example.com", "status": 1,
	}).Insert(); err != nil {
		t.Fatalf("创建被提及用户: %v", err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Model("sys_user").Where("id", mentioned).Unscoped().Delete()
	})

	sheet, err := CreateSheet(ctx, owner, SheetInput{Name: "评论测试报表-" + ids.New(), Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", sheet.ID)
	t.Cleanup(func() {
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
		TargetType: bi.TargetTypeSheet, TargetID: sheet.ID, Content: "根评论",
		Mentions: []string{" " + mentioned + " ", "", mentioned, silent},
	})
	if err != nil {
		t.Fatalf("创建根评论: %v", err)
	}
	if root.User.ID != owner.ID || len(root.Mentions) != 2 ||
		root.Mentions[0].UserID != mentioned || root.Mentions[1].UserID != silent ||
		root.Mentions[0].ID != root.ID+":"+mentioned {
		t.Fatalf("根评论结果不符(应去重去空并保留顺序): %+v", root)
	}
	rootRecord, err := g.DB().Model("bi_comment").Where("id", root.ID).Fields("mentions_json").One()
	if err != nil {
		t.Fatalf("读取评论提及列: %v", err)
	}
	var storedMentions []string
	if err = json.Unmarshal([]byte(recordString(rootRecord, "mentions_json")), &storedMentions); err != nil {
		t.Fatalf("mentions_json 应为合法 JSON 数组: %v", err)
	}
	if len(storedMentions) != 2 || storedMentions[0] != mentioned || storedMentions[1] != silent {
		t.Fatalf("mentions_json 写入不符: got=%v", storedMentions)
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
		items[0].Replies[0].ID != reply.ID || len(items[0].Mentions) != 2 {
		t.Fatalf("评论树不符: %+v", items)
	}
	if items[0].Mentions[0].UserID != mentioned || items[0].Mentions[1].UserID != silent ||
		items[0].Mentions[0].User.Name != "被提及人" || items[0].Mentions[0].ID != root.ID+":"+mentioned {
		t.Fatalf("评论列表提及用户信息/顺序不符: %+v", items[0].Mentions)
	}
	if items[0].Replies[0].Mentions == nil || len(items[0].Replies[0].Mentions) != 0 {
		t.Fatalf("无提及回复的 mentions 应为空数组: %+v", items[0].Replies[0].Mentions)
	}
	mentionTableCount, err := g.DB().GetValue(ctx,
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = database() AND table_name = 'bi_comment_mention'")
	if err != nil {
		t.Fatalf("检查提及表是否移除: %v", err)
	}
	if mentionTableCount.Int() != 0 {
		t.Fatalf("bi_comment_mention 表应已移除,实际仍存在")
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
	cleanupBiRow(t, "bi_resource", sheet.ID)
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
