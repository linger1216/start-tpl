package task

import (
	"testing"

	"stacktpl/server/internal/library/reportspec"
)

// TestValidateSubmittedReportValueAcceptsComposedObjectSnapshot 校验对象填报组合快照按数据行而非整体壳对象校验
func TestValidateSubmittedReportValueAcceptsComposedObjectSnapshot(t *testing.T) {
	schema := &reportspec.Schema{
		Kind: reportspec.KindObject,
		Fields: []reportspec.Field{{
			Id: "name", Label: "名称", Type: reportspec.TypeText, Required: true,
		}},
	}
	composed := composedReportValueOf(
		[]ReportComposedRow{{Row: map[string]any{"name": "甲方"}}}, "t1", "创建人",
	)
	if err := validateSubmittedReportValue(schema, composed); err != nil {
		t.Fatalf("合法组合快照应通过校验,得到 %v", err)
	}
	invalidComposed := composedReportValueOf(
		[]ReportComposedRow{{Row: map[string]any{"other": "x"}}}, "t1", "创建人",
	)
	if err := validateSubmittedReportValue(schema, invalidComposed); err == nil {
		t.Fatal("组合快照中的非法行应被拒绝")
	}
	if err := validateSubmittedReportValue(schema, map[string]any{"name": "单行"}); err != nil {
		t.Fatalf("普通单行对象应通过校验,得到 %v", err)
	}
	if err := validateSubmittedReportValue(schema, map[string]any{"other": "x"}); err == nil {
		t.Fatal("普通单行对象缺必填字段应被拒绝")
	}
}
