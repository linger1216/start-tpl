// Package bi 定义报表报告(BI)模块的共享值类型与常量。
// 这些类型同时被 api/v1 与 service 使用,不包含任何数据库或权限逻辑。
package bi

// 数据源类型。
const (
	SourceTypeMySQL      = "mysql"
	SourceTypePostgreSQL = "postgresql"
	// SourceTypeInternalRaw 引用数据系统的原始数据(data_raw 虚拟表)。
	SourceTypeInternalRaw = "internal_raw"
	// SourceTypeInternalSubject 引用数据系统的主体档案(data_subject 虚拟表)。
	SourceTypeInternalSubject = "internal_subject"
)

// 分享目标类型,与 bi_share.target_type 保持一致。
const (
	TargetTypeMetric = "METRIC"
	TargetTypeSheet  = "SHEET"
	TargetTypeReport = "REPORT"
)

// 列表可见范围。
const (
	ScopeAll        = "all"
	ScopeOwned      = "owned"
	ScopeSharedByMe = "sharedByMe"
	ScopeSharedToMe = "sharedToMe"
)

// SEP 是多分组字段拼接复合分组键的分隔符。
const SEP = "\x00"

// 聚合类型与合计策略。
const (
	AggregationSum   = "SUM"
	AggregationAvg   = "AVG"
	AggregationCount = "COUNT"
	AggregationMax   = "MAX"
	AggregationMin   = "MIN"

	TotalStrategyNone = "NONE"
)

// 变体名称。
const (
	VariantCurrent = "current"
	VariantLY      = "ly"
	VariantLP      = "lp"
	VariantYoY     = "yoy"
	VariantMoM     = "mom"
	VariantShare   = "share"
)

// 比较与分组常量。
const (
	LogicAnd = "AND"
	LogicOr  = "OR"
)

// Actor 是调用方身份。ID 是登录用户;Admin 表示管理员,可见全部资源并可管理他人资源。
type Actor struct {
	ID    string
	Admin bool
}

// Connection 是外部数据库数据源的连接参数。
// Password 只在保存时写入数据库;接口返回时始终置空,更新时留空表示保留原值。
type Connection struct {
	Host     string `json:"host" p:"主机" v:"required|max-length:255"`
	Port     int    `json:"port" p:"端口" v:"required|between:1,65535"`
	Database string `json:"database" p:"数据库名" v:"required|max-length:128"`
	Username string `json:"username" p:"用户名" v:"required|max-length:128"`
	Password string `json:"password" p:"密码" v:"max-length:255"`
}

// GroupMappingRow 是分组映射的单条 source → target 规则。
type GroupMappingRow struct {
	Source string `json:"source" p:"源值" v:"required|max-length:191"`
	Target string `json:"target" p:"目标值" v:"required|max-length:191"`
}

// FilterJoin 是筛选条件中的关联表配置。
type FilterJoin struct {
	Type  string `json:"type" p:"连接方式"`
	Table string `json:"table" p:"关联表"`
	Alias string `json:"alias" p:"别名"`
	On    string `json:"on" p:"连接条件"`
}

// ConditionNode 是筛选条件树的节点:条件组带 logic+items,叶子带 field/operator/value。
type ConditionNode struct {
	Logic    string          `json:"logic,omitempty"`
	Items    []ConditionNode `json:"items,omitempty"`
	Field    string          `json:"field,omitempty"`
	Operator string          `json:"operator,omitempty"`
	Value    any             `json:"value,omitempty"`
}

// IsConditionGroup 判断节点是否为条件组;叶子的 field 与 operator 必有值。
func (n ConditionNode) IsConditionGroup() bool {
	return n.Field == "" && n.Operator == ""
}

// FilterConfig 是筛选条件的配置结构。
type FilterConfig struct {
	DataSourceID  string         `json:"dataSourceId"`
	MainTableName string         `json:"mainTableName"`
	Joins         []FilterJoin   `json:"joins"`
	Conditions    *ConditionNode `json:"conditions,omitempty"`
}

// MetricGroup 是指标的分组字段配置。
type MetricGroup struct {
	Field          string `json:"field"`
	GroupMappingID string `json:"groupMappingId"`
	ForceFill      bool   `json:"forceFill"`
}

// Aggregation 是指标的聚合配置;COUNT 无 field。
type Aggregation struct {
	Type  string `json:"type"`
	Field string `json:"field,omitempty"`
}

// TotalConfig 是合计行某变体的汇总策略。
type TotalConfig struct {
	Variant  string `json:"variant"`
	Strategy string `json:"strategy"`
}

