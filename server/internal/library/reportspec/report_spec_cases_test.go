package reportspec_test

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"stacktpl/server/internal/library/reportspec"
)

func TestValidateSchemaRejectsInvalidFieldsAndLimits(t *testing.T) {
	base := func() *reportspec.Schema {
		return &reportspec.Schema{
			Id: "form1", Kind: reportspec.KindObject,
			Fields: []reportspec.Field{{Id: "name", Label: "名称", Type: reportspec.TypeText}},
		}
	}
	manyFields := func() []reportspec.Field {
		fields := make([]reportspec.Field, 0, reportspec.MaxFields+1)
		for index := 0; index <= reportspec.MaxFields; index++ {
			fields = append(fields, reportspec.Field{
				Id: fmt.Sprintf("f%d", index), Label: fmt.Sprintf("字段%d", index), Type: reportspec.TypeText,
			})
		}
		return fields
	}
	manyRules := func() []reportspec.Rule {
		rules := make([]reportspec.Rule, 0, reportspec.MaxRules+1)
		for index := 0; index <= reportspec.MaxRules; index++ {
			rules = append(rules, reportspec.Rule{Left: "name", Op: "eq", Right: "name", Message: "规则"})
		}
		return rules
	}
	cases := []struct {
		name   string
		schema *reportspec.Schema
		want   string
	}{
		{name: "空结构", schema: nil, want: "填报结构不能为空"},
		{name: "非法标识", schema: &reportspec.Schema{Id: "1bad", Kind: reportspec.KindObject}, want: "填报结构标识无效"},
		{name: "标识超长", schema: &reportspec.Schema{Id: strings.Repeat("a", 65), Kind: reportspec.KindObject}, want: "填报结构标识无效"},
		{name: "未知类型", schema: &reportspec.Schema{Id: "form1", Kind: "FORM"}, want: "填报类型无效"},
		{name: "无字段", schema: &reportspec.Schema{Id: "form1", Kind: reportspec.KindObject}, want: "至少配置一个字段"},
		{name: "字段超限", schema: &reportspec.Schema{Id: "form1", Kind: reportspec.KindObject, Fields: manyFields()}, want: "字段数量不能超过"},
		{name: "规则超限", schema: func() *reportspec.Schema {
			schema := base()
			schema.Rules = manyRules()
			return schema
		}(), want: "规则数量不能超过"},
		{name: "Excel 缺配置", schema: &reportspec.Schema{Id: "form1", Kind: reportspec.KindExcel}, want: "必须配置工作簿模板"},
		{name: "Excel 带字段", schema: &reportspec.Schema{
			Id: "form1", Kind: reportspec.KindExcel,
			Fields: []reportspec.Field{{Id: "name", Label: "名称", Type: reportspec.TypeText}},
			Excel:  &reportspec.Excel{TemplateFileId: "file-1", SheetName: "Sheet1", DataStartRow: 1},
		}, want: "不配置结构化字段"},
		{name: "非 Excel 带配置", schema: func() *reportspec.Schema {
			schema := base()
			schema.Excel = &reportspec.Excel{TemplateFileId: "file-1", SheetName: "Sheet1", DataStartRow: 1}
			return schema
		}(), want: "只有 Excel 类型可以配置工作簿模板"},
		{name: "字段标识重复", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields = append(schema.Fields, reportspec.Field{Id: "name", Label: "另一名称", Type: reportspec.TypeText})
			return schema
		}(), want: "字段标识不能重复"},
		{name: "字段标识非法", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Id = "a-b"
			return schema
		}(), want: "字段标识无效"},
		{name: "字段名空白", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Label = "  "
			return schema
		}(), want: "字段名称长度"},
		{name: "字段名超长", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Label = strings.Repeat("长", reportspec.MaxLabelLength+1)
			return schema
		}(), want: "字段名称长度"},
		{name: "字段名重复", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields = append(schema.Fields, reportspec.Field{Id: "name2", Label: " 名称 ", Type: reportspec.TypeText})
			return schema
		}(), want: "字段名称不能重复"},
		{name: "字段类型非法", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = "unknown"
			return schema
		}(), want: "字段类型无效"},
		{name: "选项超限", schema: func() *reportspec.Schema {
			schema := base()
			options := make([]string, 0, reportspec.MaxOptions+1)
			for index := 0; index <= reportspec.MaxOptions; index++ {
				options = append(options, fmt.Sprintf("o%d", index))
			}
			schema.Fields[0].Type = reportspec.TypeSelect
			schema.Fields[0].Options = options
			return schema
		}(), want: "选项不能超过"},
		{name: "选项空白", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeSelect
			schema.Fields[0].Options = []string{"a", " "}
			return schema
		}(), want: "选项长度"},
		{name: "选项超长", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeSelect
			schema.Fields[0].Options = []string{strings.Repeat("选", reportspec.MaxOptionLength+1)}
			return schema
		}(), want: "选项长度"},
		{name: "选项重复", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeSelect
			schema.Fields[0].Options = []string{"a", " a "}
			return schema
		}(), want: "选项不能重复"},
		{name: "选择字段缺选项", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeSelect
			return schema
		}(), want: "选择字段必须配置选项"},
		{name: "附件默认值", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeAttachment
			schema.Fields[0].DefaultValue = json.RawMessage(`["file-1"]`)
			return schema
		}(), want: "附件不能设置默认值"},
		{name: "默认值非标量", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].DefaultValue = json.RawMessage(`{"a":1}`)
			return schema
		}(), want: "默认值格式无效"},
		{name: "默认值数组类型错误", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].DefaultValue = json.RawMessage(`["a",1]`)
			return schema
		}(), want: "默认值格式无效"},
		{name: "数组缺元素字段", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeArray
			return schema
		}(), want: "数组字段至少要有一个元素字段"},
		{name: "数组元素字段超限", schema: func() *reportspec.Schema {
			items := make([]reportspec.Field, 0, reportspec.MaxItemFields+1)
			for index := 0; index <= reportspec.MaxItemFields; index++ {
				items = append(items, reportspec.Field{
					Id: fmt.Sprintf("i%d", index), Label: fmt.Sprintf("元素%d", index), Type: reportspec.TypeText,
				})
			}
			schema := base()
			schema.Fields[0].Type = reportspec.TypeArray
			schema.Fields[0].ItemFields = items
			return schema
		}(), want: "数组元素字段不能超过"},
		{name: "非数组带元素字段", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].ItemFields = []reportspec.Field{{Id: "i1", Label: "元素", Type: reportspec.TypeText}}
			return schema
		}(), want: "只有数组字段可以带元素字段"},
		{name: "数组元素标识重复", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeArray
			schema.Fields[0].ItemFields = []reportspec.Field{
				{Id: "i1", Label: "元素1", Type: reportspec.TypeText},
				{Id: "i1", Label: "元素2", Type: reportspec.TypeText},
			}
			return schema
		}(), want: "元素字段标识不能重复"},
		{name: "数组元素嵌套数组", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeArray
			schema.Fields[0].ItemFields = []reportspec.Field{{Id: "i1", Label: "元素", Type: reportspec.TypeArray}}
			return schema
		}(), want: "字段类型无效"},
		{name: "数组元素名称重复", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeArray
			schema.Fields[0].ItemFields = []reportspec.Field{
				{Id: "i1", Label: "元素", Type: reportspec.TypeText},
				{Id: "i2", Label: " 元素 ", Type: reportspec.TypeText},
			}
			return schema
		}(), want: "元素字段名称不能重复"},
		{name: "数组元素附件默认值", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeArray
			schema.Fields[0].ItemFields = []reportspec.Field{{
				Id: "i1", Label: "附件", Type: reportspec.TypeAttachment,
				DefaultValue: json.RawMessage(`["file-1"]`),
			}}
			return schema
		}(), want: "附件不能设置默认值"},
		{name: "条件引用不存在", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields = append(schema.Fields, reportspec.Field{
				Id: "other", Label: "其他", Type: reportspec.TypeText,
				RequiredWhen: &reportspec.Condition{Field: "missing", Equals: "x"},
			})
			return schema
		}(), want: "条件字段不存在或引用自身"},
		{name: "条件引用自身", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].RequiredWhen = &reportspec.Condition{Field: "name", Equals: "x"}
			return schema
		}(), want: "条件字段不存在或引用自身"},
		{name: "条件值非标量", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields = append(schema.Fields, reportspec.Field{
				Id: "other", Label: "其他", Type: reportspec.TypeText,
				RequiredWhen: &reportspec.Condition{Field: "name", Equals: []any{"x"}},
			})
			return schema
		}(), want: "条件值必须是"},
		{name: "元素条件引用不存在", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeArray
			schema.Fields[0].ItemFields = []reportspec.Field{{
				Id: "i1", Label: "元素", Type: reportspec.TypeText,
				RequiredWhen: &reportspec.Condition{Field: "missing", Equals: "x"},
			}}
			return schema
		}(), want: "元素字段的条件引用不存在"},
		{name: "元素条件值非标量", schema: func() *reportspec.Schema {
			schema := base()
			schema.Fields[0].Type = reportspec.TypeArray
			schema.Fields[0].ItemFields = []reportspec.Field{
				{Id: "i1", Label: "元素1", Type: reportspec.TypeText},
				{Id: "i2", Label: "元素2", Type: reportspec.TypeText,
					RequiredWhen: &reportspec.Condition{Field: "i1", Equals: map[string]any{"a": 1}}},
			}
			return schema
		}(), want: "元素字段的条件值必须是"},
		{name: "规则字段不存在", schema: func() *reportspec.Schema {
			schema := base()
			schema.Rules = []reportspec.Rule{{Left: "name", Op: "eq", Right: "missing", Message: "不一致"}}
			return schema
		}(), want: "规则字段不存在"},
		{name: "规则比较方式无效", schema: func() *reportspec.Schema {
			schema := base()
			schema.Rules = []reportspec.Rule{{Left: "name", Op: "lt", Right: "name", Message: "不一致"}}
			return schema
		}(), want: "规则比较方式无效"},
		{name: "规则提示为空", schema: func() *reportspec.Schema {
			schema := base()
			schema.Rules = []reportspec.Rule{{Left: "name", Op: "eq", Right: "name", Message: "  "}}
			return schema
		}(), want: "规则提示长度"},
		{name: "规则提示超长", schema: func() *reportspec.Schema {
			schema := base()
			schema.Rules = []reportspec.Rule{{
				Left: "name", Op: "eq", Right: "name",
				Message: strings.Repeat("规", reportspec.MaxRuleMessageLength+1),
			}}
			return schema
		}(), want: "规则提示长度"},
	}
	for _, item := range cases {
		err := reportspec.ValidateSchema(item.schema)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.want)
		}
	}
}

