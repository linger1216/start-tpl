package datascope

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/model/entity"
)

// TestPolicyContextMatchesSubjects 验证数据范围主体对用户、角色、部门与通配的匹配规则
func TestPolicyContextMatchesSubjects(t *testing.T) {
	policyCtx := &PolicyContext{
		UserID:  "u1",
		RoleIDs: []string{"r1", "r2"},
		DeptIDs: []string{"d1"},
	}
	cases := []struct {
		label   string
		subject string
		want    bool
	}{
		{"通配主体", "*", true},
		{"带空白的通配主体", " * ", true},
		{"直接用户命中", "user:u1", true},
		{"其他用户不命中", "user:u2", false},
		{"角色命中", "role:r1", true},
		{"第二个角色命中", "role:r2", true},
		{"其他角色不命中", "role:r9", false},
		{"直属部门命中", "dept:d1", true},
		{"非直属部门不命中", "dept:parent", false},
		{"缺少冒号", "user", false},
		{"缺少标识", "user:", false},
		{"未知主体类型", "org:o1", false},
		{"空主体", "", false},
		{"首尾空白主体", " user:u1 ", true},
	}
	for _, c := range cases {
		if got := policyCtx.matches(c.subject); got != c.want {
			t.Fatalf("%s: matches(%q) = %v, want %v", c.label, c.subject, got, c.want)
		}
	}
}

