package datasystem

import (
	"encoding/json"
	"testing"
)

func geometryTestReasonSubject(attrs map[string]string) Subject {
	subject := Subject{ID: "s1", SubjectName: "龙湖天钜", SubjectType: "community", Attrs: map[string]Attribute{}}
	for key, value := range attrs {
		subject.Attrs[key] = Attribute{Type: "text", Label: map[string]string{
			"community_code": "小区编号",
			"boundary":       "边界",
		}[key], Value: json.RawMessage(`"` + value + `"`)}
	}
	return subject
}

func TestSubjectRecordReasonExactMatch(t *testing.T) {
	config := MappingConfig{MatchStrategies: []MatchStrategy{{Key: "精确匹配", Match: map[string]string{"community_code": "community_code"}}}}
	subject := geometryTestReasonSubject(map[string]string{"community_code": "336"})
	source := subjectRecordSource{fields: []SubjectRecordField{{Key: "community_code", Label: "小区编号"}}}
	outputLabels := map[string]string{"community_code": "小区编号"}
	got := subjectRecordReason(config, subject, source, outputLabels)
	if got != "按「小区编号」相同(336)关联" {
		t.Fatalf("got %q", got)
	}
}

func TestSubjectRecordReasonSpatialWithin(t *testing.T) {
	config := MappingConfig{MatchStrategies: []MatchStrategy{{
		Key:     "空间匹配",
		Match:   map[string]string{"boundary": "center_lng"},
		Modes:   map[string]string{"boundary": "within"},
		SourceY: map[string]string{"boundary": "center_lat"},
	}}}
	subject := geometryTestReasonSubject(map[string]string{"boundary": "MULTIPOLYGON (((0 0, 1 0, 1 1, 0 1, 0 0)))"})
	source := subjectRecordSource{}
	outputLabels := map[string]string{"center_lng": "中心经度", "center_lat": "中心纬度"}
	got := subjectRecordReason(config, subject, source, outputLabels)
	if got != "源数据的「中心经度、中心纬度」落在本档案「边界」内" {
		t.Fatalf("got %q", got)
	}
}

func TestSubjectRecordReasonSpatialContains(t *testing.T) {
	config := MappingConfig{MatchStrategies: []MatchStrategy{{
		Key:   "空间匹配",
		Match: map[string]string{"boundary": "boundary"},
		Modes: map[string]string{"boundary": "contains"},
	}}}
	subject := geometryTestReasonSubject(map[string]string{"boundary": "MULTIPOLYGON (((0 0, 1 0, 1 1, 0 1, 0 0)))"})
	source := subjectRecordSource{fields: []SubjectRecordField{{Key: "boundary", Label: "边界"}}}
	got := subjectRecordReason(config, subject, source, nil)
	if got != "源数据的「边界」包含本档案「边界」" {
		t.Fatalf("got %q", got)
	}
}

func TestSubjectRecordReasonJoinsStrategies(t *testing.T) {
	config := MappingConfig{MatchStrategies: []MatchStrategy{
		{Key: "s1", Match: map[string]string{"community_code": "community_code"}},
		{Key: "s2", Match: map[string]string{"community_code": "other_code"}},
	}}
	subject := geometryTestReasonSubject(map[string]string{"community_code": "336"})
	source := subjectRecordSource{fields: []SubjectRecordField{
		{Key: "community_code", Label: "小区编号"},
		{Key: "other_code", Label: "旧编号"},
	}}
	got := subjectRecordReason(config, subject, source, nil)
	want := "按「小区编号」相同(336)关联；或 按本档案「小区编号」与源数据「旧编号」相同(336)关联"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