func TestValidateSchemaValidatesExcelConfig(t *testing.T) {
	excelSchema := func(config *reportspec.Excel) *reportspec.Schema {
		return &reportspec.Schema{Id: "sheet1", Kind: reportspec.KindExcel, Excel: config}
	}
	cases := []struct {
		name   string
		config *reportspec.Excel
		want   string
	}{
		{name: "模板为空", config: &reportspec.Excel{SheetName: "Sheet1", DataStartRow: 1}, want: "Excel 模板文件不能为空"},
		{name: "模板超长", config: &reportspec.Excel{TemplateFileId: strings.Repeat("f", reportspec.MaxFileIDLength+1), SheetName: "Sheet1", DataStartRow: 1}, want: "Excel 模板文件不能为空"},
		{name: "工作表为空", config: &reportspec.Excel{TemplateFileId: "file-1", SheetName: " ", DataStartRow: 1}, want: "工作表名称长度"},
		{name: "工作表超长", config: &reportspec.Excel{TemplateFileId: "file-1", SheetName: strings.Repeat("表", 32), DataStartRow: 1}, want: "工作表名称长度"},
		{name: "起始行为零", config: &reportspec.Excel{TemplateFileId: "file-1", SheetName: "Sheet1", DataStartRow: 0}, want: "数据起始行必须在 1 到 10000 之间"},
		{name: "起始行超限", config: &reportspec.Excel{TemplateFileId: "file-1", SheetName: "Sheet1", DataStartRow: 10001}, want: "数据起始行必须在 1 到 10000 之间"},
	}
	for _, item := range cases {
		err := reportspec.ValidateSchema(excelSchema(item.config))
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.want)
		}
	}
	if err := reportspec.ValidateSchema(excelSchema(&reportspec.Excel{
		TemplateFileId: "file-1", SheetName: "Sheet1", DataStartRow: 10000,
	})); err != nil {
		t.Fatalf("合法 Excel 配置不应报错: %v", err)
	}
}