// TestCompileDataScopePolicies 验证规则编译为过滤条件、空集条件与逐条规则账
func TestCompileDataScopePolicies(t *testing.T) {
	ctx := context.Background()
	policyCtx := &PolicyContext{
		UserID:  "u1",
		RoleIDs: []string{"r1"},
		DeptIDs: []string{"d1"},
		Ancestors: []NameMine{
			{ID: "parent", Name: "上级部门", Mine: false},
			{ID: "mine", Name: "本部门", Mine: true},
		},
		Children: []NameMine{
			{ID: "mine", Name: "本部门", Mine: true},
			{ID: "sub", Name: "子部门", Mine: false},
		},
	}

	t.Run("无上线规则不过滤", func(t *testing.T) {
		condition, rules, allVisible, err := compile(ctx, nil, policyCtx)
		if err != nil || condition != nil || allVisible || len(rules) != 0 {
			t.Fatalf("无规则结果不正确: condition=%+v rules=%v allVisible=%v err=%v", condition, rules, allVisible, err)
		}
	})

	t.Run("整类可见提前结束", func(t *testing.T) {
		condition, rules, allVisible, err := compile(ctx, []entity.SysDataPolicy{{
			Id: "all", Subject: "*", PluginKey: "",
		}}, policyCtx)
		if err != nil || condition != nil || !allVisible || len(rules) != 1 || rules[0].Effect != "all" {
			t.Fatalf("整类可见结果不正确: condition=%+v rules=%+v allVisible=%v err=%v", condition, rules, allVisible, err)
		}
	})

	t.Run("用户主体按插件值过滤", func(t *testing.T) {
		policy := entity.SysDataPolicy{
			Id: "p1", Subject: "user:u1", PluginKey: "self", Column: "user_id", ValueKey: "value",
		}
		condition, rules, allVisible, err := compile(ctx, []entity.SysDataPolicy{policy}, policyCtx)
		if err != nil || allVisible || condition == nil || condition.Empty {
			t.Fatalf("过滤条件不正确: condition=%+v rules=%+v allVisible=%v err=%v", condition, rules, allVisible, err)
		}
		if len(condition.Clauses) != 1 || condition.Clauses[0].Column != "user_id" ||
			!reflect.DeepEqual(condition.Clauses[0].Values, []string{"u1"}) {
			t.Fatalf("过滤子句不正确: %+v", condition.Clauses)
		}
		if len(rules) != 1 || !rules[0].Matched || rules[0].Effect != "filter" ||
			!reflect.DeepEqual(rules[0].Values, []string{"u1"}) {
			t.Fatalf("规则账不正确: %+v", rules)
		}
	})

	t.Run("未配置值域键时回退列名", func(t *testing.T) {
		policy := entity.SysDataPolicy{
			Id: "p2", Subject: "role:r1", PluginKey: "my_dept_only", Column: "id",
		}
		condition, rules, _, err := compile(ctx, []entity.SysDataPolicy{policy}, policyCtx)
		if err != nil || condition == nil || len(condition.Clauses) != 1 ||
			condition.Clauses[0].Column != "id" || !reflect.DeepEqual(condition.Clauses[0].Values, []string{"mine"}) {
			t.Fatalf("值域键回退结果不正确: condition=%+v rules=%+v err=%v", condition, rules, err)
		}
	})

	t.Run("主体不匹配时为空条件", func(t *testing.T) {
		policy := entity.SysDataPolicy{
			Id: "p3", Subject: "user:u2", PluginKey: "self", Column: "user_id",
		}
		condition, rules, allVisible, err := compile(ctx, []entity.SysDataPolicy{policy}, policyCtx)
		if err != nil || allVisible || condition == nil || !condition.Empty {
			t.Fatalf("不匹配主体应编译为空条件: condition=%+v rules=%+v allVisible=%v err=%v", condition, rules, allVisible, err)
		}
		if len(rules) != 1 || rules[0].Matched || rules[0].Effect != "not-matched" {
			t.Fatalf("不匹配规则账不正确: %+v", rules)
		}
	})

	t.Run("非法主体跳过", func(t *testing.T) {
		policy := entity.SysDataPolicy{Id: "p4", Subject: "bad"}
		condition, rules, _, err := compile(ctx, []entity.SysDataPolicy{policy}, policyCtx)
		if err != nil || condition == nil || !condition.Empty {
			t.Fatalf("非法主体应产生空条件: condition=%+v rules=%+v err=%v", condition, rules, err)
		}
		if len(rules) != 1 || rules[0].Effect != "skipped" || !strings.Contains(rules[0].Detail, "主体格式不合法") {
			t.Fatalf("非法主体规则账不正确: %+v", rules)
		}
	})

	t.Run("非法判据列跳过", func(t *testing.T) {
		policy := entity.SysDataPolicy{
			Id: "p5", Subject: "user:u1", PluginKey: "self", Column: "bad-col",
		}
		condition, rules, _, err := compile(ctx, []entity.SysDataPolicy{policy}, policyCtx)
		if err != nil || condition == nil || !condition.Empty {
			t.Fatalf("非法列名应产生空条件: condition=%+v rules=%+v err=%v", condition, rules, err)
		}
		if len(rules) != 1 || rules[0].Effect != "skipped" || !strings.Contains(rules[0].Detail, "判据列名不合法") {
			t.Fatalf("非法列名规则账不正确: %+v", rules)
		}
	})

	t.Run("插件返回空集时失败关闭", func(t *testing.T) {
		emptyCtx := &PolicyContext{
			UserID:   "u1",
			Children: []NameMine{{ID: "mine", Name: "本部门", Mine: true}},
		}
		policy := entity.SysDataPolicy{
			Id: "p6", Subject: "user:u1", PluginKey: "my_sub_departments", Column: "dept_id", ValueKey: "id",
		}
		condition, rules, _, err := compile(ctx, []entity.SysDataPolicy{policy}, emptyCtx)
		if err != nil || condition == nil || !condition.Empty {
			t.Fatalf("插件空集应产生空条件: condition=%+v rules=%+v err=%v", condition, rules, err)
		}
		if len(rules) != 1 || rules[0].Effect != "empty" {
			t.Fatalf("插件空集规则账不正确: %+v", rules)
		}
	})

	t.Run("整类可见覆盖前置过滤", func(t *testing.T) {
		policies := []entity.SysDataPolicy{
			{Id: "f1", Subject: "user:u1", PluginKey: "self", Column: "user_id"},
			{Id: "all", Subject: "*", PluginKey: ""},
		}
		condition, rules, allVisible, err := compile(ctx, policies, policyCtx)
		if err != nil || condition != nil || !allVisible || len(rules) != 2 ||
			rules[0].Effect != "filter" || rules[1].Effect != "all" {
			t.Fatalf("整类可见应取消过滤: condition=%+v rules=%+v allVisible=%v err=%v", condition, rules, allVisible, err)
		}
	})
}

