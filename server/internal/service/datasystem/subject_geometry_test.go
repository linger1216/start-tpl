package datasystem

import (
	"math"
	"testing"

	"stacktpl/server/internal/model/datasystem"
)

func geometryTestSubject(attrs map[string]string) Subject {
	subject := Subject{ID: "s1", SubjectName: "测试档案", SubjectType: "area", Status: 1, Attrs: map[string]Attribute{}}
	for key, value := range attrs {
		subject.Attrs[key] = Attribute{Type: "text", Value: engineTestJSON(value)}
	}
	return subject
}

func TestSubjectGeometryPointAcceptsBothKeyPairs(t *testing.T) {
	for _, item := range []struct {
		name  string
		attrs map[string]string
		want  bool
	}{
		{"经纬度", map[string]string{"jing_du": "121.49", "wei_du": "31.07"}, true},
		{"中心经纬度", map[string]string{"center_lng": "121.49", "center_lat": "31.07"}, true},
		{"缺纬度", map[string]string{"jing_du": "121.49"}, false},
		{"非数字", map[string]string{"jing_du": "东经", "wei_du": "31.07"}, false},
	} {
		point, ok := subjectGeometryPoint(geometryTestSubject(item.attrs).Attrs)
		if ok != item.want {
			t.Errorf("%s: got ok=%v, want %v", item.name, ok, item.want)
			continue
		}
		if ok && (math.Abs(point.Lng-121.49) > 1e-9 || math.Abs(point.Lat-31.07) > 1e-9) {
			t.Errorf("%s: got point %+v", item.name, point)
		}
	}
}

func TestSubjectGeometryFaceParsesPolygonsAndHoles(t *testing.T) {
	face, ok := subjectGeometryFace(geometryTestSubject(map[string]string{
		"boundary": "MULTIPOLYGON (((0 0, 10 0, 10 10, 0 10, 0 0), (3 3, 3 7, 7 7, 7 3, 3 3)), ((20 20, 30 20, 30 30, 20 30, 20 20)))",
	}).Attrs)
	if !ok {
		t.Fatal("MULTIPOLYGON 应解析出多边形")
	}
	if len(face.Polygons) != 2 {
		t.Fatalf("got %d polygons, want 2", len(face.Polygons))
	}
	if len(face.Polygons[0].Outer) != 5 || len(face.Polygons[0].Holes) != 1 || len(face.Polygons[1].Holes) != 0 {
		t.Fatalf("外环与洞解析不正确: %+v", face.Polygons)
	}

	// geo 库网格的裸括号坐标(省略 MULTIPOLYGON 关键字)同样要认。
	bare, ok := subjectGeometryFace(geometryTestSubject(map[string]string{
		"boundary": "(((121.489 31.069, 121.491 31.069, 121.491 31.071, 121.489 31.071, 121.489 31.069)))",
	}).Attrs)
	if !ok || len(bare.Polygons) != 1 {
		t.Fatalf("裸坐标应解析为一个面: ok=%v %+v", ok, bare)
	}

	// 没有面字段、或面文本是无效内容时不产出面。
	if _, ok = subjectGeometryFace(geometryTestSubject(map[string]string{"boundary": "不是坐标"}).Attrs); ok {
		t.Fatal("无效边界文本不应产出面")
	}
	if _, ok = subjectGeometryFace(geometryTestSubject(nil).Attrs); ok {
		t.Fatal("没有边界字段不应产出面")
	}
}

func TestSortGeometryLayersAscendingBySize(t *testing.T) {
	smallSubject := geometryTestSubject(map[string]string{
		"boundary": "MULTIPOLYGON (((0 0, 1 0, 1 1, 0 1, 0 0)))",
	})
	largeSubject := geometryTestSubject(map[string]string{
		"boundary": "MULTIPOLYGON (((0 0, 10 0, 10 10, 0 10, 0 0)))",
	})
	smallFace, _ := subjectGeometryFace(smallSubject.Attrs)
	largeFace, _ := subjectGeometryFace(largeSubject.Attrs)
	layers := []datasystem.SubjectGeometryLayer{
		{SubjectID: "large", SubjectType: "grid_area", Name: "大面", Face: largeFace},
		{SubjectID: "small", SubjectType: "community", Name: "小面", Face: smallFace},
	}
	sortGeometryLayers(layers)
	if layers[0].SubjectID != "small" || layers[1].SubjectID != "large" {
		t.Fatalf("排序后应先小后大: %+v", layers)
	}
}

func TestGeometryLayerRankOrdersPointBelowFaceLayers(t *testing.T) {
	if geometryLayerRank("area") >= geometryLayerRank("community") {
		t.Fatal("点状档案应排在小面之下")
	}
	if geometryLayerRank("community") >= geometryLayerRank("grid_owner") {
		t.Fatal("小区应排在责任网格之下")
	}
	if geometryLayerRank("grid_owner") >= geometryLayerRank("grid_area") {
		t.Fatal("责任网格应排在片区网格之下")
	}
	if isGeometryFaceType("area") || isGeometryFaceType("house") {
		t.Fatal("非面类型不应算作上层面")
	}
}

func TestSubjectMappingIsIdentitySeparatesSpatialLinks(t *testing.T) {
	identity := MappingConfig{MatchStrategies: []MatchStrategy{{Match: map[string]string{"community_code": "community_code"}}}}
	if !subjectMappingIsIdentity(identity) {
		t.Fatal("按业务键相等匹配应识别为本档案自己的记录")
	}
	spatial := MappingConfig{MatchStrategies: []MatchStrategy{{
		Match: map[string]string{"boundary": "jing_du"},
		Modes: map[string]string{"boundary": "within"},
	}}}
	if subjectMappingIsIdentity(spatial) {
		t.Fatal("按面包含匹配的空间关联不应识别为身份映射")
	}
}
