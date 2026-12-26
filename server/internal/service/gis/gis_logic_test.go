package gis

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
)

func TestParseIds(t *testing.T) {
	if ids, err := ParseIds("  "); err != nil || len(ids) != 0 {
		t.Fatalf("空白输入应返回空 ID 列表: ids=%v err=%v", ids, err)
	}
	ids, err := ParseIds(" 3, 1 ,,3, 02 ")
	if err != nil || !reflect.DeepEqual(ids, []int{3, 1, 2}) {
		t.Fatalf("ID 解析应去空去重并保留顺序: ids=%v err=%v", ids, err)
	}
	for _, invalid := range []string{"0", "-1", "abc", "1,0", "1, x"} {
		if _, err = ParseIds(invalid); err == nil {
			t.Fatalf("非法 ID 输入 %q 应报错", invalid)
		}
	}
}

func TestWhereBuilderSQLAndArgs(t *testing.T) {
	var empty where
	if got := empty.sql(); got != "1 = 1" {
		t.Fatalf("空条件应回落 1 = 1: %q", got)
	}

	conditions := where{}
	conditions.add("kind = ?", "片区网格")
	conditions.add("jiedao = ?", "徐汇")
	conditions.addLike("  ", "name", "code")
	if got := conditions.sql(); got != "kind = ? AND jiedao = ?" {
		t.Fatalf("条件拼接不符: %q", got)
	}
	if !reflect.DeepEqual(conditions.args, []any{"片区网格", "徐汇"}) {
		t.Fatalf("条件参数不符: %v", conditions.args)
	}

	likeConditions := where{}
	likeConditions.addLike(" 张 ", "name", "COALESCE(ztype,'')")
	if got := likeConditions.sql(); got != "(name LIKE ? ESCAPE '!' OR COALESCE(ztype,'') LIKE ? ESCAPE '!')" {
		t.Fatalf("模糊匹配条件不符: %q", got)
	}
	if !reflect.DeepEqual(likeConditions.args, []any{"%张%", "%张%"}) {
		t.Fatalf("模糊匹配参数不符: %v", likeConditions.args)
	}
}

func TestRecordValueHelpers(t *testing.T) {
	record := gdb.Record{
		"id":           gvar.New(7),
		"name":         gvar.New(" 示例 "),
		"empty":        gvar.New(""),
		"nil_value":    nil,
		"float_value":  gvar.New(12.5),
		"int_value":    gvar.New(5),
		"has_geometry": gvar.New(1),
	}
	if got := stringField(record, "name"); got != " 示例 " {
		t.Fatalf("stringField 不符: %q", got)
	}
	if got := stringField(record, "missing"); got != "" {
		t.Fatalf("缺失列应返回空串: %q", got)
	}
	if got := stringField(record, "nil_value"); got != "" {
		t.Fatalf("nil 值应返回空串: %q", got)
	}
	if got := optionalString(record, "empty"); got != nil {
		t.Fatalf("空串应转为 nil: %v", *got)
	}
	if got := optionalString(record, "name"); got == nil || *got != " 示例 " {
		t.Fatalf("非空字符串应返回指针: %v", got)
	}
	if got := optionalFloat(record, "float_value"); got == nil || *got != 12.5 {
		t.Fatalf("浮点取值不符: %v", got)
	}
	if got := optionalFloat(record, "missing"); got != nil {
		t.Fatalf("缺失浮点列应为 nil: %v", *got)
	}
	if got := optionalInt(record, "int_value"); got == nil || *got != 5 {
		t.Fatalf("整数取值不符: %v", got)
	}
	if got := optionalInt(record, "nil_value"); got != nil {
		t.Fatalf("nil 整数列应为 nil: %v", *got)
	}
	if !hasGeometry(record) {
		t.Fatal("has_geometry=1 应判定为有几何")
	}
	noGeometry := gdb.Record{"has_geometry": gvar.New(0)}
	if hasGeometry(noGeometry) {
		t.Fatal("has_geometry=0 应判定为无几何")
	}
	if hasGeometry(gdb.Record{}) {
		t.Fatal("缺少 has_geometry 应判定为无几何")
	}
}