// TestResolveBuiltinPlugins 验证内置值域插件按身份上下文计算输出
func TestResolveBuiltinPlugins(t *testing.T) {
	t.Setenv("DATA_SCOPE_STREET_NAMES", `["示例街道"]`)
	t.Setenv("DATA_SCOPE_NEIGHBORHOOD_TERMS", `["居委会"]`)
	ctx := context.Background()
	policyCtx := &PolicyContext{
		UserID: "u1",
		Ancestors: []NameMine{
			{ID: "street", Name: "示例街道", Mine: false},
			{ID: "neigh", Name: "阳光居委会", Mine: false},
			{ID: "mine", Name: "本部门", Mine: true},
		},
		Children: []NameMine{
			{ID: "mine", Name: "本部门", Mine: true},
			{ID: "sub", Name: "子部门", Mine: false},
			{ID: "grand", Name: "孙部门", Mine: false},
		},
	}

	cases := []struct {
		key  string
		want []map[string]string
	}{
		{"self", []map[string]string{{"value": "u1"}}},
		{" self ", []map[string]string{{"value": "u1"}}},
		{"my_departments", deptRows(policyCtx.Children)},
		{"my_dept_ancestors", deptRows(policyCtx.Ancestors)},
		{"my_dept_only", []map[string]string{{"id": "mine", "name": "本部门"}}},
		{"my_sub_departments", []map[string]string{{"id": "sub", "name": "子部门"}, {"id": "grand", "name": "孙部门"}}},
		{"my_street", []map[string]string{{"id": "street", "name": "示例街道"}}},
		{"my_neighborhood", []map[string]string{{"id": "neigh", "name": "阳光居委会"}}},
		{"fixed", []map[string]string{}},
	}
	for _, c := range cases {
		got, err := resolvePlugin(ctx, c.key, policyCtx)
		if err != nil {
			t.Fatalf("resolvePlugin(%q): %v", c.key, err)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("resolvePlugin(%q) = %#v, want %#v", c.key, got, c.want)
		}
	}

	noStreet := &PolicyContext{
		UserID:    "u1",
		Ancestors: []NameMine{{ID: "mine", Name: "本部门", Mine: true}},
	}
	if got, err := resolvePlugin(ctx, "my_street", noStreet); err != nil || len(got) != 0 {
		t.Fatalf("无街镇时应返回空集: %#v %v", got, err)
	}
	if got, err := resolvePlugin(ctx, "my_neighborhood", noStreet); err != nil || len(got) != 0 {
		t.Fatalf("无居村时应返回空集: %#v %v", got, err)
	}
}

// TestValidateDatascopeOutputs 验证值域插件输出清单的行数与字段长度校验
func TestValidateDatascopeOutputs(t *testing.T) {
	badOutputs := []struct {
		label   string
		outputs []Output
	}{
		{"空清单", nil},
		{"空数组", []Output{}},
		{"超过 200 行", func() []Output {
			rows := make([]Output, 201)
			for i := range rows {
				rows[i] = Output{Key: "k", Value: "v"}
			}
			return rows
		}()},
		{"空 key", []Output{{Key: "   ", Value: "v"}}},
		{"key 超长", []Output{{Key: strings.Repeat("k", 65), Value: "v"}}},
		{"value 超长", []Output{{Key: "k", Value: strings.Repeat("v", 257)}}},
	}
	for _, c := range badOutputs {
		err := validateOutputs(c.outputs)
		if err == nil || gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("%s: 应返回 400,得到 %v", c.label, err)
		}
	}

	okRows := make([]Output, 200)
	for i := range okRows {
		okRows[i] = Output{Key: "k", Value: "v"}
	}
	if err := validateOutputs(okRows); err != nil {
		t.Fatalf("200 行合法输出不应报错: %v", err)
	}
	if err := validateOutputs([]Output{{Key: strings.Repeat("k", 64), Value: strings.Repeat("v", 256)}}); err != nil {
		t.Fatalf("边界长度输出不应报错: %v", err)
	}
}

