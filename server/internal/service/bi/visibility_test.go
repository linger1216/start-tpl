package bi

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/bi"
)

func assertVisibilityCondition(t *testing.T, label, got string, gotArgs []any, want string, wantArgs []any) {
	t.Helper()
	if got != want {
		t.Fatalf("%s 条件不符:\n got: %s\nwant: %s", label, got, want)
	}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("%s 参数不符: got=%v want=%v", label, gotArgs, wantArgs)
	}
}

func TestVisibleResourceCondition(t *testing.T) {
	condition, args := visibleResourceCondition(Actor{ID: "u1", Admin: true}, metricKind)
	assertVisibilityCondition(t, "管理员", condition, args, "", nil)

	condition, args = visibleResourceCondition(Actor{ID: "u1"}, dataSourceKind)
	assertVisibilityCondition(t, "无分享目标类型", condition, args,
		"(created_by = ? OR share = 1)", []any{"u1"})
	if strings.Contains(condition, "EXISTS") || strings.Contains(condition, "bi_share") {
		t.Fatalf("无 targetType 资源不应追加 EXISTS: %q", condition)
	}

	condition, args = visibleResourceCondition(Actor{ID: "u1"}, metricKind)
	assertVisibilityCondition(t, "带分享目标类型", condition, args,
		"(created_by = ? OR share = 1 OR EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ? AND bi_share.target_id = bi_resource.id AND bi_resource.kind = ? AND bi_share.to_user_id = ? AND bi_share.permission = ?))",
		[]any{"u1", bi.TargetTypeMetric, "metric", "u1", "ALLOW"})
}

func TestShareExistsCondition(t *testing.T) {
	condition, args := shareExistsCondition(dataSourceKind, "bi_share.from_user_id = ?", "u1")
	assertVisibilityCondition(t, "无 targetType 分享存在性", condition, args, "1 = 0", nil)

	condition, args = shareExistsCondition(sheetKind, "bi_share.from_user_id = ?", "u1")
	assertVisibilityCondition(t, "我分享出去", condition, args,
		"EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ? AND bi_share.target_id = bi_resource.id AND bi_resource.kind = ? AND bi_share.from_user_id = ?)",
		[]any{bi.TargetTypeSheet, "sheet", "u1"})

	condition, args = shareExistsCondition(sheetKind, "bi_share.to_user_id = ? AND bi_share.permission = ?", "u1", shareGrantAllow)
	assertVisibilityCondition(t, "分享给我", condition, args,
		"EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ? AND bi_share.target_id = bi_resource.id AND bi_resource.kind = ? AND bi_share.to_user_id = ? AND bi_share.permission = ?)",
		[]any{bi.TargetTypeSheet, "sheet", "u1", "ALLOW"})
	if shareGrantAllow != "ALLOW" {
		t.Fatalf("放行权限常量必须为 ALLOW: %q", shareGrantAllow)
	}
}

func TestResourceScopeCondition(t *testing.T) {
	actor := Actor{ID: "u1"}

	condition, args := resourceScopeCondition(sheetKind, actor, bi.ScopeOwned)
	assertVisibilityCondition(t, "owned", condition, args, "created_by = ?", []any{"u1"})

	condition, args = resourceScopeCondition(sheetKind, actor, bi.ScopeSharedByMe)
	assertVisibilityCondition(t, "sharedByMe", condition, args,
		"EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ? AND bi_share.target_id = bi_resource.id AND bi_resource.kind = ? AND bi_share.from_user_id = ?)",
		[]any{bi.TargetTypeSheet, "sheet", "u1"})

	condition, args = resourceScopeCondition(sheetKind, actor, bi.ScopeSharedToMe)
	assertVisibilityCondition(t, "sharedToMe", condition, args,
		"EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ? AND bi_share.target_id = bi_resource.id AND bi_resource.kind = ? AND bi_share.to_user_id = ? AND bi_share.permission = ?)",
		[]any{bi.TargetTypeSheet, "sheet", "u1", "ALLOW"})

	condition, args = resourceScopeCondition(sheetKind, actor, bi.ScopeAll)
	assertVisibilityCondition(t, "all", condition, args,
		"(created_by = ? OR share = 1 OR EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ? AND bi_share.target_id = bi_resource.id AND bi_resource.kind = ? AND bi_share.to_user_id = ? AND bi_share.permission = ?))",
		[]any{"u1", bi.TargetTypeSheet, "sheet", "u1", "ALLOW"})

	condition, args = resourceScopeCondition(sheetKind, actor, "unknown-scope")
	assertVisibilityCondition(t, "未知 scope 回落 all", condition, args,
		"(created_by = ? OR share = 1 OR EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ? AND bi_share.target_id = bi_resource.id AND bi_resource.kind = ? AND bi_share.to_user_id = ? AND bi_share.permission = ?))",
		[]any{"u1", bi.TargetTypeSheet, "sheet", "u1", "ALLOW"})

	condition, args = resourceScopeCondition(sheetKind, Actor{ID: "u1", Admin: true}, bi.ScopeAll)
	assertVisibilityCondition(t, "管理员 all", condition, args, "", nil)

	condition, args = resourceScopeCondition(dataSourceKind, actor, bi.ScopeSharedByMe)
	assertVisibilityCondition(t, "无 targetType sharedByMe", condition, args, "1 = 0", nil)

	condition, args = resourceScopeCondition(dataSourceKind, actor, bi.ScopeSharedToMe)
	assertVisibilityCondition(t, "无 targetType sharedToMe", condition, args, "1 = 0", nil)

	condition, args = resourceScopeCondition(dataSourceKind, actor, bi.ScopeAll)
	assertVisibilityCondition(t, "无 targetType all", condition, args,
		"(created_by = ? OR share = 1)", []any{"u1"})
}

