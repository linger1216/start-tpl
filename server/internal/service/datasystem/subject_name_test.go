package datasystem

import (
	"encoding/json"
	"testing"
)

func TestSubjectNameUsesNameFieldBeforeAddress(t *testing.T) {
	mapping := Mapping{
		Mapping: MappingConfig{FieldMap: map[string]FieldMap{
			"xing_ming":      {From: []string{"reporter"}},
			"ju_zhu_di_zhi":  {From: []string{"biao_zhun_di_zhi"}},
			"shou_ji_hao_ma": {From: []string{"contactinfo"}},
		}},
	}
	row := GovernedRow{Row: 2, Values: map[string]GovernedValue{
		"reporter":         {Value: json.RawMessage(`"朱先生"`), InputHeaders: []string{"投诉人"}},
		"biao_zhun_di_zhi": {Value: json.RawMessage(`"上海市闵行区都会路"`), InputHeaders: []string{"标准地址"}},
		"contactinfo":      {Value: json.RawMessage(`"13800138000"`), InputHeaders: []string{"投诉人手机号"}},
	}}
	name := subjectNameFromRow(compileMapping(mapping, nil), row)
	if name != "朱先生" {
		t.Fatalf("name = %q, want 朱先生", name)
	}
}

func TestSubjectNameEmptyWithoutNameField(t *testing.T) {
	mapping := Mapping{
		Mapping: MappingConfig{FieldMap: map[string]FieldMap{
			"ju_zhu_di_zhi":  {From: []string{"biao_zhun_di_zhi"}},
			"shou_ji_hao_ma": {From: []string{"contactinfo"}},
		}},
	}
	row := GovernedRow{Row: 2, Values: map[string]GovernedValue{
		"biao_zhun_di_zhi": {Value: json.RawMessage(`"上海市闵行区都会路"`), InputHeaders: []string{"标准地址"}},
		"contactinfo":      {Value: json.RawMessage(`"13800138000"`), InputHeaders: []string{"投诉人手机号"}},
	}}
	if name := subjectNameFromRow(compileMapping(mapping, nil), row); name != "" {
		t.Fatalf("没有姓名字段时应留空, got %q", name)
	}
}