func TestValidateSchemaAcceptsValidConditionalAndRuleConfig(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "form_ok", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{
			{Id: "amount", Label: "金额", Type: reportspec.TypeDecimal, Required: true},
			{Id: "remark", Label: "备注", Type: reportspec.TypeText,
				RequiredWhen: &reportspec.Condition{Field: "amount", Equals: 0}},
			{Id: "items", Label: "明细", Type: reportspec.TypeArray,
				ItemFields: []reportspec.Field{
					{Id: "kind", Label: "类型", Type: reportspec.TypeText},
					{Id: "note", Label: "说明", Type: reportspec.TypeText,
						RequiredWhen: &reportspec.Condition{Field: "kind", Equals: "other"}},
				}},
		},
		Rules: []reportspec.Rule{{Left: "amount", Op: "gte", Right: "amount", Message: "金额不能小于自身"}},
	}
	if err := reportspec.ValidateSchema(schema); err != nil {
		t.Fatalf("合法结构不应报错: %v", err)
	}
}

func TestValidateValueRejectsBoundaryValues(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "form2", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{
			{Id: "text", Label: "文本", Type: reportspec.TypeText},
			{Id: "phone", Label: "手机号", Type: reportspec.TypePhone},
			{Id: "email", Label: "邮箱", Type: reportspec.TypeEmail},
			{Id: "integer", Label: "整数", Type: reportspec.TypeInteger},
			{Id: "decimal", Label: "小数", Type: reportspec.TypeDecimal},
			{Id: "date", Label: "日期", Type: reportspec.TypeDate},
			{Id: "datetime", Label: "日期时间", Type: reportspec.TypeDatetime},
			{Id: "select", Label: "单选", Type: reportspec.TypeSelect, Options: []string{"a", "b"}},
			{Id: "multi", Label: "多选", Type: reportspec.TypeMultiselect, Options: []string{"a", "b"}},
			{Id: "files", Label: "附件", Type: reportspec.TypeAttachment},
			{Id: "items", Label: "明细", Type: reportspec.TypeArray, ItemFields: []reportspec.Field{
				{Id: "name", Label: "名称", Type: reportspec.TypeText, Required: true},
				{Id: "count", Label: "数量", Type: reportspec.TypeInteger},
			}},
		},
	}
	valid := map[string]any{
		"text": strings.Repeat("字", reportspec.MAX_TEXT_LENGTH), "phone": "19999999999",
		"email": "user@example.com", "integer": float64(9007199254740992), "decimal": 1.25,
		"date": "2024-02-29", "datetime": "2026-12-04T09:30:00.123+08:00",
		"select": "a", "multi": []string{"a", "b"},
		"files": []string{"file-1", "file-2"},
		"items": []any{map[string]any{"name": "a", "count": 1}},
	}
	if issues := reportspec.ValidateValue(schema, valid); len(issues) != 0 {
		t.Fatalf("合法对象值不应报错: %+v", issues)
	}
	invalid := []struct {
		name   string
		field  string
		value  any
		expect string
	}{
		{"文本超长", "text", strings.Repeat("字", reportspec.MAX_TEXT_LENGTH+1), "值的类型或选项无效"},
		{"文本类型错误", "text", 1, "值的类型或选项无效"},
		{"手机号错误", "phone", "12800138000", "手机号码格式不正确"},
		{"手机号类型错误", "phone", 13800138000, "手机号码格式不正确"},
		{"邮箱带姓名", "email", "张三 <user@example.com>", "邮箱格式不正确"},
		{"邮箱超长", "email", strings.Repeat("a", 250) + "@b.com", "邮箱格式不正确"},
		{"整数带小数", "integer", 1.5, "值的类型或选项无效"},
		{"整数精度超限", "integer", math.Pow(2, 54), "值的类型或选项无效"},
		{"整数 NaN", "integer", math.NaN(), "值的类型或选项无效"},
		{"小数字符串", "decimal", "1.5", "值的类型或选项无效"},
		{"小数无穷", "decimal", math.Inf(1), "值的类型或选项无效"},
		{"日期非法", "date", "2026-02-29", "日期格式不正确"},
		{"日期格式错误", "date", "2026/02/03", "日期格式不正确"},
		{"日期时间缺时区", "datetime", "2026-12-04T09:30:00", "日期时间格式不正确"},
		{"日期时间非法", "datetime", "2026-12-04T25:00:00+08:00", "日期时间格式不正确"},
		{"单选非选项", "select", "c", "值的类型或选项无效"},
		{"多选重复", "multi", []any{"a", "a"}, "值的类型或选项无效"},
		{"多选非选项", "multi", []string{"a", "c"}, "值的类型或选项无效"},
		{"多选类型错误", "multi", []any{"a", 1}, "值的类型或选项无效"},
		{"附件空 ID", "files", []string{""}, "附件格式无效"},
		{"附件超长 ID", "files", []string{strings.Repeat("f", reportspec.MaxFileIDLength+1)}, "附件格式无效"},
		{"附件重复", "files", []string{"file-1", "file-1"}, "附件格式无效"},
		{"附件超限", "files", func() []string {
			values := make([]string, 0, reportspec.MAX_ATTACHMENTS+1)
			for index := 0; index <= reportspec.MAX_ATTACHMENTS; index++ {
				values = append(values, fmt.Sprintf("file-%d", index))
			}
			return values
		}(), "附件格式无效"},
		{"数组非数组", "items", "bad", "数组格式无效"},
		{"数组元素非对象", "items", []any{"bad"}, "第 1 项格式无效"},
		{"数组元素未知字段", "items", []any{map[string]any{"name": "a", "extra": 1}}, "第 1 项包含未知字段"},
		{"数组元素必填缺失", "items", []any{map[string]any{}}, "第 1 项「名称」必填"},
		{"数组元素值非法", "items", []any{map[string]any{"name": "a", "count": 1.5}}, "第 1 项「数量」值的类型或选项无效"},
		{"数组超限", "items", func() []any {
			values := make([]any, 0, reportspec.MAX_ARRAY_ITEMS+1)
			for index := 0; index <= reportspec.MAX_ARRAY_ITEMS; index++ {
				values = append(values, map[string]any{"name": "a"})
			}
			return values
		}(), "数组格式无效"},
	}
	for _, item := range invalid {
		issues := reportspec.ValidateValue(schema, map[string]any{item.field: item.value})
		if len(issues) == 0 || issues[0].Field != item.field || !strings.Contains(issues[0].Message, item.expect) {
			t.Fatalf("%s: issues = %+v, 期望字段 %s 包含 %q", item.name, issues, item.field, item.expect)
		}
	}
}