// TestParseDatascopeOutputs 验证值域插件输出 JSON 的新旧格式兼容解析
func TestParseDatascopeOutputs(t *testing.T) {
	modern := `[{"key":"dept_id","value":"d1"},{"key":"name","value":"本部门"}]`
	wantModern := []Output{{Key: "dept_id", Value: "d1"}, {Key: "name", Value: "本部门"}}
	if got := parseOutputs(modern); !reflect.DeepEqual(got, wantModern) {
		t.Fatalf("新格式解析不正确: %#v", got)
	}

	legacy := `["a"," ","b",""]`
	wantLegacy := []Output{{Key: "value", Value: "a"}, {Key: "value", Value: "b"}}
	if got := parseOutputs(legacy); !reflect.DeepEqual(got, wantLegacy) {
		t.Fatalf("旧格式解析不正确: %#v", got)
	}

	for _, raw := range []string{"", "not-json", "[]", `[" "]`} {
		got := parseOutputs(raw)
		if len(got) != 0 {
			t.Fatalf("解析 %q 应返回空结果,得到 %#v", raw, got)
		}
	}
}

// TestValidSubjectFormats 验证数据范围主体格式的合法性判断
func TestValidSubjectFormats(t *testing.T) {
	valid := []string{"*", "user:u1", "role:r1", "dept:d1"}
	for _, subject := range valid {
		if !validSubject(subject) {
			t.Fatalf("合法主体 %q 不应被拒绝", subject)
		}
	}
	invalid := []string{"", "user", "user:", "role:", "dept:", "org:o1", "*:x", " user:u1"}
	for _, subject := range invalid {
		if validSubject(subject) {
			t.Fatalf("非法主体 %q 不应通过校验", subject)
		}
	}
}

// TestConditionDisplaySQLAndArgs 验证查询条件的 SQL 展示、参数展开与空条件语义
func TestConditionDisplaySQLAndArgs(t *testing.T) {
	condition := &Condition{Clauses: []Clause{
		{Column: "id", Values: []string{"a", "b"}},
		{Column: "tenant`x", Values: []string{"c"}},
	}}
	wantSQL := "`id` in (?,?) or `tenant``x` in (?)"
	if got := condition.DisplaySQL(); got != wantSQL {
		t.Fatalf("DisplaySQL = %q, want %q", got, wantSQL)
	}
	wantArgs := []any{"a", "b", "c"}
	if got := condition.Args(); !reflect.DeepEqual(got, wantArgs) {
		t.Fatalf("Args = %#v, want %#v", got, wantArgs)
	}

	empty := &Condition{Empty: true}
	if got := empty.DisplaySQL(); got != "1 = 0" {
		t.Fatalf("空条件 SQL = %q, want 1 = 0", got)
	}
	if got := empty.Args(); len(got) != 0 {
		t.Fatalf("空条件不应有绑定参数: %#v", got)
	}

	var nilCondition *Condition
	if got := nilCondition.DisplaySQL(); got != "" {
		t.Fatalf("nil 条件 SQL 应为空: %q", got)
	}
	if got := nilCondition.Args(); got != nil {
		t.Fatalf("nil 条件参数应为 nil: %#v", got)
	}
}

