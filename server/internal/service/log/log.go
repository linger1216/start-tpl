// Package log 提供审计日志只读查询。
package log

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/convert"
)

type Filter struct {
	Path       string // 路由或资源路径
	OperatorID string
	Status     *int // 状态值
	Keyword    string
	StartTime  string
	EndTime    string
	Page       int
	PageSize   int
}

// Row 对应 sys_log 的一行（含 before/after 快照）。
type Row struct {
	Id           string
	TraceId      string
	Path         string
	Label        string
	Type         string
	OperatorId   string
	OperatorName string
	Ip           string
	Target       string
	Status       int
	ErrorCode    string
	ErrorMessage string
	Input        string
	BeforeData   *string
	AfterData    *string
	DurationMs   int
	CreatedAt    *gtime.Time
}

func buildQuery(ctx context.Context, filter Filter) (*gdb.Model, error) {
	if filter.Status != nil && *filter.Status != 0 && *filter.Status != 1 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
	}
	model := g.DB().Model("sys_log").Ctx(ctx)
	if filter.Path != "" {
		model = model.Where("path", filter.Path)
	}
	if filter.OperatorID != "" {
		model = model.Where("operator_id", filter.OperatorID)
	}
	if filter.Status != nil {
		model = model.Where("status", *filter.Status)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		pattern := "%" + convert.EscapeLike(keyword) + "%"
		model = model.Where("(label LIKE ? ESCAPE '!' OR path LIKE ? ESCAPE '!' OR target LIKE ? ESCAPE '!' OR operator_name LIKE ? ESCAPE '!' OR trace_id LIKE ? ESCAPE '!')", pattern, pattern, pattern, pattern, pattern)
	}
	if start, err := parseTime(filter.StartTime); err != nil {
		return nil, err
	} else if start != nil {
		model = model.WhereGTE("created_at", start)
	}
	if end, err := parseTime(filter.EndTime); err != nil {
		return nil, err
	} else if end != nil {
		model = model.WhereLTE("created_at", end)
	}
	return model, nil
}

func recordText(record gdb.Record, key string) string {
	if record[key] == nil || record[key].IsNil() {
		return ""
	}
	return record[key].String()
}

func optionalText(record gdb.Record, key string) *string {
	value := recordText(record, key)
	if value == "" {
		return nil
	}
	return &value
}

func rowFromRecord(record gdb.Record) Row {
	return Row{
		Id:           record["id"].String(),
		TraceId:      recordText(record, "trace_id"),
		Path:         record["path"].String(),
		Label:        recordText(record, "label"),
		Type:         recordText(record, "type"),
		OperatorId:   recordText(record, "operator_id"),
		OperatorName: recordText(record, "operator_name"),
		Ip:           recordText(record, "ip"),
		Target:       recordText(record, "target"),
		Status:       record["status"].Int(),
		ErrorCode:    recordText(record, "error_code"),
		ErrorMessage: recordText(record, "error_message"),
		Input:        recordText(record, "input"),
		BeforeData:   optionalText(record, "before_data"),
		AfterData:    optionalText(record, "after_data"),
		DurationMs:   record["duration_ms"].Int(),
		CreatedAt:    record["created_at"].GTime(),
	}
}

func scanRows(records []gdb.Record) []Row {
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		rows = append(rows, rowFromRecord(record))
	}
	return rows
}

// Page 返回分页日志与总条数。
func Page(ctx context.Context, filter Filter) ([]Row, int, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	model, err := buildQuery(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	total, err := model.Clone().Count()
	if err != nil {
		return nil, 0, err
	}
	records, err := model.OrderDesc("created_at").OrderDesc("id").Page(page, pageSize).All()
	if err != nil {
		return nil, 0, err
	}
	return scanRows(records), total, nil
}

func parseTime(raw string) (*gtime.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	if value, ok := convert.ParseTime(raw); ok {
		return gtime.New(value), nil
	}
	return nil, gerror.NewCode(consts.CodeBadRequest, fmt.Sprintf("时间格式不正确: %s", raw))
}