func TestDecodeStringsFromRecord(t *testing.T) {
	cases := []struct {
		raw  string
		want []string
	}{
		{"", []string{}},
		{`["a","b"]`, []string{"a", "b"}},
		{`null`, []string{}},
		{`not-json`, []string{}},
		{`{"a":1}`, []string{}},
	}
	for _, testCase := range cases {
		record := gdb.Record{"addresses": gvar.New(testCase.raw)}
		got := decodeStrings(record, "addresses")
		if got == nil || !reflect.DeepEqual(got, testCase.want) {
			t.Fatalf("decodeStrings(%q)=%v, want %v", testCase.raw, got, testCase.want)
		}
	}
	if got := decodeStrings(gdb.Record{}, "addresses"); got == nil || len(got) != 0 {
		t.Fatalf("缺失列应返回空切片: %v", got)
	}
}

func TestMapGisRecords(t *testing.T) {
	t.Run("网格", func(t *testing.T) {
		grid := mapGrid(gdb.Record{
			"id": gvar.New(11), "kind": gvar.New("责任网格"), "level": gvar.New(2),
			"code": gvar.New("G11"), "name": gvar.New("网格名"), "parent_code": gvar.New("G1"),
			"jiedao": gvar.New("徐汇"), "ztype": gvar.New("细分"),
			"area_meters": gvar.New(100.5), "center_lng": gvar.New(121.4), "center_lat": gvar.New(31.2),
			"geometry": gvar.New("POLYGON ()"), "attrs": gvar.New(`{"k":"v"}`),
			"has_geometry": gvar.New(1),
		})
		if grid.Id != 11 || grid.Kind != "责任网格" || grid.Level != 2 || grid.Code != "G11" || grid.Name != "网格名" || grid.Jiedao != "徐汇" {
			t.Fatalf("网格基础字段不符: %+v", grid)
		}
		if grid.ParentCode == nil || *grid.ParentCode != "G1" || grid.Ztype == nil || *grid.Ztype != "细分" {
			t.Fatalf("网格可空字段不符: %+v", grid)
		}
		if grid.AreaMeters == nil || *grid.AreaMeters != 100.5 || grid.CenterLng == nil || *grid.CenterLng != 121.4 || grid.CenterLat == nil || *grid.CenterLat != 31.2 {
			t.Fatalf("网格数值字段不符: %+v", grid)
		}
		if grid.Geometry != "POLYGON ()" || grid.Attrs == nil || *grid.Attrs != `{"k":"v"}` || !grid.HasGeometry {
			t.Fatalf("网格几何/属性字段不符: %+v", grid)
		}
	})

	t.Run("小区", func(t *testing.T) {
		community := mapCommunity(gdb.Record{
			"id": gvar.New(21), "name": gvar.New("小区"), "region_xq": gvar.New("接口小区"),
			"jiedao": gvar.New("徐汇"), "type_name": gvar.New("住宅"), "source": gvar.New("一张图"),
			"addresses": gvar.New(`["地址1","地址2"]`), "center_lng": gvar.New(121.1), "center_lat": gvar.New(31.1),
			"geometry": gvar.New("MULTIPOLYGON ()"), "grid_name": gvar.New("网格"), "grid_code": gvar.New("G21"),
			"alias": gvar.New(`["别名1"]`), "region_jw": gvar.New("居委"), "updated_at": gvar.New("2026-01-02 03:04:05"),
			"has_geometry": gvar.New(1), "building_count": gvar.New(3), "poi_count": gvar.New(4),
		})
		if community.Id != 21 || community.Name != "小区" || community.TypeName != "住宅" || community.UpdatedAt != "2026-01-02 03:04:05" {
			t.Fatalf("小区基础字段不符: %+v", community)
		}
		if community.RegionXq == nil || *community.RegionXq != "接口小区" || community.GridCode == nil || *community.GridCode != "G21" || community.RegionJw == nil || *community.RegionJw != "居委" {
			t.Fatalf("小区可空字段不符: %+v", community)
		}
		if !reflect.DeepEqual(community.Addresses, []string{"地址1", "地址2"}) || !reflect.DeepEqual(community.Alias, []string{"别名1"}) {
			t.Fatalf("小区数组字段不符: %+v", community)
		}
		if community.CenterLng == nil || *community.CenterLng != 121.1 || community.CenterLat == nil || *community.CenterLat != 31.1 {
			t.Fatalf("小区坐标字段不符: %+v", community)
		}
		if !community.HasGeometry || community.BuildingCount != 3 || community.PoiCount != 4 {
			t.Fatalf("小区统计字段不符: %+v", community)
		}
	})

	t.Run("楼栋", func(t *testing.T) {
		building := mapBuilding(gdb.Record{
			"id": gvar.New(31), "uid": gvar.New("uid-1"), "building_no": gvar.New("25号"),
			"type_name": gvar.New("住宅"), "center_lng": gvar.New(121.2), "center_lat": gvar.New(31.3),
			"geometry": gvar.New("POLYGON ()"), "grid_name": gvar.New("网格"), "grid_code": gvar.New("G31"),
			"community_id": gvar.New(21), "community_name": gvar.New("小区"),
			"village_id": gvar.New(41), "village_name": gvar.New("村"),
			"updated_at": gvar.New("2026-01-03 00:00:00"), "has_geometry": gvar.New(1),
		})
		if building.Id != 31 || building.Uid != "uid-1" || building.TypeName != "住宅" {
			t.Fatalf("楼栋基础字段不符: %+v", building)
		}
		if building.BuildingNo == nil || *building.BuildingNo != "25号" || building.CommunityId == nil || *building.CommunityId != 21 || building.VillageId == nil || *building.VillageId != 41 {
			t.Fatalf("楼栋可空字段不符: %+v", building)
		}
		if building.CommunityName == nil || *building.CommunityName != "小区" || building.VillageName == nil || *building.VillageName != "村" {
			t.Fatalf("楼栋关联名称不符: %+v", building)
		}
		if !building.HasGeometry || building.CenterLng == nil || *building.CenterLng != 121.2 {
			t.Fatalf("楼栋几何字段不符: %+v", building)
		}
	})

	t.Run("POI", func(t *testing.T) {
		record := gdb.Record{
			"id": gvar.New(51), "uid": gvar.New("poi-uid"), "name": gvar.New("POI"), "type_name": gvar.New("餐饮"),
			"exttype": gvar.New("POI"), "addresses": gvar.New(`["地址A","地址B"]`), "alias": gvar.New(`["别名A"]`),
			"jiedao": gvar.New("徐汇"), "region_jw": gvar.New("居委"), "grid_code": gvar.New("G51"), "grid_name": gvar.New("网格"),
			"lng": gvar.New(121.5), "lat": gvar.New(31.5), "point_x": gvar.New(100), "point_y": gvar.New(200),
			"community_id": gvar.New(21), "community_name": gvar.New("小区"), "village_id": gvar.New(41), "village_name": gvar.New("村"),
			"address": gvar.New("主地址"), "updated_at": gvar.New("2026-01-04 00:00:00"),
		}
		listPOI := mapPoi(record, false)
		if listPOI.Id != 51 || listPOI.Uid != "poi-uid" || listPOI.Name == nil || *listPOI.Name != "POI" ||
			listPOI.TypeName == nil || *listPOI.TypeName != "餐饮" || listPOI.Exttype == nil || *listPOI.Exttype != "POI" {
			t.Fatalf("POI 基础字段不符: %+v", listPOI)
		}
		if listPOI.Jiedao == nil || *listPOI.Jiedao != "徐汇" || listPOI.RegionJw == nil || *listPOI.RegionJw != "居委" ||
			listPOI.GridCode == nil || *listPOI.GridCode != "G51" || listPOI.GridName == nil || *listPOI.GridName != "网格" {
			t.Fatalf("POI 可空字段不符: %+v", listPOI)
		}
		if listPOI.Lng == nil || *listPOI.Lng != 121.5 || listPOI.Lat == nil || *listPOI.Lat != 31.5 ||
			listPOI.PointX == nil || *listPOI.PointX != 100 || listPOI.PointY == nil || *listPOI.PointY != 200 {
			t.Fatalf("POI 坐标字段不符: %+v", listPOI)
		}
		if listPOI.CommunityId == nil || *listPOI.CommunityId != 21 || listPOI.CommunityName == nil || *listPOI.CommunityName != "小区" ||
			listPOI.VillageId == nil || *listPOI.VillageId != 41 || listPOI.VillageName == nil || *listPOI.VillageName != "村" {
			t.Fatalf("POI 关联字段不符: %+v", listPOI)
		}
		if listPOI.Address == nil || *listPOI.Address != "主地址" || listPOI.UpdatedAt != "2026-01-04 00:00:00" {
			t.Fatalf("POI 地址与更新时间不符: %+v", listPOI)
		}
		if listPOI.Addresses == nil || len(listPOI.Addresses) != 0 || listPOI.Alias == nil || len(listPOI.Alias) != 0 {
			t.Fatalf("列表模式 POI 不应展开地址与别名: %+v", listPOI)
		}
		detailPOI := mapPoi(record, true)
		if !reflect.DeepEqual(detailPOI.Addresses, []string{"地址A", "地址B"}) || !reflect.DeepEqual(detailPOI.Alias, []string{"别名A"}) {
			t.Fatalf("详情模式 POI 应展开地址与别名: %+v", detailPOI)
		}
	})

	t.Run("村", func(t *testing.T) {
		village := mapVillage(gdb.Record{
			"id": gvar.New(61), "name": gvar.New("村"), "jiedao": gvar.New("徐汇"), "type_name": gvar.New("自然村"),
			"source": gvar.New("自治网格"), "addresses": gvar.New(`["村地址"]`),
			"center_lng": gvar.New(121.6), "center_lat": gvar.New(31.6), "geometry": gvar.New("POLYGON ()"),
			"grid_name": gvar.New("网格"), "grid_code": gvar.New("G61"), "alias": gvar.New(`["村别名"]`),
			"region_jw": gvar.New("村委"), "updated_at": gvar.New("2026-01-05 00:00:00"),
			"has_geometry": gvar.New(1), "poi_count": gvar.New(9),
		})
		if village.Id != 61 || village.Name != "村" || village.TypeName != "自然村" || village.UpdatedAt != "2026-01-05 00:00:00" {
			t.Fatalf("村基础字段不符: %+v", village)
		}
		if village.Jiedao == nil || *village.Jiedao != "徐汇" || village.Source == nil || *village.Source != "自治网格" ||
			village.RegionJw == nil || *village.RegionJw != "村委" {
			t.Fatalf("村可空字段不符: %+v", village)
		}
		if !reflect.DeepEqual(village.Addresses, []string{"村地址"}) || !reflect.DeepEqual(village.Alias, []string{"村别名"}) {
			t.Fatalf("村数组字段不符: %+v", village)
		}
		if village.CenterLng == nil || *village.CenterLng != 121.6 || village.CenterLat == nil || *village.CenterLat != 31.6 ||
			!village.HasGeometry || village.PoiCount != 9 {
			t.Fatalf("村几何与统计字段不符: %+v", village)
		}
	})
}

