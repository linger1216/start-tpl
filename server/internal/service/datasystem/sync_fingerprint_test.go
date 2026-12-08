package datasystem

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRowsFingerprintIgnoresOrder(t *testing.T) {
	first := []windowRow{
		{Key: "1", Cells: map[string]string{"name": "张三", "phone": "139"}},
		{Key: "2", Cells: map[string]string{"name": "李四", "phone": "138"}},
	}
	second := []windowRow{first[1], first[0]}
	if rowsFingerprint(first) != rowsFingerprint(second) {
		t.Fatal("同样内容换个顺序,指纹应该相同")
	}
	// 切片复制的是结构体,Cells 是同一份 map,必须换一份再改。
	second[0].Cells = map[string]string{"name": "李四", "phone": "137"}
	if rowsFingerprint(first) == rowsFingerprint(second) {
		t.Fatal("内容变了,指纹应该不同")
	}
}

func TestSourceConfigLegacyFlatJSON(t *testing.T) {
	var config SourceConfig
	if err := json.Unmarshal([]byte(`{"sheet":"Sheet1","headerRow":1,"dataStartRow":2,"fields":[{"key":"a","header":"A"}]}`), &config); err != nil {
		t.Fatal(err)
	}
	if config.Excel == nil || config.Excel.Sheet != "Sheet1" || config.Excel.HeaderRow != 1 || config.Excel.DataStartRow != 2 {
		t.Fatalf("旧格式应该搬进 Excel 块, got %+v", config.Excel)
	}
}

func TestValidateSourceRejectsMismatchedBlock(t *testing.T) {
	fields := []SourceField{{Key: "a", Header: "A"}}
	config := SourceConfig{
		Fields: fields,
		Excel:  &ExcelSource{Sheet: "Sheet1", HeaderRow: 1, DataStartRow: 2},
		HTTP:   &HTTPSource{URL: "https://example.com/rows", Method: "GET"},
	}
	err := ValidateSource(SourceTypeHTTP, config)
	if err == nil || !strings.Contains(err.Error(), "Excel") {
		t.Fatalf("接口源带 Excel 参数应该报错, got %v", err)
	}
}
