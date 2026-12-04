package datascope

import (
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/api/v1"
	datascopesvc "stacktpl/server/internal/service/datascope"
)

func TestDataScopeSimpleMappers(t *testing.T) {
	resources, err := toDataScopeResources([]datascopesvc.ResourceMeta{{
		Table: "demo_grid", Label: "网格", PK: "id",
		Columns: []datascopesvc.ColumnMeta{{Column: "id", Label: "ID", DataType: "varchar"}},
	}})
	if err != nil || len(resources) != 1 || len(resources[0].Columns) != 1 || resources[0].Columns[0].Column != "id" {
		t.Fatalf("toDataScopeResources: %+v %v", resources, err)
	}
	plugins, err := toDataScopePlugins([]datascopesvc.PluginInfo{{Key: "self", Label: "本人", ValueKeys: []string{"value"}, Builtin: true}})
	if err != nil || len(plugins) != 1 || plugins[0].Key != "self" || !plugins[0].Builtin {
		t.Fatalf("toDataScopePlugins: %+v %v", plugins, err)
	}
	now := gtime.NewFromTime(gtime.Now().Time)
	pluginRow, err := toDataScopePluginRow(datascopesvc.PluginRow{
		Id: "p1", PluginKey: "key", Label: "插件", OutputValues: []datascopesvc.Output{{Key: "k", Value: "v"}},
		Status: 1, Remark: "备注", CreatedAt: now, UpdatedAt: now,
	})
	if err != nil || !reflect.DeepEqual(pluginRow, v1.DataScopePluginRow{
		Id: "p1", PluginKey: "key", Label: "插件", OutputValues: []v1.DataScopeOutput{{Key: "k", Value: "v"}},
		Status: 1, Remark: "备注", CreatedAt: now, UpdatedAt: now,
	}) {
		t.Fatalf("toDataScopePluginRow: %+v %v", pluginRow, err)
	}
	emptyPlugin, err := toDataScopePluginRow(datascopesvc.PluginRow{Id: "p2"})
	if err != nil || emptyPlugin.OutputValues == nil {
		t.Fatalf("空输出应为 []: %+v %v", emptyPlugin, err)
	}
	column, columnLabel, valueKey, pluginKey, pluginLabel := "id", "ID", "value", "self", "本人"
	policy, err := toDataScopePolicy(datascopesvc.PolicyRow{
		Id: "r1", Status: 2, Subject: "user:u1", SubjectLabel: "用户", Resource: "demo_grid",
		ResourceLabel: "网格", Column: &column, ColumnLabel: &columnLabel, ValueKey: &valueKey,
		PluginKey: &pluginKey, PluginLabel: &pluginLabel, Remark: "备注", CreatedAt: now, UpdatedAt: now,
	})
	if err != nil || policy.Id != "r1" || policy.Column == nil || *policy.Column != "id" || policy.Status != 2 {
		t.Fatalf("toDataScopePolicy: %+v %v", policy, err)
	}
	names, err := toDataScopeNames([]datascopesvc.NameMine{{ID: "d1", Name: "部门", Mine: true}})
	if err != nil || len(names) != 1 || names[0].Name != "部门" || !names[0].Mine {
		t.Fatalf("toDataScopeNames: %+v %v", names, err)
	}
}

func TestDataScopePreviewMapper(t *testing.T) {
	now := gtime.NewFromTime(gtime.Now().Time)
	source := &datascopesvc.PreviewResult{
		Visible: 2, Total: 3, Condition: "id in (?)", Sample: []string{"1", "2"},
		Rules: []datascopesvc.RuleBreakdown{{ID: "r1", Subject: "user:u1", Matched: true, Effect: "filter", Detail: "ok", Values: []string{"1"}}},
		Rows:  []map[string]any{{"id": "1"}}, Warning: "warn",
		SQL: &datascopesvc.PreviewSQL{
			Count: datascopesvc.SQLPreview{Text: "select count(*)", Params: []any{"1"}},
			Rows:  datascopesvc.SQLPreview{Text: "select *", Params: []any{"1"}},
		},
		UserID: "u1", UserName: "用户", IsMe: false, Roles: []string{"角色"},
		Ancestors:     []datascopesvc.NameMine{{ID: "d1", Name: "上级", Mine: false}},
		Children:      []datascopesvc.NameMine{{ID: "d1", Name: "本部门", Mine: true}},
		ResourceLabel: "网格", TrialRule: &datascopesvc.TrialRuleInfo{Id: "r1", Status: 2, Subject: "user:u1", SubjectLabel: "用户"},
	}
	got, err := toDataScopePreview(source)
	if err != nil || got == nil {
		t.Fatalf("toDataScopePreview: %+v %v", got, err)
	}
	if got.Visible != 2 || got.SQL == nil || got.SQL.Count.Text != "select count(*)" ||
		got.TrialRule == nil || got.TrialRule.Id != "r1" || len(got.Ancestors) != 1 || !got.Children[0].Mine {
		t.Fatalf("预览映射不正确: %+v", got)
	}
	test, err := toDataScopePluginTest(&datascopesvc.PluginTest{
		PluginKey: "self", UserName: "用户", IsMe: true, Roles: []string{"角色"},
		Ancestors: []datascopesvc.NameMine{{ID: "d1", Name: "上级"}},
		Children:  []datascopesvc.NameMine{{ID: "d1", Name: "本部门", Mine: true}},
		Rows:      []map[string]string{{"value": "u1"}}, Message: "ok",
	})
	if err != nil || test == nil || test.PluginKey != "self" || len(test.Rows) != 1 || test.Rows[0]["value"] != "u1" {
		t.Fatalf("toDataScopePluginTest: %+v %v", test, err)
	}
	_ = now
}

func TestDataScopeReverseMappers(t *testing.T) {
	outputs, err := fromDataScopeOutputs([]v1.DataScopeOutput{{Key: "k", Value: "v"}})
	if err != nil || len(outputs) != 1 || outputs[0].Key != "k" || outputs[0].Value != "v" {
		t.Fatalf("fromDataScopeOutputs: %+v %v", outputs, err)
	}
	if ptr, err := fromDataScopeOutputsPtr(nil); err != nil || ptr != nil {
		t.Fatalf("nil 输出应保持 nil: %+v %v", ptr, err)
	}
	value := []v1.DataScopeOutput{{Key: "k", Value: "v"}}
	ptr, err := fromDataScopeOutputsPtr(&value)
	if err != nil || ptr == nil || len(*ptr) != 1 || (*ptr)[0].Key != "k" {
		t.Fatalf("fromDataScopeOutputsPtr: %+v %v", ptr, err)
	}
}
