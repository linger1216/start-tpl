package bi

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/model/bi"
)

func TestPageBoundsClamps(t *testing.T) {
	cases := []struct {
		page, size         int
		wantPage, wantSize int
	}{
		{0, 0, 1, 20},
		{-5, -1, 1, 20},
		{1, 1, 1, 1},
		{3, 50, 3, 50},
		{2, 500, 2, 100},
		{2_000_000, 10, 1_000_000, 10},
	}
	for _, testCase := range cases {
		page, size := PageBounds(testCase.page, testCase.size)
		if page != testCase.wantPage || size != testCase.wantSize {
			t.Fatalf("PageBounds(%d,%d)=(%d,%d), want (%d,%d)",
				testCase.page, testCase.size, page, size, testCase.wantPage, testCase.wantSize)
		}
	}
}

func TestJSONDocumentRoundTripAndErrors(t *testing.T) {
	var document map[string]any
	if err := decodeJSONDocument("   ", "指标配置", &document); err != nil || document != nil {
		t.Fatalf("空文档应保持目标不变: doc=%v err=%v", document, err)
	}
	if err := decodeJSONDocument(`{"a":1}`, "指标配置", &document); err != nil || document["a"] != float64(1) {
		t.Fatalf("合法文档解析失败: doc=%v err=%v", document, err)
	}
	if err := decodeJSONDocument("{", "指标配置", &document); err == nil || err.Error() != "指标配置格式无效" {
		t.Fatalf("非法文档文案不符: %v", err)
	} else if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法文档应返回 400 业务码: %v", err)
	}

	encoded, err := encodeJSONDocument(map[string]any{"a": 1}, "指标配置")
	if err != nil || encoded != `{"a":1}` {
		t.Fatalf("序列化结果不符: %q err=%v", encoded, err)
	}
	if _, err = encodeJSONDocument(make(chan int), "指标配置"); err == nil || err.Error() != "指标配置序列化失败" {
		t.Fatalf("不可序列化值文案不符: %v", err)
	} else if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("序列化失败应返回 400 业务码: %v", err)
	}
}

func TestResourceMetaFromRecord(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	record := gdb.Record{
		"id":          gvar.New("r-1"),
		"name":        gvar.New("名称"),
		"description": gvar.New("描述"),
		"share":       gvar.New(1),
		"status":      gvar.New(0),
		"created_by":  gvar.New("u1"),
		"updated_by":  gvar.New("u2"),
		"created_at":  gvar.New(created),
	}
	meta := resourceMetaFromRecord(record)
	if meta.ID != "r-1" || meta.Name != "名称" || meta.Description != "描述" || meta.Share != 1 || meta.Status != 0 ||
		meta.CreatedBy != "u1" || meta.UpdatedBy != "u2" || meta.CreatedAt == nil || !meta.CreatedAt.Time.Equal(created) ||
		meta.UpdatedAt != nil {
		t.Fatalf("记录元数据解析不符: %+v", meta)
	}

	empty := resourceMetaFromRecord(gdb.Record{"name": gvar.New(nil), "share": gvar.New(nil), "created_at": gvar.New(gtime.New(0))})
	if empty.Name != "" || empty.Share != 0 || empty.CreatedAt != nil {
		t.Fatalf("空列/零时间应归一为空值: %+v", empty)
	}
	if got := recordString(record, "missing"); got != "" {
		t.Fatalf("缺失列应返回空串: %q", got)
	}
	if got := recordInt(record, "missing"); got != 0 {
		t.Fatalf("缺失列应返回 0: %d", got)
	}
	if got := recordTime(record, "missing"); got != nil {
		t.Fatalf("缺失时间列应返回 nil: %v", got)
	}
}

func TestApplyResourceAccessStripsPassword(t *testing.T) {
	anon := func(actor Actor, createdBy string) bool { return canManageResource(actor, createdBy) }
	if !anon(Actor{Admin: true}, "other") || !anon(Actor{ID: "u1"}, "u1") || anon(Actor{ID: "u1"}, "u2") || anon(Actor{}, "") {
		t.Fatal("管理权判定不符")
	}

	source := DataSource{
		ResourceMeta: ResourceMeta{ID: "ds-1", CreatedBy: "u1"},
		Connection:   bi.Connection{Host: "db", Port: 3306, Password: "secret"},
	}
	applyResourceAccess(&source, "张三", true, func(item *DataSource) *ResourceMeta { return &item.ResourceMeta })
	if source.Connection.Password != "" || source.Connection.Host != "db" || source.CreatedByName != "张三" || !source.CanManage {
		t.Fatalf("数据源访问信息不符或密码未清空: %+v", source)
	}

	metric := Metric{ResourceMeta: ResourceMeta{ID: "m-1"}}
	applyResourceAccess(&metric, "李四", false, func(item *Metric) *ResourceMeta { return &item.ResourceMeta })
	if metric.CreatedByName != "李四" || metric.CanManage {
		t.Fatalf("指标访问信息不符: %+v", metric)
	}
}

