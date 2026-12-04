package v1

import "github.com/gogf/gf/v2/frame/g"

type DataScopeResourcesReq struct {
	g.Meta `path:"/data-scope/resources" method:"get" tags:"DataScope" summary:"可配置资源表"`
}

type DataScopeResourcesRes struct {
	Rows []DataScopeResource `json:"rows"`
}

type DataScopePluginsReq struct {
	g.Meta `path:"/data-scope/plugins" method:"get" tags:"DataScope" summary:"规则可选值域插件"`
}

type DataScopePluginsRes struct {
	Rows []DataScopePluginOption `json:"rows"`
}

type ListDataScopePoliciesReq struct {
	g.Meta `path:"/data-scope/policies" method:"get" tags:"DataScope" summary:"数据范围规则"`
}

type ListDataScopePoliciesRes struct {
	Rows []DataScopePolicy `json:"rows"`
}

type CreateDataScopePolicyReq struct {
	g.Meta    `path:"/data-scope/policies" method:"post" tags:"DataScope" summary:"新增数据范围规则"`
	Subject   string  `json:"subject" p:"主体" v:"required|max-length:48"`
	Resource  string  `json:"resource" p:"资源表" v:"required|max-length:64"`
	Column    *string `json:"column" p:"判据列" v:"max-length:64"`
	ValueKey  *string `json:"valueKey" p:"值域 key" v:"max-length:64"`
	PluginKey *string `json:"pluginKey" p:"值域插件" v:"max-length:64"`
	Remark    *string `json:"remark" p:"说明" v:"max-length:255"`
	Status    *int    `json:"status" p:"状态" v:"in:0,1,2"`
}

type CreateDataScopePolicyRes = DataScopePolicy

type UpdateDataScopePolicyReq struct {
	g.Meta    `path:"/data-scope/policies/{id}" method:"patch" tags:"DataScope" summary:"修改数据范围规则"`
	Id        string  `json:"id" in:"path" p:"ID" v:"required"`
	Subject   *string `json:"subject" p:"主体" v:"max-length:48"`
	Resource  *string `json:"resource" p:"资源表" v:"max-length:64"`
	Column    *string `json:"column" p:"判据列" v:"max-length:64"`
	ValueKey  *string `json:"valueKey" p:"值域 key" v:"max-length:64"`
	PluginKey *string `json:"pluginKey" p:"值域插件" v:"max-length:64"`
	Remark    *string `json:"remark" p:"说明" v:"max-length:255"`
	Status    *int    `json:"status" p:"状态" v:"in:0,1,2"`
}

type UpdateDataScopePolicyRes struct {
	Id      string `json:"id"`
	Status  int    `json:"status"`
	Demoted bool   `json:"demoted"`
}

type RemoveDataScopePoliciesReq struct {
	g.Meta `path:"/data-scope/policies" method:"delete" tags:"DataScope" summary:"删除数据范围规则"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required"`
}

type RemoveDataScopePoliciesRes struct {
	Removed int `json:"removed"`
}

type PreviewDataScopeReq struct {
	g.Meta      `path:"/data-scope/preview" method:"get" tags:"DataScope" summary:"预览数据范围"`
	Resource    string `json:"resource" p:"资源表" v:"required|max-length:64"`
	RuleId      string `json:"ruleId" p:"规则 ID" v:"max-length:36"`
	UserId      string `json:"userId" p:"预览用户" v:"max-length:36"`
	SampleLimit int    `json:"sampleLimit" p:"样张数" v:"between:0,20"`
	WithRows    bool   `json:"withRows" p:"是否取样张"`
}

type PreviewDataScopeRes struct {
	*DataScopePreview
}

type ListDataPluginsReq struct {
	g.Meta `path:"/data-plugins" method:"get" tags:"DataPlugin" summary:"值域插件清单"`
}

type ListDataPluginsRes struct {
	Builtin []DataScopePluginOption `json:"builtin"`
	Custom  []DataScopePluginRow    `json:"custom"`
}

type TestDataPluginReq struct {
	g.Meta    `path:"/data-plugins/{pluginKey}/evaluation" method:"get" tags:"DataPlugin" summary:"试跑值域插件"`
	PluginKey string `json:"pluginKey" in:"path" p:"插件标识" v:"required|max-length:64"`
}

type TestDataPluginRes struct {
	*DataScopePluginTest
}

type CreateDataPluginReq struct {
	g.Meta       `path:"/data-plugins" method:"post" tags:"DataPlugin" summary:"新增值域插件"`
	PluginKey    string            `json:"pluginKey" p:"插件标识" v:"required|max-length:64"`
	Label        string            `json:"label" p:"名称" v:"required|max-length:64"`
	OutputValues []DataScopeOutput `json:"outputValues" p:"输出值"`
	Remark       *string           `json:"remark" p:"说明" v:"max-length:255"`
	Status       *int              `json:"status" p:"状态" v:"in:0,1"`
}

type CreateDataPluginRes = DataScopePluginRow

type UpdateDataPluginReq struct {
	g.Meta       `path:"/data-plugins/{pluginKey}" method:"patch" tags:"DataPlugin" summary:"修改值域插件"`
	PluginKey    string             `json:"pluginKey" in:"path" p:"插件标识" v:"required"`
	Label        *string            `json:"label" p:"名称" v:"max-length:64"`
	OutputValues *[]DataScopeOutput `json:"outputValues" p:"输出值"`
	Remark       *string            `json:"remark" p:"说明" v:"max-length:255"`
	Status       *int               `json:"status" p:"状态" v:"in:0,1"`
}

type UpdateDataPluginRes struct {
	PluginKey string `json:"pluginKey"`
}

type RemoveDataPluginsReq struct {
	g.Meta     `path:"/data-plugins" method:"delete" tags:"DataPlugin" summary:"删除值域插件"`
	PluginKeys string `json:"pluginKeys" in:"query" p:"插件标识列表" v:"required"`
	Force      bool   `json:"force" in:"query" p:"强制删除"`
}

type RemoveDataPluginsRes struct {
	Removed int `json:"removed"`
}