func TestValidateValueChecksRowsConditionsAndRules(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "sheet2", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{
			{Id: "kind", Label: "类型", Type: reportspec.TypeText, Required: true},
			{Id: "reason", Label: "原因", Type: reportspec.TypeText,
				RequiredWhen: &reportspec.Condition{Field: "kind", Equals: "other"}},
			{Id: "min", Label: "下限", Type: reportspec.TypeDecimal},
			{Id: "max", Label: "上限", Type: reportspec.TypeDecimal},
		},
		Rules: []reportspec.Rule{
			{Left: "min", Op: "lte", Right: "max", Message: "下限不能大于上限"},
			{Left: "kind", Op: "eq", Right: "kind", Message: "类型必须一致"},
		},
	}
	if issues := reportspec.ValidateValue(schema, []any{}); len(issues) != 1 || issues[0].Message != "填报行数无效" {
		t.Fatalf("空表格应报行数无效: %+v", issues)
	}
	if issues := reportspec.ValidateValue(schema, "bad"); len(issues) != 1 || issues[0].Message != "填报行数无效" {
		t.Fatalf("非数组表格应报行数无效: %+v", issues)
	}
	issues := reportspec.ValidateValue(schema, []any{
		map[string]any{"kind": "other"},
		map[string]any{"kind": "normal", "min": 10, "max": 5, "extra": "x"},
	})
	if len(issues) < 3 {
		t.Fatalf("应同时报告条件必填、规则失败与未知字段: %+v", issues)
	}
	foundConditional, foundRule, foundUnknown := false, false, false
	for _, issue := range issues {
		if issue.Row == 0 && issue.Field == "reason" && issue.Message == "此项必填" {
			foundConditional = true
		}
		if issue.Row == 1 && issue.Field == "min" && issue.Message == "下限不能大于上限" {
			foundRule = true
		}
		if issue.Row == 1 && issue.Field == "extra" && issue.Message == "未知字段" {
			foundUnknown = true
		}
	}
	if !foundConditional || !foundRule || !foundUnknown {
		t.Fatalf("错误定位不完整: %+v", issues)
	}
	if issues := reportspec.ValidateValue(schema, []any{
		map[string]any{"kind": "normal", "min": 1, "max": 2},
		map[string]any{"kind": "other", "reason": "说明"},
	}); len(issues) != 0 {
		t.Fatalf("合法表格不应报错: %+v", issues)
	}

	objectSchema := &reportspec.Schema{
		Id: "form3", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{
			{Id: "flag", Label: "标记", Type: reportspec.TypeText, Required: true},
		},
	}
	if issues := reportspec.ValidateValue(objectSchema, "bad"); len(issues) != 1 || issues[0].Row != -1 || issues[0].Message != "记录格式无效" {
		t.Fatalf("对象非映射应报记录格式无效: %+v", issues)
	}
	if issues := reportspec.ValidateValue(objectSchema, map[string]any{"unknown": "x"}); len(issues) != 2 {
		t.Fatalf("对象缺必填和未知字段应报两条错误: %+v", issues)
	}
}