func TestCanManageResource(t *testing.T) {
	if !canManageResource(Actor{ID: "u1", Admin: true}, "other") {
		t.Fatal("管理员应可管理任何资源")
	}
	if !canManageResource(Actor{ID: "u1"}, "u1") {
		t.Fatal("创建者应可管理自己的资源")
	}
	if canManageResource(Actor{ID: "u1"}, "u2") {
		t.Fatal("非创建者不应可管理")
	}
	if canManageResource(Actor{}, "") {
		t.Fatal("空身份不应可管理")
	}
}

func TestInputHelpers(t *testing.T) {
	if normalizeResourceShare(1) != 1 || normalizeResourceShare(5) != 0 || normalizeResourceShare(0) != 0 {
		t.Fatal("share 应归一到 0/1")
	}
	one := 1
	zero := 0
	if resolveResourceStatus(&one, 0) != 1 || resolveResourceStatus(nil, 1) != 1 || resolveResourceStatus(&zero, 1) != 0 {
		t.Fatal("状态缺省回退不正确")
	}
	if _, err := normalizeResourceStatus(2); err == nil {
		t.Fatal("非法状态应报错")
	}
}

func TestResourceKindTargetTypes(t *testing.T) {
	if metricKind.targetType != bi.TargetTypeMetric || metricKind.table != "bi_resource" || metricKind.kind != "metric" {
		t.Fatalf("指标资源映射不符: %+v", metricKind)
	}
	if sheetKind.targetType != bi.TargetTypeSheet || sheetKind.table != "bi_resource" || sheetKind.kind != "sheet" {
		t.Fatalf("报表资源映射不符: %+v", sheetKind)
	}
	if reportKind.targetType != bi.TargetTypeReport || reportKind.table != "bi_resource" || reportKind.kind != "report" {
		t.Fatalf("报告资源映射不符: %+v", reportKind)
	}
	if groupMappingKind.table != "bi_resource" || groupMappingKind.kind != "group_mapping" || groupMappingKind.targetType != "" {
		t.Fatalf("分组映射资源映射不符: %+v", groupMappingKind)
	}
	if filterKind.table != "bi_resource" || filterKind.kind != "filter" || filterKind.targetType != "" {
		t.Fatalf("筛选条件资源映射不符: %+v", filterKind)
	}
	if dataSourceKind.table != "bi_data_source" || dataSourceKind.kind != "" || dataSourceKind.targetType != "" {
		t.Fatalf("数据源资源映射不符: %+v", dataSourceKind)
	}
}

func sheetListIDs(items []Sheet) map[string]bool {
	result := make(map[string]bool, len(items))
	for _, item := range items {
		result[item.ID] = true
	}
	return result
}

