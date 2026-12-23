package bi

import (
	"strings"
	"testing"

	"stacktpl/server/internal/model/bi"
)

func TestNormalizeShareTargetType(t *testing.T) {
	for _, input := range []string{"metric", "SHEET", " Report "} {
		if _, err := normalizeShareTargetType(input); err != nil {
			t.Fatalf("合法目标类型 %q 不应报错: %v", input, err)
		}
	}
	if got, _ := normalizeShareTargetType(" sheet "); got != bi.TargetTypeSheet {
		t.Fatalf("应规范成大写: %q", got)
	}
	if _, err := normalizeShareTargetType("UNKNOWN"); err == nil {
		t.Fatal("非法目标类型应报错")
	}
}

func TestNormalizeSharePermission(t *testing.T) {
	if got, err := normalizeSharePermission(""); err != nil || got != "ALLOW" {
		t.Fatalf("空权限默认 ALLOW: %q %v", got, err)
	}
	if got, err := normalizeSharePermission("deny"); err != nil || got != "DENY" {
		t.Fatalf("权限应规范成大写: %q %v", got, err)
	}
	if _, err := normalizeSharePermission("WRITE"); err == nil {
		t.Fatal("非法权限应报错")
	}
}

func TestNormalizeShareCandidates(t *testing.T) {
	got := normalizeShareCandidates("u1", []string{"u1", " u2 ", "u2", "", "u3"})
	if len(got) != 2 || got[0] != "u2" || got[1] != "u3" {
		t.Fatalf("候选接收人应去重并排除自己: %v", got)
	}
}

func TestNormalizeShareRootIDs(t *testing.T) {
	got := normalizeShareRootIDs([]string{" r1 ", "", "r2", "r1", "  ", "r3"})
	if len(got) != 3 || got[0] != "r1" || got[1] != "r2" || got[2] != "r3" {
		t.Fatalf("根 ID 应去空去重并保留顺序: %v", got)
	}
}

func TestEncodeShareTreeDeleteSQL(t *testing.T) {
	sql, args := encodeShareTreeDeleteSQL([]string{"root-one", "root-two"})
	if !strings.Contains(sql, "WITH RECURSIVE") || !strings.Contains(sql, "DELETE FROM bi_share") {
		t.Fatalf("删除 SQL 应使用递归 CTE: %s", sql)
	}
	if strings.Count(sql, "?") != 2 || len(args) != 2 || args[0] != "root-one" || args[1] != "root-two" {
		t.Fatalf("根 ID 应通过占位符参数传递: sql=%s args=%v", sql, args)
	}
	if strings.Contains(sql, "root-one") || strings.Contains(sql, "root-two") {
		t.Fatalf("SQL 不应拼接根 ID: %s", sql)
	}
}

func TestCanManageShare(t *testing.T) {
	if !canManageShare(Actor{ID: "u1", Admin: true}, "u2") {
		t.Fatal("管理员应可管理任何分享")
	}
	if !canManageShare(Actor{ID: "u1"}, "u1") {
		t.Fatal("发起人应可撤销自己的分享")
	}
	if canManageShare(Actor{ID: "u1"}, "u2") {
		t.Fatal("非发起人不应可撤销")
	}
}

func TestShareTargetKindAndInvalidInputs(t *testing.T) {
	kind, label, err := shareTargetKind(bi.TargetTypeSheet)
	if err != nil || kind.table != "bi_resource" || kind.kind != "sheet" || label != "报表" {
		t.Fatalf("SHEET 目标描述不符: kind=%+v label=%q err=%v", kind, label, err)
	}
	if _, _, err = shareTargetKind("UNKNOWN"); err == nil {
		t.Fatal("未知目标类型应报错")
	}
	if got := normalizeShareCandidates("", []string{"  ", "", "u1", "u1"}); len(got) != 1 || got[0] != "u1" {
		t.Fatalf("空分享人时仍应去空去重: %v", got)
	}
}

func TestAuthorizeShareCreation(t *testing.T) {
	owner := Actor{ID: "u1"}
	if err := authorizeShareCreation(owner, bi.TargetTypeSheet, "s1", "u1", "", nil); err != nil {
		t.Fatalf("owner 直分享应通过: %v", err)
	}
	if err := authorizeShareCreation(Actor{ID: "u2", Admin: true}, bi.TargetTypeSheet, "s1", "u1", "", nil); err != nil {
		t.Fatalf("管理员直分享应通过: %v", err)
	}
	if err := authorizeShareCreation(Actor{ID: "u2"}, bi.TargetTypeSheet, "s1", "u1", "", nil); err == nil {
		t.Fatal("非 owner 直分享应被拒绝")
	}
	parent := &shareParent{ID: "sh1", ToUserID: "u2", TargetType: bi.TargetTypeSheet, TargetID: "s1", Permission: "ALLOW"}
	if err := authorizeShareCreation(Actor{ID: "u2"}, bi.TargetTypeSheet, "s1", "u1", "sh1", parent); err != nil {
		t.Fatalf("有效父分享转发应通过: %v", err)
	}
	if err := authorizeShareCreation(Actor{ID: "u2"}, bi.TargetTypeSheet, "s1", "u1", "sh1", nil); err == nil {
		t.Fatal("父分享不存在应被拒绝")
	}
	cases := []shareParent{
		{ID: "sh1", ToUserID: "u3", TargetType: bi.TargetTypeSheet, TargetID: "s1", Permission: "ALLOW"},
		{ID: "sh1", ToUserID: "u2", TargetType: bi.TargetTypeSheet, TargetID: "s2", Permission: "ALLOW"},
		{ID: "sh1", ToUserID: "u2", TargetType: bi.TargetTypeReport, TargetID: "s1", Permission: "ALLOW"},
		{ID: "sh1", ToUserID: "u2", TargetType: bi.TargetTypeSheet, TargetID: "s1", Permission: "DENY"},
	}
	for index, invalid := range cases {
		if err := authorizeShareCreation(Actor{ID: "u2"}, bi.TargetTypeSheet, "s1", "u1", "sh1", &invalid); err == nil {
			t.Fatalf("第 %d 个非法父分享应被拒绝", index)
		}
	}
}
