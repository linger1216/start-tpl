package v1

import "github.com/gogf/gf/v2/os/gtime"

// DataScopeOutput 是值域插件的一项静态输出。
type DataScopeOutput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// DataScopeResourceColumn 是资源表的一列。
type DataScopeResourceColumn struct {
	Column   string `json:"column"`
	Label    string `json:"label"`
	DataType string `json:"dataType"`
}

// DataScopeResource 是可配置资源表。
type DataScopeResource struct {
	Table   string                    `json:"table"`
	Label   string                    `json:"label"`
	PK      string                    `json:"pk"`
	Columns []DataScopeResourceColumn `json:"columns"`
}

// DataScopePluginOption 是规则编辑器里的插件选项。
type DataScopePluginOption struct {
	Key       string   `json:"key"`
	Label     string   `json:"label"`
	ValueKeys []string `json:"valueKeys"`
	Builtin   bool     `json:"builtin"`
}

// DataScopePluginRow 是自定义值域插件台账行。
type DataScopePluginRow struct {
	Id           string            `json:"id"`
	PluginKey    string            `json:"pluginKey"`
	Label        string            `json:"label"`
	OutputValues []DataScopeOutput `json:"outputValues"`
	Status       int               `json:"status"`
	Remark       string            `json:"remark"`
	CreatedAt    *gtime.Time       `json:"createdAt"`
	UpdatedAt    *gtime.Time       `json:"updatedAt"`
}

// DataScopePolicy 是数据范围规则台账行。
type DataScopePolicy struct {
	Id            string      `json:"id"`
	Status        int         `json:"status"`
	Subject       string      `json:"subject"`
	SubjectLabel  string      `json:"subjectLabel"`
	Resource      string      `json:"resource"`
	ResourceLabel string      `json:"resourceLabel"`
	Column        *string     `json:"column"`
	ColumnLabel   *string     `json:"columnLabel"`
	ValueKey      *string     `json:"valueKey"`
	PluginKey     *string     `json:"pluginKey"`
	PluginLabel   *string     `json:"pluginLabel"`
	Remark        string      `json:"remark"`
	CreatedAt     *gtime.Time `json:"createdAt"`
	UpdatedAt     *gtime.Time `json:"updatedAt"`
}

// DataScopeSQLPreview 是预览 SQL 与绑定参数。
type DataScopeSQLPreview struct {
	Text   string `json:"text"`
	Params []any  `json:"params"`
}

// DataScopePreviewSQL 是计数与样张查询的 SQL。
type DataScopePreviewSQL struct {
	Count DataScopeSQLPreview `json:"count"`
	Rows  DataScopeSQLPreview `json:"rows"`
}

// DataScopeRule 是单条规则的试算账。
type DataScopeRule struct {
	ID      string   `json:"id"`
	Subject string   `json:"subject"`
	Matched bool     `json:"matched"`
	Effect  string   `json:"effect"`
	Detail  string   `json:"detail"`
	Values  []string `json:"values"`
}

// DataScopeNameMine 是部门名称及是否直接所属。
type DataScopeNameMine struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	Mine bool   `json:"mine"`
}

// DataScopeTrialRule 标识本次额外参与试算的规则。
type DataScopeTrialRule struct {
	Id           string `json:"id"`
	Status       int    `json:"status"`
	Subject      string `json:"subject"`
	SubjectLabel string `json:"subjectLabel"`
}

// DataScopePreview 是数据范围试算结果。
type DataScopePreview struct {
	Visible       int                  `json:"visible"`
	Total         int                  `json:"total"`
	Condition     string               `json:"condition"`
	Sample        []string             `json:"sample"`
	Rules         []DataScopeRule      `json:"rules"`
	Rows          []map[string]any     `json:"rows"`
	Warning       string               `json:"warning,omitempty"`
	SQL           *DataScopePreviewSQL `json:"sql,omitempty"`
	UserID        string               `json:"userId"`
	UserName      string               `json:"userName"`
	IsMe          bool                 `json:"isMe"`
	Roles         []string             `json:"roles"`
	Ancestors     []DataScopeNameMine  `json:"ancestors"`
	Children      []DataScopeNameMine  `json:"children"`
	ResourceLabel string               `json:"resourceLabel"`
	TrialRule     *DataScopeTrialRule  `json:"trialRule"`
}

// DataScopePluginTest 是值域插件试跑结果。
type DataScopePluginTest struct {
	PluginKey string              `json:"pluginKey"`
	UserName  string              `json:"userName"`
	IsMe      bool                `json:"isMe"`
	Roles     []string            `json:"roles"`
	Ancestors []DataScopeNameMine `json:"ancestors"`
	Children  []DataScopeNameMine `json:"children"`
	Rows      []map[string]string `json:"rows"`
	Message   string              `json:"message,omitempty"`
}