func TestWKTGeometryParsing(t *testing.T) {
	if got := wktParts("POINT (1 2)"); got != "(1 2)" {
		t.Fatalf("wktParts 不符: %q", got)
	}
	if got := wktParts("no parens"); got != "" {
		t.Fatalf("无括号应返回空串: %q", got)
	}
	rings := ringsOf("((1 2, 4 2, 4 4, 1 4, 1 2))")
	if len(rings) != 1 || len(rings[0]) != 5 {
		t.Fatalf("ringsOf 应解析出一个五点多边形: %+v", rings)
	}
	if !inRing(2, 2, rings[0]) {
		t.Fatal("多边形内的点应命中")
	}
	if inRing(5, 5, rings[0]) {
		t.Fatal("多边形外的点不应命中")
	}
	lng, lat := centroidOf(rings[0])
	if lng != 2.2 || lat != 2.8 {
		t.Fatalf("centroidOf 不符: %v %v", lng, lat)
	}
	if x, y := centroidOf(nil); x != 0 || y != 0 {
		t.Fatalf("空环质心应为 0,0: %v %v", x, y)
	}
	invalidRings := ringsOf("((1 2, bad, 3 4, a b, 5 6, 1 2))")
	if len(invalidRings) != 1 || len(invalidRings[0]) != 4 {
		t.Fatalf("应跳过非法点对并保留足够点数的环: %+v", invalidRings)
	}
	if len(ringsOf("((1 2, 3 4))")) != 0 {
		t.Fatal("少于三个点的环应被丢弃")
	}
}

