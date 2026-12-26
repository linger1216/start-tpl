package datasystem

import (
	"encoding/json"
	"math"
	"testing"
)

// 校验 WKT 面关键字识别忽略大小写和首尾空白。
func TestIsWKTPolygonTextRecognizesKeywords(t *testing.T) {
	for _, text := range []string{
		"MULTIPOLYGON (((0 0,1 0,1 1,0 0)))",
		" polygon((0 0,1 0,1 1,0 0)) ",
		"\tMultiPolygon Z (((0 0,1 0,1 1,0 0)))",
	} {
		if !isWKTPolygonText(text) {
			t.Fatalf("%q 应识别为 WKT 面文本", text)
		}
	}
	for _, text := range []string{"POINT(1 2)", "120.5,31.2", ""} {
		if isWKTPolygonText(text) {
			t.Fatalf("%q 不应识别为 WKT 面文本", text)
		}
	}
}

// 校验几何数值、坐标文本与坐标对象解析拒绝非有限数和非法格式。
func TestSpatialCoordinateHelpersParseAndReject(t *testing.T) {
	if got := nestedArrayDepth([]any{1, []any{2, []any{3}}}); got != 3 {
		t.Fatalf("嵌套数组深度错误: %d", got)
	}
	if got := nestedArrayDepth("scalar"); got != 0 {
		t.Fatalf("标量深度应为 0: %d", got)
	}
	if got := nestedArrayDepth([]any{}); got != 1 {
		t.Fatalf("空数组深度应为 1: %d", got)
	}
	if number, err := parseCoordinateNumber(" 120.5 "); err != nil || number != 120.5 {
		t.Fatalf("合法坐标解析错误: %v %v", number, err)
	}
	for _, text := range []string{"", "NaN", "Inf", "abc"} {
		if _, err := parseCoordinateNumber(text); err == nil {
			t.Fatalf("%q 应解析失败", text)
		}
	}
	if point, err := parseCoordinateText("POINT(120.5 31.2)"); err != nil || point.X != 120.5 || point.Y != 31.2 {
		t.Fatalf("POINT 文本解析错误: %+v %v", point, err)
	}
	if point, err := parseCoordinateText("120.5，31.2"); err != nil || point.X != 120.5 || point.Y != 31.2 {
		t.Fatalf("中文逗号坐标解析错误: %+v %v", point, err)
	}
	for _, text := range []string{"120.5", "a,b", "120.5,b"} {
		if _, err := parseCoordinateText(text); err == nil {
			t.Fatalf("%q 应解析失败", text)
		}
	}
	if point, ok := spatialPointFromMap(map[string]any{"lng": 120.5, "lat": 31.2}); !ok || point.X != 120.5 || point.Y != 31.2 {
		t.Fatalf("lng/lat 对象解析错误: %+v %v", point, ok)
	}
	if point, ok := spatialPointFromMap(map[string]any{"经度": "120.5", "纬度": "31.2"}); !ok || point.X != 120.5 || point.Y != 31.2 {
		t.Fatalf("中文键对象解析错误: %+v %v", point, ok)
	}
	if _, ok := spatialPointFromMap(map[string]any{"lng": 120.5}); ok {
		t.Fatal("缺少纬度应解析失败")
	}
	if _, ok := spatialPointFromMap(map[string]any{"lng": "x", "lat": 31.2}); ok {
		t.Fatal("非数字坐标应解析失败")
	}
	if value, ok := spatialMapValue(map[string]any{"x": 1, "lng": 2}, "lng", "x"); !ok || value != 2 {
		t.Fatalf("按键顺序取值错误: %#v %v", value, ok)
	}
	if _, ok := spatialMapValue(map[string]any{"x": 1}, "lng", "lon"); ok {
		t.Fatal("缺少键应返回 false")
	}
	if number, ok := spatialNumber(json.Number("3.5")); !ok || number != 3.5 {
		t.Fatalf("json.Number 解析错误: %v %v", number, ok)
	}
	if number, ok := spatialNumber(" 4.5 "); !ok || number != 4.5 {
		t.Fatalf("文本数字解析错误: %v %v", number, ok)
	}
	if _, ok := spatialNumber(math.NaN()); ok {
		t.Fatal("NaN 不应视为有效数字")
	}
	if _, ok := spatialNumber(true); ok {
		t.Fatal("布尔值不应视为数字")
	}
	if isFiniteNumber(math.Inf(1)) || isFiniteNumber(math.NaN()) || !isFiniteNumber(1.5) {
		t.Fatal("有限数判断错误")
	}
	if _, err := parseSpatialPointPair(raw("120.5"), raw("31.2")); err != nil {
		t.Fatalf("双字段坐标解析错误: %v", err)
	}
	if _, err := parseSpatialPointPair(raw(""), raw("31.2")); err == nil {
		t.Fatal("空 X 坐标应报错")
	}
}

// 校验包含与落在两种空间关系判断以及未知匹配方式返回 false。
func TestSpatialRelationMatchHandlesKnownModes(t *testing.T) {
	square := mustParseSpatial(t, spatialTestSquare)
	point := mustParseSpatial(t, `{"type":"Point","coordinates":[5,5]}`)
	outside := mustParseSpatial(t, `{"type":"Point","coordinates":[20,20]}`)
	if !spatialRelationMatch(matchModeWithin, point, square) {
		t.Fatal("源点落在主体面内应匹配 within")
	}
	if spatialRelationMatch(matchModeWithin, outside, square) {
		t.Fatal("面外点不应匹配 within")
	}
	if !spatialRelationMatch(matchModeContains, square, point) {
		t.Fatal("源面包含主体点应匹配 contains")
	}
	if spatialRelationMatch(matchModeContains, point, square) {
		t.Fatal("源点不能包含主体面")
	}
	if spatialRelationMatch("overlaps", square, point) {
		t.Fatal("未知匹配方式应返回 false")
	}
}

// 校验坐标字段解析对空值、无法识别文本和非数组对象返回明确错误。
func TestParseSpatialSourceGeometryRejectsMalformed(t *testing.T) {
	for _, value := range []json.RawMessage{raw(""), json.RawMessage("null"), raw("not-coordinate"), raw(120.5)} {
		if _, err := parseSpatialSourceGeometry(value); err == nil {
			t.Fatalf("%s 应解析失败", value)
		}
	}
}
