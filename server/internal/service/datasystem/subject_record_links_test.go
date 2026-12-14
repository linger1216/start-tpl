package datasystem

import (
	"encoding/json"
	"testing"
)

func TestValidateLinkMappingAllowsNoWrites(t *testing.T) {
	output := OutputSchema{Fields: []OutputField{{Key: "手机号", Type: "text"}}}
	config := MappingConfig{
		Mode:            "link",
		MatchStrategies: []MatchStrategy{{Key: "手机号", Match: map[string]string{"shou_ji_hao_ma": "手机号"}}},
	}
	if err := ValidateMapping(output, config); err != nil {
		t.Fatalf("仅关联映射不应要求写入字段: %v", err)
	}
	config.OnMissing = "create"
	if err := ValidateMapping(output, config); err == nil {
		t.Fatal("仅关联映射不能新建档案")
	}
}

func TestComputeRecordLinksMatchesExistingSubject(t *testing.T) {
	subject := Subject{
		ID: "person-1", SubjectName: "张三", SubjectType: "people", Status: 1,
		Attrs: map[string]Attribute{
			"shou_ji_hao_ma": {Type: "text", Value: json.RawMessage(`"13800138000"`)},
		},
	}
	mapping := Mapping{
		ID: "mapping-1", TargetSubjectType: "people", Status: 1,
		Mapping: MappingConfig{
			Mode:            "link",
			MatchStrategies: []MatchStrategy{{Key: "手机号", Match: map[string]string{"shou_ji_hao_ma": "手机号"}}},
		},
	}
	row := GovernedRow{
		Row: 3, RawRecordID: "raw-1",
		Values: map[string]GovernedValue{
			"手机号": {Type: "text", Value: json.RawMessage(`"13800138000"`)},
		},
	}
	links, issues, _ := ComputeRecordLinks("诉件.xlsx", Source{ID: "source-1"}, Pipeline{ID: "pipeline-1"}, []Mapping{mapping}, []Subject{subject}, []GovernedRow{row})
	if len(issues) != 0 {
		t.Fatalf("issues=%+v", issues)
	}
	if len(links) != 1 || links[0].SubjectID != "person-1" || links[0].RawRecordID != "raw-1" {
		t.Fatalf("links=%+v", links)
	}
	changes, _, _ := ComputePreview("诉件.xlsx", Source{ID: "source-1"}, Pipeline{ID: "pipeline-1"}, []Mapping{mapping}, []Subject{subject}, []GovernedRow{row})
	if len(changes) != 0 {
		t.Fatalf("仅关联映射不应产生字段变更: %+v", changes)
	}
}