func TestNumberValueAcceptsNumericTypes(t *testing.T) {
	cases := []struct {
		value any
		want  float64
		ok    bool
	}{
		{float64(1.5), 1.5, true}, {float32(2.5), 2.5, true},
		{int(3), 3, true}, {int8(4), 4, true}, {int16(5), 5, true},
		{int32(6), 6, true}, {int64(7), 7, true},
		{uint(8), 8, true}, {uint8(9), 9, true}, {uint16(10), 10, true},
		{uint32(11), 11, true}, {uint64(12), 12, true},
		{json.Number("13.5"), 13.5, true}, {json.Number("bad"), 0, false},
		{"13", 0, false}, {true, 0, false}, {nil, 0, false},
	}
	for _, item := range cases {
		got, ok := reportspec.NumberValue(item.value)
		if ok != item.ok || (ok && got != item.want) {
			t.Fatalf("NumberValue(%#v) = %v, %v; want %v, %v", item.value, got, ok, item.want, item.ok)
		}
	}
}

func TestRowsOfNormalizesDraftShapes(t *testing.T) {
	objectSchema := &reportspec.Schema{Id: "form", Kind: reportspec.KindObject}
	tableSchema := &reportspec.Schema{Id: "sheet", Kind: reportspec.KindTable}
	excelSchema := &reportspec.Schema{Id: "excel", Kind: reportspec.KindExcel}
	if rows := reportspec.RowsOf(nil, map[string]any{"a": 1}); rows != nil {
		t.Fatalf("nil 结构应返回 nil: %+v", rows)
	}
	if rows := reportspec.RowsOf(excelSchema, map[string]any{"a": 1}); rows != nil {
		t.Fatalf("Excel 结构应返回 nil: %+v", rows)
	}
	if rows := reportspec.RowsOf(objectSchema, map[string]any{"a": 1}); len(rows) != 1 || rows[0]["a"] != 1 {
		t.Fatalf("对象结构应包成单行: %+v", rows)
	}
	if rows := reportspec.RowsOf(tableSchema, []string{"a"}); rows != nil {
		t.Fatalf("表格字符串数组不应转行: %+v", rows)
	}
	if rows := reportspec.RowsOf(tableSchema, []any{map[string]any{"a": 1}, "bad"}); len(rows) != 1 || rows[0]["a"] != 1 {
		t.Fatalf("表格数组应过滤非映射: %+v", rows)
	}
	composed := map[string]any{"__records": []any{map[string]any{"a": 1}, map[string]any{"a": 2}}}
	if rows := reportspec.RowsOf(objectSchema, composed); len(rows) != 2 {
		t.Fatalf("组合值应按 __records 展开: %+v", rows)
	}
	if rows := reportspec.RowsOf(tableSchema, composed); len(rows) != 2 {
		t.Fatalf("表格组合值应按 __records 展开: %+v", rows)
	}
}

