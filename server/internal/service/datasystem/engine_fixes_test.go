package datasystem

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestGovernRowsFromKeepsRowNumberOffsetAcrossEmptyRows(t *testing.T) {
	config := SourceConfig{Fields: []SourceField{{Key: "name", Label: "姓名"}}}
	output := OutputSchema{Fields: []OutputField{{Key: "name", Label: "姓名", Type: "text", FromRaw: "name"}}}
	rows := []map[string]string{{"name": "  "}, {"name": "甲"}}
	governed, issues, err := GovernRowsFrom(config, nil, output, rows, 500)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("issues=%+v", issues)
	}
	if len(governed) != 1 || governed[0].Row != 502 {
		t.Fatalf("governed=%+v", governed)
	}
	rawIndex := governed[0].Row - 500 - 1
	if rawIndex != 1 {
		t.Fatalf("rawIndex=%d", rawIndex)
	}
}

func TestValidateSourceRejectsMismatchedConfigBlocks(t *testing.T) {
	fields := []SourceField{{Key: "a", Label: "A"}}
	httpConfig := &HTTPSource{URL: "https://example.com/rows", Method: "GET"}
	dbConfig := &DatabaseSource{Type: "mysql", Host: "h", Port: 3306, Name: "db", User: "u", Table: "t"}
	excelConfig := &ExcelSource{Sheet: "Sheet1", HeaderRow: 1, DataStartRow: 2}
	cases := []struct {
		name   string
		kind   string
		config SourceConfig
	}{
		{"excel 携带接口配置", SourceTypeExcel, SourceConfig{Fields: fields, Excel: excelConfig, HTTP: httpConfig}},
		{"excel 携带数据库配置", SourceTypeExcel, SourceConfig{Fields: fields, Excel: excelConfig, Database: dbConfig}},
		{"接口携带数据库配置", SourceTypeHTTP, SourceConfig{Fields: fields, HTTP: httpConfig, Database: dbConfig}},
		{"数据库携带接口配置", SourceTypeDatabase, SourceConfig{Fields: fields, Database: dbConfig, HTTP: httpConfig}},
	}
	for _, item := range cases {
		if err := ValidateSource(item.kind, item.config); err == nil {
			t.Fatalf("%s: 应拒绝混配的配置块", item.name)
		}
	}
}

func TestNormalizeSubjectFieldsRejectsInvalidKey(t *testing.T) {
	if _, err := normalizeSubjectFields([]SubjectFieldSchema{{Key: strings.Repeat("a", 129), Label: "过长", Type: "text"}}); err == nil {
		t.Fatal("超过 128 字符的字段键应拒绝")
	}
	if _, err := normalizeSubjectFields([]SubjectFieldSchema{{Key: "a\x00b", Label: "控制字符", Type: "text"}}); err == nil {
		t.Fatal("含控制字符的字段键应拒绝")
	}
}

func TestEqualValueNormalizesArrayWhitespace(t *testing.T) {
	left := json.RawMessage(`["a","b"]`)
	right := json.RawMessage(`[ "a" , "b" ]`)
	if !EqualValue(left, right) {
		t.Fatal("同一数组的不同空白格式应视为相同值")
	}
	if EqualValue(left, json.RawMessage(`["b","a"]`)) {
		t.Fatal("顺序不同的数组不应视为相同值")
	}
}

func TestGovernRowsConcurrentPreservesOrder(t *testing.T) {
	config := SourceConfig{Fields: []SourceField{{Key: "value", Label: "值"}}}
	steps := []Step{{OperatorID: "trim", Inputs: map[string]string{"value": "value"}, Outputs: map[string]string{"value": "value"}}}
	output := OutputSchema{Fields: []OutputField{{Key: "value", Type: "text"}}}
	rows := make([]map[string]string, 0, 40)
	for index := range 40 {
		rows = append(rows, map[string]string{"value": fmt.Sprintf(" 行-%02d ", index)})
	}
	governed, issues, err := GovernRowsFrom(config, steps, output, rows, 100)
	if err != nil || len(issues) != 0 || len(governed) != len(rows) {
		t.Fatalf("rows=%d issues=%+v err=%v", len(governed), issues, err)
	}
	for index, row := range governed {
		if row.Row != 101+index || string(row.Values["value"].Value) != fmt.Sprintf(`"行-%02d"`, index) {
			t.Fatalf("第 %d 行顺序/值不对: row=%d value=%s", index, row.Row, row.Values["value"].Value)
		}
	}
}
