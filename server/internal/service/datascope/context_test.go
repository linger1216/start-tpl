package datascope

import (
	"testing"

	"stacktpl/server/internal/model/entity"
)

// TestCollectDeptAncestorsMarksDirectDeptsRegardlessOfOrder 校验祖先部门 Mine 标记不依赖直属部门顺序
func TestCollectDeptAncestorsMarksDirectDeptsRegardlessOfOrder(t *testing.T) {
	byID := map[string]entity.SysDept{
		"root":   {Id: "root", Name: "总部"},
		"parent": {Id: "parent", ParentId: "root", Name: "父部门"},
		"child":  {Id: "child", ParentId: "parent", Name: "子部门"},
	}
	for _, order := range [][]string{
		{"child", "parent"},
		{"parent", "child"},
	} {
		ancestors := collectDeptAncestors(byID, order)
		flags := map[string]bool{}
		for _, item := range ancestors {
			flags[item.ID] = item.Mine
		}
		if !flags["parent"] || !flags["child"] {
			t.Fatalf("顺序 %v 下直属部门 Mine 应为 true,得到 %+v", order, ancestors)
		}
		if flags["root"] {
			t.Fatalf("顺序 %v 下非直属祖先 Mine 应为 false,得到 %+v", order, ancestors)
		}
		if len(ancestors) != 3 {
			t.Fatalf("顺序 %v 下应去重收集 3 个部门,得到 %+v", order, ancestors)
		}
	}
}
