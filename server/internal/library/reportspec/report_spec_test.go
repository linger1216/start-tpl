package reportspec_test

import (
	"encoding/json"
	"strings"
	"testing"

	"stacktpl/server/internal/library/reportspec"
)

func parseSchema(t *testing.T, raw string) *reportspec.Schema {
	t.Helper()
	schema, err := reportspec.Parse([]byte(raw))
	if err != nil {
		t.Fatalf("解析结构: %v", err)
	}
	return schema
}

func TestParseValidSchemas(t *testing.T) {
	object := parseSchema(t, `{
		"id":"obj","kind":"OBJECT","rules":[],
		"fields":[
			{"id":"name","label":"姓名","type":"text","required":true},
			{"id":"photo","label":"照片","type":"attachment"},
			{"id":"items","label":"明细","type":"array","itemFields":[
				{"id":"region","label":"区域","type":"select","options":["east","west"]},
				{"id":"file","label":"附件","type":"attachment"}
			]}
		]
	}`)
	if object.Kind != reportspec.KindObject || len(object.Fields) != 3 {
		t.Fatalf("OBJECT 结构不正确: %+v", object)
	}
	table := parseSchema(t, `{"id":"tab","kind":"TABLE","fields":[{"id":"region","label":"区域","type":"text"}],"rules":[]}`)
	if table.Kind != reportspec.KindTable {
		t.Fatalf("TABLE 结构不正确: %+v", table)
	}
	excel := parseSchema(t, `{"id":"xls","kind":"EXCEL","fields":[],"rules":[],"excel":{"templateFileId":"file1","sheetName":"Sheet1","dataStartRow":2}}`)
	if excel.Excel == nil || excel.Excel.DataStartRow != 2 {
		t.Fatalf("EXCEL 结构不正确: %+v", excel)
	}
}

