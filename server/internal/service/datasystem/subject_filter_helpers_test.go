package datasystem

import (
	"encoding/json"
	"strings"
	"testing"
)

// 校验档案字段筛选的 JSON 路径转义字段名里的反斜杠与引号。
func TestSubjectValueJSONPathEscapesField(t *testing.T) {
	if got := subjectValueJSONPath("a.b"); got != `$."a.b".value` {
		t.Fatalf("点号字段路径错误: %q", got)
	}
	if got := subjectValueJSONPath(`x"y\z`); got != `$."x\"y\\z".value` {
		t.Fatalf("特殊字符转义错误: %q", got)
	}
}

// 校验标量筛选与数组筛选生成参数化查询条件，数组 JSON 值走包含或等值双分支。
func TestSubjectFieldFilterWhereMatchesScalarAndArray(t *testing.T) {
	sql, args := subjectFieldFilterWhere(SubjectFieldFilter{Field: "status", Type: "text", Value: "open"})
	if sql != "JSON_UNQUOTE(JSON_EXTRACT(attrs_json, ?)) = ?" || len(args) != 2 || args[0] != `$."status".value` || args[1] != "open" {
		t.Fatalf("标量筛选条件错误: %q %#v", sql, args)
	}
	sql, args = subjectFieldFilterWhere(SubjectFieldFilter{Field: "tags", Type: "array", Value: "标签A"})
	if !strings.HasPrefix(sql, "JSON_CONTAINS(JSON_EXTRACT(attrs_json, ?), JSON_QUOTE(?))") || len(args) != 2 || args[0] != `$."tags".value` || args[1] != "标签A" {
		t.Fatalf("数组文本元素筛选条件错误: %q %#v", sql, args)
	}
	sql, args = subjectFieldFilterWhere(SubjectFieldFilter{Field: "tags", Type: "array", Value: `["标签A","标签B"]`})
	if !strings.Contains(sql, " OR ") || len(args) != 4 || args[0] != `$."tags".value` || args[1] != `["标签A","标签B"]` || args[2] != `$."tags".value` || args[3] != `["标签A","标签B"]` {
		t.Fatalf("数组 JSON 值筛选条件错误: %q %#v", sql, args)
	}
	sql, args = subjectFieldFilterWhere(SubjectFieldFilter{Field: "flag", Type: "boolean", Value: "true"})
	if sql != "JSON_UNQUOTE(JSON_EXTRACT(attrs_json, ?)) = ?" || args[1] != "true" {
		t.Fatalf("布尔筛选应走标量等值: %q %#v", sql, args)
	}
}

// 校验数组字段筛选选项会展开元素，标量字段只返回非空标量文本。
func TestSubjectFilterTokensExtractsScalarValues(t *testing.T) {
	tokens := subjectFilterTokens("array", json.RawMessage(`["a", 1, null, {"x":1}, " ", "b"]`))
	if len(tokens) != 3 || tokens[0] != "a" || tokens[1] != "1" || tokens[2] != "b" {
		t.Fatalf("数组元素提取错误: %#v", tokens)
	}
	for _, raw := range []string{`"a"`, `not-array`, `{"a":1}`, `[]`} {
		if got := subjectFilterTokens("array", json.RawMessage(raw)); len(got) != 0 {
			t.Fatalf("非法数组 %s 应返回空: %#v", raw, got)
		}
	}
	if got := subjectFilterTokens("text", json.RawMessage(`" 张三 "`)); len(got) != 1 || got[0] != " 张三 " {
		t.Fatalf("文本标量提取错误: %#v", got)
	}
	if got := subjectFilterTokens("boolean", json.RawMessage(`true`)); len(got) != 1 || got[0] != "true" {
		t.Fatalf("布尔标量提取错误: %#v", got)
	}
	for _, raw := range []string{``, `null`, `{"a":1}`, `[1,2]`, `"   "`} {
		if got := subjectFilterScalarToken(json.RawMessage(raw)); got != "" {
			t.Fatalf("%s 不应成为标量选项: %q", raw, got)
		}
	}
}

// 校验字段筛选参数的数量、字段名、类型、取值和长度限制。
func TestValidateSubjectFieldFiltersRejectsInvalidInputs(t *testing.T) {
	if err := ValidateSubjectFieldFilters([]SubjectFieldFilter{{Field: "status", Type: "text", Value: "open"}}); err != nil {
		t.Fatalf("合法筛选不应报错: %v", err)
	}
	tooMany := make([]SubjectFieldFilter, maxSubjectFieldFilters+1)
	for index := range tooMany {
		tooMany[index] = SubjectFieldFilter{Field: "f", Type: "text", Value: "v"}
	}
	cases := []struct {
		name    string
		filters []SubjectFieldFilter
		want    string
	}{
		{"数量超限", tooMany, "最多 20 个"},
		{"非法字段", []SubjectFieldFilter{{Field: " bad", Type: "text", Value: "v"}}, "缺少有效字段"},
		{"非法类型", []SubjectFieldFilter{{Field: "f", Type: "blob", Value: "v"}}, "筛选类型无效"},
		{"缺少值", []SubjectFieldFilter{{Field: "f", Type: "text", Value: ""}}, "缺少选项值"},
		{"值过长", []SubjectFieldFilter{{Field: "f", Type: "text", Value: strings.Repeat("x", 513)}}, "筛选值过长"},
	}
	for _, item := range cases {
		err := ValidateSubjectFieldFilters(item.filters)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 期望包含 %q，得到 %v", item.name, item.want, err)
		}
	}
	if err := ValidateSubjectFieldFilters([]SubjectFieldFilter{{Field: "f", Type: "text", Value: strings.Repeat("x", 512)}}); err != nil {
		t.Fatalf("512 长度筛选值应合法: %v", err)
	}
}