func TestPickFaceSelectsByPoints(t *testing.T) {
	partA := "((0 0, 10 0, 10 10, 0 10, 0 0))"
	partB := "((100 100, 110 100, 110 110, 100 110, 100 100))"
	parts := []string{partA, partB}
	picked := pickFace(parts, [][2]float64{{5, 5}})
	if len(picked) != 1 || picked[0] != partA {
		t.Fatalf("应选中包含点的面: %v", picked)
	}
	if got := pickFace(parts, nil); len(got) != 2 {
		t.Fatalf("无点时不应筛选: %v", got)
	}
	if got := pickFace(parts, [][2]float64{{50, 50}}); len(got) != 2 {
		t.Fatalf("无命中时不应筛选: %v", got)
	}
	if got := pickFace(parts[:1], [][2]float64{{50, 50}}); len(got) != 1 || got[0] != partA {
		t.Fatalf("单面时原样返回: %v", got)
	}
}

func TestTopValueAndTopValues(t *testing.T) {
	if got := topValue(map[string]int{"b": 2, "a": 2}); got != "a" {
		t.Fatalf("同票应取字典序更小的键: %q", got)
	}
	if got := topValue(map[string]int{"b": 2, "a": 2, "d": 3}); got != "d" {
		t.Fatalf("应取出现次数最多的值: %q", got)
	}
	if got := topValue(nil); got != "" {
		t.Fatalf("空统计应返回空串: %q", got)
	}
	counts := map[string]int{"b": 2, "a": 2, "": 99, "c": 1, "d": 3}
	if got := topValues(counts, 2); !reflect.DeepEqual(got, []string{"d", "a"}) {
		t.Fatalf("topValues 排序截断不符: %v", got)
	}
	if got := topValues(counts, 10); !reflect.DeepEqual(got, []string{"d", "a", "b", "c"}) {
		t.Fatalf("topValues 应过滤空键: %v", got)
	}
	if got := topValues(map[string]int{"a": 1}, 0); len(got) != 0 {
		t.Fatalf("limit 为 0 应返回空: %v", got)
	}
}