func TestDefaultDraftOfBuildsKindSpecificDefaults(t *testing.T) {
	if got := reportspec.DefaultDraftOf(nil); got != nil {
		t.Fatalf("nil 结构草稿应为 nil: %#v", got)
	}
	excel := reportspec.DefaultDraftOf(&reportspec.Schema{Kind: reportspec.KindExcel})
	if record, ok := excel.(map[string]any); !ok || len(record) != 1 || record["fileId"] != nil {
		t.Fatalf("Excel 草稿应为空文件句柄: %#v", excel)
	}
	table := reportspec.DefaultDraftOf(&reportspec.Schema{Kind: reportspec.KindTable})
	if rows, ok := table.([]map[string]any); !ok || len(rows) != 0 {
		t.Fatalf("表格草稿应为空数组: %#v", table)
	}
	object := reportspec.DefaultDraftOf(&reportspec.Schema{
		Kind: reportspec.KindObject,
		Fields: []reportspec.Field{
			{Id: "name", Type: reportspec.TypeText, DefaultValue: json.RawMessage(`"默认"`)},
			{Id: "count", Type: reportspec.TypeInteger, DefaultValue: json.RawMessage(`5`)},
			{Id: "empty", Type: reportspec.TypeText},
			{Id: "nullValue", Type: reportspec.TypeText, DefaultValue: json.RawMessage(`null`)},
		},
	})
	record, ok := object.(map[string]any)
	if !ok || record["name"] != "默认" || record["count"] != float64(5) || record["nullValue"] != nil {
		t.Fatalf("对象草稿应写入默认值: %#v", object)
	}
	if _, exists := record["empty"]; exists {
		t.Fatalf("未配置默认值的字段不应出现在草稿: %#v", record)
	}
}

