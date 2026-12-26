package quality

import "testing"

// TestApplyInventoryTestStatsCopiesSliceAndResetsMissing 校验统计叠加不修改缓存切片并清零缺失项
func TestApplyInventoryTestStatsCopiesSliceAndResetsMissing(t *testing.T) {
	base := []InventoryItem{
		{Id: "test-a", Title: "用例A", RunCount: 9, FailCount: 4},
		{Id: "test-b", Title: "用例B", RunCount: 2, FailCount: 1},
	}
	stats := map[string]TestStatCounts{
		"test-a": {RunCount: 3, FailCount: 1},
	}
	out := applyInventoryTestStats(base, stats)
	if base[0].RunCount != 9 || base[0].FailCount != 4 {
		t.Fatalf("缓存切片被原地修改: %+v", base[0])
	}
	if out[0].RunCount != 3 || out[0].FailCount != 1 {
		t.Fatalf("命中统计未叠加: %+v", out[0])
	}
	if out[1].RunCount != 0 || out[1].FailCount != 0 {
		t.Fatalf("缺失统计应清零: %+v", out[1])
	}
	if out[0].Id != "test-a" || out[1].Id != "test-b" {
		t.Fatalf("返回结果顺序或内容被破坏: %+v", out)
	}
}
