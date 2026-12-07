package datasystem

import (
	"strings"
	"testing"
)

func TestOperatorRegistryHasStableSlots(t *testing.T) {
	trim, found := FindOperator("trim")
	if !found || len(trim.Inputs) != 1 || len(trim.Outputs) != 1 {
		t.Fatalf("trim 注册项缺失或槽位不符: %+v", trim)
	}
	split, found := FindOperator("split_contact")
	if !found || len(split.Outputs) != 2 {
		t.Fatalf("split_contact 应有两个输出槽: %+v", split)
	}
	if _, found := FindOperator("normalize_date"); !found {
		t.Fatal("日期标准化应按稳定 ID 注册")
	}
	if _, found := FindOperator("normalize_date_dmy_slash"); found {
		t.Fatal("日期标准化只保留一个,不应再有按格式拆分的算子")
	}
	if _, found := FindOperator("nope"); found {
		t.Fatal("未知 ID 不应被找到")
	}
	for _, def := range ListOperators("") {
		if strings.ContainsAny(def.ID, "/ ") {
			t.Fatalf("算子 ID 必须 URL-safe: %q", def.ID)
		}
		if def.Run == nil {
			t.Fatalf("算子 %s 缺少执行函数", def.ID)
		}
	}
}

func TestListOperatorsFiltersKeyword(t *testing.T) {
	if defs := ListOperators(""); len(defs) != 4 {
		t.Fatalf("内置算子应为 4 个(去除空格/去除脏字符/联系人拆分/日期标准化),实际 %d", len(defs))
	}
	if results := ListOperators("日期标准化"); len(results) != 1 || results[0].ID != "normalize_date" {
		t.Fatalf("日期标准化只应命中一个算子: %+v", results)
	}
	if results := ListOperators("手机号"); len(results) != 1 || results[0].ID != "split_contact" {
		t.Fatalf("按说明过滤结果不符: %+v", results)
	}
	if results := ListOperators("首尾"); len(results) != 1 || results[0].ID != "trim" {
		t.Fatalf("首尾空格应命中 trim: %+v", results)
	}
}

func TestCleanTextOperator(t *testing.T) {
	cases := map[string]string{
		"张 三　":            "张三",
		"李四（13800138000）": "李四13800138000",
		"A-001\t":         "A001",
		"a​b\x00!":        "ab",
		" José Núñez ":    "JoséNúñez",
	}
	for input, want := range cases {
		got := cleanText(input)
		if got != want {
			t.Fatalf("cleanText(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestValidatePipelineChecksSlots(t *testing.T) {
	source := SourceConfig{Sheet: "S", HeaderRow: 1, DataStartRow: 2, Fields: []SourceField{{Key: "a", Header: "A"}}}
	output := OutputSchema{Fields: []OutputField{{Key: "a", Type: "text"}}}
	if err := ValidatePipeline(source, []Step{{OperatorID: ""}}, output); err == nil {
		t.Fatal("缺少 operatorId 的步骤应被拒绝")
	}
	unknown := Step{OperatorID: "nope", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "a"}}
	if err := ValidatePipeline(source, []Step{unknown}, output); err == nil || !strings.Contains(err.Error(), "未知的治理算子") {
		t.Fatalf("未知算子应报错: %v", err)
	}
	missingInput := Step{OperatorID: "trim", Outputs: map[string]string{"value": "a"}}
	if err := ValidatePipeline(source, []Step{missingInput}, output); err == nil {
		t.Fatal("缺少输入槽绑定应被拒绝")
	}
	duplicate := Step{OperatorID: "split_contact",
		Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"name": "x", "phone": "x"}}
	if err := ValidatePipeline(source, []Step{duplicate}, OutputSchema{Fields: []OutputField{{Key: "x", Type: "text"}}}); err == nil {
		t.Fatal("同一算子两个输出槽绑定同一业务键应被拒绝")
	}
	ok := Step{OperatorID: "trim", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "a"}}
	if err := ValidatePipeline(source, []Step{ok}, output); err != nil {
		t.Fatalf("合法步骤应通过: %v", err)
	}
	unknownParam := Step{OperatorID: "trim", Inputs: map[string]string{"value": "a"},
		Outputs: map[string]string{"value": "a"}, Params: map[string]string{"nope": "x"}}
	if err := ValidatePipeline(source, []Step{unknownParam}, output); err == nil || !strings.Contains(err.Error(), "未知的参数") {
		t.Fatalf("未知参数应报错: %v", err)
	}
	splitStep := Step{OperatorID: "split_contact", Inputs: map[string]string{"value": "a"},
		Outputs: map[string]string{"name": "n", "phone": "p"}, Params: map[string]string{"separator": ","}}
	if err := ValidatePipeline(source, []Step{splitStep},
		OutputSchema{Fields: []OutputField{{Key: "n", Type: "text"}, {Key: "p", Type: "text"}}}); err != nil {
		t.Fatalf("带自定义分隔符的联系人拆分应通过: %v", err)
	}
}
