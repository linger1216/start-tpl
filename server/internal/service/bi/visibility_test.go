package bi

import (
	"reflect"
	"testing"

	"stacktpl/server/internal/model/bi"
)

func TestVisibleResourceCondition(t *testing.T) {
	condition, args := visibleResourceCondition(Actor{ID: "u1", Admin: true}, []string{"m1"})
	if condition != "" || len(args) != 0 {
		t.Fatalf("管理员不应附加可见性条件: %q %v", condition, args)
	}

	condition, args = visibleResourceCondition(Actor{ID: "u1"}, nil)
	if condition != "(created_by = ? OR share = 1)" {
		t.Fatalf("无条件分享: %q", condition)
	}
	if !reflect.DeepEqual(args, []any{"u1"}) {
		t.Fatalf("参数应为当前用户: %v", args)
	}

	condition, args = visibleResourceCondition(Actor{ID: "u1"}, []string{"m1", "m2"})
	if condition != "(created_by = ? OR share = 1 OR id IN (?,?))" {
		t.Fatalf("带分享条件: %q", condition)
	}
	if !reflect.DeepEqual(args, []any{"u1", "m1", "m2"}) {
		t.Fatalf("带分享参数: %v", args)
	}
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
	if metricKind.targetType != bi.TargetTypeMetric || metricKind.table != "bi_metric" {
		t.Fatalf("指标资源映射不符: %+v", metricKind)
	}
	if sheetKind.targetType != bi.TargetTypeSheet || sheetKind.table != "bi_sheet" {
		t.Fatalf("报表资源映射不符: %+v", sheetKind)
	}
	if reportKind.targetType != bi.TargetTypeReport || reportKind.table != "bi_report" {
		t.Fatalf("报告资源映射不符: %+v", reportKind)
	}
}