func TestShapePartsAndAppendUnique(t *testing.T) {
	item := onemapItem{
		ShData: []onemapShape{
			{EntityType: "AOI", Extinfo84: "POLYGON ((0 0, 1 0, 1 1, 0 0))"},
			{EntityType: "aoi", Extinfo84: "BAD"},
			{EntityType: "bld", Extinfo84: "POLYGON ((2 2, 3 2, 3 3, 2 2))"},
			{EntityType: "aoi", Extinfo84: "MULTIPOLYGON ((4 4, 5 4, 5 5, 4 4))"},
		},
		ExtData: map[string]any{"region_jd": " 徐汇 ", "num": float64(1)},
	}
	parts := shapeParts(item, "aoi")
	want := []string{"((0 0, 1 0, 1 1, 0 0))", "((4 4, 5 4, 5 5, 4 4))"}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("shapeParts 不符: %v", parts)
	}
	if got := shapeParts(item, "none"); len(got) != 0 {
		t.Fatalf("无匹配实体应返回空: %v", got)
	}
	if got := extText(item, "region_jd"); got != "徐汇" {
		t.Fatalf("extText 应 trim: %q", got)
	}
	if got := extText(item, "num"); got != "" {
		t.Fatalf("非字符串扩展值应返回空: %q", got)
	}
	if got := extText(onemapItem{}, "region_jd"); got != "" {
		t.Fatalf("空 ExtData 应返回空: %q", got)
	}

	seen := map[string]bool{}
	out := appendUnique(seen, nil, "", "a", "b", "a", "", "c")
	if !reflect.DeepEqual(out, []string{"a", "b", "c"}) {
		t.Fatalf("appendUnique 去空去重保留顺序不符: %v", out)
	}
	out = appendUnique(seen, out, "b", "d")
	if !reflect.DeepEqual(out, []string{"a", "b", "c", "d"}) {
		t.Fatalf("appendUnique 应在已有集合上继续去重: %v", out)
	}
}