// TestPolicyRowLabelMapping 验证规则台账行的主体、资源、列与插件标签映射
func TestPolicyRowLabelMapping(t *testing.T) {
	labels := &labelMap{
		users:   map[string]string{"u1": "用户一"},
		roles:   map[string]string{"r1": "角色一"},
		depts:   map[string]string{"d1": "部门一"},
		plugins: map[string]string{"self": "本人"},
		resources: map[string]ResourceMeta{
			"demo_grid": {Table: "demo_grid", Label: "网格", Columns: []ColumnMeta{{Column: "dept_id", Label: "部门"}}},
		},
	}
	subjectCases := []struct{ subject, want string }{
		{"*", "所有人"},
		{"user:u1", "用户一"},
		{"role:r1", "角色一"},
		{"dept:d1", "部门一"},
		{"user:missing", "user:missing"},
		{"bad", "bad"},
	}
	for _, c := range subjectCases {
		row := toPolicyRow(entity.SysDataPolicy{Subject: c.subject, Resource: "demo_grid"}, labels)
		if row.SubjectLabel != c.want {
			t.Fatalf("主体 %q 标签 = %q, want %q", c.subject, row.SubjectLabel, c.want)
		}
	}

	row := toPolicyRow(entity.SysDataPolicy{
		Id: "p1", PublishStatus: PolicyLive, Subject: "*", Resource: "demo_grid",
		Column: "dept_id", PluginKey: "self", ValueKey: "id", Remark: "备注",
	}, labels)
	if row.ResourceLabel != "网格" || row.ColumnLabel == nil || *row.ColumnLabel != "部门" ||
		row.PluginLabel == nil || *row.PluginLabel != "本人" || row.ValueKey == nil || *row.ValueKey != "id" {
		t.Fatalf("台账标签映射不正确: %+v", row)
	}
	if row.Status != PolicyLive || row.Remark != "备注" {
		t.Fatalf("状态或备注映射不正确: %+v", row)
	}

	fallback := toPolicyRow(entity.SysDataPolicy{
		Subject: "user:u1", Resource: "unknown", Column: "raw_col", PluginKey: "unknown",
	}, labels)
	if fallback.ResourceLabel != "unknown" || fallback.ColumnLabel == nil || *fallback.ColumnLabel != "raw_col" ||
		fallback.PluginLabel == nil || *fallback.PluginLabel != "unknown" {
		t.Fatalf("未知标签应回退原始值: %+v", fallback)
	}

	emptyOptional := toPolicyRow(entity.SysDataPolicy{Subject: "user:u1", Resource: "demo_grid"}, labels)
	if emptyOptional.Column != nil || emptyOptional.ValueKey != nil || emptyOptional.PluginKey != nil || emptyOptional.PluginLabel != nil {
		t.Fatalf("空可选字段应映射为 nil: %+v", emptyOptional)
	}
}

// TestEnvListParsing 验证环境变量名单的 JSON 解析、空值回退与非法值关闭
func TestEnvListParsing(t *testing.T) {
	key := "DATA_SCOPE_TEST_ENV_LIST_9271"
	fallback := []string{"默认项"}

	t.Setenv(key, "")
	if got := envList(key, fallback); !reflect.DeepEqual(got, fallback) {
		t.Fatalf("空环境变量应回退默认值: %#v", got)
	}
	t.Setenv(key, "   ")
	if got := envList(key, fallback); !reflect.DeepEqual(got, fallback) {
		t.Fatalf("空白环境变量应回退默认值: %#v", got)
	}
	t.Setenv(key, `["a","b"]`)
	if got := envList(key, fallback); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("合法 JSON 列表解析不正确: %#v", got)
	}
	t.Setenv(key, "not-json")
	if got := envList(key, fallback); len(got) != 0 {
		t.Fatalf("非法 JSON 应按空名单关闭: %#v", got)
	}
}

// TestDatascopeDedupeStrings 验证数据范围参数去重并丢弃空项
func TestDatascopeDedupeStrings(t *testing.T) {
	cases := []struct {
		in   []string
		want []string
	}{
		{[]string{"a", "b", "a", "c"}, []string{"a", "b", "c"}},
		{[]string{"", "a", "", "a"}, []string{"a"}},
		{nil, []string{}},
	}
	for _, c := range cases {
		got := dedupe(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("dedupe(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
