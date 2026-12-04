package datascope

import (
	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	datascopesvc "stacktpl/server/internal/service/datascope"
)

func toDataScopeResources(rows []datascopesvc.ResourceMeta) ([]v1.DataScopeResource, error) {
	items, err := convert.MapStructs[v1.DataScopeResource](rows)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].Columns == nil {
			items[i].Columns = []v1.DataScopeResourceColumn{}
		}
	}
	return items, nil
}

func toDataScopePlugins(rows []datascopesvc.PluginInfo) ([]v1.DataScopePluginOption, error) {
	return convert.MapStructs[v1.DataScopePluginOption](rows)
}

func toDataScopePluginRows(rows []datascopesvc.PluginRow) ([]v1.DataScopePluginRow, error) {
	items, err := convert.MapStructs[v1.DataScopePluginRow](rows)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].OutputValues == nil {
			items[i].OutputValues = []v1.DataScopeOutput{}
		}
	}
	return items, nil
}

func toDataScopePluginRow(row datascopesvc.PluginRow) (v1.DataScopePluginRow, error) {
	item, err := convert.MapStruct[v1.DataScopePluginRow](row)
	if err != nil {
		return item, err
	}
	if item.OutputValues == nil {
		item.OutputValues = []v1.DataScopeOutput{}
	}
	return item, nil
}

func toDataScopePolicies(rows []datascopesvc.PolicyRow) ([]v1.DataScopePolicy, error) {
	return convert.MapStructs[v1.DataScopePolicy](rows)
}

func toDataScopePolicy(row datascopesvc.PolicyRow) (v1.DataScopePolicy, error) {
	return convert.MapStruct[v1.DataScopePolicy](row)
}

func toDataScopePreview(row *datascopesvc.PreviewResult) (*v1.DataScopePreview, error) {
	out, err := convert.MapStructPtr[v1.DataScopePreview](row)
	if err != nil || out == nil {
		return out, err
	}
	normalizeDataScopePreview(out)
	return out, nil
}

func normalizeDataScopePreview(out *v1.DataScopePreview) {
	if out.Sample == nil {
		out.Sample = []string{}
	}
	if out.Rules == nil {
		out.Rules = []v1.DataScopeRule{}
	}
	if out.Rows == nil {
		out.Rows = []map[string]any{}
	}
	if out.Roles == nil {
		out.Roles = []string{}
	}
	if out.Ancestors == nil {
		out.Ancestors = []v1.DataScopeNameMine{}
	}
	if out.Children == nil {
		out.Children = []v1.DataScopeNameMine{}
	}
}

func toDataScopeNames(rows []datascopesvc.NameMine) ([]v1.DataScopeNameMine, error) {
	return convert.MapStructs[v1.DataScopeNameMine](rows)
}

func toDataScopePluginTest(row *datascopesvc.PluginTest) (*v1.DataScopePluginTest, error) {
	out, err := convert.MapStructPtr[v1.DataScopePluginTest](row)
	if err != nil || out == nil {
		return out, err
	}
	if out.Roles == nil {
		out.Roles = []string{}
	}
	if out.Ancestors == nil {
		out.Ancestors = []v1.DataScopeNameMine{}
	}
	if out.Children == nil {
		out.Children = []v1.DataScopeNameMine{}
	}
	if out.Rows == nil {
		out.Rows = []map[string]string{}
	}
	return out, nil
}

func fromDataScopeOutputs(rows []v1.DataScopeOutput) ([]datascopesvc.Output, error) {
	return convert.MapStructs[datascopesvc.Output](rows)
}

func fromDataScopeOutputsPtr(rows *[]v1.DataScopeOutput) (*[]datascopesvc.Output, error) {
	if rows == nil {
		return nil, nil
	}
	items, err := fromDataScopeOutputs(*rows)
	if err != nil {
		return nil, err
	}
	return &items, nil
}
