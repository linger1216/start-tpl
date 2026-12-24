package datasystem

import (
	"encoding/json"
	"strings"
	"testing"
)

const spatialTestSquare = `{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}`

func spatialTestSubject(id, name, geometry string) Subject {
	return Subject{
		ID: id, SubjectName: name, SubjectType: "community", Status: 1,
		Attrs: map[string]Attribute{
			"name":     {Type: "text", Value: engineTestJSON(name)},
			"boundary": {Type: "text", Value: engineTestJSON(geometry)},
			"point":    {Type: "text", Value: engineTestJSON(`{"type":"Point","coordinates":[5,5]}`)},
		},
	}
}

func TestSpatialPointInPolygonAndHoles(t *testing.T) {
	geometry, err := parseSpatialGeometryValue(json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]],[[3,3],[3,7],[7,7],[7,3],[3,3]]]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		name  string
		point spatialPoint
		want  bool
	}{
		{"面内", spatialPoint{X: 1, Y: 1}, true},
		{"边界", spatialPoint{X: 0, Y: 5}, true},
		{"洞内", spatialPoint{X: 5, Y: 5}, false},
		{"洞边", spatialPoint{X: 3, Y: 4}, true},
		{"面外", spatialPoint{X: 11, Y: 5}, false},
	} {
		if got := geometryCoversPoint(geometry, item.point); got != item.want {
			t.Errorf("%s: got %v, want %v", item.name, got, item.want)
		}
	}
	if !geometryContains(geometry, pointGeometry(spatialPoint{X: 1, Y: 1})) ||
		geometryContains(geometry, pointGeometry(spatialPoint{X: 5, Y: 5})) {
		t.Fatal("within/contains 判断不正确")
	}
}

func TestSpatialGeoJSONForms(t *testing.T) {
	forms := []string{
		spatialTestSquare,
		`{"type":"Feature","properties":{},"geometry":` + spatialTestSquare + `}`,
		`{"type":"FeatureCollection","features":[{"type":"Feature","geometry":` + spatialTestSquare + `}]}`,
		`{"type":"GeometryCollection","geometries":[` + spatialTestSquare + `]}`,
		`{"type":"MultiPolygon","coordinates":[[[[0,0],[10,0],[10,10],[0,10],[0,0]]]]}`,
	}
	point := pointGeometry(spatialPoint{X: 5, Y: 5})
	for _, form := range forms {
		geometry, err := parseSpatialGeometryValue(engineTestJSON(form))
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", form, err)
		}
		if !geometryContains(geometry, point) {
			t.Fatalf("应包含中心点: %s", form)
		}
	}
}

func TestSpatialCoordinateSources(t *testing.T) {
	for _, raw := range []string{
		engineTestJSONValue("120.5,31.2"),
		engineTestJSONValue("120.5 31.2"),
		`[120.5,31.2]`,
		`{"x":120.5,"y":31.2}`,
		`{"lng":120.5,"lat":31.2}`,
		engineTestJSONValue(`{"type":"Point","coordinates":[120.5,31.2]}`),
	} {
		geometry, err := parseSpatialSourceGeometry(json.RawMessage(raw))
		if err != nil {
			t.Fatalf("解析坐标 %s 失败: %v", raw, err)
		}
		if !geometryCoversPoint(geometry, spatialPoint{X: 120.5, Y: 31.2}) {
			t.Fatalf("坐标 %s 解析错误", raw)
		}
	}
	geometry, err := parseSpatialPointPair(json.RawMessage(`"120.5"`), json.RawMessage(`31.2`))
	if err != nil || !geometryCoversPoint(geometry, spatialPoint{X: 120.5, Y: 31.2}) {
		t.Fatalf("X/Y 双字段解析错误: %+v %v", geometry, err)
	}
}

func engineTestJSONValue(text string) string {
	encoded, _ := json.Marshal(text)
	return string(encoded)
}

