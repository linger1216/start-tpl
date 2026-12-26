package datascope

import (
	"testing"

	datascopesvc "stacktpl/server/internal/service/datascope"
)

// TestDataScopeMappersNormalizeEmptySlices 验证数据范围映射把 nil 集合归一为空数组并安全处理 nil 输入
func TestDataScopeMappersNormalizeEmptySlices(t *testing.T) {
	resources, err := toDataScopeResources([]datascopesvc.ResourceMeta{{Table: "demo_grid"}})
	if err != nil || len(resources) != 1 || resources[0].Columns == nil || len(resources[0].Columns) != 0 {
		t.Fatalf("资源列应归一为空数组: %+v %v", resources, err)
	}
	if emptyResources, err := toDataScopeResources(nil); err != nil || emptyResources == nil || len(emptyResources) != 0 {
		t.Fatalf("空资源列表应为空数组: %+v %v", emptyResources, err)
	}

	rows, err := toDataScopePluginRows([]datascopesvc.PluginRow{{Id: "p1"}})
	if err != nil || len(rows) != 1 || rows[0].OutputValues == nil || len(rows[0].OutputValues) != 0 {
		t.Fatalf("插件输出应归一为空数组: %+v %v", rows, err)
	}

	preview, err := toDataScopePreview(&datascopesvc.PreviewResult{})
	if err != nil || preview == nil {
		t.Fatalf("空预览映射失败: %+v %v", preview, err)
	}
	if preview.Sample == nil || preview.Rules == nil || preview.Rows == nil || preview.Roles == nil ||
		preview.Ancestors == nil || preview.Children == nil {
		t.Fatalf("预览集合字段应归一为空数组: %+v", preview)
	}
	if nilPreview, err := toDataScopePreview(nil); err != nil || nilPreview != nil {
		t.Fatalf("nil 预览输入应返回 nil: %+v %v", nilPreview, err)
	}

	pluginTest, err := toDataScopePluginTest(&datascopesvc.PluginTest{})
	if err != nil || pluginTest == nil {
		t.Fatalf("空插件试跑映射失败: %+v %v", pluginTest, err)
	}
	if pluginTest.Roles == nil || pluginTest.Ancestors == nil || pluginTest.Children == nil || pluginTest.Rows == nil {
		t.Fatalf("插件试跑集合字段应归一为空数组: %+v", pluginTest)
	}
	if nilTest, err := toDataScopePluginTest(nil); err != nil || nilTest != nil {
		t.Fatalf("nil 插件试跑输入应返回 nil: %+v %v", nilTest, err)
	}
}