func TestRequireResourceManager(t *testing.T) {
	if err := requireResourceManager(Actor{Admin: true}, "u1", "指标"); err != nil {
		t.Fatalf("管理员应允许修改: %v", err)
	}
	if err := requireResourceManager(Actor{ID: "u1"}, "u1", "指标"); err != nil {
		t.Fatalf("创建者应允许修改: %v", err)
	}
	err := requireResourceManager(Actor{ID: "u2"}, "u1", "指标")
	if err == nil || err.Error() != "只有指标创建者或管理员可以修改" {
		t.Fatalf("非创建者错误文案不符: %v", err)
	}
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非创建者应返回 403 业务码: %v", err)
	}
}

func TestShareAndScopeConditions(t *testing.T) {
	if condition, args := shareExistsCondition(dataSourceKind, ""); condition != "1 = 0" || args != nil {
		t.Fatalf("无目标类型资源分享条件应恒假: %q %v", condition, args)
	}
	condition, args := shareExistsCondition(metricKind, "bi_share.to_user_id = ? AND bi_share.permission = ?", "u9", shareGrantAllow)
	wantCondition := "EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ?" +
		" AND bi_share.target_id = bi_resource.id AND bi_resource.kind = ?" +
		" AND bi_share.to_user_id = ? AND bi_share.permission = ?)"
	if condition != wantCondition || !reflect.DeepEqual(args, []any{bi.TargetTypeMetric, "metric", "u9", shareGrantAllow}) {
		t.Fatalf("指标分享存在条件不符: condition=%q args=%v", condition, args)
	}

	if condition, args = visibleResourceCondition(Actor{ID: "u1", Admin: true}, metricKind); condition != "" || args != nil {
		t.Fatalf("管理员可见条件应为空: %q %v", condition, args)
	}
	condition, args = visibleResourceCondition(Actor{ID: "u1"}, dataSourceKind)
	if condition != "(created_by = ? OR share = 1)" || !reflect.DeepEqual(args, []any{"u1"}) {
		t.Fatalf("数据源可见条件不符: %q %v", condition, args)
	}
	condition, args = visibleResourceCondition(Actor{ID: "u1"}, metricKind)
	if !strings.Contains(condition, "bi_share.target_type = ?") || len(args) != 5 ||
		args[0] != "u1" || args[1] != bi.TargetTypeMetric || args[2] != "metric" || args[3] != "u1" || args[4] != shareGrantAllow {
		t.Fatalf("指标可见条件不符: %q %v", condition, args)
	}

	condition, args = resourceScopeCondition(metricKind, Actor{ID: "u1"}, bi.ScopeOwned)
	if condition != "created_by = ?" || !reflect.DeepEqual(args, []any{"u1"}) {
		t.Fatalf("owned 范围条件不符: %q %v", condition, args)
	}
	condition, args = resourceScopeCondition(metricKind, Actor{ID: "u1"}, bi.ScopeSharedByMe)
	if !strings.Contains(condition, "bi_share.from_user_id = ?") || len(args) != 3 ||
		args[0] != bi.TargetTypeMetric || args[1] != "metric" || args[2] != "u1" {
		t.Fatalf("sharedByMe 范围条件不符: %q %v", condition, args)
	}
	condition, args = resourceScopeCondition(metricKind, Actor{ID: "u1"}, bi.ScopeSharedToMe)
	if !strings.Contains(condition, "bi_share.permission = ?") || len(args) != 4 ||
		args[0] != bi.TargetTypeMetric || args[1] != "metric" || args[2] != "u1" || args[3] != shareGrantAllow {
		t.Fatalf("sharedToMe 范围条件不符: %q %v", condition, args)
	}
	condition, args = resourceScopeCondition(dataSourceKind, Actor{ID: "u1"}, bi.ScopeSharedToMe)
	if condition != "1 = 0" || args != nil {
		t.Fatalf("数据源不支持分享范围应恒假: %q %v", condition, args)
	}
	condition, args = resourceScopeCondition(dataSourceKind, Actor{ID: "u1"}, "unknown")
	if condition != "(created_by = ? OR share = 1)" || !reflect.DeepEqual(args, []any{"u1"}) {
		t.Fatalf("未知范围应回退 all: %q %v", condition, args)
	}
}

func TestResolveStatusAndShare(t *testing.T) {
	fallback := 1
	if got := resolveResourceStatus(nil, fallback); got != fallback {
		t.Fatalf("缺省状态应取 fallback: %d", got)
	}
	zero := 0
	if got := resolveResourceStatus(&zero, fallback); got != 0 {
		t.Fatalf("显式状态应优先: %d", got)
	}
	if normalizeResourceShare(1) != 1 || normalizeResourceShare(0) != 0 || normalizeResourceShare(2) != 0 || normalizeResourceShare(-1) != 0 {
		t.Fatal("共享标记应只保留 1")
	}
}
