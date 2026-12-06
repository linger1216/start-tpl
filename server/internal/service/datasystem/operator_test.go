package datasystem

import "testing"

func TestValidateOperatorGuardsParams(t *testing.T) {
	if err := ValidateOperator(OperatorTrim, StepParams{}); err != nil {
		t.Fatalf("trim 不应要求参数: %v", err)
	}
	if err := ValidateOperator(OperatorNormalizeDate, StepParams{}); err == nil {
		t.Fatal("日期标准化缺格式应报错")
	}
	if err := ValidateOperator(OperatorNormalizeDate, StepParams{Formats: []string{"DD/MM/YYYY"}}); err != nil {
		t.Fatalf("合法格式被拒: %v", err)
	}
	if err := ValidateOperator(OperatorNormalizeDate, StepParams{Formats: []string{"???"}}); err == nil {
		t.Fatal("未知格式应报错")
	}
	if err := ValidateOperator(OperatorSplitContact, StepParams{Formats: []string{"YYYY-MM-DD"}}); err == nil {
		t.Fatal("拆分不需要日期格式")
	}
	if err := ValidateOperator("nope", StepParams{}); err == nil {
		t.Fatal("未知操作应报错")
	}
}

func TestPipelineRequiresOperatorReference(t *testing.T) {
	source := SourceConfig{Sheet: "S", HeaderRow: 1, DataStartRow: 2, Fields: []SourceField{{Key: "a", Header: "A"}}}
	output := OutputSchema{Fields: []OutputField{{Key: "a", Type: "text"}}}
	step := Step{Op: "trim", Input: "a", Output: "a"}
	if err := ValidatePipeline(source, []Step{step}, output); err == nil {
		t.Fatal("缺少 operatorId 的步骤应被拒绝")
	}
	step.OperatorID = "op-1"
	if err := ValidatePipeline(source, []Step{step}, output); err != nil {
		t.Fatalf("带算子引用的步骤应通过: %v", err)
	}
}
