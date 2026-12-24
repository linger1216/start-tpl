package gis

import "testing"

func TestMatchBuildingRecordsOnlyTarget(t *testing.T) {
	raws := []onemapItem{
		{Uid: "target-uid", Name: "宝铭浦秀苑25号", Exttype: "BUILDING"},
		{Uid: "other-uid", Name: "宝铭浦秀苑10号", Exttype: "BUILDING"},
		{Uid: "community-uid", Name: "宝铭浦秀苑", Exttype: "AOI"},
	}
	matched := matchBuildingRecords(raws, "target-uid", "宝铭浦秀苑", "25号")
	if len(matched) != 1 || matched[0].Uid != "target-uid" {
		t.Fatalf("应只匹配目标楼栋: %+v", matched)
	}

	byName := matchBuildingRecords(raws[:2], "", "宝铭浦秀苑", "25号")
	if len(byName) != 1 || byName[0].Uid != "target-uid" {
		t.Fatalf("uid 缺失时应按完整名称匹配: %+v", byName)
	}

	noFace := matchBuildingRecords(raws, "target-uid", "宝铭浦秀苑", "25号")
	parts := appendUnique(map[string]bool{}, nil, shapeParts(noFace[0], "bld")...)
	if len(parts) != 0 {
		t.Fatalf("目标记录没有 bld 面时不应借用其它楼栋的面: %+v", parts)
	}
}
