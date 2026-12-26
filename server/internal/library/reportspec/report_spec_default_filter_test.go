package reportspec_test

import (
	"encoding/json"
	"strings"
	"testing"

	"stacktpl/server/internal/library/reportspec"
)

// TestValidateSchemaChecksDefaultValueAgainstFieldType 校验默认值必须符合字段类型与选项
func TestValidateSchemaChecksDefaultValueAgainstFieldType(t *testing.T) {
	textSchema := func() *reportspec.Schema {
		return &reportspec.Schema{
			Id: "form1", Kind: reportspec.KindObject,
			Fields: []reportspec.Field{{
				Id: "name", Label: "名称", Type: reportspec.TypeText,
				DefaultValue: json.RawMessage(`5`),
			}},
		}
	}
	if err := reportspec.ValidateSchema(textSchema()); err == nil || !strings.Contains(err.Error(), "默认值") {
		t.Fatalf("文本字段数字默认值应拒绝,得到 %v", err)
	}

	selectSchema := func() *reportspec.Schema {
		return &reportspec.Schema{
			Id: "form1", Kind: reportspec.KindObject,
			Fields: []reportspec.Field{{
				Id: "level", Label: "级别", Type: reportspec.TypeSelect,
				Options: []string{"high", "low"}, DefaultValue: json.RawMessage(`"other"`),
			}},
		}
	}
	if err := reportspec.ValidateSchema(selectSchema()); err == nil || !strings.Contains(err.Error(), "默认值") {
		t.Fatalf("选择字段非选项默认值应拒绝,得到 %v", err)
	}

	validSchema := &reportspec.Schema{
		Id: "form1", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{
			{Id: "name", Label: "名称", Type: reportspec.TypeText, DefaultValue: json.RawMessage(`"默认"`)},
			{Id: "count", Label: "数量", Type: reportspec.TypeInteger, DefaultValue: json.RawMessage(`5`)},
			{Id: "level", Label: "级别", Type: reportspec.TypeSelect, Options: []string{"high", "low"}, DefaultValue: json.RawMessage(`"low"`)},
		},
	}
	if err := reportspec.ValidateSchema(validSchema); err != nil {
		t.Fatalf("合法默认值应通过,得到 %v", err)
	}
}

// TestFilterRowsTrimsConditionField 校验过滤条件字段名两端空白不影响匹配
func TestFilterRowsTrimsConditionField(t *testing.T) {
	rows := []map[string]any{{"region": "east", "score": 1.0}}
	matched := reportspec.FilterRows(rows, []reportspec.Filter{{Field: " region ", Value: "east"}})
	if len(matched) != 1 {
		t.Fatalf("字段带空白的条件应匹配到 1 行,得到 %d", len(matched))
	}
	if !reportspec.RowMatchesFilter(rows[0], []reportspec.Filter{{Field: "\tregion\n", Value: "east"}}) {
		t.Fatal("RowMatchesFilter 应按 trim 后的字段名匹配")
	}
}
