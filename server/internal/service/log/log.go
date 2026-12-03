// Package log 提供审计日志只读查询。
package log

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

type Filter struct {
	Path       string // 路由或资源路径
	OperatorID string
	Status     *int // 状态值
	Keyword    string
	StartTime  string
	EndTime    string
	Limit      int
}

func List(ctx context.Context, filter Filter) ([]entity.SysLog, error) {
	if filter.Status != nil && *filter.Status != 0 && *filter.Status != 1 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
	}
	limit := filter.Limit
	if limit < 1 || limit > 500 {
		limit = 200
	}
	cols := dao.SysLog.Columns()
	model := dao.SysLog.Ctx(ctx)
	if filter.Path != "" {
		model = model.Where(cols.Path, filter.Path)
	}
	if filter.OperatorID != "" {
		model = model.Where(cols.OperatorId, filter.OperatorID)
	}
	if filter.Status != nil {
		model = model.Where(cols.Status, *filter.Status)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		model = model.Where("(label LIKE ? OR path LIKE ? OR target LIKE ? OR operator_name LIKE ? OR trace_id LIKE ?)", pattern, pattern, pattern, pattern, pattern)
	}
	if start, err := parseTime(filter.StartTime); err != nil {
		return nil, err
	} else if start != nil {
		model = model.WhereGTE(cols.CreatedAt, start)
	}
	if end, err := parseTime(filter.EndTime); err != nil {
		return nil, err
	} else if end != nil {
		model = model.WhereLTE(cols.CreatedAt, end)
	}
	records, err := model.OrderDesc(cols.CreatedAt).Limit(limit).All()
	if err != nil {
		return nil, err
	}
	rows := make([]entity.SysLog, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var row entity.SysLog
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func parseTime(raw string) (*gtime.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if value, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return gtime.New(value), nil
		}
	}
	return nil, gerror.NewCode(consts.CodeBadRequest, "时间格式不正确")
}