func TestGeometryOfCentroid(t *testing.T) {
	if geometry, lng, lat := geometryOf(nil); geometry != "" || lng != nil || lat != nil {
		t.Fatalf("空 parts 应返回空几何: %q %v %v", geometry, lng, lat)
	}
	partA := "((0 0, 1 0, 1 1, 0 1, 0 0))"
	partB := "((0 0, 2 0, 4 0, 4 2, 2 2, 0 2))"
	geometry, lng, lat := geometryOf([]string{partA, partB})
	wantGeometry := "MULTIPOLYGON (" + partA + ", " + partB + ")"
	if geometry != wantGeometry {
		t.Fatalf("geometryOf 拼接不符:\n%s\n---期望---\n%s", geometry, wantGeometry)
	}
	if lng == nil || lat == nil || *lng != 2 || *lat != 1 {
		t.Fatalf("应取最长环的质心: lng=%v lat=%v", lng, lat)
	}
	noRing := "((bad))"
	geometry, lng, lat = geometryOf([]string{noRing})
	if geometry != "MULTIPOLYGON (((bad)))" || lng != nil || lat != nil {
		t.Fatalf("无可解析环时只返回几何: %q %v %v", geometry, lng, lat)
	}
}

func TestNormalizeBuildingName(t *testing.T) {
	if got := normalizeBuildingName(" 宝铭 浦秀苑\t25号 "); got != "宝铭浦秀苑25号" {
		t.Fatalf("应去掉所有空白: %q", got)
	}
	if got := normalizeBuildingName("A B C"); got != "abc" {
		t.Fatalf("应统一小写: %q", got)
	}
	if got := normalizeBuildingName("   "); got != "" {
		t.Fatalf("纯空白应返回空串: %q", got)
	}
}

func TestBuildURLQueryAppending(t *testing.T) {
	values := url.Values{}
	values.Set("query", "a b")
	if got := buildURL("https://gis.example/search", values); got != "https://gis.example/search?query=a+b" {
		t.Fatalf("无已有参数时应使用 ? 拼接: %q", got)
	}
	if got := buildURL("https://gis.example/search?k=1", values); got != "https://gis.example/search?k=1&query=a+b" {
		t.Fatalf("已有参数时应使用 & 拼接: %q", got)
	}
}
