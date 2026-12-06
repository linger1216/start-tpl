package datasystem

import "testing"

func TestPreviewOperatorRunsSamples(t *testing.T) {
	trimSamples, err := PreviewOperator(Operator{Op: OperatorTrim, Params: StepParams{}}, []string{" 张三 "})
	if err != nil || len(trimSamples) != 1 || trimSamples[0].Outputs["输出"] != "张三" {
		t.Fatalf("trim preview: %+v err=%v", trimSamples, err)
	}
	split, err := PreviewOperator(Operator{Op: OperatorSplitContact, Params: StepParams{}}, []string{"李四(138 0013 8000)"})
	if err != nil || split[0].Outputs["姓名"] != "李四" || split[0].Outputs["手机号"] != "13800138000" {
		t.Fatalf("split preview: %+v err=%v", split, err)
	}
	bad, err := PreviewOperator(Operator{Op: OperatorSplitContact, Params: StepParams{}}, []string{"无手机号"})
	if err != nil || bad[0].Error == "" {
		t.Fatalf("split 失败应带错误: %+v err=%v", bad, err)
	}
	date, err := PreviewOperator(Operator{Op: OperatorNormalizeDate, Params: StepParams{Formats: []string{"DD/MM/YYYY"}}}, []string{"05/12/2026"})
	if err != nil || date[0].Outputs["输出"] != "2026-12-05" {
		t.Fatalf("date preview: %+v err=%v", date, err)
	}
}