func TestResourceVisibilityScopesAndSharePermissions(t *testing.T) {
	ctx := requireBiIntegrationDB(t)
	owner := Actor{ID: ids.New()}
	recipient := Actor{ID: ids.New()}
	denied := Actor{ID: ids.New()}
	viewer := Actor{ID: ids.New()}
	outsider := Actor{ID: ids.New()}
	admin := Actor{ID: ids.New(), Admin: true}
	name := "可见性测试-" + ids.New()

	privateSheet, err := CreateSheet(ctx, owner, SheetInput{Name: name + "-私有", Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建私有报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", privateSheet.ID)
	publicSheet, err := CreateSheet(ctx, owner, SheetInput{Name: name + "-公开", Config: sampleSheetConfig(), Share: 1})
	if err != nil {
		t.Fatalf("创建公开报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", publicSheet.ID)
	sharedSheet, err := CreateSheet(ctx, owner, SheetInput{Name: name + "-分享", Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建分享报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", sharedSheet.ID)
	recipientSheet, err := CreateSheet(ctx, recipient, SheetInput{Name: name + "-接收人", Config: sampleSheetConfig()})
	if err != nil {
		t.Fatalf("创建接收人报表: %v", err)
	}
	cleanupBiRow(t, "bi_resource", recipientSheet.ID)
	t.Cleanup(func() {
		_, _ = g.DB().Model("bi_share").WhereIn("target_id", []string{sharedSheet.ID, recipientSheet.ID}).Unscoped().Delete()
	})

	if _, err = CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: sharedSheet.ID, ToUserIDs: []string{recipient.ID}, Permission: "ALLOW",
	}); err != nil {
		t.Fatalf("创建 ALLOW 分享: %v", err)
	}
	if _, err = CreateShares(ctx, owner, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: sharedSheet.ID, ToUserIDs: []string{denied.ID}, Permission: "DENY",
	}); err != nil {
		t.Fatalf("创建 DENY 分享: %v", err)
	}
	// 非 ALLOW/DENY 的合法落库值同样不应放行可见性。
	if _, err = g.DB().Model("bi_share").Data(g.Map{
		"id": ids.New(), "target_type": bi.TargetTypeSheet, "target_id": sharedSheet.ID,
		"from_user_id": owner.ID, "to_user_id": viewer.ID, "permission": "VIEW",
		"status": 1, "created_by": owner.ID, "updated_by": owner.ID,
	}).Insert(); err != nil {
		t.Fatalf("插入非 ALLOW 分享: %v", err)
	}
	if _, err = CreateShares(ctx, recipient, ShareInput{
		TargetType: bi.TargetTypeSheet, TargetID: recipientSheet.ID, ToUserIDs: []string{outsider.ID}, Permission: "ALLOW",
	}); err != nil {
		t.Fatalf("创建接收人分享: %v", err)
	}

	// 详情可见性:owner/share=1/ALLOW 可见;DENY 与非 ALLOW 不可见;管理员旁路。
	if _, err = GetSheet(ctx, owner, privateSheet.ID); err != nil {
		t.Fatalf("owner 应可见私有报表: %v", err)
	}
	if _, err = GetSheet(ctx, outsider, publicSheet.ID); err != nil {
		t.Fatalf("share=1 报表应对所有用户可见: %v", err)
	}
	if _, err = GetSheet(ctx, recipient, sharedSheet.ID); err != nil {
		t.Fatalf("ALLOW 接收人应可见: %v", err)
	}
	if _, err = GetSheet(ctx, denied, sharedSheet.ID); err == nil {
		t.Fatal("DENY 分享不应放行可见性")
	}
	if _, err = GetSheet(ctx, viewer, sharedSheet.ID); err == nil {
		t.Fatal("permission 非 ALLOW 不应放行可见性")
	}
	if _, err = GetSheet(ctx, admin, sharedSheet.ID); err != nil {
		t.Fatalf("管理员应可见任意资源: %v", err)
	}

	// scope 列表:owned/sharedByMe/sharedToMe/all/未知 scope。
	ownerSharedByMe, total, err := ListSheets(ctx, owner, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeSharedByMe})
	if err != nil || total != 1 || !sheetListIDs(ownerSharedByMe)[sharedSheet.ID] {
		t.Fatalf("owner sharedByMe 应只含我分享出去的报表: total=%d items=%+v err=%v", total, ownerSharedByMe, err)
	}
	ownerSharedToMe, total, err := ListSheets(ctx, owner, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeSharedToMe})
	if err != nil || total != 0 || len(ownerSharedToMe) != 0 {
		t.Fatalf("owner sharedToMe 应为空: total=%d items=%+v err=%v", total, ownerSharedToMe, err)
	}
	ownerOwned, total, err := ListSheets(ctx, owner, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeOwned})
	if err != nil || total != 3 || !sheetListIDs(ownerOwned)[privateSheet.ID] {
		t.Fatalf("owner owned 应含三条自有报表: total=%d items=%+v err=%v", total, ownerOwned, err)
	}

	recipientSharedToMe, total, err := ListSheets(ctx, recipient, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeSharedToMe})
	if err != nil || total != 1 || !sheetListIDs(recipientSharedToMe)[sharedSheet.ID] {
		t.Fatalf("recipient sharedToMe 应只含 ALLOW 分享报表: total=%d items=%+v err=%v", total, recipientSharedToMe, err)
	}
	recipientSharedByMe, total, err := ListSheets(ctx, recipient, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeSharedByMe})
	if err != nil || total != 1 || !sheetListIDs(recipientSharedByMe)[recipientSheet.ID] {
		t.Fatalf("recipient sharedByMe 应只含我分享出去的报表: total=%d items=%+v err=%v", total, recipientSharedByMe, err)
	}
	deniedSharedToMe, total, err := ListSheets(ctx, denied, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeSharedToMe})
	if err != nil || total != 0 || len(deniedSharedToMe) != 0 {
		t.Fatalf("DENY 接收人 sharedToMe 应为空: total=%d items=%+v err=%v", total, deniedSharedToMe, err)
	}
	viewerSharedToMe, total, err := ListSheets(ctx, viewer, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeSharedToMe})
	if err != nil || total != 0 || len(viewerSharedToMe) != 0 {
		t.Fatalf("非 ALLOW 接收人 sharedToMe 应为空: total=%d items=%+v err=%v", total, viewerSharedToMe, err)
	}

	recipientAll, total, err := ListSheets(ctx, recipient, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeAll})
	if err != nil || total != 3 {
		t.Fatalf("recipient all 应含公开/分享/自有报表: total=%d items=%+v err=%v", total, recipientAll, err)
	}
	recipientAllIDs := sheetListIDs(recipientAll)
	if recipientAllIDs[privateSheet.ID] || !recipientAllIDs[publicSheet.ID] ||
		!recipientAllIDs[sharedSheet.ID] || !recipientAllIDs[recipientSheet.ID] {
		t.Fatalf("recipient all 可见集合不符: %+v", recipientAllIDs)
	}
	recipientUnknown, total, err := ListSheets(ctx, recipient, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: "unknown-scope"})
	if err != nil || total != 3 || !reflect.DeepEqual(sheetListIDs(recipientUnknown), recipientAllIDs) {
		t.Fatalf("未知 scope 应等价 all: total=%d items=%+v err=%v", total, recipientUnknown, err)
	}
	adminAll, total, err := ListSheets(ctx, admin, ListFilter{Page: 1, PageSize: 20, Keyword: name, Scope: bi.ScopeAll})
	if err != nil || total != 4 {
		t.Fatalf("管理员 all 应看到全部报表: total=%d items=%+v err=%v", total, adminAll, err)
	}

	// 无 targetType 的资源只依赖 owner/share;sharedByMe/sharedToMe 恒为空。
	mappingName := "可见性映射-" + ids.New()
	mapping, err := CreateGroupMapping(ctx, owner, GroupMappingInput{
		Name: mappingName, Config: []bi.GroupMappingRow{{Source: "a", Target: "A"}},
	})
	if err != nil {
		t.Fatalf("创建分组映射: %v", err)
	}
	cleanupBiRow(t, "bi_resource", mapping.ID)
	if _, err = GetGroupMapping(ctx, outsider, mapping.ID); err == nil {
		t.Fatal("私有分组映射不应被其他用户看到")
	}
	if _, err = GetGroupMapping(ctx, admin, mapping.ID); err != nil {
		t.Fatalf("管理员应可见私有分组映射: %v", err)
	}
	if _, err = UpdateGroupMapping(ctx, owner, mapping.ID, GroupMappingInput{
		Name: mappingName, Config: []bi.GroupMappingRow{{Source: "a", Target: "A"}}, Share: 1,
	}); err != nil {
		t.Fatalf("共享分组映射: %v", err)
	}
	if _, err = GetGroupMapping(ctx, outsider, mapping.ID); err != nil {
		t.Fatalf("share=1 分组映射应被其他用户可见: %v", err)
	}
	for _, scope := range []string{bi.ScopeSharedByMe, bi.ScopeSharedToMe} {
		items, total, listErr := ListGroupMappings(ctx, outsider, ListFilter{Page: 1, PageSize: 10, Keyword: mappingName, Scope: scope})
		if listErr != nil || total != 0 || len(items) != 0 {
			t.Fatalf("无 targetType 资源 %s 应为空: total=%d items=%+v err=%v", scope, total, items, listErr)
		}
	}
	unknownItems, total, err := ListGroupMappings(ctx, outsider, ListFilter{Page: 1, PageSize: 10, Keyword: mappingName, Scope: "unknown-scope"})
	if err != nil || total != 1 || len(unknownItems) != 1 || unknownItems[0].ID != mapping.ID {
		t.Fatalf("无 targetType 资源未知 scope 应回落 all: total=%d items=%+v err=%v", total, unknownItems, err)
	}
}
