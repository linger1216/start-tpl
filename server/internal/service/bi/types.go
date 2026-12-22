// Package bi 实现报表报告(BI)模块的数据源、分组映射、筛选条件、指标与查询引擎。
package bi

import (
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/model/bi"
)

// 常量别名,方便同包使用。
const (
	SourceTypeMySQL           = bi.SourceTypeMySQL
	SourceTypePostgreSQL      = bi.SourceTypePostgreSQL
	SourceTypeInternalRaw     = bi.SourceTypeInternalRaw
	SourceTypeInternalSubject = bi.SourceTypeInternalSubject
)

// Actor 是调用方身份。
type Actor = bi.Actor

// ListFilter 是列表接口的公共过滤条件。
type ListFilter struct {
	Page     int
	PageSize int
	Keyword  string
	Status   *int
	Scope    string
}

// DataSource 是数据源的一行业务数据。
type DataSource struct {
	ID            string
	Name          string
	SourceType    string
	RefID         string
	RefName       string
	Connection    bi.Connection
	Share         int
	Status        int
	CreatedBy     string
	UpdatedBy     string
	CreatedAt     *gtime.Time
	UpdatedAt     *gtime.Time
	CreatedByName string
	CanManage     bool
}

// DataSourceInput 是数据源创建/更新入参。
type DataSourceInput struct {
	Name       string
	SourceType string
	Connection bi.Connection
	Share      int
	Status     *int
}

// ProbeInput 是数据源探测入参。ID 可选,用于密码留空时沿用已保存的密码。
type ProbeInput struct {
	ID         string
	SourceType string
	Connection bi.Connection
}

// ImportDataSourceItem 是批量导入数据系统资源的一项入参。
type ImportDataSourceItem struct {
	Kind  string
	RefID string
}

// ImportSkippedItem 是批量导入中被跳过的一项及原因。
type ImportSkippedItem struct {
	RefID  string
	Reason string
}

// ImportDataSourcesResult 是批量导入的结果:成功生成的 BI 数据源与跳过项。
type ImportDataSourcesResult struct {
	Rows    []DataSource
	Skipped []ImportSkippedItem
}

// GroupMapping 是分组映射的一行业务数据。
type GroupMapping struct {
	ID            string
	Name          string
	Config        []bi.GroupMappingRow
	Share         int
	Status        int
	CreatedBy     string
	UpdatedBy     string
	CreatedAt     *gtime.Time
	UpdatedAt     *gtime.Time
	CreatedByName string
	CanManage     bool
}

// GroupMappingInput 是分组映射创建/更新入参。
type GroupMappingInput struct {
	Name   string
	Config []bi.GroupMappingRow
	Share  int
	Status *int
}

// Filter 是筛选条件的一行业务数据。
type Filter struct {
	ID            string
	Name          string
	Description   string
	Config        bi.FilterConfig
	Share         int
	Status        int
	CreatedBy     string
	UpdatedBy     string
	CreatedAt     *gtime.Time
	UpdatedAt     *gtime.Time
	CreatedByName string
	CanManage     bool
}

// FilterInput 是筛选条件创建/更新入参。
type FilterInput struct {
	Name        string
	Description string
	Config      bi.FilterConfig
	Share       int
	Status      *int
}

// Metric 是指标的一行业务数据。
type Metric struct {
	ID            string
	Name          string
	Description   string
	Config        bi.MetricConfig
	Share         int
	Status        int
	CreatedBy     string
	UpdatedBy     string
	CreatedAt     *gtime.Time
	UpdatedAt     *gtime.Time
	CreatedByName string
	CanManage     bool
}

// MetricInput 是指标创建/更新入参。
type MetricInput struct {
	Name        string
	Description string
	Config      bi.MetricConfig
	Share       int
	Status      *int
}

// MetricView 是指标预览/查询的视图参数。
type MetricView struct {
	TimeRange  *bi.TimeRange
	Page       int
	PageSize   int
	GroupValue string
}

// Sheet 是报表的一行业务数据。
type Sheet struct {
	ID            string
	Name          string
	Description   string
	Config        bi.SheetConfig
	Share         int
	Status        int
	CreatedBy     string
	UpdatedBy     string
	CreatedAt     *gtime.Time
	UpdatedAt     *gtime.Time
	CreatedByName string
	CanManage     bool
}

// SheetInput 是报表创建/更新入参。
type SheetInput struct {
	Name        string
	Description string
	Config      bi.SheetConfig
	Share       int
	Status      *int
}

// Report 是报告的一行业务数据。
type Report struct {
	ID            string
	Name          string
	Description   string
	Config        bi.ReportConfig
	Share         int
	Status        int
	CreatedBy     string
	UpdatedBy     string
	CreatedAt     *gtime.Time
	UpdatedAt     *gtime.Time
	CreatedByName string
	CanManage     bool
}

// ReportInput 是报告创建/更新入参。
type ReportInput struct {
	Name        string
	Description string
	Config      bi.ReportConfig
	Share       int
	Status      *int
}

// UserBrief 是分享/评论里展示的用户简要信息。
type UserBrief struct {
	ID    string
	Name  string
	Email string
}

// Share 是一行分享记录及其目标/用户信息。
type Share struct {
	ID            string
	TargetType    string
	TargetID      string
	TargetName    string
	FromUser      *UserBrief
	ToUser        *UserBrief
	Permission    string
	ParentShareID string
	ChildCount    int
	CreatedAt     *gtime.Time
}

// ShareInput 是批量创建分享的入参。
type ShareInput struct {
	TargetType    string
	TargetID      string
	ToUserIDs     []string
	Permission    string
	ParentShareID string
}

// ShareGrantee 是目标资源的直接接收人。
type ShareGrantee struct {
	ShareID    string
	UserID     string
	UserName   string
	UserEmail  string
	Permission string
	CreatedAt  *gtime.Time
}

// CommentMention 是评论里的一次 @提及。
type CommentMention struct {
	ID     string
	UserID string
	User   UserBrief
}

// Comment 是一条评论及其用户、提及与回复。
type Comment struct {
	ID         string
	TargetType string
	TargetID   string
	UserID     string
	Content    string
	ParentID   string
	Status     int
	CreatedAt  *gtime.Time
	UpdatedAt  *gtime.Time
	User       UserBrief
	Mentions   []CommentMention
	Replies    []Comment
}

// CommentInput 是创建评论入参。
type CommentInput struct {
	TargetType string
	TargetID   string
	Content    string
	ParentID   string
	Mentions   []string
}