func TestAttachmentIDsCollectsDeclaredFields(t *testing.T) {
	schema := &reportspec.Schema{
		Id: "form", Kind: reportspec.KindObject,
		Fields: []reportspec.Field{
			{Id: "files", Type: reportspec.TypeAttachment},
			{Id: "items", Type: reportspec.TypeArray, ItemFields: []reportspec.Field{
				{Id: "photos", Type: reportspec.TypeAttachment},
				{Id: "name", Type: reportspec.TypeText},
			}},
			{Id: "undeclared", Type: reportspec.TypeText},
		},
	}
	if ids := reportspec.AttachmentIDs(nil, nil); ids != nil {
		t.Fatalf("nil 结构应返回 nil: %#v", ids)
	}
	rows := []map[string]any{
		{"files": []any{"file-1", "", "file-1", 2}, "undeclared": []string{"file-x"}},
		{"items": []any{
			map[string]any{"photos": []string{"file-2", "file-1"}, "name": "a"},
			"bad",
		}},
	}
	ids := reportspec.AttachmentIDs(schema, rows)
	if len(ids) != 2 || ids[0] != "file-1" || ids[1] != "file-2" {
		t.Fatalf("附件提取应去重保序且只认模板字段: %#v", ids)
	}
}

func TestValidateFiltersEnforcesTableOnlyRules(t *testing.T) {
	table := &reportspec.Schema{
		Id: "sheet", Kind: reportspec.KindTable,
		Fields: []reportspec.Field{
			{Id: "region", Label: "区域", Type: reportspec.TypeText},
			{Id: "tag", Label: "标签", Type: reportspec.TypeMultiselect, Options: []string{"a"}},
			{Id: "files", Label: "附件", Type: reportspec.TypeAttachment},
			{Id: "items", Label: "明细", Type: reportspec.TypeArray, ItemFields: []reportspec.Field{
				{Id: "name", Label: "名称", Type: reportspec.TypeText},
			}},
		},
	}
	if err := reportspec.ValidateFilters(table, [][]reportspec.Filter{nil, {}}); err != nil {
		t.Fatalf("空范围应直接放行: %v", err)
	}
	if err := reportspec.ValidateFilters(table, [][]reportspec.Filter{{{Field: " region ", Value: "east"}}}); err != nil {
		t.Fatalf("字段名应允许首尾空白: %v", err)
	}
	cases := []struct {
		name    string
		schema  *reportspec.Schema
		filters [][]reportspec.Filter
		want    string
	}{
		{"非表格", &reportspec.Schema{Id: "form", Kind: reportspec.KindObject,
			Fields: []reportspec.Field{{Id: "region", Type: reportspec.TypeText}}},
			[][]reportspec.Filter{{{Field: "region", Value: "east"}}}, "数据范围只支持表格填报"},
		{"范围为空结构", nil, [][]reportspec.Filter{{{Field: "region", Value: "east"}}}, "数据范围只支持表格填报"},
		{"字段空白", table, [][]reportspec.Filter{{{Field: " ", Value: "east"}}}, "数据范围字段无效或重复"},
		{"字段重复", table, [][]reportspec.Filter{{{Field: "region", Value: "east"}, {Field: " region ", Value: "west"}}}, "数据范围字段无效或重复"},
		{"字段不存在", table, [][]reportspec.Filter{{{Field: "missing", Value: "east"}}}, "数据范围字段无效或重复"},
		{"多选字段", table, [][]reportspec.Filter{{{Field: "tag", Value: "a"}}}, "数据范围不支持数组、多选或附件字段"},
		{"附件字段", table, [][]reportspec.Filter{{{Field: "files", Value: "f"}}}, "数据范围不支持数组、多选或附件字段"},
		{"数组字段", table, [][]reportspec.Filter{{{Field: "items", Value: "x"}}}, "数据范围不支持数组、多选或附件字段"},
		{"值非标量", table, [][]reportspec.Filter{{{Field: "region", Value: []string{"east"}}}}, "数据范围的值无效"},
	}
	for _, item := range cases {
		err := reportspec.ValidateFilters(item.schema, item.filters)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.want)
		}
	}
	many := make([]reportspec.Filter, 0, 21)
	for index := 0; index < 21; index++ {
		many = append(many, reportspec.Filter{Field: fmt.Sprintf("f%d", index), Value: "x"})
	}
	if err := reportspec.ValidateFilters(table, [][]reportspec.Filter{many}); err == nil || !strings.Contains(err.Error(), "不能超过 20 条") {
		t.Fatalf("超过 20 条条件应拒绝: %v", err)
	}
}

