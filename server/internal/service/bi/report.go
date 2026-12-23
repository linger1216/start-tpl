package bi

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
)

var supportedReportCanvases = map[string]bool{
	"grid": true, "white": true, "dot": true, "transparent": true,
}

func decodeReportRecord(record gdb.Record) (Report, error) {
	item := Report{
		ResourceMeta: resourceMetaFromRecord(record),
	}
	if err := decodeJSONDocument(recordString(record, "config_json"), "报告配置", &item.Config); err != nil {
		return Report{}, err
	}
	item.Config = normalizeReportConfig(item.Config)
	return item, nil
}

func normalizeReportConfig(config bi.ReportConfig) bi.ReportConfig {
	if config.Components == nil {
		config.Components = []map[string]any{}
	}
	return config
}

func validateReportConfig(config bi.ReportConfig) error {
	canvas := strings.TrimSpace(config.Canvas)
	if canvas != "" && !supportedReportCanvases[canvas] {
		return badRequestError("不支持的画布类型: " + config.Canvas)
	}
	return nil
}

func truncateReportName(value string) string {
	runes := []rune(value)
	if len(runes) <= 191 {
		return value
	}
	return string(runes[:191])
}

// ListReports 返回当前用户可见报告分页列表。
func ListReports(ctx context.Context, actor Actor, filter ListFilter) ([]Report, int, error) {
	return listResourceItems(ctx, reportKind, actor, filter, decodeReportRecord, func(item *Report) *ResourceMeta {
		return &item.ResourceMeta
	})
}

// GetReport 读取一条可见报告。
func GetReport(ctx context.Context, actor Actor, id string) (Report, error) {
	return getResourceItem(ctx, reportKind, actor, id, "报告", decodeReportRecord, func(item *Report) *ResourceMeta {
		return &item.ResourceMeta
	})
}

// CreateReport 新建报告。
func CreateReport(ctx context.Context, actor Actor, input ReportInput) (Report, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Report{}, badRequestError("报告名称不能为空")
	}
	config := normalizeReportConfig(input.Config)
	if err := validateReportConfig(config); err != nil {
		return Report{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, 1))
	if err != nil {
		return Report{}, err
	}
	document, err := encodeJSONDocument(config, "报告配置")
	if err != nil {
		return Report{}, err
	}
	id, err := insertResourceRow(ctx, reportKind, actor, g.Map{
		"name":        name,
		"description": strings.TrimSpace(input.Description),
		"config_json": document,
		"share":       normalizeResourceShare(input.Share),
		"status":      status,
	})
	if err != nil {
		return Report{}, err
	}
	return GetReport(ctx, actor, id)
}

// UpdateReport 更新报告。
func UpdateReport(ctx context.Context, actor Actor, id string, input ReportInput) (Report, error) {
	previous, err := getManagedResource(ctx, reportKind, actor, id, "报告", decodeReportRecord)
	if err != nil {
		return Report{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Report{}, badRequestError("报告名称不能为空")
	}
	config := normalizeReportConfig(input.Config)
	if err = validateReportConfig(config); err != nil {
		return Report{}, err
	}
	status, err := normalizeResourceStatus(resolveResourceStatus(input.Status, previous.Status))
	if err != nil {
		return Report{}, err
	}
	document, err := encodeJSONDocument(config, "报告配置")
	if err != nil {
		return Report{}, err
	}
	if err = updateResourceRow(ctx, reportKind, actor, id, g.Map{
		"name":        name,
		"description": strings.TrimSpace(input.Description),
		"config_json": document,
		"share":       normalizeResourceShare(input.Share),
		"status":      status,
	}); err != nil {
		return Report{}, err
	}
	return GetReport(ctx, actor, id)
}

// RemoveReport 软删报告,并连带失效关联分享。
func RemoveReport(ctx context.Context, actor Actor, id string) error {
	return removeManagedResource(ctx, reportKind, actor, id, "报告", func() error {
		return invalidateTargetShares(ctx, bi.TargetTypeReport, id)
	})
}

// CloneReport 复制报告:名称追加 "-复制",新 owner 持有且不共享。
func CloneReport(ctx context.Context, actor Actor, id string) (Report, error) {
	source, err := getManagedResource(ctx, reportKind, actor, id, "报告", decodeReportRecord)
	if err != nil {
		return Report{}, err
	}
	document, err := encodeJSONDocument(normalizeReportConfig(source.Config), "报告配置")
	if err != nil {
		return Report{}, err
	}
	newID, err := insertResourceRow(ctx, reportKind, actor, g.Map{
		"name":        truncateReportName(source.Name + "-复制"),
		"description": source.Description,
		"config_json": document,
		"share":       0,
		"status":      1,
	})
	if err != nil {
		return Report{}, err
	}
	return GetReport(ctx, actor, newID)
}