func TestParseRejectsInvalidSchemas(t *testing.T) {
	cases := map[string]string{
		"重复字段": `{"id":"s","kind":"OBJECT","fields":[
			{"id":"a","label":"A","type":"text"},{"id":"a","label":"B","type":"text"}]}`,
		"字段名称重复": `{"id":"s","kind":"OBJECT","fields":[
			{"id":"a","label":"姓名","type":"text"},{"id":"b","label":" 姓名 ","type":"text"}]}`,
		"元素字段名称重复": `{"id":"s","kind":"OBJECT","fields":[{"id":"a","label":"A","type":"array",
			"itemFields":[{"id":"x","label":"名称","type":"text"},{"id":"y","label":"名称","type":"text"}]}]}`,
		"选择缺选项": `{"id":"s","kind":"OBJECT","fields":[{"id":"a","label":"A","type":"select"}]}`,
		"选项重复": `{"id":"s","kind":"OBJECT","fields":[
			{"id":"a","label":"A","type":"select","options":["x","x"]}]}`,
		"条件引用自身": `{"id":"s","kind":"OBJECT","fields":[
			{"id":"a","label":"A","type":"text","requiredWhen":{"field":"a","equals":"x"}}]}`,
		"规则字段不存在": `{"id":"s","kind":"OBJECT","fields":[
			{"id":"a","label":"A","type":"text"}],"rules":[{"left":"a","op":"eq","right":"b","message":"m"}]}`,
		"Excel 缺配置": `{"id":"s","kind":"EXCEL","fields":[]}`,
		"Excel 带字段": `{"id":"s","kind":"EXCEL","fields":[{"id":"a","label":"A","type":"text"}],
			"excel":{"templateFileId":"f","sheetName":"S","dataStartRow":1}}`,
		"对象带 Excel": `{"id":"s","kind":"OBJECT","fields":[{"id":"a","label":"A","type":"text"}],
			"excel":{"templateFileId":"f","sheetName":"S","dataStartRow":1}}`,
		"数组缺元素": `{"id":"s","kind":"OBJECT","fields":[{"id":"a","label":"A","type":"array"}]}`,
		"元素重复": `{"id":"s","kind":"OBJECT","fields":[{"id":"a","label":"A","type":"array",
			"itemFields":[{"id":"x","label":"X","type":"text"},{"id":"x","label":"Y","type":"text"}]}]}`,
		"元素套数组": `{"id":"s","kind":"OBJECT","fields":[{"id":"a","label":"A","type":"array",
			"itemFields":[{"id":"x","label":"X","type":"array","itemFields":[{"id":"y","label":"Y","type":"text"}]}]}]}`,
		"附件默认值": `{"id":"s","kind":"OBJECT","fields":[
			{"id":"a","label":"A","type":"attachment","defaultValue":["f"]}]}`,
		"非法类型": `{"id":"s","kind":"OBJECT","fields":[{"id":"a","label":"A","type":"object"}]}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := reportspec.Parse([]byte(raw)); err == nil {
				t.Fatal("应校验失败")
			}
		})
	}
}

func TestFileIDLengthLimit(t *testing.T) {
	fileID := strings.Repeat("f", reportspec.MaxFileIDLength)
	excel := parseSchema(t, `{"id":"x","kind":"EXCEL","fields":[],
		"excel":{"templateFileId":"`+fileID+`","sheetName":"Sheet1","dataStartRow":1}}`)
	if excel.Excel == nil || excel.Excel.TemplateFileId != fileID {
		t.Fatalf("36 字符文件 ID 应可保存: %+v", excel.Excel)
	}
	tooLong := fileID + "f"
	if _, err := reportspec.Parse([]byte(`{"id":"x","kind":"EXCEL","fields":[],
		"excel":{"templateFileId":"` + tooLong + `","sheetName":"Sheet1","dataStartRow":1}}`)); err == nil {
		t.Fatal("超过 36 字符的文件 ID 应校验失败")
	}
	attachment := parseSchema(t, `{"id":"o","kind":"OBJECT","fields":[{"id":"file","label":"附件","type":"attachment"}]}`)
	if issues := reportspec.ValidateValue(attachment, map[string]any{"file": []any{fileID}}); len(issues) != 0 {
		t.Fatalf("36 字符附件 ID 应合法: %+v", issues)
	}
	if issues := reportspec.ValidateValue(attachment, map[string]any{"file": []any{tooLong}}); len(issues) == 0 {
		t.Fatal("超过 36 字符的附件 ID 应校验失败")
	}
}

func TestDefaultDraftRowsAndAttachmentIDs(t *testing.T) {
	schema := parseSchema(t, `{
		"id":"s","kind":"OBJECT",
		"fields":[
			{"id":"name","label":"姓名","type":"text","defaultValue":"张三"},
			{"id":"files","label":"文件","type":"attachment"},
			{"id":"items","label":"明细","type":"array","itemFields":[
				{"id":"sub","label":"子附件","type":"attachment"}
			]}
		]
	}`)
	draft := reportspec.DefaultDraftOf(schema).(map[string]any)
	if draft["name"] != "张三" || len(draft) != 1 {
		t.Fatalf("表单默认值不正确: %+v", draft)
	}
	rows := reportspec.RowsOf(schema, map[string]any{"name": "李四"})
	if len(rows) != 1 || rows[0]["name"] != "李四" {
		t.Fatalf("表单行不正确: %+v", rows)
	}
	composed := reportspec.RowsOf(schema, map[string]any{"__records": []any{map[string]any{"name": "王五"}}})
	if len(composed) != 1 || composed[0]["name"] != "王五" {
		t.Fatalf("组合行不正确: %+v", composed)
	}
	table := parseSchema(t, `{"id":"t","kind":"TABLE","fields":[{"id":"region","label":"区域","type":"text"}]}`)
	if rows := reportspec.RowsOf(table, []any{map[string]any{"region": "east"}}); len(rows) != 1 {
		t.Fatalf("表格行不正确: %+v", rows)
	}
	if value := reportspec.DefaultDraftOf(table).([]map[string]any); len(value) != 0 {
		t.Fatalf("表格默认草稿应为空: %+v", value)
	}
	excel := parseSchema(t, `{"id":"x","kind":"EXCEL","fields":[],"excel":{"templateFileId":"f","sheetName":"S","dataStartRow":1}}`)
	if draft := reportspec.DefaultDraftOf(excel).(map[string]any); draft["fileId"] != nil {
		t.Fatalf("Excel 默认草稿不正确: %+v", draft)
	}

	ids := reportspec.AttachmentIDs(schema, []map[string]any{
		{"files": []any{"f1", "f2"}, "items": []any{
			map[string]any{"sub": []any{"f2", "f3"}},
		}},
	})
	if strings.Join(ids, ",") != "f1,f2,f3" {
		t.Fatalf("附件提取不正确: %+v", ids)
	}
}

func TestValidateValue(t *testing.T) {
	schema := parseSchema(t, `{
		"id":"s","kind":"OBJECT",
		"fields":[
			{"id":"name","label":"姓名","type":"text","required":true},
			{"id":"phone","label":"手机","type":"phone"},
			{"id":"email","label":"邮箱","type":"email"},
			{"id":"age","label":"年龄","type":"integer"},
			{"id":"score","label":"分数","type":"decimal"},
			{"id":"region","label":"区域","type":"select","options":["east","west"]},
			{"id":"tags","label":"标签","type":"multiselect","options":["a","b"]},
			{"id":"day","label":"日期","type":"date"},
			{"id":"at","label":"时间","type":"datetime"},
			{"id":"files","label":"附件","type":"attachment"},
			{"id":"extra","label":"条件","type":"text","requiredWhen":{"field":"region","equals":"east"}},
			{"id":"items","label":"明细","type":"array","itemFields":[
				{"id":"itemName","label":"名称","type":"text","required":true},
				{"id":"itemFile","label":"附件","type":"attachment"}
			]}
		],
		"rules":[{"left":"score","op":"lte","right":"age","message":"分数不能高于年龄"}]
	}`)
	valid := map[string]any{
		"name": "张三", "phone": "13800138000", "email": "a@example.com",
		"age": float64(30), "score": float64(20), "region": "east", "tags": []any{"a", "b"},
		"day": "2026-12-04", "at": "2026-12-04T09:30:00Z", "files": []any{"file1"},
		"extra": "x", "items": []any{
			map[string]any{"itemName": "明细一", "itemFile": []any{"file2"}},
		},
	}
	if issues := reportspec.ValidateValue(schema, valid); len(issues) != 0 {
		t.Fatalf("合法值不应报错: %+v", issues)
	}

	cases := []struct {
		name  string
		field string
		value any
		want  string
	}{
		{"必填", "name", "", "此项必填"},
		{"条件必填", "extra", "", "此项必填"},
		{"手机", "phone", "123", "手机号码格式不正确"},
		{"邮箱", "email", "bad", "邮箱格式不正确"},
		{"整数", "age", 1.5, "值的类型或选项无效"},
		{"小数", "score", "80", "值的类型或选项无效"},
		{"单选", "region", "north", "值的类型或选项无效"},
		{"多选重复", "tags", []any{"a", "a"}, "值的类型或选项无效"},
		{"日期", "day", "2026-02-30", "日期格式不正确"},
		{"日期时间", "at", "2026-12-04 09:30", "日期时间格式不正确"},
		{"附件重复", "files", []any{"f", "f"}, "附件格式无效"},
		{"数组必填", "items", []any{map[string]any{"itemFile": []any{"f"}}}, "第 1 项「名称」必填"},
		{"数组未知字段", "items", []any{map[string]any{"itemName": "x", "bad": 1}}, "第 1 项包含未知字段"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			value := cloneMap(t, valid)
			if test.name == "条件必填" {
				value["extra"] = ""
			} else {
				value[test.field] = test.value
			}
			issues := reportspec.ValidateValue(schema, value)
			if test.want == "" {
				if len(issues) != 0 {
					t.Fatalf("不应报错: %+v", issues)
				}
				return
			}
			if len(issues) == 0 || !strings.Contains(issues[0].Message, test.want) {
				t.Fatalf("错误不正确: %+v", issues)
			}
		})
	}

	badRule := cloneMap(t, valid)
	badRule["score"] = float64(100)
	if issues := reportspec.ValidateValue(schema, badRule); len(issues) == 0 ||
		issues[0].Message != "分数不能高于年龄" {
		t.Fatalf("规则校验不正确: %+v", issues)
	}
	unknown := cloneMap(t, valid)
	unknown["bad"] = "x"
	if issues := reportspec.ValidateValue(schema, unknown); len(issues) == 0 ||
		issues[len(issues)-1].Message != "未知字段" {
		t.Fatalf("未知字段校验不正确: %+v", issues)
	}

	arraySchema := parseSchema(t, `{"id":"a","kind":"OBJECT","fields":[{"id":"rows","label":"行","type":"array",
		"itemFields":[{"id":"f","label":"文件","type":"attachment"}]}]}`)
	if issues := reportspec.ValidateValue(arraySchema, map[string]any{"rows": []any{"bad"}}); len(issues) == 0 {
		t.Fatal("数组项不是对象应报错")
	}
}

func TestValidateFiltersAndFilterRows(t *testing.T) {
	schema := parseSchema(t, `{"id":"t","kind":"TABLE","fields":[
		{"id":"region","label":"区域","type":"text"},
		{"id":"tags","label":"标签","type":"multiselect","options":["a"]},
		{"id":"file","label":"附件","type":"attachment"},
		{"id":"rows","label":"明细","type":"array","itemFields":[{"id":"note","label":"备注","type":"text"}]}
	]}`)
	rows := []map[string]any{
		{"region": "east", "tags": []any{"a"}},
		{"region": "west", "tags": []any{"a"}},
	}
	filter := []reportspec.Filter{{Field: "region", Value: "east"}}
	if err := reportspec.ValidateFilters(schema, [][]reportspec.Filter{filter}); err != nil {
		t.Fatalf("合法范围: %v", err)
	}
	if got := reportspec.FilterRows(rows, filter); len(got) != 1 || got[0]["region"] != "east" {
		t.Fatalf("过滤结果不正确: %+v", got)
	}
	for name, filters := range map[string][][]reportspec.Filter{
		"数组字段":  {{reportspec.Filter{Field: "rows", Value: "x"}}},
		"多选字段":  {{reportspec.Filter{Field: "tags", Value: "a"}}},
		"附件字段":  {{reportspec.Filter{Field: "file", Value: "f"}}},
		"字段不存在": {{reportspec.Filter{Field: "missing", Value: "x"}}},
		"字段重复":  {{reportspec.Filter{Field: "region", Value: "east"}, {Field: "region", Value: "west"}}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := reportspec.ValidateFilters(schema, filters); err == nil {
				t.Fatal("应校验失败")
			}
		})
	}
	object := parseSchema(t, `{"id":"o","kind":"OBJECT","fields":[{"id":"a","label":"A","type":"text"}]}`)
	if err := reportspec.ValidateFilters(object, [][]reportspec.Filter{filter}); err == nil {
		t.Fatal("非表格模板不能配置数据范围")
	}
}

func cloneMap(t *testing.T, value map[string]any) map[string]any {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("序列化: %v", err)
	}
	var out map[string]any
	if err = json.Unmarshal(body, &out); err != nil {
		t.Fatalf("反序列化: %v", err)
	}
	return out
}