func TestFilterRowsMatchesScalarAndArrayValues(t *testing.T) {
	rows := []map[string]any{
		{"id": "1", "region": "east", "score": 10, "flag": true, "tags": []any{"a", "b"}},
		{"id": "2", "region": "west", "score": "10", "flag": false, "tags": []string{"a", "b"}},
		{"id": "3", "region": nil},
	}
	all := reportspec.FilterRows(rows, nil)
	if len(all) != len(rows) {
		t.Fatalf("空范围应返回全部行: %d", len(all))
	}
	if got := reportspec.FilterRows(rows, []reportspec.Filter{{Field: "region", Value: "east"}}); len(got) != 1 || got[0]["id"] != "1" {
		t.Fatalf("字符串条件过滤不正确: %+v", got)
	}
	if got := reportspec.FilterRows(rows, []reportspec.Filter{{Field: "score", Value: float64(10)}}); len(got) != 1 || got[0]["id"] != "1" {
		t.Fatalf("数值条件不应把字符串数字当数值匹配: %+v", got)
	}
	if got := reportspec.FilterRows(rows, []reportspec.Filter{{Field: "flag", Value: true}}); len(got) != 1 || got[0]["id"] != "1" {
		t.Fatalf("布尔条件过滤不正确: %+v", got)
	}
	if got := reportspec.FilterRows(rows, []reportspec.Filter{{Field: "tags", Value: []any{"a", "b"}}}); len(got) != 1 || got[0]["id"] != "1" {
		t.Fatalf("数组条件应递归比较: %+v", got)
	}
	if got := reportspec.FilterRows(rows, []reportspec.Filter{{Field: "region", Value: nil}}); len(got) != 1 || got[0]["id"] != "3" {
		t.Fatalf("空值条件过滤不正确: %+v", got)
	}
	if got := reportspec.FilterRows(rows, []reportspec.Filter{{Field: "region", Value: "east"}, {Field: "score", Value: 11}}); len(got) != 0 {
		t.Fatalf("多条件应按 AND 过滤: %+v", got)
	}
	if !reportspec.RowMatchesFilter(nil, nil) || reportspec.RowMatchesFilter(nil, []reportspec.Filter{{Field: "a", Value: 1}}) {
		t.Fatal("nil 行在空范围应放行、有范围应拒绝")
	}
	if reportspec.RowMatchesFilter(map[string]any{"a": "x"}, []reportspec.Filter{{Field: "a", Value: "y"}}) {
		t.Fatal("值不相等应拒绝")
	}
}