func TestComputeSpatialWithinMatch(t *testing.T) {
	mapping := Mapping{
		ID: "m", TargetSubjectType: "community",
		Mapping: MappingConfig{
			MatchStrategies: []MatchStrategy{{
				Key: "空间", Match: map[string]string{"boundary": "point"},
				Modes: map[string]string{"boundary": matchModeWithin},
			}},
			FieldMap: map[string]FieldMap{"name": {From: []string{"sourceName"}}},
		},
	}
	inside := spatialTestSubject("inside", "小区A", spatialTestSquare)
	outside := spatialTestSubject("outside", "小区B", `{"type":"Polygon","coordinates":[[[20,20],[30,20],[30,30],[20,30],[20,20]]]}`)
	rows := []GovernedRow{{
		Row: 2,
		Values: engineTestValues(map[string]string{
			"point": `"5,5"`, "sourceName": `"某案件"`,
		}),
	}}
	changes, _, issues, matched := computeMatch("案件.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, []Subject{outside, inside}, rows)
	if len(issues) != 0 {
		t.Fatalf("issues=%+v", issues)
	}
	if len(matched) != 1 || matched[0] != "inside" || len(changes) != 1 || changes[0].SubjectID != "inside" {
		t.Fatalf("should match inside only: matched=%+v changes=%+v", matched, changes)
	}
}

func TestComputeSpatialContainsAndSourceY(t *testing.T) {
	mapping := Mapping{
		ID: "m", TargetSubjectType: "community",
		Mapping: MappingConfig{
			MatchStrategies: []MatchStrategy{{
				Key: "空间", Match: map[string]string{"boundary": "x"},
				Modes:   map[string]string{"boundary": matchModeWithin},
				SourceY: map[string]string{"boundary": "y"},
			}},
			FieldMap: map[string]FieldMap{"name": {From: []string{"sourceName"}}},
		},
	}
	subject := spatialTestSubject("inside", "小区A", spatialTestSquare)
	rows := []GovernedRow{{
		Row: 2,
		Values: map[string]GovernedValue{
			// 源用 X/Y 双字段组成点,主体字段存 GeoJSON 面:within = 源被主体包含。
			"x":          {Type: "number", Value: json.RawMessage("5")},
			"y":          {Type: "number", Value: json.RawMessage("5")},
			"sourceName": {Type: "text", Value: engineTestJSON("某案件")},
		},
	}}
	_, _, issues, matched := computeMatch("案件.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, []Subject{subject}, rows)
	if len(issues) != 0 || len(matched) != 1 || matched[0] != "inside" {
		t.Fatalf("源 X/Y 点应被主体多边形包含: matched=%+v issues=%+v", matched, issues)
	}

	mapping.Mapping.MatchStrategies[0].Modes["boundary"] = matchModeContains
	_, _, issues, matched = computeMatch("案件.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, []Subject{subject}, rows)
	if len(matched) != 0 || len(issues) != 1 || issues[0].Code != "subject_not_found" {
		t.Fatalf("源点不应包含主体多边形: matched=%+v issues=%+v", matched, issues)
	}
}

func TestComputeSpatialPolygonContainsPolygon(t *testing.T) {
	small := `{"type":"Polygon","coordinates":[[[1,1],[2,1],[2,2],[1,2],[1,1]]]}`
	mapping := Mapping{
		ID: "m", TargetSubjectType: "community",
		Mapping: MappingConfig{
			MatchStrategies: []MatchStrategy{{
				Key: "空间", Match: map[string]string{"boundary": "polygon"},
				Modes: map[string]string{"boundary": matchModeContains},
			}},
		},
	}
	subject := spatialTestSubject("inside", "小区A", small)
	row := GovernedRow{Row: 2, Values: engineTestValues(map[string]string{"polygon": engineTestJSONValue(spatialTestSquare)})}
	_, _, issues, matched := computeMatch("案件.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, []Subject{subject}, []GovernedRow{row})
	if len(issues) != 0 || len(matched) != 1 || matched[0] != "inside" {
		t.Fatalf("大面应包含小面: matched=%+v issues=%+v", matched, issues)
	}
}

func TestValidateSpatialMatchModes(t *testing.T) {
	output := OutputSchema{Fields: []OutputField{
		{Key: "x", Type: "text"}, {Key: "y", Type: "text"}, {Key: "geo", Type: "text"},
	}}
	valid := MappingConfig{
		MatchStrategies: []MatchStrategy{{
			Key: "空间", Match: map[string]string{"boundary": "x"},
			Modes: map[string]string{"boundary": matchModeWithin}, SourceY: map[string]string{"boundary": "y"},
		}},
		FieldMap: map[string]FieldMap{"name": {From: []string{"geo"}}},
	}
	if err := ValidateMapping(output, valid); err != nil {
		t.Fatalf("有效空间映射应通过: %v", err)
	}
	cases := []struct {
		name string
		edit func(*MappingConfig)
		want string
	}{
		{"未知匹配方式", func(c *MappingConfig) { c.MatchStrategies[0].Modes["boundary"] = "overlaps" }, "匹配方式无效"},
		{"方式引用不存在条件", func(c *MappingConfig) { c.MatchStrategies[0].Modes["missing"] = matchModeWithin }, "不存在的条件"},
		{"非空间配 Y", func(c *MappingConfig) { c.MatchStrategies[0].Modes["boundary"] = matchModeValue }, "只有空间匹配才能配置 Y 字段"},
		{"Y 引用无效字段", func(c *MappingConfig) { c.MatchStrategies[0].SourceY["boundary"] = "bad" }, "Y 字段无效"},
		{"XY 相同", func(c *MappingConfig) { c.MatchStrategies[0].SourceY["boundary"] = "x" }, "X、Y 字段不能相同"},
	}
	for _, item := range cases {
		config := MappingConfig{
			MatchStrategies: []MatchStrategy{{
				Key: "空间", Match: map[string]string{"boundary": "x"},
				Modes: map[string]string{"boundary": matchModeWithin}, SourceY: map[string]string{"boundary": "y"},
			}},
			FieldMap: map[string]FieldMap{"name": {From: []string{"geo"}}},
		}
		item.edit(&config)
		err := ValidateMapping(output, config)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Errorf("%s: err=%v, want %q", item.name, err, item.want)
		}
	}
	types := []SubjectTypeSchema{
		{Type: "community", Fields: []SubjectFieldSchema{{Key: "boundary", Type: "text"}}},
		{Type: "bad", Fields: []SubjectFieldSchema{{Key: "boundary", Type: "number"}}},
		{Type: "array", Fields: []SubjectFieldSchema{{Key: "boundary", Type: "array"}}},
	}
	if err := validateSpatialMappingTargets("community", valid, types); err != nil {
		t.Fatalf("文本字段应允许空间匹配: %v", err)
	}
	if err := validateSpatialMappingTargets("bad", valid, types); err == nil {
		t.Fatal("数字字段不应允许空间匹配")
	}
	if err := validateSpatialMappingTargets("array", valid, types); err == nil {
		t.Fatal("数组字段不应允许空间匹配")
	}
	missing := valid
	missing.MatchStrategies = []MatchStrategy{{
		Key: "空间", Match: map[string]string{"ghost": "x"}, Modes: map[string]string{"ghost": matchModeWithin},
	}}
	if err := validateSpatialMappingTargets("community", missing, types); err == nil {
		t.Fatal("主体缺少 GeoJSON 字段应报错")
	}
}

func TestSpatialWKTParser(t *testing.T) {
	wkt := "MULTIPOLYGON (((0 0, 10 0, 10 10, 0 10, 0 0)))"
	geometry, err := parseSpatialGeometryValue(engineTestJSON(wkt))
	if err != nil {
		t.Fatal(err)
	}
	if !geometryCoversPoint(geometry, spatialPoint{X: 5, Y: 5}) || geometryCoversPoint(geometry, spatialPoint{X: 15, Y: 5}) {
		t.Fatal("WKT multipolygon contains wrong")
	}
	// geo.grid 里的裸嵌套坐标(省略 MULTIPOLYGON 关键字)
	bare := "(((0 0, 10 0, 10 10, 0 10, 0 0)))"
	geometry, err = parseSpatialGeometryValue(engineTestJSON(bare))
	if err != nil {
		t.Fatal(err)
	}
	if !geometryCoversPoint(geometry, spatialPoint{X: 5, Y: 5}) {
		t.Fatal("bare WKT coordinates should be parsed as multipolygon")
	}
	polygon := "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), (3 3, 3 7, 7 7, 7 3, 3 3))"
	geometry, err = parseSpatialGeometryValue(engineTestJSON(polygon))
	if err != nil {
		t.Fatal(err)
	}
	if geometryCoversPoint(geometry, spatialPoint{X: 5, Y: 5}) || !geometryCoversPoint(geometry, spatialPoint{X: 1, Y: 1}) {
		t.Fatal("WKT polygon with hole wrong")
	}
}

func TestSpatialGridIndexMatchesBruteForce(t *testing.T) {
	subjects := []spatialSubject{
		{Subject: &Subject{ID: "a"}, Geometry: mustParseSpatial(t, `{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}`)},
		{Subject: &Subject{ID: "b"}, Geometry: mustParseSpatial(t, `{"type":"Polygon","coordinates":[[[20,20],[30,20],[30,30],[20,30],[20,20]]]}`)},
	}
	grid := buildSpatialGridIndex(subjects)
	found := map[string]bool{}
	grid.forEachCandidate(pointGeometry(spatialPoint{X: 5, Y: 5}).BBox, func(index int) bool {
		if spatialRelationMatch(matchModeWithin, pointGeometry(spatialPoint{X: 5, Y: 5}), subjects[index].Geometry) {
			found[subjects[index].Subject.ID] = true
		}
		return true
	})
	if !found["a"] || found["b"] {
		t.Fatalf("grid candidate mismatch: %v", found)
	}
}

func mustParseSpatial(t *testing.T, value string) *spatialGeometry {
	t.Helper()
	geometry, err := parseSpatialGeometryValue(json.RawMessage(value))
	if err != nil {
		t.Fatal(err)
	}
	return geometry
}

func TestLinkMappingAllowsMultipleSpatialMatches(t *testing.T) {
	first := spatialTestSubject("a", "小区A", spatialTestSquare)
	second := spatialTestSubject("b", "小区B", `{"type":"Polygon","coordinates":[[[2,2],[8,2],[8,8],[2,8],[2,2]]]}`)
	row := GovernedRow{Row: 2, RawRecordID: "raw-1", Values: engineTestValues(map[string]string{"jing_du": `"5"`, "wei_du": `"5"`})}
	linkMapping := Mapping{
		ID: "link", TargetSubjectType: "community",
		Mapping: MappingConfig{
			Mode: "link",
			MatchStrategies: []MatchStrategy{{
				Key: "空间", Match: map[string]string{"boundary": "jing_du"},
				Modes: map[string]string{"boundary": matchModeWithin}, SourceY: map[string]string{"boundary": "wei_du"},
			}},
		},
	}
	links, issues, _ := ComputeRecordLinks("案件.xlsx", Source{ID: "s"}, Pipeline{ID: "p"}, []Mapping{linkMapping}, []Subject{first, second}, []GovernedRow{row})
	if len(issues) != 0 || len(links) != 2 {
		t.Fatalf("空间关联应命中的多份档案都建立关联: links=%+v issues=%+v", links, issues)
	}
	copyMapping := linkMapping
	copyMapping.Mapping.Mode = "copy"
	copyMapping.Mapping.FieldMap = map[string]FieldMap{"name": {From: []string{"name"}}}
	_, issues, _ = ComputePreview("案件.xlsx", Source{ID: "s"}, Pipeline{ID: "p"}, []Mapping{copyMapping}, []Subject{first, second}, []GovernedRow{row})
	if len(issues) != 1 || issues[0].Code != "ambiguous_subject" {
		t.Fatalf("复制字段映射命中多份仍应报歧义: %+v", issues)
	}
}
