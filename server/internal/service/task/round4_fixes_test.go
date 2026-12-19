package task

import (
	"encoding/json"
	"strings"
	"testing"

	"stacktpl/server/internal/library/reportspec"
)

func TestReadOnlyReportFieldsChecksNestedArrayItems(t *testing.T) {
	schema := &reportspec.Schema{
		Fields: []reportspec.Field{{
			Id: "items", Label: "明细", Type: reportspec.TypeArray,
			ItemFields: []reportspec.Field{{
				Id: "code", Label: "编码", Type: "text", ReadOnly: true,
				DefaultValue: json.RawMessage(`"X"`),
			}},
		}},
	}
	bad := []map[string]any{{"items": []any{map[string]any{"code": "Y"}}}}
	if err := assertReadOnlyReportFields(schema, bad); err == nil || !strings.Contains(err.Error(), "编码") {
		t.Fatalf("嵌套只读字段被改写时应拒绝，得到 %v", err)
	}
	good := []map[string]any{{"items": []any{map[string]any{"code": "X"}}}}
	if err := assertReadOnlyReportFields(schema, good); err != nil {
		t.Fatalf("保持默认值的嵌套只读字段应通过: %v", err)
	}
}

func TestReportExcelSnapshotExcludesUnsubmittedDraft(t *testing.T) {
	children := []ReportChild{{
		TaskId: "child-1", Name: "子任务", Submitted: false,
		Draft: json.RawMessage(`{"fileId":"draft-file"}`),
	}, {
		TaskId: "child-2", Name: "已提交", Submitted: true,
		Payload: json.RawMessage(`{"fileId":"submitted-file"}`),
	}}
	snapshot := reportExcelSnapshotOf("parent", nil, children, false, true)
	ids, _ := snapshot["fileIds"].([]string)
	if len(ids) != 1 || ids[0] != "submitted-file" {
		t.Fatalf("快照只能包含已提交文件，得到 %#v", ids)
	}
	sources := reportExcelSourcesOf("parent", nil, children, false, true)
	if len(sources) != 2 || sources[0].Submitted || !sources[1].Submitted {
		t.Fatalf("展示口径应保留未提交提示，得到 %#v", sources)
	}
}