// TimeRange 是查询时间范围,日期格式为 YYYY-MM-DD 或 RFC3339。
type TimeRange struct {
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

// MetricFilter 是指标内嵌的关联与条件。
type MetricFilter struct {
	Joins      []FilterJoin   `json:"joins"`
	Conditions *ConditionNode `json:"conditions,omitempty"`
}

// MetricConfig 是指标的完整查询配置。
type MetricConfig struct {
	DataSourceID     string        `json:"dataSourceId"`
	MainTableName    string        `json:"mainTableName"`
	SearchTimeField  string        `json:"searchTimeField"`
	Groups           []MetricGroup `json:"groups"`
	Aggregation      []Aggregation `json:"aggregation"`
	Filter           MetricFilter  `json:"filter"`
	Total            []TotalConfig `json:"total,omitempty"`
	DefaultTimeRange *TimeRange    `json:"defaultTimeRange,omitempty"`
}

// PreviewRow 是指标预览的一行数据。Total 使用指针以便 NONE 策略输出 null。
type PreviewRow struct {
	Group   string   `json:"group"`
	Current *float64 `json:"current"`
	LY      *float64 `json:"ly"`
	LP      *float64 `json:"lp"`
	YoY     *float64 `json:"yoy"`
	MoM     *float64 `json:"mom"`
	Share   *float64 `json:"share"`
}

// PreviewMeta 是 PreviewResult 的时间范围元信息。
type PreviewMeta struct {
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

// PreviewResult 是指标预览/查询的统一返回形状。
type PreviewResult struct {
	Rows    []PreviewRow `json:"rows"`
	Total   PreviewRow   `json:"total"`
	Columns []string     `json:"columns"`
	Meta    PreviewMeta  `json:"meta"`
}

// ProbeResult 是数据源连接探测结果。
type ProbeResult struct {
	OK        bool   `json:"ok"`
	Message   string `json:"message"`
	ElapsedMs int64  `json:"elapsedMs"`
}

// ColumnInfo 是外部数据源的一列信息。
type ColumnInfo struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Comment      string `json:"comment"`
	IsPrimaryKey bool   `json:"isPrimaryKey"`
}

// TableInfo 是外部数据源的一张表信息。
type TableInfo struct {
	Name    string       `json:"name"`
	Comment string       `json:"comment"`
	Columns []ColumnInfo `json:"columns"`
}

// SchemaResult 是数据源表结构列表。
type SchemaResult struct {
	Tables []TableInfo `json:"tables"`
}

// FieldValueItem 是字段提取出的一个去重值及其出现次数。
type FieldValueItem struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// FieldValuesResult 是字段去重值提取结果;Truncated 表示结果超过了 limit。
type FieldValuesResult struct {
	Values    []FieldValueItem `json:"values"`
	Truncated bool             `json:"truncated"`
}

// ImportableDatabaseSource 是可导入的数据库数据源(数据系统 database 数据源)。
type ImportableDatabaseSource struct {
	SourceID string `json:"sourceId"`
	Name     string `json:"name"`
	Engine   string `json:"engine"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Share    int    `json:"share"`
	Imported bool   `json:"imported"`
}

// ImportableRawSource 是可导入的原始数据数据源(数据系统任意类型数据源)。
type ImportableRawSource struct {
	SourceID   string `json:"sourceId"`
	Name       string `json:"name"`
	SourceType string `json:"sourceType"`
	FieldCount int    `json:"fieldCount"`
	RowCount   int    `json:"rowCount"`
	Imported   bool   `json:"imported"`
}

// ImportableSubject 是可导入的主体档案类型。
type ImportableSubject struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	FieldCount int    `json:"fieldCount"`
	RowCount   int    `json:"rowCount"`
	Imported   bool   `json:"imported"`
}

// ImportableDataSources 是可导入的数据系统资源清单。
type ImportableDataSources struct {
	Databases  []ImportableDatabaseSource `json:"databases"`
	RawSources []ImportableRawSource      `json:"rawSources"`
	Subjects   []ImportableSubject        `json:"subjects"`
}

// UserBrief 是分享/评论里展示的用户简要信息。
type UserBrief struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// SheetColumnFormat 是列节点数字前后缀格式。
type SheetColumnFormat struct {
	Prefix string `json:"prefix,omitempty"`
	Suffix string `json:"suffix,omitempty"`
}

// SheetColumnConfig 是报表列树节点;父节点无 mode,叶子带 mode 与 data。
// Data 保留原始 JSON 形状(group/user 为对象,formula 为 token 数组,metric 为 {id,variant})。
type SheetColumnConfig struct {
	ID         string              `json:"id"`
	Label      string              `json:"label"`
	Mode       string              `json:"mode,omitempty"`
	Data       any                 `json:"data,omitempty"`
	Children   []SheetColumnConfig `json:"children,omitempty"`
	Format     *SheetColumnFormat  `json:"format,omitempty"`
	SearchTime *TimeRange          `json:"searchTime,omitempty"`
	Appearance map[string]any      `json:"appearance,omitempty"`
	Sort       string              `json:"sort,omitempty"`
}

// SheetTotalConfig 是报表合计配置:每个变体一个聚合策略。
type SheetTotalConfig struct {
	Enabled    bool              `json:"enabled"`
	Strategies map[string]string `json:"strategies,omitempty"`
}

// SheetConfig 是报表的完整配置。
type SheetConfig struct {
	Columns    []SheetColumnConfig `json:"columns"`
	Total      SheetTotalConfig    `json:"total"`
	Appearance map[string]any      `json:"appearance,omitempty"`
}

// SheetPreviewColumn 是报表预览请求里对某列的指标引用。
type SheetPreviewColumn struct {
	ColumnID  string     `json:"columnId" p:"列 ID" v:"required|max-length:64"`
	MetricID  string     `json:"metricId" p:"指标 ID" v:"required|max-length:36"`
	TimeRange *TimeRange `json:"timeRange" p:"时间范围"`
}

// SheetPreviewResult 是报表预览结果:按列 ID 输出行与合计。
type SheetPreviewResult struct {
	Rows   map[string][]PreviewRow `json:"rows"`
	Totals map[string]PreviewRow   `json:"totals"`
}

// SheetCompatResult 是新指标能否加入已有报表列树的检查结果。
type SheetCompatResult struct {
	OK       bool     `json:"ok"`
	Reason   string   `json:"reason,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// ReportConfig 是画布报告的配置;组件对象保持原始形状以免编辑器字段丢失。
type ReportConfig struct {
	Components []map[string]any `json:"components"`
	Canvas     string           `json:"canvas"`
	Width      float64          `json:"width"`
	Height     float64          `json:"height"`
}
